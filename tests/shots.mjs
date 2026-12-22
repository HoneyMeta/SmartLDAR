// Browser smoke test: logs in, opens the main pages, fails on console errors or failed API
// calls, and saves a screenshot of each page. Uses an installed Chrome (no browser download).
//   SMARTLDAR_URL=http://127.0.0.1:18650 SMARTLDAR_USER=admin SMARTLDAR_ADMIN_PASSWORD=... node shots.mjs [outdir]
// SHOTS_LOCALE=en and SHOTS_THEME=dark switch the interface language and theme.
import { chromium } from 'playwright-core'
import fs from 'node:fs'
import path from 'node:path'

const base = process.env.SMARTLDAR_URL ?? 'http://127.0.0.1:18650'
const user = process.env.SMARTLDAR_USER ?? 'admin'
const password = process.env.SMARTLDAR_ADMIN_PASSWORD
const out = process.argv[2] ?? 'output'
const chrome = process.env.CHROME_PATH ?? ['C:/Program Files/Google/Chrome/Application/chrome.exe', '/usr/bin/google-chrome', '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'].find((p) => fs.existsSync(p))
if (!password) throw new Error('SMARTLDAR_ADMIN_PASSWORD is required')
fs.mkdirSync(out, { recursive: true })

const browser = await chromium.launch({ executablePath: chrome, headless: true })
const en = process.env.SHOTS_LOCALE === 'en'
const page = await browser.newPage({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1, locale: en ? 'en-US' : 'zh-CN' })
await page.addInitScript(([lang, theme]) => {
  localStorage.setItem('smartldar.locale', lang)
  if (theme) localStorage.setItem('smartldar.theme', theme)
}, [en ? 'en' : 'zh', process.env.SHOTS_THEME ?? ''])
const L = (zh, english) => (en ? english : zh)
const problems = []
page.on('console', (m) => m.type() === 'error' && problems.push(`console: ${m.text()}`))
page.on('pageerror', (e) => problems.push(`pageerror: ${e.message}`))
page.on('response', (r) => r.url().includes('/api/') && r.status() >= 500 && problems.push(`HTTP ${r.status()} ${r.url()}`))

await page.goto(base + '/login')
await page.getByLabel(L('用户名', 'Username')).fill(user)
await page.getByLabel(L('密码', 'Password')).fill(password)
await page.getByRole('button', { name: L('登录', 'Sign in') }).click()
await page.waitForURL((u) => !u.pathname.startsWith('/login'))

async function shot(name, url, waitFor) {
  await page.goto(base + url)
  await page.waitForLoadState('networkidle')
  if (waitFor) await page.waitForSelector(waitFor, { timeout: 10000 })
  await page.waitForTimeout(400)
  await page.screenshot({ path: path.join(out, name + '.png') })
  console.log('shot', name)
  if (en) await cjk(name)
}

// In English, list the Chinese text still on the page (demo data is Chinese; UI text should not be).
const seen = new Set()
async function cjk(name) {
  const text = await page.evaluate(() => document.body.innerText)
  const runs = [...new Set(text.match(/[\u4e00-\u9fff][^\n\t]{0,40}/g) ?? [])].filter((r) => !seen.has(r))
  runs.forEach((r) => seen.add(r))
  if (runs.length) fs.appendFileSync(path.join(out, 'cjk.txt'), `== ${name}\n${runs.join('\n')}\n`)
}

const api = async (p) => (await page.request.get(base + p)).json()
await shot('01-dashboard', '/', '.kpi')
await shot('02-groups', '/groups', '.el-table__row')
const groups = await api('/api/e/point_group?size=5')
const gid = groups.items[1]?.id ?? groups.items[0]?.id
if (gid) await shot('03-group-marking', `/groups/${gid}`, 'svg image')
await shot('04-plans', '/plans', '.el-table__row')
const tasks = await api('/api/e/detect_task?size=5')
if (tasks.items[0]) await shot('05-task', `/tasks/${tasks.items[0].id}`, '.el-table__row')
await shot('06-repairs', '/repairs?x=1', '.el-table')
const repairs = await api('/api/e/repair?size=5')
if (repairs.items[0]) await shot('07-repair', `/repairs/${repairs.items[0].id}`, '.el-timeline, .el-empty')
await shot('08-detections', '/e/detection', '.el-table__row')
await page.goto(base + '/selfcheck')
await page.waitForLoadState('networkidle')
await page.getByRole('button', { name: L('自查', 'Self-check') }).click()
await page.waitForSelector('.kpi-tile')
await page.waitForTimeout(300)
await page.screenshot({ path: path.join(out, '09-selfcheck.png') })
console.log('shot 09-selfcheck')
const runs = await api('/api/e/emission_run?size=1')
if (runs.items[0]) await shot('10-emission', `/emission?run=${runs.items[0].id}`, '.kpi-tile')
await shot('11-qc', '/qc', '.el-form')
await shot('12-users', '/admin/users', '.el-table__row')
await shot('13-audit', '/admin/audit', '.el-table__row')
await shot('14-units', '/e/unit', '.el-table__row')
await shot('15-reports', '/reports', '.el-table__row')

