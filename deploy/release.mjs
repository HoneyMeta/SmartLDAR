#!/usr/bin/env node
// Builds SmartLDAR release archives: the web UI embedded in one static Go binary per platform, with the
// licences, docs and service samples, plus a source archive and SHA256SUMS. Needs Go 1.26, Node.js 22+, pnpm 10, git.
//
//   node deploy/release.mjs --version 0.1.0 [--out dist] [--targets linux/amd64,linux/arm64,windows/amd64]
//                           [--edition open|pro]  pro builds the commercial edition (needs the commercial sources)
//                           [--docs DIR]      PDFs in DIR go into docs/ of each archive (ASCII file names)
//                           [--skip-web]      reuse server/internal/webui/dist
//
// Archive times come from the last commit, so the same commit and toolchain give the same archives.
import { spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import zlib from 'node:zlib';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const arg = (name, def) => { const i = process.argv.indexOf('--' + name); return i > 0 ? process.argv[i + 1] : def; };
const flag = name => process.argv.includes('--' + name);
const version = arg('version');
const out = path.resolve(arg('out', path.join(root, 'dist')));
const targets = arg('targets', 'linux/amd64,linux/arm64,windows/amd64').split(',').map(s => s.trim()).filter(Boolean);
const docsDir = arg('docs');
const edition = arg('edition', 'open');
if (!['open', 'pro'].includes(edition)) fail('--edition must be open or pro');
const pro = edition === 'pro';
// Commercial sources follow a naming rule (docs/editions.md); the open edition's source archive must not contain them.
const commercialPath = p => p.split('/').some(s => s === 'pro' || s.startsWith('pro_')) || /_pro\.[^./]+$/.test(p);
if (!version || !/^\d+\.\d+\.\d+(-[0-9A-Za-z.]+)?$/.test(version)) fail('--version X.Y.Z[-pre] is required');

function fail(msg) { console.error('release: ' + msg); process.exit(1); }
function run(cmd, args, opts = {}) {
  const r = spawnSync(cmd, args, { stdio: 'inherit', ...opts });
  if (r.status !== 0) fail(`${cmd} ${args.join(' ')} failed (${r.error ? r.error.message : 'exit ' + r.status})`);
}
function capture(cmd, args, opts = {}) {
  const r = spawnSync(cmd, args, { encoding: 'utf8', ...opts });
  return r.status === 0 ? r.stdout.trim() : '';
}

const commit = capture('git', ['rev-parse', '--short=12', 'HEAD'], { cwd: root });
const mtime = Number(capture('git', ['log', '-1', '--format=%ct'], { cwd: root })) || Math.floor(Date.now() / 1000);
if (capture('git', ['status', '--porcelain', '--untracked-files=no'], { cwd: root })) console.warn('release: warning: the work tree has uncommitted changes');

// 1. Web UI -> server/internal/webui/dist (embedded by go:embed).
const dist = path.join(root, 'server', 'internal', 'webui', 'dist');
if (!flag('skip-web')) {
  // One command string through the shell: pnpm is a .cmd on Windows, which Node only starts via a shell.
  run('pnpm install --frozen-lockfile', [], { cwd: path.join(root, 'web'), shell: true });
  run('pnpm build', [], { cwd: path.join(root, 'web'), shell: true, env: { ...process.env, SMARTLDAR_EDITION: edition } });
}
if (!fs.existsSync(path.join(dist, 'index.html'))) fail('no web build in server/internal/webui/dist');

// 2. One archive per platform.
fs.mkdirSync(out, { recursive: true });
const common = ['LICENSE', 'NOTICE', 'THIRD-PARTY-NOTICES.md', 'README.md', 'README.en.md', 'SECURITY.md', 'CHANGELOG.md', 'COMMERCIAL-LICENSE.md']
  .filter(f => fs.existsSync(path.join(root, f))).map(f => [f, path.join(root, f)]);
const docs = ['user-manual.md', 'deploy-guide.md', 'guide-customization.md', 'report-auto-marking.md']
  .map(f => ['docs/' + f, path.join(root, 'docs', f)]);
if (docsDir) {
  for (const f of fs.readdirSync(docsDir).filter(f => f.toLowerCase().endsWith('.pdf')).sort()) {
    if (!/^[\x21-\x7e]+$/.test(f)) fail(`--docs: use ASCII file names (${f})`);
    docs.push(['docs/' + f, path.join(docsDir, f)]);
  }
}
const made = [];
for (const t of targets) {
  const [goos, goarch] = t.split('/');
  if (!goos || !goarch) fail('bad target ' + t);
  const exe = goos === 'windows' ? 'smartldar.exe' : 'smartldar';
  const bin = path.join(out, `.build-${goos}-${goarch}`, exe);
  console.log(`release: building ${goos}/${goarch}`);
  run('go', ['build', '-trimpath', ...(pro ? ['-tags', 'pro'] : []), '-ldflags', `-s -w -X github.com/HoneyMeta/SmartLDAR/server/internal/app.Version=${version}`, '-o', bin, './cmd/smartldar'],
    { cwd: path.join(root, 'server'), env: { ...process.env, CGO_ENABLED: '0', GOOS: goos, GOARCH: goarch } });
  const extra = goos === 'windows'
    ? [['run-smartldar.ps1', path.join(root, 'deploy', 'windows', 'run-smartldar.ps1')], ['smartldar.env.example', path.join(root, 'deploy', 'windows', 'smartldar.env.example')]]
    : [['smartldar.service', path.join(root, 'deploy', 'linux', 'smartldar.service')], ['smartldar.env.example', path.join(root, 'deploy', 'linux', 'smartldar.env.example')]];
  const base = `smartldar-${pro ? 'commercial-' : ''}${version}-${goos}-${goarch}`;
  const entries = [[exe, bin, 0o755], ...common, ...extra, ...docs].map(([name, file, mode]) => ({ name: `${base}/${name}`, data: fs.readFileSync(file), mode: mode || 0o644 }));
  const file = path.join(out, base + (goos === 'windows' ? '.zip' : '.tar.gz'));
  fs.writeFileSync(file, goos === 'windows' ? zip(entries) : tgz(base, entries));
  fs.rmSync(path.dirname(bin), { recursive: true, force: true });
  made.push(file);
}

// 3. Source archive (for Docker builds without git): open edition only, and only from a tree without commercial sources.
if (!pro) {
  if (capture('git', ['ls-files'], { cwd: root }).split('\n').some(commercialPath)) {
    console.warn('release: skipping the source archive: this tree contains commercial sources');
  } else {
    const src = path.join(out, `smartldar-${version}-src.tar.gz`);
    run('git', ['archive', '--format=tar.gz', `--prefix=smartldar-${version}/`, '-o', src, 'HEAD'], { cwd: root });
    made.push(src);
  }
}

// 4. Checksums.
const sums = made.map(f => `${createHash('sha256').update(fs.readFileSync(f)).digest('hex')}  ${path.basename(f)}`).join('\n') + '\n';
fs.writeFileSync(path.join(out, 'SHA256SUMS'), sums);
process.stdout.write(`release: ${version} ${edition} (commit ${commit || 'unknown'})\n` + sums);

// ---- archive writers (no dependencies) ----

function tgz(base, entries) {
  const blocks = [];
  const header = (name, size, mode, type) => {
    const h = Buffer.alloc(512);
    let n = Buffer.from(name), prefix = Buffer.alloc(0);
    if (n.length > 100) { const i = name.lastIndexOf('/', 154); prefix = Buffer.from(name.slice(0, i)); n = Buffer.from(name.slice(i + 1)); }
    if (n.length > 100 || prefix.length > 155) fail('path too long for tar: ' + name);
    n.copy(h, 0);
    h.write(mode.toString(8).padStart(7, '0') + '\0', 100, 'ascii');
    h.write('0000000\0', 108, 'ascii');
    h.write('0000000\0', 116, 'ascii');
    h.write(size.toString(8).padStart(11, '0') + '\0', 124, 'ascii');
    h.write(mtime.toString(8).padStart(11, '0') + '\0', 136, 'ascii');
    h.write('        ', 148, 'ascii');
    h.write(type, 156, 'ascii');
    h.write('ustar\0' + '00', 257, 'ascii');
    h.write('root', 265, 'ascii');
    h.write('root', 297, 'ascii');
    prefix.copy(h, 345);
    let sum = 0;
    for (const b of h) sum += b;
    h.write(sum.toString(8).padStart(6, '0') + '\0 ', 148, 'ascii');
    return h;
  };
  const dirs = new Set();
  for (const e of entries) {
    const parts = e.name.split('/');
    for (let i = 1; i < parts.length; i++) {
      const d = parts.slice(0, i).join('/') + '/';
      if (!dirs.has(d)) { dirs.add(d); blocks.push(header(d, 0, 0o755, '5')); }
    }
    blocks.push(header(e.name, e.data.length, e.mode, '0'), e.data);
    const pad = (512 - (e.data.length % 512)) % 512;
    if (pad) blocks.push(Buffer.alloc(pad));
  }
  blocks.push(Buffer.alloc(1024));
  return zlib.gzipSync(Buffer.concat(blocks), { level: 9 });
}

function zip(entries) {
  const d = new Date(mtime * 1000);
  const dosTime = (d.getUTCHours() << 11) | (d.getUTCMinutes() << 5) | (d.getUTCSeconds() >> 1);
  const dosDate = ((d.getUTCFullYear() - 1980) << 9) | ((d.getUTCMonth() + 1) << 5) | d.getUTCDate();
  const locals = [], central = [];
  let offset = 0;
  for (const e of entries) {
    const name = Buffer.from(e.name);
    const body = zlib.deflateRawSync(e.data, { level: 9 });
    const crc = zlib.crc32(e.data);
    const lh = Buffer.alloc(30);
    lh.writeUInt32LE(0x04034b50, 0); lh.writeUInt16LE(20, 4); lh.writeUInt16LE(0x0800, 6); lh.writeUInt16LE(8, 8);
    lh.writeUInt16LE(dosTime, 10); lh.writeUInt16LE(dosDate, 12); lh.writeUInt32LE(crc, 14);
    lh.writeUInt32LE(body.length, 18); lh.writeUInt32LE(e.data.length, 22); lh.writeUInt16LE(name.length, 26); lh.writeUInt16LE(0, 28);
    const ch = Buffer.alloc(46);
    ch.writeUInt32LE(0x02014b50, 0); ch.writeUInt16LE((3 << 8) | 20, 4); ch.writeUInt16LE(20, 6); ch.writeUInt16LE(0x0800, 8); ch.writeUInt16LE(8, 10);
    ch.writeUInt16LE(dosTime, 12); ch.writeUInt16LE(dosDate, 14); ch.writeUInt32LE(crc, 16);
    ch.writeUInt32LE(body.length, 20); ch.writeUInt32LE(e.data.length, 24); ch.writeUInt16LE(name.length, 28);
    ch.writeUInt32LE(((0o100000 | e.mode) << 16) >>> 0, 38); ch.writeUInt32LE(offset, 42);
    locals.push(lh, name, body);
    central.push(ch, name);
    offset += lh.length + name.length + body.length;
  }
  const cd = Buffer.concat(central);
  const end = Buffer.alloc(22);
  end.writeUInt32LE(0x06054b50, 0); end.writeUInt16LE(entries.length, 8); end.writeUInt16LE(entries.length, 10);
  end.writeUInt32LE(cd.length, 12); end.writeUInt32LE(offset, 16);
  return Buffer.concat([...locals, cd, end]);
}
