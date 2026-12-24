#!/usr/bin/env node
// Builds the Windows trial package: smartldar.exe, a private PostgreSQL and a file to double-click
// (see `smartldar trial`). Runs on Windows; needs Node.js 22+ and tar with xz support (part of Windows 11
// and Windows Server 2025).
//
//   node deploy/trial.mjs --version 0.2.0 --exe path\smartldar.exe [--out dist]
//                         [--crt DIR]       folder with vcruntime140.dll, vcruntime140_1.dll and msvcp140.dll
//                                           (default: the redistributable files of an installed Visual Studio)
//                         [--downloads DIR] keep the downloads here and use them again
import { spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { zip } from './archive.mjs';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const arg = (name, def) => { const i = process.argv.indexOf('--' + name); return i > 0 ? process.argv[i + 1] : def; };
const version = arg('version'), exe = arg('exe');
const out = path.resolve(arg('out', path.join(root, 'dist')));
const downloads = path.resolve(arg('downloads', fs.mkdtempSync(path.join(os.tmpdir(), 'smartldar-trial-'))));
const fail = msg => { console.error('trial: ' + msg); process.exit(1); };
if (!version || !/^\d+\.\d+\.\d+(-[0-9A-Za-z.]+)?$/.test(version)) fail('--version X.Y.Z[-pre] is required');
if (!exe || !fs.existsSync(exe)) fail('--exe: smartldar.exe not found');

// PostgreSQL as built by EDB, repackaged by the zonky embedded-postgres project. After a change of the version
// check the list of files below, the versions in deploy/windows/trial/licenses/README.txt and the LGPL sources.
const PG = {
  urls: ['https://repo1.maven.org/maven2/', 'https://repo.maven.apache.org/maven2/'].map(m => m + 'io/zonky/test/postgres/embedded-postgres-binaries-windows-amd64/18.7.0/embedded-postgres-binaries-windows-amd64-18.7.0.jar'),
  sha256: '789d0261833f6c1fc9ea9e0a882ba5ef5d49366144516a44ed6fd7461d08c3f8',
};
// The server, what it links to, and the two libraries initdb loads.
const PG_FILES = [
  ...['initdb.exe', 'pg_ctl.exe', 'postgres.exe', 'libpq.dll', 'icudt77.dll', 'icuin77.dll', 'icuuc77.dll', 'libcrypto-3-x64.dll', 'libssl-3-x64.dll',
    'libiconv-2.dll', 'libintl-9.dll', 'liblz4.dll', 'libxml2.dll', 'libzstd.dll', 'zlib1.dll'].map(f => 'bin/' + f),
  'lib/plpgsql.dll', 'lib/dict_snowball.dll', 'share/extension/plpgsql.control', 'share/extension/plpgsql--1.0.sql',
];
const PG_SHARE = /^share\/(?:timezone\/|timezonesets\/|tsearch_data\/|postgres\.bki$|errcodes\.txt$|sql_features\.txt$|[a-z_]+\.sql$|(?:postgresql|pg_hba|pg_ident)\.conf\.sample$)/;
const CRT = ['vcruntime140.dll', 'vcruntime140_1.dll', 'msvcp140.dll'];
// The LGPL asks for the sources to be offered next to the binaries.
const GNU = ['https://ftpmirror.gnu.org/', 'https://ftp.gnu.org/gnu/'];
const SOURCES = [
  { urls: GNU.map(m => m + 'libiconv/libiconv-1.19.tar.gz'), sha256: '88dd96a8c0464eca144fc791ae60cd31cd8ee78321e67397e25fc095c4a19aa6' },
  { urls: GNU.map(m => m + 'gettext/gettext-0.19.8.tar.xz'), sha256: '9c1781328238caa1685d7bc7a2e1dcf1c6c134e86b42ed554066734b621bd12f' },
];

async function download({ urls, sha256 }) {
  const file = path.join(downloads, path.basename(urls[0]));
  const good = () => fs.existsSync(file) && createHash('sha256').update(fs.readFileSync(file)).digest('hex') === sha256;
  for (const url of urls) {
    if (good()) break;
    console.log('trial: downloading ' + url);
    try {
      const res = await fetch(url);
      if (!res.ok) throw new Error('HTTP ' + res.status);
      fs.writeFileSync(file, Buffer.from(await res.arrayBuffer()));
      if (!good()) throw new Error('checksum mismatch');
    } catch (e) {
      console.warn(`trial: ${url}: ${e.message}`);
    }
  }
  return good() ? file : fail(path.basename(file) + ': no download with the expected checksum');
}
const tar = args => {
  // The tar of Windows, not the one of Git for Windows: only the first one reads zip (jar) files.
  const cmd = process.platform === 'win32' ? path.join(process.env.SystemRoot, 'System32', 'tar.exe') : 'tar';
  const r = spawnSync(cmd, args, { stdio: 'inherit' });
  if (r.status !== 0) fail(`tar ${args.join(' ')} failed (${r.error ? r.error.message : 'exit ' + r.status})`);
};
function crtFolder() {
  if (arg('crt')) return path.resolve(arg('crt'));
  const vswhere = path.join(process.env['ProgramFiles(x86)'] ?? '', 'Microsoft Visual Studio', 'Installer', 'vswhere.exe');
  const r = spawnSync(vswhere, ['-latest', '-products', '*', '-property', 'installationPath'], { encoding: 'utf8' });
  const redist = path.join((r.stdout ?? '').trim(), 'VC', 'Redist', 'MSVC');
  const found = r.status === 0 && fs.existsSync(redist) ? fs.readdirSync(redist).sort().reverse().flatMap(v => {
    const x64 = path.join(redist, v, 'x64');
    return fs.existsSync(x64) ? fs.readdirSync(x64).filter(d => /^Microsoft\.VC\d+\.CRT$/.test(d)).map(d => path.join(x64, d)) : [];
  }) : [];
  return found.find(d => CRT.every(f => fs.existsSync(path.join(d, f)))) ?? fail('no Visual C++ runtime found, give its folder with --crt');
}

fs.mkdirSync(downloads, { recursive: true });
fs.mkdirSync(out, { recursive: true });
const crt = crtFolder();
const [jar, ...sources] = await Promise.all([PG, ...SOURCES].map(download));
const work = fs.mkdtempSync(path.join(os.tmpdir(), 'smartldar-pg-'));
tar(['-xf', jar, '-C', work]);
const txz = fs.readdirSync(work).find(f => f.endsWith('.txz')) ?? fail('no .txz in the PostgreSQL package');
const pg = path.join(work, 'pgsql');
fs.mkdirSync(pg);
tar(['-xf', path.join(work, txz), '-C', pg]);

const walk = (dir, base = '') => fs.readdirSync(dir, { withFileTypes: true }).sort((a, b) => (a.name < b.name ? -1 : 1))
  .flatMap(e => (e.isDirectory() ? walk(path.join(dir, e.name), `${base}${e.name}/`) : [base + e.name]));
const missing = PG_FILES.filter(f => !fs.existsSync(path.join(pg, f)));
if (missing.length) fail('not in the PostgreSQL package: ' + missing.join(', '));

const own = path.join(root, 'deploy', 'windows', 'trial');
// Read by Windows Notepad and cmd: CR LF whatever the checkout has; a byte order mark tells Notepad the encoding.
const text = (file, bom) => Buffer.from((bom ? '\ufeff' : '') + fs.readFileSync(file, 'utf8').replace(/\r?\n/g, '\r\n').replaceAll('VERSION', version));
const base = `smartldar-${version}-windows-amd64-trial`;
const entries = [
  ['双击开始体验.cmd', text(path.join(own, 'start.cmd'))],
  ['体验说明.txt', text(path.join(own, 'readme.txt'), true)],
  ['smartldar.exe', fs.readFileSync(exe)],
  ...['LICENSE', 'NOTICE', 'THIRD-PARTY-NOTICES.md'].map(f => [f, fs.readFileSync(path.join(root, f))]),
  ...walk(path.join(own, 'licenses')).map(f => ['licenses/' + f, text(path.join(own, 'licenses', f), true)]),
  ...walk(pg).filter(f => PG_FILES.includes(f) || PG_SHARE.test(f)).map(f => ['pgsql/' + f, fs.readFileSync(path.join(pg, f))]),
  ...CRT.map(f => ['pgsql/bin/' + f, fs.readFileSync(path.join(crt, f))]),
].map(([name, data]) => ({ name: `${base}/${name}`, data, mode: /\.(exe|dll|cmd)$/.test(name) ? 0o755 : 0o644 }));
const r = spawnSync('git', ['log', '-1', '--format=%ct'], { cwd: root, encoding: 'utf8' });
const mtime = Number((r.stdout ?? '').trim()) || Math.floor(Date.now() / 1000);
const made = [[base + '.zip', zip(entries, mtime)],
  [`smartldar-${version}-trial-lgpl-sources.zip`, zip(sources.map(f => ({ name: path.basename(f), data: fs.readFileSync(f), mode: 0o644 })), mtime)]];
for (const [name, data] of made) {
  fs.writeFileSync(path.join(out, name), data);
  console.log(`${createHash('sha256').update(data).digest('hex')}  ${name}  (${(data.length / 1e6).toFixed(1)} MB)`);
}
fs.rmSync(work, { recursive: true, force: true });
