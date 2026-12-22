// One-off check of the AI marking preview in the editor (spends one model call).
// usage: node ai-marking.mjs <out.png>   env: SMARTLDAR_URL, SMARTLDAR_USER, SMARTLDAR_ADMIN_PASSWORD
import { chromium } from 'playwright-core'

const base = process.env.SMARTLDAR_URL ?? 'http://127.0.0.1:18650'
const exe = process.env.CHROME ?? 'C:/Program Files/Google/Chrome/Application/chrome.exe'
const browser = await chromium.launch({ executablePath: exe })
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } })
const errors = []
page.on('pageerror', (e) => errors.push(String(e)))
await page.goto(base + '/login')
await page.getByLabel('用户名').fill(process.env.SMARTLDAR_USER ?? 'admin')
await page.getByLabel('密码').fill(process.env.SMARTLDAR_ADMIN_PASSWORD)
await page.getByRole('button', { name: '登录' }).click()
await page.waitForURL((u) => !u.pathname.startsWith('/login'))
const groups = await page.evaluate(async () => (await (await fetch('/api/e/point_group?size=3')).json()).items)
await page.goto(base + '/groups/' + groups[2].id)
await page.waitForSelector('svg image')
await page.getByRole('button', { name: 'AI 标点（预览）' }).click()
await page.waitForSelector('circle[data-kind="ai"], .el-message--error, .el-message--success', { timeout: 300000 })
await page.waitForTimeout(800)
await page.screenshot({ path: process.argv[2] })
console.log('ai rings:', await page.locator('circle[data-kind="ai"]').count(), 'errors:', errors.length)
await browser.close()
