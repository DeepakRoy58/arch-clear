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

  const firstRow = page.locator('[data-clean-row]').first()
  const initialRowColor = await firstRow.evaluate((row) => getComputedStyle(row).backgroundColor)
  await firstRow.hover()
  await page.waitForFunction((color) => getComputedStyle(document.querySelector('[data-clean-row]')).backgroundColor !== color, initialRowColor)
  const hoveredRowColor = await firstRow.evaluate((row) => getComputedStyle(row).backgroundColor)
  assert.notEqual(hoveredRowColor, initialRowColor, 'clean row must have a visible hover state')
  await firstRow.locator('.row-copy').click()
  assert.equal(await firstRow.locator('.selection-input').isChecked(), true, 'clicking row content must select it')
  assert.match(await page.locator('.footer-action').innerText(), /review 1/)

  await page.getByRole('tab', { name: 'analyze' }).click()
  await page.waitForSelector('[data-directory-row]')
  const analysisHeading = await page.locator('#analysis-heading').innerText()
  const analysisEntryCount = await page.locator('[data-directory-row]').count()
  const topAnalysisEntry = await page.locator('[data-directory-row]').first().innerText()
  assert.equal(analysisHeading, 'Where your space lives.')
  assert.ok(analysisEntryCount > 0, 'disk analysis must show home-folder entries')
  assert.match(topAnalysisEntry, /\.cache/)

  const failingPage = await browser.newPage()
  await failingPage.addInitScript(() => {
    window.runtime = {}
  })
  await failingPage.goto('http://127.0.0.1:4173', { waitUntil: 'networkidle' })
  await failingPage.waitForSelector('.startup-error')
  const startupErrorCard = await failingPage.locator('.startup-error').innerText()
  assert.match(startupErrorCard, /The Wails backend API is unavailable\./)

  const liveScanPage = await browser.newPage()
  await liveScanPage.addInitScript(() => {
    window.runtime = {}
    window.go = {
      api: {
        Service: {
          DemoMode: async () => true,
          FrontendReady: async () => {},
          Scan: async () => [
            {
              Path: '/var/cache/pacman/pkg/first.pkg.tar.zst',
              Description: 'package cache archive',
              Reason: 'review package cache archive',
              Size: 1024,
              Tier: 1
            },
            {
              Path: '/var/cache/pacman/pkg/second.pkg.tar.zst',
              Description: 'package cache archive',
              Reason: 'review package cache archive',
              Size: 2048,
              Tier: 1
            }
          ]
        }
      }
    }
  })
  let liveScanErrors = 0
  liveScanPage.on('console', (message) => {
    if (message.type() === 'error') liveScanErrors += 1
  })
  liveScanPage.on('pageerror', () => (liveScanErrors += 1))
  await liveScanPage.goto('http://127.0.0.1:4173', { waitUntil: 'networkidle' })
  await liveScanPage.waitForSelector('[data-clean-row]')
  const liveRows = await liveScanPage.locator('[data-clean-row]').count()
  const liveRowNames = await liveScanPage.locator('.row-copy strong').allTextContents()
  assert.equal(liveRows, 2, 'distinct paths with the same description must remain separate rows')
  assert.deepEqual(liveRowNames, ['first.pkg.tar.zst', 'second.pkg.tar.zst'])
  assert.equal(liveScanErrors, 0, 'real scan fixture must not trigger Svelte errors')

  console.log(JSON.stringify({
    tabs,
    cleanRowCount: rowCount,
    footerButton,
    consoleErrorCount,
    bodyTextLength,
    analysisHeading,
    analysisEntryCount,
    topAnalysisEntry: topAnalysisEntry.split('\n')[0],
    startupErrorCard,
    duplicateDescriptionRows: liveRows,
    duplicateDescriptionErrorCount: liveScanErrors
  }, null, 2))
  await liveScanPage.close()
  await failingPage.close()
} finally {
  await browser?.close()
  if (server.exitCode === null) {
    server.kill('SIGTERM')
    await new Promise((resolve) => server.once('exit', resolve))
  }
}
