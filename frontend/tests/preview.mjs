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

const iconURI = 'data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCI+PHJlY3Qgd2lkdGg9IjI0IiBoZWlnaHQ9IjI0IiBmaWxsPSIjRTM5MTdGIi8+PC9zdmc+'

const cleanRows = [
  { Path: '/fixture/cache/first', Description: 'cache fixture', Reason: 'review cache', Size: 1024, Tier: 1 },
  { Path: '/fixture/cache/second', Description: 'cache fixture', Reason: 'review cache', Size: 2048, Tier: 1 }
]

const apps = [
  {
    ID: '/fixture/apps/firefox.desktop',
    Name: 'Firefox',
    Version: '128.0',
    Package: 'firefox',
    Source: 'pacman',
    DesktopFile: '/fixture/apps/firefox.desktop',
    Exec: '/usr/bin/firefox',
    Icon: iconURI,
    Categories: ['Network'],
    Size: 209715200,
    Installed: 1,
    LastUsed: 2
  },
  {
    ID: '/fixture/apps/editor.desktop',
    Name: 'Editor',
    Version: '1.0',
    Package: 'editor',
    Source: 'pacman',
    DesktopFile: '/fixture/apps/editor.desktop',
    Exec: '/usr/bin/editor',
    Icon: '',
    Categories: ['Utility'],
    Size: 1048576,
    Installed: 2,
    LastUsed: 1
  }
]

const packages = [
  {
    Name: 'firefox',
    Version: '128.0',
    Description: 'web browser',
    Group: 'network',
    InstallReason: 'Explicitly installed',
    Size: 209715200,
    Dependencies: ['gtk3', 'nss'],
    UpdateAvailable: false,
    UpdateVersion: '',
    Orphan: false
  },
  {
    Name: 'old-lib',
    Version: '1.0',
    Description: 'orphan library',
    Group: 'none',
    InstallReason: 'Installed as a dependency',
    Size: 4096,
    Dependencies: [],
    UpdateAvailable: true,
    UpdateVersion: '1.1',
    Orphan: true
  }
]

const analysis = {
  TotalBytes: 1000,
  UsedBytes: 600,
  AvailableBytes: 400,
  Entries: [
    { Name: '.cache', Kind: 'directory', Size: 400, Files: 4 },
    { Name: 'Downloads', Kind: 'directory', Size: 200, Files: 2 }
  ],
  TotalEntries: 2,
  ScannedEntries: 6,
  SkippedMounts: 0,
  Partial: false,
  Truncated: false
}

