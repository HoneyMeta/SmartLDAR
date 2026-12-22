// Checks that every t('…') key in the web sources has an English translation, and that the
// placeholders ({p0}, {name}) of each translation match its key. No dependencies:
//   node tests/i18n-check.mjs
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../web/src')
const enSrc = fs.readFileSync(path.join(root, 'locales/en.ts'), 'utf8')
const en = new Map()
for (const m of enSrc.matchAll(/^\s*("(?:[^"\\]|\\.)*"):\s*("(?:[^"\\]|\\.)*"),\s*$/gm)) en.set(JSON.parse(m[1]), JSON.parse(m[2]))

const files = []
const walk = (d) => {
  for (const f of fs.readdirSync(d, { withFileTypes: true })) {
    const p = path.join(d, f.name)
    if (f.isDirectory()) {
      if (f.name !== 'locales') walk(p)
    } else if (/\.(vue|ts)$/.test(f.name) && f.name !== 'i18n.ts') files.push(p)
  }
}
walk(root)

const unquote = (s) => s.replace(/\\n/g, '\n').replace(/\\(['\\])/g, '$1')
const placeholders = (s) => [...s.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort().join(',')
const problems = []
let keys = 0
for (const f of files) {
  const src = fs.readFileSync(f, 'utf8')
  const rel = path.relative(root, f)
  const found = [...src.matchAll(/(?<![\w.$])t\(\s*'((?:[^'\\]|\\.)*)'/g)].map((m) => unquote(m[1]))
  // label maps are translated through tr({...}); values are keys too
  if (rel === 'labels.ts') for (const m of src.matchAll(/:\s*'((?:[^'\\]|\\.)*)'/g)) found.push(unquote(m[1]))
  for (const k of found) {
    if (!/[\u4e00-\u9fff\u3000-\u303f\uff00-\uffef]/.test(k)) continue
    keys++
    if (!en.has(k)) problems.push(`${rel}: missing English for ${JSON.stringify(k)}`)
    else if (placeholders(k) !== placeholders(en.get(k))) problems.push(`${rel}: placeholders differ for ${JSON.stringify(k)}`)
  }
}
// Field help texts from the server's entity metadata are translated in the web client through t().
const metaSrc = fs.readFileSync(path.join(root, '../../server/internal/meta/entities.go'), 'utf8')
for (const m of metaSrc.matchAll(/\bHelp:\s*("(?:[^"\\]|\\.)*")/g)) {
  const k = JSON.parse(m[1])
  keys++
  if (!en.has(k)) problems.push(`server/internal/meta/entities.go: missing English for help ${JSON.stringify(k)}`)
}
// Server texts marked tk("…") (fixed texts and message templates) are translated in the web client too.
const goFiles = []
const walkGo = (d) => {
  for (const f of fs.readdirSync(d, { withFileTypes: true })) {
    const p = path.join(d, f.name)
    if (f.isDirectory()) walkGo(p)
    else if (f.name.endsWith('.go') && !f.name.endsWith('_test.go')) goFiles.push(p)
  }
}
walkGo(path.join(root, '../../server/internal'))
for (const f of goFiles) {
  const src = fs.readFileSync(f, 'utf8')
  for (const m of src.matchAll(/\btk\(("(?:[^"\\]|\\.)*")\)/g)) {
    const k = JSON.parse(m[1])
    keys++
    const rel = path.relative(path.join(root, '../..'), f).replace(/\\/g, '/')
    if (!en.has(k)) problems.push(`${rel}: missing English for ${JSON.stringify(k)}`)
    else if (placeholders(k) !== placeholders(en.get(k))) problems.push(`${rel}: placeholders differ for ${JSON.stringify(k)}`)
  }
}
if (problems.length) {
  console.error(problems.join('\n'))
  console.error(`${problems.length} problem(s)`)
  process.exit(1)
}
console.log(`i18n ok: ${keys} keys checked, ${en.size} translations`)