// Report templates: the template page, the packs, a unit from a template, and the template
// reports themselves (Word and PDF) on the demo data.
await shot('25-report-templates', '/admin/templates', '.el-table__row')
await shot('26-packs', '/packs', '.pack')
await page.goto(base + '/e/unit')
await page.waitForLoadState('networkidle')
await page.getByRole('button', { name: L('从模板新建', 'New from template') }).click()
await page.waitForSelector('.el-dialog .el-form')
await page.locator('.el-dialog .el-form-item', { hasText: L('装置模板', 'Unit template') }).locator('.el-select').click()
await page.locator('.el-select-dropdown__item:visible').first().click()
await page.waitForTimeout(400)
await page.screenshot({ path: path.join(out, '27-unit-template.png') })
console.log('shot 27-unit-template')
if (en) await cjk('27-unit-template')
await page.keyboard.press('Escape')
{
  const ents = await api('/api/e/enterprise?size=1')
  const e0 = ents.items[0]?.id
  const y = new Date().getFullYear()
  const tryGet = async (what, p, mime) => {
    const t0 = Date.now()
    const r = await page.request.get(base + p, { timeout: 150000 })
    if (!r.ok() || !(r.headers()['content-type'] ?? '').includes(mime)) problems.push(`${what}: HTTP ${r.status()} ${(await r.text()).slice(0, 200)}`)
    else {
      const body = await r.body()
      fs.writeFileSync(path.join(out, what), body)
      console.log('ok', what, body.length, 'bytes', Date.now() - t0, 'ms')
    }
  }
  if (e0) {
    const q = `enterprise_id=${e0}&from=${y - 1}-01-01&to=${y}-12-31`
    await tryGet('detection.docx', `/api/reports/template.docx?kind=detection&${q}`, 'wordprocessingml')
    await tryGet('detection.pdf', `/api/reports/template.pdf?kind=detection&${q}`, 'pdf')
    await tryGet('qc_records.docx', `/api/reports/template.docx?kind=qc_records&${q}`, 'wordprocessingml')
    // Regulator export formats (commercial edition; the open edition lists none).
    for (const f of (await api(`/api/reports/exports?enterprise_id=${e0}`)).items ?? []) {
      await tryGet(`export-${f.key}.xlsx`, `/api/reports/export.xlsx?format=${f.key}&${q}`, 'spreadsheetml')
    }
  }
  if (repairs.items[0]) await tryGet('repair_order.pdf', `/api/reports/template.pdf?kind=repair_order&repair_id=${repairs.items[0].id}`, 'pdf')
}

// AI pages. With a model configured, the accountant drafts a report analysis and the assistant
// answers one question (both call the real model).
const health = await api('/api/health')
const ents = await api('/api/e/enterprise?size=5')
const ent0 = ents.items[0]?.id
if (health.ai && ent0) {
  const r = await page.request.post(base + '/api/ai/skills/draft_report_analysis/run', { data: { enterprise_id: ent0, args: {} }, headers: { 'X-SmartLDAR': '1' } })
  if (!r.ok()) problems.push(`draft_report_analysis: HTTP ${r.status()} ${await r.text()}`)
}
await shot('16-workers', '/ai/workers', '.worker')
await shot('17-drafts', '/ai/drafts', '.el-table__row, .el-empty')
if (await page.locator('.el-table__row').count()) {
  await page.locator('.el-table__row').first().click()
  await page.waitForSelector('.el-drawer .actions, .el-drawer .el-tag')
  await page.waitForTimeout(400)
  await page.screenshot({ path: path.join(out, '18-draft.png') })
  console.log('shot 18-draft')
  if (en) await cjk('18-draft')
}
// AI customization: the change sets, one opened, and the custom reports (if any are published).
await shot('22-ext', '/ext', '.el-table__row, .el-empty')
const sets = await api('/api/ext/changesets')
if (sets.items?.[0]) {
  await shot('23-ext-set', `/ext?id=${sets.items[0].id}`, '.el-drawer .op, .el-drawer .footer')
}
await shot('24-ext-reports', '/ext/reports', '.rep, .el-empty')
await page.goto(base + '/ai/kb')
await page.waitForLoadState('networkidle')
await page.getByPlaceholder(L('例如：GB 31570 泄漏认定浓度、延迟修复、不可达', 'e.g. GB 31570 leak definition, delayed repair, inaccessible')).fill(L('延迟修复', 'delayed repair 延迟修复'))
await page.keyboard.press('Enter')
await page.waitForSelector('.hit')
await page.waitForTimeout(300)
await page.screenshot({ path: path.join(out, '19-kb.png') })
console.log('shot 19-kb')
await page.goto(base + '/')
await page.waitForLoadState('networkidle')
await page.keyboard.press('Control+k')
await page.waitForSelector('.cmd input')
await page.locator('.cmd input').focus()
await page.keyboard.type(gid ? (groups.items[1] ?? groups.items[0]).code.slice(0, 9) : 'LDAR')
await page.waitForSelector('.cmd .item')
await page.waitForTimeout(600)
await page.screenshot({ path: path.join(out, '20-command.png') })
console.log('shot 20-command')
await page.keyboard.press('Escape')
if (health.ai) {
  // The AI dock opens by default on wide screens; open it from the top bar otherwise.
  if (!(await page.locator('.dock.open').count())) await page.locator('[data-test=ai-toggle]').click()
  await page.locator('.dock .hint').first().click()
  await page.waitForSelector('.answer .text, .answer .err', { timeout: 120000 })
  await page.waitForTimeout(500)
  await page.screenshot({ path: path.join(out, '21-assistant.png') })
  console.log('shot 21-assistant')
  if (await page.locator('.answer .err').count()) problems.push('assistant: ' + (await page.locator('.answer .err').innerText()))
}
await browser.close()

if (problems.length) {
  console.error(problems.join('\n'))
  process.exit(1)
}
console.log('ok')