function stubService(config) {
  const { cleanRows, apps, packages = [], analysis, fail } = config
  const state = { removed: false, cleanupCall: null, packageCall: null, uninstalled: new Set() }
  window.__state = state
  window.runtime = {
    EventsOn: (name, callback) => {
      if (name === 'cleanup-progress') window.__progress = callback
      return () => {}
    }
  }
  window.go = {
    api: {
      Service: {
        BuildInfo: async () => 'arch-clear v0.2.3 (fixture, 2026-12-08T00:00:00Z)',
        DemoMode: async () => true,
        FrontendReady: async () => {},
        Scan: async () => (state.removed ? [] : cleanRows),
        PreviewCleanup: async (paths) => ({
          PlanHash: 'fixture-plan-hash',
          Items: paths.map((path) => ({
            Path: path,
            Description: 'cache fixture',
            Reason: 'review cache',
            Size: path.endsWith('first') ? 1024 : 2048,
            Tier: 1
          })),
          TotalSize: paths.reduce((total, path) => total + (path.endsWith('first') ? 1024 : 2048), 0)
        }),
        ExecuteCleanup: async (paths, planHash) => {
          state.cleanupCall = { paths, planHash }
          if (fail) throw new Error('permission denied for this path')
          state.removed = true
          const steps = paths.map((path, index) => ({
            Index: index + 1,
            Total: paths.length,
            Status: 'removed',
            Message: 'removed'
          }))
          return { PlanHash: 'fixture-plan-hash', Finished: true, Steps: steps }
        },
        Applications: async () => apps.filter((app) => !state.uninstalled.has(app.Package)),
        PreviewPackageRemoval: async (names) => ({
          Packages: names.map((name) => ({ Name: name, Size: 1024 })),
          TotalSize: names.length * 1024,
          PlanHash: 'package-plan-hash'
        }),
        ExecutePackageRemoval: async (names, planHash) => {
          state.packageCall = { names, planHash }
          if (fail) throw new Error('pkexec was dismissed')
          for (const name of names) state.uninstalled.add(name)
          return {
            PlanHash: 'package-plan-hash',
            Finished: true,
            Steps: names.map((name, index) => ({
              Index: index + 1,
              Total: names.length,
              Status: 'removed',
              Message: name
            }))
          }
        },
        Packages: async () => packages,
        SystemStatus: async () => {
          throw new Error('status fixture is not used')
        },
        AnalyzeHome: async () => analysis
      }
    }
  }
}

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

  const page = await browser.newPage({ viewport: { width: 1180, height: 760 } })
  const pageErrors = []
  page.on('pageerror', (error) => pageErrors.push(error.message))
  page.on('console', (message) => {
    if (message.type() === 'error') pageErrors.push(message.text())
  })
  await page.addInitScript(stubService, { cleanRows, apps, packages, analysis, fail: false })
  await page.goto('http://127.0.0.1:4173', { waitUntil: 'networkidle' })
  await page.waitForSelector('[data-clean-row]')

  assert.deepEqual(await page.locator('.nav-tab').allTextContents(), ['clean', 'apps', 'status', 'analyze', 'packages'])
  assert.equal(await page.locator('.nav-tab.active').innerText(), 'clean')
  assert.equal(await page.locator('[data-clean-row]').count(), 2)

  const firstRow = page.locator('[data-clean-row]').first()
  await firstRow.locator('.row-copy').click()
  assert.equal(await firstRow.locator('.selection-input').isChecked(), true, 'row tick must be checked')
  assert.match(await page.locator('.footer-action').innerText(), /^clean up · 1\.0 kib$/)

  await page.locator('.footer-action').click()
  await page.waitForSelector('[data-confirm-list]')
  assert.equal(await page.locator('.confirm-dialog h2').innerText(), 'remove these items?')
  assert.equal(await page.locator('[data-confirm-list] li').count(), 1)
  assert.equal(await page.locator('[data-confirm-list] code').first().innerText(), '/fixture/cache/first')
  assert.equal(await page.locator('.confirm-action').innerText(), 'remove 1.0 kib')

  await page.locator('.confirm-action').click()
  await page.waitForSelector('[data-clean-row]', { state: 'detached' })
  assert.equal(await page.locator('[data-clean-row]').count(), 0, 'removed rows must disappear')
  assert.equal(await page.locator('.confirm-dialog').count(), 0, 'dialog must close after removal')
  assert.equal(await page.locator('.selection-count').innerText(), '0 selected')
  assert.equal(await page.locator('.footer-action').isDisabled(), true)
  const cleanupCall = await page.evaluate(() => window.__state.cleanupCall)
  assert.deepEqual(cleanupCall.paths, ['/fixture/cache/first'])
  assert.equal(cleanupCall.planHash, 'fixture-plan-hash')
  assert.equal(pageErrors.length, 0, `clean page errors: ${pageErrors.join('; ')}`)
  await page.screenshot({ path: '/tmp/arch-clear-clean.png' })

  await page.getByRole('tab', { name: 'apps' }).click()
  await page.waitForSelector('[data-apps-screen]')
  await page.waitForSelector('[data-app-row]')
  assert.equal(await page.locator('[data-app-row]').count(), 2)
  assert.equal(await page.locator('.app-icon img').count(), 1, 'resolved desktop icons must render as images')
  const iconBox = await page.locator('.app-icon').first().boundingBox()
  const checkboxBox = await page.locator('.app-checkbox').first().boundingBox()
  assert.deepEqual([iconBox.width, iconBox.height], [40, 40])
  assert.deepEqual([checkboxBox.width, checkboxBox.height], [20, 20])

  const firefoxRow = page.locator('[data-app-row]').filter({ hasText: 'Firefox' })
  await firefoxRow.locator('.app-main').click()
  await page.waitForSelector('[data-app-expanded]')
  assert.match(await page.locator('.removes-line').innerText(), /^removes 200\.0 mib · 1 more to review$/)
  assert.equal(await page.locator('.ready-line').innerText(), 'ready to remove')
  assert.ok(await page.locator('[data-removal-row]').count() >= 1)
  assert.equal(await page.locator('.apps-count').innerText(), '1 apps · 200.0 mib')
  const appsFooterText = await page.locator('.apps-count').innerText()
  assert.equal(await page.locator('.remove-pill').innerText(), 'remove 1')
  assert.equal(await page.locator('.mini-app-icon').count(), 1)
  await page.screenshot({ path: '/tmp/arch-clear-apps.png' })

  await page.locator('.remove-pill').click()
  await page.waitForSelector('.confirm-dialog')
  assert.equal(await page.locator('.confirm-dialog h2').innerText(), 'remove these items?')
  assert.equal(await page.locator('[data-confirm-list] code').first().innerText(), 'firefox')
  assert.equal(await page.locator('.confirm-action').innerText(), 'remove 1 packages')
  await page.locator('.confirm-action').click()
  await page.waitForFunction(() => document.querySelectorAll('[data-app-row]').length === 1)
  assert.equal(await page.locator('.apps-count').innerText(), '0 apps · 0 b')
  assert.equal(await page.locator('.apps-notice').innerText(), 'removed 1 package')
  assert.equal(await page.locator('.remove-pill').isDisabled(), true)
  const packageCall = await page.evaluate(() => window.__state.packageCall)
  assert.deepEqual(packageCall.names, ['firefox'])
  assert.equal(packageCall.planHash, 'package-plan-hash')
  const appsRowsAfterRemoval = await page.locator('[data-app-row]').count()

  await page.getByRole('tab', { name: 'analyze' }).click()
  try {
    await page.waitForSelector('[data-analysis-screen]', { timeout: 5000 })
  } catch (error) {
    console.log('ANALYZE DEBUG', JSON.stringify({ pageErrors, body: await page.locator('body').innerText() }))
    throw error
  }
  await page.waitForSelector('[data-strata-row]')
  assert.equal(await page.locator('[data-strata-row]').count(), 2, 'analyze must render the strata rows')
  assert.ok(await page.locator('[data-space-cell]').count() >= 2, 'analyze must render the space map')
  await page.locator('[data-strata-row]').first().click()
  assert.equal(await page.locator('[data-analysis-detail] h2').innerText(), '.cache')
  assert.equal(pageErrors.length, 0, `analyze page errors: ${pageErrors.join('; ')}`)

  await page.getByRole('tab', { name: 'packages' }).click()
  await page.waitForSelector('[data-packages-screen]')
  await page.waitForSelector('[data-package-row]')
  assert.equal(await page.locator('[data-package-row]').count(), 2, 'packages must render the inventory')
  assert.equal(await page.locator('.package-row .package-icon svg').count(), 2, 'package rows must render icons')
  await page.locator('[data-package-row="old-lib"]').click()
  assert.equal(await page.locator('[data-package-detail] h2').innerText(), 'old-lib')
  assert.equal(pageErrors.length, 0, `packages page errors: ${pageErrors.join('; ')}`)
  await page.screenshot({ path: '/tmp/arch-clear-packages.png' })

  const errorPage = await browser.newPage({ viewport: { width: 1180, height: 760 } })
  await errorPage.addInitScript(stubService, { cleanRows, apps, packages, analysis, fail: true })
  await errorPage.goto('http://127.0.0.1:4173', { waitUntil: 'networkidle' })
  await errorPage.waitForSelector('[data-clean-row]')
  await errorPage.locator('[data-clean-row]').first().locator('.row-copy').click()
  await errorPage.locator('.footer-action').click()
  await errorPage.waitForSelector('.confirm-action')
  await errorPage.locator('.confirm-action').click()
  await errorPage.waitForSelector('.confirm-error')
  const message = await errorPage.locator('.confirm-error').innerText()
  assert.match(message, /^permission denied/, 'execution errors must be visible and lowercase')

  console.log(JSON.stringify({
    tabs: await page.locator('.nav-tab').allTextContents(),
    cleanRowsAfterRemoval: await page.locator('[data-clean-row]').count(),
    cleanupCall,
    appsRows: appsRowsAfterRemoval,
    packageCall,
    iconSize: [iconBox.width, iconBox.height],
    checkboxSize: [checkboxBox.width, checkboxBox.height],
    footerText: appsFooterText,
    errorMessage: message
  }, null, 2))
  await page.close()
  await errorPage.close()
} finally {
  await browser?.close()
  if (server.exitCode === null) {
    server.kill('SIGTERM')
    await new Promise((resolve) => server.once('exit', resolve))
  }
}
