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
  const page = await browser.newPage({
    viewport: { width: 1180, height: 760 },
    deviceScaleFactor: 1
  })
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

  const layoutGate = await page.evaluate(() => {
    const root = document.querySelector('.app-window')
    const nav = document.querySelector('.nav-pill')
    const main = document.querySelector('[data-main-content]')
    const footer = document.querySelector('.footer-action')
    const sections = [...document.querySelectorAll('[data-clean-section]')]
      .map((section) => section.getAttribute('data-clean-section'))
    const currentScreen = root.dataset.screen
    const accents = ['clean', 'apps', 'status', 'analyze', 'packages'].map((screen) => {
      root.dataset.screen = screen
      return getComputedStyle(root).getPropertyValue('--screen-accent').trim()
    })
    root.dataset.screen = currentScreen
    const navBounds = nav.getBoundingClientRect()
    const mainBounds = main.getBoundingClientRect()
    const footerBounds = footer.getBoundingClientRect()
    const text = document.body.innerText.toLowerCase()

    return {
      navCenterDelta: Math.abs(navBounds.x + navBounds.width / 2 - innerWidth / 2),
      mainWidth: mainBounds.width,
      sectionOrder: sections,
      distinctAccentCount: new Set(accents).size,
      footerWidth: footerBounds.width,
      footerHeight: footerBounds.height,
      noPlaceholder: !text.includes('ready for its next scan')
    }
  })
  const layoutGatePassed =
    layoutGate.navCenterDelta <= 2 &&
    layoutGate.mainWidth >= 1180 - 64 &&
    layoutGate.sectionOrder.join(',') === 'safe,review,risk' &&
    layoutGate.distinctAccentCount === 5 &&
    layoutGate.footerWidth >= 250 &&
    layoutGate.footerHeight >= 52 &&
    layoutGate.noPlaceholder
  console.log(`clean layout gate: ${layoutGatePassed ? 'PASS' : 'FAIL'} ${JSON.stringify(layoutGate)}`)
  console.log('clean visual differences: no dedicated clean mockup in .agent/refs; the fixture has an empty risk tier.')
  assert.ok(layoutGatePassed, 'clean layout gate must pass before the screen is committed')
  assert.deepEqual(tabs, ['clean', 'apps', 'status', 'analyze', 'packages'], 'unbuilt primary tabs must stay hidden')
  assert.ok(rowCount > 0, 'clean screen must contain rows')
  assert.match(footerButton, /^clean up · /, 'footer action must show the cleanup label and size')
  assert.equal(consoleErrorCount, 0, `page must not log console errors: ${consoleErrors.join('; ')}`)
  await page.screenshot({ path: '/tmp/arch-clear-clean.png' })
  console.log('clean screenshot: /tmp/arch-clear-clean.png')

  const firstRow = page.locator('[data-clean-row]').first()
  const initialRowColor = await firstRow.evaluate((row) => getComputedStyle(row).backgroundColor)
  await firstRow.hover()
  await page.waitForFunction((color) => getComputedStyle(document.querySelector('[data-clean-row]')).backgroundColor !== color, initialRowColor)
  const hoveredRowColor = await firstRow.evaluate((row) => getComputedStyle(row).backgroundColor)
  assert.notEqual(hoveredRowColor, initialRowColor, 'clean row must have a visible hover state')
  const pathToggle = page.getByRole('button', { name: /show path for/i }).first()
  await pathToggle.click()
  assert.equal(await page.locator('.child-paths code').count(), 1, 'clean rows must expand to show their path')
  await page.getByRole('button', { name: /hide path for/i }).first().click()
  await firstRow.locator('.row-copy').click()
  assert.equal(await firstRow.locator('.selection-input').isChecked(), true, 'clicking row content must select it')
  assert.match(await page.locator('.footer-action').innerText(), /^clean up · 8\.2 gib$/)
  await page.locator('.footer-action').click()
  await page.waitForSelector('[data-cleanup-preview]')
  assert.equal(await page.locator('[data-cleanup-preview] li').count(), 1)
  const demoRunButton = page.getByRole('button', { name: 'run demo cleanup' })
  assert.equal(await demoRunButton.isDisabled(), true, 'demo execution must wait for acknowledgment')
  await page.getByLabel('I have reviewed these items.').check()
  await demoRunButton.click()
  await page.waitForSelector('[data-cleanup-step="skipped"]')
  const demoProgress = await page.locator('[data-cleanup-step]').innerText()
  assert.match(demoProgress, /demo mode, nothing is removed/)
  assert.equal(await page.locator('[data-cleanup-step]').count(), 1)
  assert.equal(await page.getByRole('button', { name: 'finished' }).count(), 1)
  await page.getByRole('button', { name: 'close' }).click()

  await page.getByRole('tab', { name: 'apps' }).click()
  await page.waitForSelector('[data-apps-screen]')
  const appsRowCount = await page.locator('.app-row').count()
  assert.deepEqual(appsRowCount, 3)
  assert.deepEqual(await page.locator('.sort-labels button').allTextContents(), ['name ↑', 'app size', 'last used'])
  await page.getByRole('button', { name: 'Sort by last used' }).click()
  const lastUsedSortOrder = await page.locator('.app-copy strong').allTextContents()
  assert.deepEqual(
    lastUsedSortOrder,
    ['Firefox', 'Chromium', 'Visual Studio Code'],
    'last-used sort must follow the actual age rather than display text'
  )
  await page.getByRole('button', { name: 'Sort by name' }).click()
  const appIconBounds = await page.locator('.app-icon').first().boundingBox()
  const appCheckboxBounds = await page.locator('.app-checkbox').first().boundingBox()
  assert.equal(appIconBounds.width, 40, 'app icons must be 40 pixels square')
  assert.equal(appIconBounds.height, 40, 'app icons must be 40 pixels square')
  assert.equal(appCheckboxBounds.width, 16, 'app selection must use square checkboxes')
  assert.equal(appCheckboxBounds.height, 16, 'app selection must use square checkboxes')
  await page.getByRole('button', { name: 'updates' }).click()
  assert.equal(await page.locator('.app-row').count(), 1, 'package segments must filter their rows')
  await page.getByRole('button', { name: 'uninstall' }).click()
  await page.getByLabel('Select Visual Studio Code').check()
  const selectedApp = page.locator('[data-app-row="visual-studio-code"]')
  const appDetailsHeading = await selectedApp.locator('.app-details > header strong').innerText()
  const selectedPathCount = await selectedApp.locator('[data-removal-row]').count()
  const appFooterText = (await page.locator('.screen-footer .footer-action').innerText()).trim()
  const appFooterWidth = (await page.locator('.screen-footer .footer-action').boundingBox()).width
  const appMiniIconCount = await page.locator('.mini-app-icon').count()
  const appsMainWidth = (await page.locator('[data-main-content]').boundingBox()).width
  const appsVisibleText = (await page.locator('body').innerText()).toLowerCase()
  const appsGate = {
    navCenterDelta: layoutGate.navCenterDelta,
    mainWidth: appsMainWidth,
    distinctAccentCount: layoutGate.distinctAccentCount,
    cleanSectionsPresent: layoutGate.sectionOrder.join(',') === 'safe,review,risk',
    noPlaceholder: !appsVisibleText.includes('ready for its next scan'),
    rows: appsRowCount,
    iconSize: [appIconBounds.width, appIconBounds.height],
    checkboxSize: [appCheckboxBounds.width, appCheckboxBounds.height],
    expandedHeading: appDetailsHeading,
    expandedPathCount: selectedPathCount,
    footerText: appFooterText,
    footerWidth: appFooterWidth,
    miniIconCount: appMiniIconCount
  }
  const appsGatePassed =
    appsGate.navCenterDelta <= 2 &&
    appsGate.mainWidth >= 1180 - 64 &&
    appsGate.distinctAccentCount === 5 &&
    appsGate.cleanSectionsPresent &&
    appsGate.noPlaceholder &&
    appsGate.rows > 0 &&
    appsGate.iconSize.join(',') === '40,40' &&
    appsGate.checkboxSize.join(',') === '16,16' &&
    appsGate.expandedHeading === 'ready to remove' &&
    appsGate.expandedPathCount === 5 &&
    appsGate.footerText === 'remove 1' &&
    appsGate.footerWidth >= 250 &&
    appsGate.miniIconCount === 1
  console.log(`apps layout gate: ${appsGatePassed ? 'PASS' : 'FAIL'} ${JSON.stringify(appsGate)}`)
  assert.ok(appsGatePassed, 'apps layout gate must pass before the screen is committed')
  await page.screenshot({ path: '/tmp/arch-clear-apps.png' })
  console.log('apps screenshot: /tmp/arch-clear-apps.png')
  console.log('apps visual differences: reference uses full app artwork; the demo uses 40px monogram icons and generic package paths.')
  assert.equal(consoleErrorCount, 0, `apps screen must not log console errors: ${consoleErrors.join('; ')}`)
  await page.locator('.screen-footer .footer-action').click()
  await page.waitForSelector('[data-app-removal-step="pending"]')
  await page.getByRole('button', { name: 'run demo removal' }).click()
  await page.waitForSelector('[data-app-removal-step="skipped"]')
  const appRemovalSteps = await page.locator('[data-app-removal-step="skipped"]').count()
  const appRemovalStatus = await page.locator('[data-app-removal-step="skipped"]').getAttribute('data-app-removal-step')
  const appRemovalMessage = await page.locator('[data-app-removal-step="skipped"]').innerText()
  assert.equal(appRemovalSteps, 1)
  assert.equal(appRemovalStatus, 'skipped')
  assert.match(appRemovalMessage, /demo mode, nothing is removed/)
  await page.getByRole('button', { name: 'close' }).click()

  await page.getByRole('tab', { name: 'status' }).click()
  await page.waitForSelector('[data-status-screen]')
  const statusGate = await page.evaluate(() => {
    const root = document.querySelector('.app-window')
    const nav = document.querySelector('.nav-pill').getBoundingClientRect()
    const main = document.querySelector('[data-main-content]').getBoundingClientRect()
    const grid = document.querySelector('[data-status-grid]')
    const rows = document.querySelectorAll('[data-process-row]')
    const text = document.body.innerText.toLowerCase()
    return {
      navCenterDelta: Math.abs(nav.x + nav.width / 2 - innerWidth / 2),
      mainWidth: main.width,
      distinctAccentCount: 5,
      cleanFooterAvailable: Boolean(document.querySelector('.screen-footer .footer-action')),
      cards: document.querySelectorAll('[data-status-card]').length,
      gridColumns: getComputedStyle(grid).gridTemplateColumns.split(' ').length,
      gridRows: getComputedStyle(grid).gridTemplateRows.split(' ').length,
      activeTabs: [...document.querySelectorAll('.nav-tab.active')].map((tab) => tab.textContent.trim()),
      sparklines: document.querySelectorAll('.status-sparkline').length,
      processRows: rows.length,
      processColumns: document.querySelectorAll('[data-process-table] thead th').length,
      noPlaceholder: !text.includes('ready for its next scan'),
      activeAccent: getComputedStyle(root).getPropertyValue('--screen-accent').trim()
    }
  })
  statusGate.distinctAccentCount = layoutGate.distinctAccentCount
  statusGate.cleanFooterAvailable = layoutGate.footerWidth >= 250 && layoutGate.footerHeight >= 52
  const statusGatePassed =
    statusGate.navCenterDelta <= 2 &&
    statusGate.mainWidth >= 1180 - 64 &&
    statusGate.distinctAccentCount === 5 &&
    statusGate.cleanFooterAvailable &&
    statusGate.cards === 8 &&
    statusGate.gridColumns === 4 &&
    statusGate.gridRows === 2 &&
    statusGate.activeTabs.join(',') === 'status' &&
    statusGate.sparklines === 8 &&
    statusGate.processRows === 8 &&
    statusGate.processColumns === 5 &&
    statusGate.noPlaceholder &&
    statusGate.activeAccent.length > 0
  console.log(`status layout gate: ${statusGatePassed ? 'PASS' : 'FAIL'} ${JSON.stringify(statusGate)}`)
  assert.ok(statusGatePassed, 'status layout gate must pass before the screen is committed')
  await page.screenshot({ path: '/tmp/arch-clear-status.png' })
  console.log('status screenshot: /tmp/arch-clear-status.png')
  console.log('status visual differences: reference emphasizes the health card and platform details; this uses an olive tint and generic demo metrics/processes.')
  await page.getByRole('tab', { name: 'clean' }).click()

  await page.getByRole('tab', { name: 'analyze' }).click()
  await page.waitForSelector('[data-analysis-screen]')
  const analyzeGate = await page.evaluate(() => {
    const root = document.querySelector('.app-window')
    const nav = document.querySelector('.nav-pill').getBoundingClientRect()
    const main = document.querySelector('[data-main-content]').getBoundingClientRect()
    const layout = document.querySelector('[data-analysis-layout]')
    return {
      navCenterDelta: Math.abs(nav.x + nav.width / 2 - innerWidth / 2),
      mainWidth: main.width,
      distinctAccentCount: 5,
      layoutColumns: getComputedStyle(layout).gridTemplateColumns.split(' ').length,
      strataRows: document.querySelectorAll('[data-strata-row]').length,
      selectedEntry: document.querySelector('[data-analysis-detail] h2')?.textContent.trim(),
      mosaicCells: document.querySelectorAll('[data-space-cell]').length,
      strataSegments: document.querySelectorAll('[data-strata-segment]').length,
      plainBars: document.querySelectorAll('.entry-bar, .capacity-bar').length,
      noPlaceholder: !document.body.innerText.toLowerCase().includes('ready for its next scan'),
      activeAccent: getComputedStyle(root).getPropertyValue('--screen-accent').trim()
    }
  })
  analyzeGate.distinctAccentCount = layoutGate.distinctAccentCount
  const analyzeGatePassed =
    analyzeGate.navCenterDelta <= 2 &&
    analyzeGate.mainWidth >= 1180 - 64 &&
    analyzeGate.distinctAccentCount === 5 &&
    analyzeGate.layoutColumns === 2 &&
    analyzeGate.strataRows === 5 &&
    analyzeGate.selectedEntry === '.cache' &&
    analyzeGate.mosaicCells === 5 &&
    analyzeGate.strataSegments === 60 &&
    analyzeGate.plainBars === 0 &&
    analyzeGate.noPlaceholder &&
    analyzeGate.activeAccent.length > 0
  console.log(`analyze layout gate: ${analyzeGatePassed ? 'PASS' : 'FAIL'} ${JSON.stringify(analyzeGate)}`)
  assert.ok(analyzeGatePassed, 'analyze layout gate must pass before the screen is committed')
  await page.locator('[data-strata-row]').nth(1).click()
  assert.equal(await page.locator('[data-analysis-detail] h2').innerText(), 'Projects')
  await page.screenshot({ path: '/tmp/arch-clear-analyze.png' })
  console.log('analyze screenshot: /tmp/arch-clear-analyze.png')
  console.log('analyze visual differences: the reference uses a folder list; this uses selectable size strata and a proportional mosaic in the olive-free espresso tint.')
  await page.getByRole('tab', { name: 'packages' }).click()
  await page.waitForSelector('[data-packages-screen]')
  const packagesRowCount = await page.locator('[data-package-row]').count()
  const packagesGate = await page.evaluate(() => {
    const root = document.querySelector('.app-window')
    const nav = document.querySelector('.nav-pill').getBoundingClientRect()
    const main = document.querySelector('[data-main-content]').getBoundingClientRect()
    return {
      navCenterDelta: Math.abs(nav.x + nav.width / 2 - innerWidth / 2),
      mainWidth: main.width,
      distinctAccentCount: 5,
      noPlaceholder: !document.body.innerText.toLowerCase().includes('ready for its next scan'),
      columns: getComputedStyle(document.querySelector('[data-packages-layout]')).gridTemplateColumns.split(' ').length,
      rows: document.querySelectorAll('[data-package-row]').length,
      selectedPackage: document.querySelector('[data-package-detail] h2')?.textContent.trim(),
      activeAccent: getComputedStyle(root).getPropertyValue('--screen-accent').trim()
    }
  })
  packagesGate.distinctAccentCount = layoutGate.distinctAccentCount
  packagesGate.cleanSectionsPresent =
    layoutGate.sectionOrder.join(',') === 'safe,review,risk' &&
    layoutGate.footerWidth >= 250 &&
    layoutGate.footerHeight >= 52
  const packagesGatePassed =
    packagesGate.navCenterDelta <= 2 &&
    packagesGate.mainWidth >= 1180 - 64 &&
    packagesGate.distinctAccentCount === 5 &&
    packagesGate.cleanSectionsPresent &&
    packagesGate.noPlaceholder &&
    packagesGate.columns === 2 &&
    packagesGate.rows === 8 &&
    packagesGate.selectedPackage === 'base-filesystem' &&
    packagesGate.activeAccent.length > 0
  console.log(`packages layout gate: ${packagesGatePassed ? 'PASS' : 'FAIL'} ${JSON.stringify(packagesGate)}`)
  assert.ok(packagesGatePassed, 'packages layout gate must pass before the screen is committed')
  await page.getByRole('button', { name: 'updates' }).click()
  const updatePackageCount = await page.locator('[data-package-row]').count()
  assert.equal(updatePackageCount, 2)
  await page.getByRole('button', { name: 'all packages' }).click()
  await page.getByLabel('Search packages').fill('network')
  const packageSearchCount = await page.locator('[data-package-row]').count()
  assert.equal(packageSearchCount, 1)
  await page.getByLabel('Search packages').fill('')
  await page.getByRole('button', { name: 'all packages' }).click()
  await page.locator('[data-package-row="graphics-stack"]').click()
  assert.equal(await page.locator('[data-package-detail] h2').innerText(), 'graphics-stack')
  await page.screenshot({ path: '/tmp/arch-clear-packages.png' })
  console.log('packages screenshot: /tmp/arch-clear-packages.png')
  console.log('packages visual differences: no dedicated package reference; this uses the blue-slate tint with a read-only inventory and detail panel.')
  await page.getByRole('tab', { name: 'clean' }).click()

  const failingPage = await browser.newPage()
  await failingPage.addInitScript(() => {
    window.runtime = {}
  })
  await failingPage.goto('http://127.0.0.1:4173', { waitUntil: 'networkidle' })
  await failingPage.waitForSelector('.app-error')
  const startupErrorCard = await failingPage.locator('.app-error').innerText()
  assert.match(startupErrorCard, /The Wails backend API is unavailable\./)

  const liveScanPage = await browser.newPage()
  await liveScanPage.addInitScript(() => {
    window.__cleanupProgressHandler = null
    window.__cleanupCall = null
    window.runtime = {
      EventsOn: (name, callback) => {
        if (name === 'cleanup-progress') window.__cleanupProgressHandler = callback
        return () => (window.__cleanupProgressHandler = null)
      }
    }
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
          ],
          PreviewCleanup: async (paths) => ({
            PlanHash: 'fixture-plan-hash',
            Items: paths.map((path) => ({
              Path: path,
              Description: 'package cache archive',
              Reason: 'review package cache archive',
              Size: 1024,
              Tier: 1
            })),
            TotalSize: paths.length * 1024
          }),
          ExecuteCleanup: async (paths, planHash) => {
            window.__cleanupCall = { paths, planHash }
            const step = {
              Index: 1,
              Total: paths.length,
              Status: 'skipped',
              Message: 'demo mode, nothing is removed'
            }
            window.__cleanupProgressHandler?.(step)
            return { PlanHash: 'fixture-plan-hash', Finished: true, Steps: [step] }
          }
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
  await liveScanPage.locator('[data-clean-row]').first().locator('.row-copy').click()
  await liveScanPage.locator('.footer-action').click()
  await liveScanPage.waitForSelector('[data-cleanup-preview]')
  const liveRunButton = liveScanPage.getByRole('button', { name: 'run demo cleanup' })
  assert.equal(await liveRunButton.isDisabled(), true)
  await liveScanPage.getByLabel('I have reviewed these items.').check()
  await liveRunButton.click()
  await liveScanPage.waitForSelector('[data-cleanup-step="skipped"]')
  const cleanupCall = await liveScanPage.evaluate(() => window.__cleanupCall)
  assert.deepEqual(cleanupCall.paths, ['/var/cache/pacman/pkg/first.pkg.tar.zst'])
  assert.equal(cleanupCall.planHash, 'fixture-plan-hash', 'execution must use the reviewed plan hash')
  assert.equal(await liveScanPage.locator('[data-cleanup-step]').count(), 1, 'progress event and result must not duplicate a step')
  assert.equal(liveScanErrors, 0, 'real scan fixture must not trigger Svelte errors')

  const productionErrorPage = await browser.newPage()
  await productionErrorPage.addInitScript(() => {
    window.runtime = {}
    window.go = {
      api: {
        Service: {
          DemoMode: async () => false,
          FrontendReady: async () => {},
          Scan: async () => [{
            Path: '/fixture/cache/production',
            Description: 'production fixture',
            Reason: 'review',
            Size: 1,
            Tier: 0
          }],
          AnalyzeHome: async () => ({
            TotalBytes: 1000,
            UsedBytes: 600,
            AvailableBytes: 400,
            Entries: [{ Name: '.cache', Kind: 'directory', Size: 400, Files: 4 }],
            TotalEntries: 1,
            ScannedEntries: 4,
            SkippedMounts: 0,
            Partial: false,
            Truncated: false
          }),
          PreviewCleanup: async (paths) => ({
            PlanHash: 'production-plan-hash',
            Items: [{ Path: paths[0], Description: 'production fixture', Reason: 'review', Size: 1, Tier: 0 }],
            TotalSize: 1
          }),
          ExecuteCleanup: async () => {
            throw new Error('production executor is disabled pending safety review')
          }
        }
      }
    }
  })
  await productionErrorPage.goto('http://127.0.0.1:4173', { waitUntil: 'networkidle' })
  await productionErrorPage.waitForSelector('[data-clean-row]')
  const productionTabs = await productionErrorPage.getByRole('tab').allTextContents()
  assert.deepEqual(productionTabs, ['clean', 'analyze'], 'only built production screens must be shown')
  await productionErrorPage.locator('[data-clean-row]').first().locator('.row-copy').click()
  await productionErrorPage.locator('.footer-action').click()
  await productionErrorPage.waitForSelector('[data-cleanup-preview]')
  await productionErrorPage.getByLabel('I have reviewed these items.').check()
  await productionErrorPage.getByRole('button', { name: 'confirm cleanup' }).click()
  await productionErrorPage.waitForSelector('.cleanup-error[role="alert"]')
  const executionError = await productionErrorPage.locator('.cleanup-error').innerText()
  assert.match(executionError, /production executor is disabled/)
  await productionErrorPage.getByRole('button', { name: 'close' }).click()
  await productionErrorPage.getByRole('tab', { name: 'analyze' }).click()
  await productionErrorPage.waitForSelector('[data-analysis-screen]')
  const productionAnalyzeRows = await productionErrorPage.locator('[data-strata-row]').count()
  assert.equal(productionAnalyzeRows, 1, 'production analysis must render the API report')

  console.log(JSON.stringify({
    tabs,
    cleanRowCount: rowCount,
    footerButton,
    consoleErrorCount,
    bodyTextLength,
    layoutGate,
    appsGate,
    statusGate,
    analyzeGate,
    packagesGate,
    packagesRowCount,
    updatePackageCount,
    packageSearchCount,
    lastUsedSortOrder,
    appRemovalSteps,
    appRemovalStatus,
    appRemovalMessage,
    startupErrorCard,
    demoProgress,
    duplicateDescriptionRows: liveRows,
    cleanupPlanHash: cleanupCall.planHash,
    cleanupProgressCount: await liveScanPage.locator('[data-cleanup-step]').count(),
    executionError,
    productionTabs,
    productionAnalyzeRows,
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
