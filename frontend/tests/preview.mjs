import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import { setTimeout as delay } from 'node:timers/promises'
import { chromium } from 'playwright'

const root = new URL('..', import.meta.url)
const cwd = decodeURIComponent(root.pathname.replace(/\/$/, ''))
const build = spawn('npm', ['run', 'build'], { cwd, stdio: 'inherit' })
const buildExit = await new Promise((resolve, reject) => {
  build.once('error', reject)
  build.once('exit', (code) => resolve(code))
})
assert.equal(buildExit, 0, 'frontend build must succeed before preview')

const server = spawn('npm', ['run', 'preview', '--', '--host', '127.0.0.1', '--port', '4173', '--strictPort'], {
  cwd,
  stdio: ['ignore', 'pipe', 'pipe']
})
let serverOutput = ''
server.stdout.on('data', (chunk) => (serverOutput += chunk))
server.stderr.on('data', (chunk) => (serverOutput += chunk))

let browser
try {
  let ready = false
  for (let attempt = 0; attempt < 100; attempt += 1) {
    if (server.exitCode !== null) throw new Error(`vite preview exited early:\n${serverOutput}`)
    try {
      const response = await fetch('http://127.0.0.1:4173')
      if (response.ok) {
        ready = true
        break
      }
    } catch {
      await delay(100)
    }
  }
  assert.ok(ready, `vite preview did not start:\n${serverOutput}`)

  const launchOptions = { headless: true }
  if (existsSync('/usr/bin/chromium')) launchOptions.executablePath = '/usr/bin/chromium'
  browser = await chromium.launch(launchOptions)
  const page = await browser.newPage()
  let consoleErrorCount = 0
  const consoleErrors = []
  page.on('console', (message) => {
    if (message.type() === 'error') {
      consoleErrorCount += 1
      consoleErrors.push(message.text())
    }
  })
  page.on('pageerror', (error) => {
    consoleErrorCount += 1
    consoleErrors.push(`pageerror: ${error.message}`)
  })

  await page.goto('http://127.0.0.1:4173', { waitUntil: 'networkidle' })
  try {
    await page.waitForSelector('nav.nav-pill')
  } catch (error) {
    console.error(JSON.stringify({
      consoleErrors,
      bodyText: await page.locator('body').innerText()
    }))
    throw error
  }

  const tabs = await page.locator('.nav-tab').allTextContents()
  const rowCount = await page.locator('[data-clean-row]').count()
  const footerButton = (await page.locator('.footer-action').innerText()).trim()
  const bodyTextLength = await page.locator('body').innerText().then((text) => text.length)

  assert.deepEqual(tabs, ['clean', 'packages', 'apps', 'analyze', 'status'])
  assert.ok(rowCount > 0, 'clean screen must contain rows')
  assert.ok(footerButton.length > 0, 'footer action must have visible text')
  assert.equal(consoleErrorCount, 0, `page must not log console errors: ${consoleErrors.join('; ')}`)

  const failingPage = await browser.newPage()
  await failingPage.addInitScript(() => {
    window.runtime = {}
  })
  await failingPage.goto('http://127.0.0.1:4173', { waitUntil: 'networkidle' })
  await failingPage.waitForSelector('.startup-error')
  const startupErrorCard = await failingPage.locator('.startup-error').innerText()
  assert.match(startupErrorCard, /The Wails backend API is unavailable\./)

  console.log(JSON.stringify({
    tabs,
    cleanRowCount: rowCount,
    footerButton,
    consoleErrorCount,
    bodyTextLength,
    startupErrorCard
  }, null, 2))
  await failingPage.close()
} finally {
  await browser?.close()
  if (server.exitCode === null) {
    server.kill('SIGTERM')
    await new Promise((resolve) => server.once('exit', resolve))
  }
}
