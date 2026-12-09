import assert from 'node:assert/strict'
import { spawn, execFileSync } from 'node:child_process'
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
  { Path: '/fixture/cache/first', Description: 'package cache archive', Reason: 'review package cache archive', Size: 1024, Tier: 1 },
  { Path: '/fixture/cache/second', Description: 'ai tool session', Reason: 'review ai session older than 90 days', Size: 2048, Tier: 1 }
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
    InstallReason: 'explicit',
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
    InstallReason: 'dependency',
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

const manyPackages = Array.from({ length: 3000 }, (_, index) => ({
  Name: `pkg-${String(index).padStart(4, '0')}`,
  Version: '1.0-1',
  Description: 'fixture package',
  Group: 'none',
  InstallReason: index % 2 ? 'explicit' : 'dependency',
  Size: (index + 1) * 1024,
  Dependencies: [],
  RequiredBy: [],
  UpdateAvailable: false,
  UpdateVersion: '',
  Orphan: index < 2,
  Foreign: false
}))

const statusFixture = {
  CollectedAt: '2026-12-08T10:00:00Z',
  CPUPercent: 23.4,
  CPUCores: 8,
  MemoryUsedBytes: 8 * 1024 ** 3,
  MemoryTotalBytes: 16 * 1024 ** 3,
  SwapUsedBytes: 0,
  SwapTotalBytes: 0,
  DiskUsedBytes: 100 * 1024 ** 3,
  DiskTotalBytes: 400 * 1024 ** 3,
  LoadAverage: [0.8, 0.6, 0.4],
  UptimeSeconds: 3600,
  ProcessCount: 300,
  NetworkRxKiBPerSecond: 12,
  NetworkTxKiBPerSecond: 3,
  AppGroups: [
    { Key: 'app:firefox', Name: 'Firefox', Icon: iconURI, Kind: 'app', MainPID: 100, PIDs: [100, 200], Count: 2, MemoryBytes: 2 * 1024 ** 3, CPUPercent: 83.2, Command: '/usr/lib/firefox/firefox', Executable: '/usr/lib/firefox' },
    { Key: 'app:editor', Name: 'Editor', Icon: '', Kind: 'app', MainPID: 300, PIDs: [300], Count: 1, MemoryBytes: 400 * 1024 ** 2, CPUPercent: 12.5, Command: '/usr/bin/editor', Executable: '/usr/bin/editor' },
    { Key: 'process:bash', Name: 'bash', Icon: '', Kind: 'process', MainPID: 400, PIDs: [400], Count: 1, MemoryBytes: 20 * 1024 ** 2, CPUPercent: 0.3, Command: 'bash', Executable: '/usr/bin/bash' }
  ]
}

function stubService(config) {
  const { cleanRows, apps, packages = [], analysis, status, health, fail } = config
  const state = { removed: false, cleanupCall: null, packageCall: null, uninstalled: new Set() }
  state.settings = {
    ReviewItems: 'trash',
    AISessionDays: 90,
    PackageCacheKeep: 2,
    ReduceMotion: 'system',
    LastPlace: 'home',
    LastPath: ''
  }
  state.scanCalls = 0
  state.desktop = 'not installed'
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
        BuildInfo: async () => 'arch-clear v0.2.3 (1a2b3c4, 2026-12-08T00:00:00Z)',
        SandboxPath: async () => '/tmp/arch-clear-sandbox',
        DemoMode: async () => true,
        FrontendReady: async () => {},
        Scan: async () => {
          state.scanCalls += 1
          return state.removed ? [] : cleanRows
        },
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
        PackageFiles: async () => 42,
        MarkPackage: async (name, asDependency) => {
          state.markCall = { name, asDependency }
        },
        AppCacheSizes: async () => ({ '/fixture/apps/firefox.desktop': 2097152, '/fixture/apps/editor.desktop': 1048576 }),
        AppDetails: async (id) => ({
          ID: id,
          Home: '/fixture/root',
          Name: 'Firefox',
          Version: '128.0',
          Size: 211000000,
          Active: 0,
          Rows: [
            { Path: 'pacman package firefox', Label: 'application', Tier: 'proven', Kind: 'pacman', Package: 'firefox', Size: 209715200, Default: true },
            { Path: '/fixture/root/.config/firefox', Label: 'settings', Tier: 'risk', Kind: 'file', Size: 1048576, Default: false },
            { Path: '/fixture/root/.cache/firefox', Label: 'cache', Tier: 'safe', Kind: 'file', Size: 524288, Default: true },
            { Path: '/fixture/root/.config/firefox/Cookies', Label: 'sign in data', Tier: 'risk', Kind: 'file', Size: 2048, Default: false },
            { Path: '/fixture/root/.config/firefox-backup', Label: 'possible leftover', Tier: 'speculative', Kind: 'file', Size: 1024, Default: false }
          ]
        }),
        ForgetApp: async () => {},
        PreviewLeftovers: async (paths) => ({
          Items: paths.map((path) => ({ Path: path, Size: 1024 })),
          PlanHash: 'leftover-hash',
          TotalSize: paths.length * 1024
        }),
        ExecuteLeftovers: async (paths, planHash) => {
          state.leftoverCall = { paths, planHash }
          return { PlanHash: 'leftover-hash', Finished: true, Steps: [] }
        },
        CancelAnalyze: async () => {},
        AnalyzeProgress: async () => ({
          Path: '/fixture/root', Total: 5000000000, Running: true, FreeBytes: 92000000000, VolumeTotal: 100000000000,
          Entries: [{ Name: 'incoming', Path: '/fixture/incoming', Size: 1000, Files: 3, IsDir: true }]
        }),
        FolderMtime: async () => 1700000000,
        Places: async () => ({
          Places: [
            { Path: '/fixture/root', Label: 'home', Kind: 'place' },
            { Path: '/', Label: 'filesystem', Kind: 'place' }
          ],
          Folders: [{ Path: '/fixture/root/Downloads', Label: 'downloads', Kind: 'folder' }],
          Drives: [{ Path: '/', Label: 'root · /', Kind: 'drive', Used: 100, Total: 400 }],
          System: [{ Path: '/usr', Label: '/usr', Kind: 'system' }]
        }),
        Settings: async () => state.settings,
        SaveSettings: async (next) => {
          state.settings = next
          state.saved = next
          return next
        },
        HealthReport: async () => health || {
          PolkitAgent: 'running',
          Pkexec: 'found',
          PacmanLock: 'free',
          GraphicsLibs: 'found',
          DesktopEntry: state.desktop
        },
        JournalSize: async () => 102760448,
        StateInfo: async () => ({
          Settings: '/tmp/xdg/arch-clear/settings.json',
          Operations: '/tmp/state/arch-clear/operations.log',
          OperationsSize: 240,
          Log: '/tmp/state/arch-clear/arch-clear.log',
          LogSize: 120
        }),
        License: async () => 'mit',
        InstallDesktopEntry: async (install) => {
          state.desktop = install ? 'installed' : 'not installed'
          return state.desktop
        },
        OpenStateFolder: async () => {},
        ResetSettings: async () => {
          state.settings = {
            ReviewItems: 'trash',
            AISessionDays: 90,
            PackageCacheKeep: 2,
            ReduceMotion: 'system',
            LastPlace: 'home',
            LastPath: ''
          }
          return state.settings
        },
        ClearHistory: async () => {},
        SystemStatus: async () => status,
        OpenPath: async () => {},
        AnalyzeHome: async () => analysis,
        AnalyzeFolder: async (path) => {
          if (!path) {
            await new Promise((resolve) => setTimeout(resolve, 700))
            return {
              Path: '/fixture/root',
              Total: 8000000000,
              FreeBytes: 92000000000,
              Protected: false,
              Reason: '',
              Entries: [
                { Name: '.cache', Path: '/fixture/root/.cache', Size: 4000000000, Files: 1200, IsDir: true },
                { Name: 'Downloads', Path: '/fixture/root/Downloads', Size: 1500000000, Files: 40, IsDir: true },
                { Name: 'Videos', Path: '/fixture/root/Videos', Size: 1000000000, Files: 12, IsDir: true },
                { Name: 'Documents', Path: '/fixture/root/Documents', Size: 800000000, Files: 300, IsDir: true },
                { Name: '.local', Path: '/fixture/root/.local', Size: 500000000, Files: 900, IsDir: true },
                { Name: 'Pictures', Path: '/fixture/root/Pictures', Size: 150000000, Files: 200, IsDir: true },
                { Name: 'Music', Path: '/fixture/root/Music', Size: 40000000, Files: 30, IsDir: true },
                { Name: '.config', Path: '/fixture/root/.config', Size: 10000000, Files: 80, IsDir: true, Protected: true, Reason: 'protected system path' },
                { Name: 'Dust', Path: '/fixture/dust', Size: 2400000000, Files: 9, IsDir: true }
              ]
            }
          }
          if (path === '/fixture/dust') {
            return {
              Path: path, Total: 2313451, FreeBytes: 92000000000, VolumeTotal: 100000000000, Protected: false, Reason: '',
              Entries: [
                { Name: 'big.bin', Path: `${path}/big.bin`, Size: 2306867, Files: 1, IsDir: false },
                { Name: 'mid.txt', Path: `${path}/mid.txt`, Size: 12288, Files: 1, IsDir: false },
                { Name: 'tiny-19', Path: `${path}/tiny-19`, Size: 19, Files: 1, IsDir: false },
                { Name: 'tiny-17', Path: `${path}/tiny-17`, Size: 17, Files: 1, IsDir: false },
                { Name: 'tiny-15', Path: `${path}/tiny-15`, Size: 15, Files: 1, IsDir: false },
                { Name: 'zero.log', Path: `${path}/zero.log`, Size: 0, Files: 1, IsDir: false }
              ]
            }
          }
          return {
            Path: path,
            Total: 4000000000,
            FreeBytes: 92000000000,
            Protected: false,
            Reason: '',
            Entries: [
              { Name: 'chromium', Path: `${path}/chromium`, Size: 3000000000, Files: 1000, IsDir: true },
              { Name: 'mozilla', Path: `${path}/mozilla`, Size: 1000000000, Files: 200, IsDir: true }
            ]
          }
        }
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
  await page.addInitScript(stubService, { cleanRows, apps, packages, analysis, status: statusFixture, fail: false })
  await page.goto('http://127.0.0.1:4173', { waitUntil: 'networkidle' })
  await page.waitForSelector('[data-clean-row]')

  assert.deepEqual(await page.locator('.nav-tab').allTextContents(), ['clean', 'apps', 'status', 'analyze', 'packages'])
  const logoBox = await page.locator('[data-logo="nav"]').boundingBox()
  assert.deepEqual([Math.round(logoBox.width), Math.round(logoBox.height)], [28, 28], 'the nav logo must render 28 px')
  await page.screenshot({ path: '/tmp/nav-logo.png' })
  const logoPixel = execFileSync('python3', ['../tools/pngpixel.py', '/tmp/nav-logo.png', String(Math.round(logoBox.x + 14)), String(Math.round(logoBox.y + 14))], { cwd, encoding: 'utf8' }).trim()
  const pillPixel = execFileSync('python3', ['../tools/pngpixel.py', '/tmp/nav-logo.png', String(Math.round(logoBox.x - 10)), String(Math.round(logoBox.y + 14))], { cwd, encoding: 'utf8' }).trim()
  assert.notEqual(logoPixel, pillPixel, 'the nav logo pixels must differ from the pill background')
  assert.equal(await page.locator('.nav-tab.active').innerText(), 'clean')
  assert.equal(await page.locator('[data-clean-row]').count(), 2)
  assert.equal(await page.locator('[data-clean-banner]').count(), 0, 'a healthy machine must show no banner')
  assert.equal(await page.locator('[data-journal-row]').count(), 0, 'the journal row must not appear on the clean route')
  assert.equal(await page.locator('.tier-graph').evaluate((node) => node.getBoundingClientRect().height), 12, 'the tier graph must be 12 px')
  const tierLegend = await page.locator('.tier-legend li').allInnerTexts()
  assert.equal(tierLegend.length, 3, 'the legend must list safe, review and risk')
  assert.match(tierLegend[0], /^safe/)
  assert.match(tierLegend[1], /^review/)
  assert.match(tierLegend[2], /^risk/)
  assert.equal(await page.locator('.clean-controls .dropdown-pill').count(), 2, 'clean must offer the ai and cache dropdowns')
  await page.getByRole('button', { name: 'keep versions' }).click()
  await page.getByRole('option', { name: 'keep 1' }).click()
  await page.waitForFunction(() => window.__state.saved?.PackageCacheKeep === 1)
  assert.ok(await page.evaluate(() => window.__state.scanCalls > 1), 'changing the keep count must rescan')
  await page.getByRole('button', { name: 'older than' }).click()
  await page.getByRole('option', { name: '30 days' }).click()
  await page.waitForFunction(() => window.__state.saved?.AISessionDays === 30)

  assert.equal(await page.locator('.select-all').count(), 0, 'no select all pill is allowed')
  const reviewCheck = page.locator('[data-clean-section="review"] .group-check')
  await reviewCheck.focus()
  await page.keyboard.press('Space')
  assert.equal(await page.locator('.selection-count').innerText(), '2 selected', 'the review tick must select the review items')
  assert.equal(await page.locator('[data-clean-section="safe"] .group-check').isDisabled(), true, 'an empty group checkbox is disabled')
  for (const input of await page.locator('[data-clean-section="review"] .selection-input').all()) {
    await input.uncheck()
  }
  assert.equal(await page.locator('.selection-count').innerText(), '0 selected')

  assert.equal(await page.locator('[data-clean-section] .group-heading').count(), 3, 'all three headers must be visible')
  assert.equal(await page.locator('[data-clean-section="review"] [data-clean-row]').count(), 2, 'review is open by default')
  await page.locator('[data-clean-section="review"] .group-heading').click()
  await page.waitForFunction(() => document.querySelectorAll('[data-clean-section="review"] [data-clean-row]').length === 0)
  assert.equal(await page.locator('[data-clean-section="review"] .chevron.open').count(), 0, 'the chevron must rotate back when closed')
  await page.locator('[data-clean-section="review"] .group-heading').click()
  await page.waitForFunction(() => document.querySelectorAll('[data-clean-section="review"] [data-clean-row]').length === 2)
  for (let step = 0; step < 5; step += 1) {
    const before = await page.locator('[data-clean-section="review"] [data-clean-row]').count()
    await page.locator('[data-clean-section="review"] .group-heading').click()
    await page.waitForFunction((previous) => document.querySelectorAll('[data-clean-section="review"] [data-clean-row]').length !== previous, before)
  }
  const collapsedCheckbox = page.locator('[data-clean-section="review"] .group-check')
  await collapsedCheckbox.evaluate((node) => {
    node.checked = true
    node.dispatchEvent(new Event('change', { bubbles: true }))
  })
  await delay(250)
  assert.equal(await page.locator('.selection-count').innerText(), '2 selected', 'select all must work while collapsed')
  await page.locator('[data-clean-section="review"] .group-heading').click()
  await page.waitForFunction(() => document.querySelectorAll('[data-clean-section="review"] [data-clean-row]').length === 2)
  for (const input of await page.locator('[data-clean-section="review"] .selection-input').all()) {
    await input.uncheck()
  }
  assert.equal(await page.locator('.selection-count').innerText(), '0 selected')

  const bar = await page.evaluate(() => {
    const segments = [...document.querySelectorAll('.tier-segment')].map((node) => getComputedStyle(node).backgroundColor)
    return {
      segments,
      legendTicks: document.querySelectorAll('.tier-legend .tier-tick svg').length,
      headerTicks: document.querySelectorAll('[data-clean-section] .group-icon svg').length,
      dots: document.querySelectorAll('.tier-swatch, .group-dot').length
    }
  })
  assert.equal(bar.segments.length, 1, 'only non-zero categories get a segment')
  assert.equal(bar.segments[0], 'rgb(226, 212, 172)', 'the review segment uses the light review token')
  assert.equal(bar.legendTicks, 3, 'the legend uses tick icons')
  assert.equal(bar.headerTicks, 3, 'the headers use tick icons')
  assert.equal(bar.dots, 0, 'no colour dots remain')
  await page.locator('.tier-segment').first().hover()
  await delay(200)
  assert.equal(await page.locator('.bar-tooltip').count(), 0, 'hovering a segment must not show a pill')
  const firstRow = page.locator('[data-clean-row]').first()
  await firstRow.locator('.row-copy').click()
  assert.equal(await firstRow.locator('.selection-input').isChecked(), true, 'row tick must be checked')
  assert.match(await page.locator('.footer-action').innerText(), /^clean up · 1\.0 kib$/)

  const toggle = page.locator('[data-clean-row] .path-toggle').first()
  await toggle.click()
  assert.equal(await page.locator('.child-paths').count(), 1, 'plus must expand the path')
  await toggle.click()
  assert.equal(await page.locator('.child-paths').count(), 0, 'plus must collapse the path')
  assert.ok(await page.locator('[data-clean-row] .row-icon svg').count() > 0, 'every clean row needs a category icon')

  await page.locator('.footer-action').click()
  await page.waitForSelector('[data-confirm-list]')
  const dialogBox = await page.locator('.confirm-dialog').boundingBox()
  const dialogCenter = [dialogBox.x + dialogBox.width / 2, dialogBox.y + dialogBox.height / 2]
  assert.ok(Math.abs(dialogCenter[0] - 590) <= 3 && Math.abs(dialogCenter[1] - 380) <= 3, `confirm dialog must be centered, got ${dialogCenter}`)
  const overlay = await page.locator('.confirm-backdrop').evaluate((node) => getComputedStyle(node).backgroundColor)
  assert.match(overlay, /rgba\(0, 0, 0, 0\.6/, 'confirm dialog needs a dark overlay')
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
  await page.waitForSelector('[data-toast="success"]')
  const toastTexts = await page.locator('[data-toast]').allTextContents()
  assert.ok(toastTexts.some((text) => text.includes('1.0 kib cleaned successfully')), `cleanup toast must use the real size: ${toastTexts.join(' | ')}`)
  await page.waitForFunction(() => [...document.querySelectorAll('[data-toast]')].some((node) => node.textContent.includes('cleanup complete')))
  const summaryText = await page.locator('[data-toast]').last().innerText()
  assert.match(summaryText, /cleanup complete! you successfully freed 1\.0 kib of disk space\./)
  const cleanupCall = await page.evaluate(() => window.__state.cleanupCall)
  assert.deepEqual(cleanupCall.paths, ['/fixture/cache/first'])
  assert.equal(cleanupCall.planHash, 'fixture-plan-hash')
  assert.equal(pageErrors.length, 0, `clean page errors: ${pageErrors.join('; ')}`)
  await page.screenshot({ path: '/tmp/arch-clear-clean.png' })

  await page.getByRole('tab', { name: 'apps' }).click()
  await page.waitForSelector('[data-apps-screen]')
  await page.waitForSelector('[data-app-row]')
  assert.equal(await page.locator('[data-app-row]').count(), 2)
  assert.equal(await page.locator('[data-app-row] .source-chip').count(), 2, 'every app row shows a source chip')
  const rowBoxes = await page.locator('[data-app-row]').evaluateAll((nodes) => nodes.map((node) => {
    const box = node.getBoundingClientRect()
    return { top: box.top, height: box.height }
  }))
  assert.ok(rowBoxes.every((box) => Math.abs(box.height - 70) < 1), `closed app rows must be 70 px: ${rowBoxes.map((box) => box.height)}`)
  for (let index = 1; index < rowBoxes.length; index += 1) {
    assert.ok(Math.abs(rowBoxes[index].top - rowBoxes[index - 1].top - 70) < 1, 'consecutive rows must be exactly 70 px apart')
  }
  const headPadding = await page.locator('[data-testid="app-head"]').first().evaluate((node) => parseFloat(getComputedStyle(node).paddingLeft))
  assert.equal(headPadding, 32, 'row content must be padded 32 px')
  assert.equal(await page.locator('.app-icon img').count(), 1, 'resolved desktop icons must render as images')
  const iconBox = await page.locator('.app-icon').first().boundingBox()
  const checkboxBox = await page.locator('.app-checkbox').first().boundingBox()
  assert.deepEqual([iconBox.width, iconBox.height], [40, 40])
  assert.deepEqual([checkboxBox.width, checkboxBox.height], [20, 20])
  const headChecks = await page.locator('[data-testid="app-head"] .app-checkbox').evaluateAll((nodes) =>
    nodes.slice(0, 5).map((node) => {
      const box = node.getBoundingClientRect()
      return { left: box.left, top: box.top, right: box.right, bottom: box.bottom, width: box.width, height: box.height, mid: box.top + box.height / 2 }
    })
  )
  await page.screenshot({ path: '/tmp/apps-checkbox.png' })
  const readPixel = (x, y) => execFileSync('python3', ['../tools/pngpixel.py', '/tmp/apps-checkbox.png', String(Math.round(x)), String(Math.round(y))], { cwd, encoding: 'utf8' }).trim().split(',').map(Number)
  let lightest = 255
  for (const box of headChecks) {
    const background = readPixel(box.left - 12, box.mid)
    let best = -255
    for (const [x, y] of [
      [box.left, box.mid], [box.left + 1, box.mid], [box.left + 2, box.mid],
      [box.right, box.mid], [box.right - 1, box.mid],
      [box.left + box.width / 2, box.top], [box.left + box.width / 2, box.top + 1],
      [box.left + box.width / 2, box.bottom], [box.left + box.width / 2, box.bottom - 1]
    ]) {
      const pixel = readPixel(x, y)
      best = Math.max(best, Math.min(...pixel.map((value, index) => value - background[index])))
    }
    lightest = Math.min(lightest, best)
  }
  assert.ok(lightest >= 25, `checkbox border must be at least 25 levels lighter than the row, got ${lightest}`)
  console.log(`checkbox contrast gate: PASS rows=${headChecks.length} min delta=${lightest}`)

  assert.equal(await page.locator('.cache-pill').count(), 0, 'no cache pill is allowed in a row')
  await page.getByRole('button', { name: 'select all caches' }).click()
  await page.waitForFunction(() => /^2 caches/.test(document.querySelector('.apps-count')?.innerText || ''))
  const footerBox = await page.locator('[data-apps-footer]').boundingBox()
  const navBox = await page.locator('.nav-pill').boundingBox()
  const footerCenter = footerBox.x + footerBox.width / 2
  const navCenter = navBox.x + navBox.width / 2
  assert.ok(Math.abs(footerCenter - navCenter) <= 2, `footer must center on the nav axis: ${footerCenter} vs ${navCenter}`)
  assert.ok(Math.abs(footerCenter - 590) <= 2, `footer must center on the window: ${footerCenter}`)
  assert.ok(footerBox.width < 1180 * 0.7, `footer must be content width: ${footerBox.width}`)
  assert.equal(Math.round(footerBox.height), 64)
  await page.getByRole('button', { name: 'Sort by cache' }).click()
  assert.equal(await page.locator('[data-app-row]').first().getAttribute('data-app-row'), '/fixture/apps/firefox.desktop', 'cache sort must put the biggest cache first')
  await page.getByRole('button', { name: 'clear selection' }).click()

  const firefoxRow = page.locator('[data-app-row]').filter({ hasText: 'Firefox' })
  await firefoxRow.locator('.app-main').click()
  await page.waitForSelector('[data-app-expanded]')
  assert.equal(await page.locator('[data-app-expanded]').count(), 1, 'exactly one expanded card')
  assert.equal(await page.locator('[data-app-expanded] .app-expanded').count(), 0, 'no nested card')
  const headerText = await page.locator('[data-testid="app"][data-open]').first().innerText()
  assert.ok(!/unknown|unavailable/i.test(headerText), `header must not contain a placeholder: ${headerText}`)
  assert.match(headerText, /removes /)
  assert.equal(await page.locator('.head-caret').count(), 1)
  const headerCheckbox = await page.locator('[data-testid="app-checkbox"]').first().boundingBox()
  assert.deepEqual([headerCheckbox.width, headerCheckbox.height], [20, 20])
  const rows = page.locator('[data-leftover-row]')
  assert.ok(await rows.count() >= 4, 'the pacman fixture must show at least 4 rows')
  const captions = await page.locator('.leftover-scroll .row-caption').allInnerTexts()
  assert.deepEqual(captions, ['ready to remove', 'more to review', 'related developer data'], 'the three captions must be in order')
  assert.equal(await page.locator('.leftover-row .signs-out').count(), 1, 'sign in rows must say signs you out')
  const firstLeftover = rows.first()
  assert.equal((await firstLeftover.boundingBox()).height, 36, 'leftover rows must be 36 px')
  assert.equal((await firstLeftover.locator('.leftover-label').boundingBox()).width, 160, 'label column must be 160 px')
  const configRow = page.locator('[data-leftover-row="/fixture/root/.config/firefox"]')
  assert.match(await configRow.locator('.leftover-path').innerText(), /^~/, 'home paths must show a tilde')
  assert.match(await firstLeftover.locator('.leftover-size').innerText(), /^(\d|empty|\?)/, 'the size column must be a size')
  const speculative = page.locator('[data-leftover-row="/fixture/root/.config/firefox-backup"] input')
  assert.equal(await speculative.isChecked(), false, 'speculative rows start unticked')
  await page.getByRole('button', { name: 'only caches' }).click()
  assert.equal(await page.locator('[data-leftover-row="/fixture/root/.cache/firefox"] input').isChecked(), true, 'only caches ticks cache rows')
  assert.equal(await page.locator('[data-leftover-row="/fixture/root/.config/firefox"] input').isChecked(), false, 'only caches leaves settings rows alone')
  assert.match(await page.locator('.remove-pill').innerText(), /^clean up · /)
  await page.locator('[data-leftover-row="pacman package firefox"] input').check()
  await page.waitForFunction(() => document.querySelector('.remove-pill')?.innerText === 'remove 1')
  assert.equal(await page.locator('.apps-count').innerText(), '1 app · 200.5 mib')
  const appsFooterText = await page.locator('.apps-count').innerText()
  assert.equal(await page.locator('.mini-app-icon').count(), 1)
  await page.screenshot({ path: '/tmp/arch-clear-apps.png' })

  await page.locator('.remove-pill').click()
  await page.waitForSelector('.confirm-dialog')
  assert.equal(await page.locator('.confirm-dialog h2').innerText(), 'remove these items?')
  assert.equal(await page.locator('[data-confirm-list] li').count(), 2, 'the dialog lists exactly the ticked rows')
  assert.equal(await page.locator('.confirm-action').innerText(), 'remove 2')
  await page.locator('.confirm-action').click()
  await page.waitForFunction(() => document.querySelectorAll('[data-app-row]').length === 1)
  const packageCall = await page.evaluate(() => window.__state.packageCall)
  assert.deepEqual(packageCall.names, ['firefox'])
  const leftoverCall = await page.evaluate(() => window.__state.leftoverCall)
  assert.equal(leftoverCall.paths.length, 1, 'leftover files go through the leftover executor')
  const appsRowsAfterRemoval = await page.locator('[data-app-row]').count()

  await page.getByRole('tab', { name: 'analyze' }).click()
  try {
    await page.waitForSelector('[data-analysis-screen]', { timeout: 5000 })
  } catch (error) {
    console.log('ANALYZE DEBUG', JSON.stringify({ pageErrors, body: await page.locator('body').innerText() }))
    throw error
  }
  await page.waitForSelector('[data-folder-row]:has-text("incoming")')
  const partialShown = (await page.locator('.side-summary').innerText()).includes('1 items')
  assert.ok(partialShown, 'a partial progress report must render while scanning')
  try {
    await page.waitForFunction(() => document.querySelectorAll('[data-folder-row]').length === 9, { timeout: 5000 })
  } catch (error) {
    console.log('PARTIAL DEBUG', JSON.stringify({
      rows: await page.locator('[data-folder-row]').allTextContents(),
      summary: await page.locator('.side-summary').innerText(),
      errors: pageErrors
    }))
    throw error
  }
  await delay(700)
  try {
    await page.waitForSelector('[data-tile]', { timeout: 5000 })
  } catch (error) {
    console.log('ANALYZE DEBUG', JSON.stringify({ pageErrors, body: await page.locator('body').innerText() }))
    throw error
  }
  await delay(700)
  const analyzeGate = await page.evaluate(() => {
    const box = (selector) => document.querySelector(selector)?.getBoundingClientRect()
    const side = box('.analyze-side')
    const row = box('[data-folder-row]')
    const bar = box('.distribution-bar')
    const map = box('[data-treemap]')
    const footer = box('[data-analyze-footer]')
    const tiles = [...document.querySelectorAll('[data-tile]')]
    const rects = tiles.map((tile) => ({ key: tile.getAttribute('data-tile'), size: Number(tile.getAttribute('data-tile-size')), rect: tile.getBoundingClientRect(), style: getComputedStyle(tile) }))
    const mapArea = map.width * map.height
    let overlaps = 0
    for (let i = 0; i < rects.length; i += 1) {
      for (let j = i + 1; j < rects.length; j += 1) {
        const a = rects[i].rect
        const b = rects[j].rect
        const width = Math.min(a.right, b.right) - Math.max(a.left, b.left)
        const height = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top)
        if (width > 1 && height > 1) overlaps += 1
      }
    }
    let minGap = Infinity
    for (let i = 0; i < rects.length; i += 1) {
      for (let j = i + 1; j < rects.length; j += 1) {
        const a = rects[i].rect
        const b = rects[j].rect
        const vertical = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top)
        if (vertical <= 2) continue
        const horizontal = Math.max(b.left - a.right, a.left - b.right)
        if (horizontal >= 0) minGap = Math.min(minGap, horizontal)
      }
    }
    const gradients = new Set(rects.map((tile) => tile.style.backgroundImage)).size
    const text = document.body.innerText.toLowerCase()
    const clipped = tiles.some((tile) => [...tile.querySelectorAll('strong, code')].some((node) => node.scrollWidth > node.clientWidth + 1))
    const tooSmall = rects.filter((tile) => tile.rect.width < 111 || tile.rect.height < 71).length
    const outside = rects.filter((tile) => tile.rect.left < map.left - 1 || tile.rect.top < map.top - 1 || tile.rect.right > map.right + 1 || tile.rect.bottom > map.bottom + 1).length
    const biggestShare = Math.max(...rects.map((tile) => (tile.rect.width * tile.rect.height) / mapArea))
    const barSegments = [...document.querySelectorAll('.distribution-segment')].map((node) => node.getBoundingClientRect().width)
    const legend = document.querySelector('.distribution-legend')
    const folderIcons = [...document.querySelectorAll('[data-folder-icon]')].map((node) => node.getAttribute('data-folder-icon'))
    return {
      sideWidth: side.width,
      folderRow: row.height,
      barHeight: bar.height,
      footerGap: footer ? footer.top - map.bottom : 0,
      radius: rects[0]?.style.borderRadius,
      overlaps,
      minGap: Math.round(minGap * 10) / 10,
      gradients,
      readOnly: text.includes('read only'),
      clipped,
      tileCount: tiles.length,
      tooSmall,
      mapSize: document.querySelector('[data-treemap]').getAttribute('data-map-size'),
      layoutDebug: document.querySelector('[data-treemap]').getAttribute('data-layout-debug'),
      tileRects: rects.map((tile) => [tile.key.split('/').at(-1), Math.round(tile.rect.left), Math.round(tile.rect.top), Math.round(tile.rect.width), Math.round(tile.rect.height)]),
      smallestTile: rects.map((tile) => [tile.key, Math.round(tile.rect.width), Math.round(tile.rect.height)]).sort((a, b) => a[1] * a[2] - b[1] * b[2])[0],
      outside,
      biggestShare: Math.round(biggestShare * 1000) / 1000,
      barSegments: barSegments.length,
      smallestSegment: Math.round(Math.min(...barSegments) * 10) / 10,
      legendCount: legend.querySelectorAll('.legend-item').length,
      legendOverflow: legend.scrollWidth > legend.clientWidth + 1,
      folderIcons: folderIcons.length,
      homeIcons: folderIcons.filter((name) => name === 'home').length,
      emptyIcons: folderIcons.filter((name) => !name).length,
      removeZero: text.includes('remove 0')
    }
  })
  const analyzeGatePassed =
    Math.abs(analyzeGate.sideWidth - 270) < 1 &&
    Math.abs(analyzeGate.folderRow - 52) < 1 &&
    analyzeGate.barHeight === 16 &&
    analyzeGate.footerGap <= 24 &&
    analyzeGate.radius === '14px' &&
    analyzeGate.tooSmall === 0 &&
    analyzeGate.outside === 0 &&
    (analyzeGate.tileCount < 3 || analyzeGate.biggestShare <= 0.6) &&
    analyzeGate.barSegments > 0 &&
    analyzeGate.smallestSegment >= 11.5 &&
    analyzeGate.legendCount >= analyzeGate.barSegments &&
    !analyzeGate.legendOverflow &&
    analyzeGate.folderIcons > 0 &&
    analyzeGate.homeIcons === 0 &&
    analyzeGate.emptyIcons === 0 &&
    !analyzeGate.removeZero &&
    analyzeGate.overlaps === 0 &&
    analyzeGate.minGap >= 3.9 &&
    analyzeGate.gradients >= 5 &&
    !analyzeGate.readOnly &&
    !analyzeGate.clipped
  console.log(`analyze gate: ${analyzeGatePassed ? 'PASS' : 'FAIL'} ${JSON.stringify(analyzeGate)}`)
  assert.ok(analyzeGatePassed, 'analyze gate must pass')

  for (const [width, height] of [[1180, 760], [920, 600]]) {
    await page.setViewportSize({ width, height })
    const overflow = await page.evaluate(() => {
      const main = document.querySelector('.analyze-main')
      const edge = main.getBoundingClientRect().right
      const offenders = [...main.querySelectorAll('*')]
        .filter((node) => node.getBoundingClientRect().right > edge + 1)
        .slice(0, 6)
        .map((node) => `${node.tagName.toLowerCase()}.${String(node.className).split(' ')[0] || ''} ${Math.round(node.getBoundingClientRect().right - edge)}`)
      return { page: document.documentElement.scrollWidth - innerWidth, main: main.scrollWidth - main.clientWidth, offenders }
    })
    assert.ok(overflow.page <= 0 && overflow.main <= 0, `analyze overflow at ${width}x${height}: ${JSON.stringify(overflow)}`)
    console.log(`analyze overflow ${width}x${height}: PASS ${JSON.stringify(overflow)}`)
  }
  await page.setViewportSize({ width: 1180, height: 760 })

  await page.locator('[data-folder-row]').filter({ hasText: 'Dust' }).locator('.folder-main').click()
  await page.waitForSelector('[data-folder-row]:has-text("big.bin")')
  await delay(700)
  assert.equal(await page.locator('[data-tile]').count(), 2, 'dust fixture must render the big tile and the dust tile')
  assert.equal(await page.locator('.distribution-segment').count(), 2, 'dust fixture bar must have two segments')
  assert.equal(await page.locator('[data-sandbox-chip]').count(), 1, 'sandbox chip must show when ARCH_CLEAR_HOME is active')
  await page.locator('.up-button').click()
  await page.waitForSelector('[data-folder-row]:has-text(".cache")')

  await page.locator('.places-button').click()
  await page.waitForSelector('[data-places-popover]')
  const placesText = (await page.locator('[data-places-popover]').innerText()).toLowerCase()
  assert.ok(placesText.includes('home') && placesText.includes('filesystem'), 'places popover must list home and filesystem')
  assert.equal(await page.locator('.places-row').count(), 5, 'places popover must group every place row')
  await page.keyboard.press('Escape')
  await page.keyboard.press('Control+l')
  await page.waitForSelector('.path-field')
  await page.locator('.path-field').fill('/fixture/dust')
  await page.keyboard.press('Enter')
  await page.waitForSelector('[data-folder-row]:has-text("big.bin")')
  await page.locator('.up-button').click()
  await page.waitForSelector('[data-folder-row]:has-text(".cache")')
  await page.locator('[data-folder-row] .folder-main').first().click()
  await page.waitForFunction(() => document.querySelectorAll('[data-folder-row]').length === 2)
  assert.equal(await page.locator('.analyze-breadcrumb').innerText().then((text) => text.includes('.cache')), true, 'breadcrumb must show the descended folder')
  await page.locator('.up-button').click()
  await page.waitForFunction(() => document.querySelectorAll('[data-folder-row]').length === 9)
  assert.equal(pageErrors.length, 0, `analyze page errors: ${pageErrors.join('; ')}`)

  await page.getByRole('tab', { name: 'packages' }).click()
  try {
    await page.waitForSelector('[data-packages-screen]', { timeout: 6000 })
  } catch (error) {
    console.log('PACKAGES DEBUG', JSON.stringify({ pageErrors, body: await page.locator('body').innerText() }))
    throw error
  }
  await page.waitForSelector('[data-package-row]')
  assert.equal(await page.locator('[data-package-row]').count(), 2, 'packages must render the inventory')
  assert.equal(await page.locator('.package-row .package-icon svg').count(), 2, 'package rows must render icons')
  assert.equal(await page.locator('[data-needed-by]').count(), 2, 'every row shows a needed by column')
  await page.waitForFunction(() => /files\s*42/.test(document.querySelector('[data-package-detail]')?.innerText || ''))
  await page.locator('[data-package-row="old-lib"]').click()
  await page.waitForSelector('[data-why]')
  assert.match(await page.locator('[data-why]').innerText(), /nothing needs it/, 'an orphan explains itself')
  await page.getByRole('button', { name: 'mark as explicit' }).click()
  await page.waitForFunction(() => /explicit/.test(document.querySelector('[data-package-detail] .package-facts')?.innerText || ''))
  const markCall = await page.evaluate(() => window.__state.markCall)
  assert.deepEqual(markCall, { name: 'old-lib', asDependency: false }, 'mark must go to the helper with the right reason')
  assert.equal(await page.getByRole('button', { name: 'mark as dependency' }).count(), 1, 'the button flips after the mark')
  assert.equal(await page.locator('.package-row input[type=checkbox]').count(), 0, 'the packages screen has no checkboxes')
  await page.locator('[data-package-row="old-lib"], [data-package-row="old-lib"]').first().click()
  await page.waitForSelector('[data-package-detail] h2')
  assert.equal(await page.locator('[data-package-detail] h2').innerText(), 'old-lib')
  assert.match(await page.locator('[data-package-detail] .package-facts').innerText(), /explicit|dependency/)
  assert.ok(!/explicitly/i.test(await page.locator('[data-packages-screen]').innerText()), 'no explicitly text')
  await page.getByRole('button', { name: 'updates', exact: true }).click()
  assert.equal(await page.locator('[data-package-row]').count(), 1, 'updates filter must keep the update row')
  await page.getByRole('button', { name: 'orphans', exact: true }).click()
  assert.equal(await page.locator('[data-package-row]').count(), 1, 'orphans filter must keep the orphan row')
  await page.getByRole('button', { name: 'all packages', exact: true }).click()
  assert.equal(await page.locator('[data-package-row]').count(), 2, 'all packages must restore both rows')

  await page.locator('[data-sort-headers] button', { hasText: 'name' }).click()
  await delay(120)
  const firstByName = await page.locator('[data-package-row]').first().getAttribute('data-package-row')
  await page.locator('[data-sort-headers] button', { hasText: 'size' }).click()
  await delay(120)
  assert.notEqual(await page.locator('[data-package-row]').first().getAttribute('data-package-row'), firstByName, 'sorting by size must reorder the rows')
  await page.locator('[data-package-row="old-lib"]').click()
  await page.waitForSelector('[data-preview-row]')
  assert.equal(await page.locator('[data-preview-row]').evaluate((node) => node.tagName.toLowerCase()), 'button', 'preview names must be clickable')
  await page.locator('[data-package-row="firefox"]').click()
  await page.locator('[data-package-detail] .dependency-chip', { hasText: 'gtk3' }).click()
  await page.waitForSelector('[data-package-detail] .missing-note')
  assert.match(await page.locator('[data-package-detail] .missing-note').innerText(), /^gtk3 is not installed/)
  await page.locator('[data-package-row="old-lib"]').click()
  await page.waitForSelector('[data-preview-row]')
  const previewTotal = await page.locator('[data-removal-preview]').innerText()
  assert.match(previewTotal, /frees /)
  assert.equal(await page.locator('[data-preview-row]').count(), 1)
  await page.locator('.remove-button').click()
  await page.waitForSelector('.confirm-dialog')
  assert.equal(await page.locator('.confirm-dialog .confirm-action').isDisabled(), true, 'confirm waits for the acknowledgment')
  await page.locator('.confirm-risk input').check()
  await page.locator('.confirm-dialog .confirm-action').click()
  await page.waitForSelector('.confirm-dialog', { state: 'detached' })
  assert.equal(pageErrors.length, 0, `packages page errors: ${pageErrors.join('; ')}`)
  await page.screenshot({ path: '/tmp/arch-clear-packages.png' })

  await page.getByRole('button', { name: 'settings' }).click()
  await page.waitForSelector('[data-settings-screen]')
  await page.waitForSelector('[data-settings-card="cleanup"]')
  const settingsGate = await page.evaluate(() => {
    const query = (selector) => document.querySelector(selector)
    const box = (selector) => query(selector)?.getBoundingClientRect()
    const titles = [...document.querySelectorAll('[data-settings-card]')].map((node) => node.getAttribute('data-settings-card'))
    const settingsText = query('[data-settings-screen]').innerText.toLowerCase()
    const forbidden = ['ai tool sessions', 'package cache', 'polkit', 'pkexec', 'pacman lock', 'failed services', 'journal size', 'check again', 'notifications', 'feedback']
      .filter((text) => settingsText.includes(text))
    const categories = [...document.querySelectorAll('.settings-categories button')].map((node) => ({
      height: node.getBoundingClientRect().height,
      label: node.innerText.trim().toLowerCase(),
      icon: node.querySelector('svg path')?.getAttribute('d') || ''
    }))
    const card = query('[data-settings-card="cleanup"]')
    const cardBox = card.getBoundingClientRect()
    const style = getComputedStyle(card)
    const row = card.querySelector('.setting-row').getBoundingClientRect()
    const control = card.querySelector('.setting-control').getBoundingClientRect()
    const copy = card.querySelector('.setting-copy').getBoundingClientRect()
    const segmented = card.querySelector('.segmented').getBoundingClientRect()
    const thumb = card.querySelector('.segmented .thumb').getBoundingClientRect()
    const activeTab = card.querySelector('.segmented button[aria-selected="true"]').getBoundingClientRect()
    const thumbDelta = Math.max(Math.abs(thumb.left - activeTab.left), Math.abs(thumb.width - activeTab.width))
    return {
      titles,
      forbidden,
      unknown: document.body.innerText.toLowerCase().includes('unknown'),
      buildStamp: document.querySelectorAll('[data-build-stamp]').length,
      buildRow: query('[data-setting-row="build"]').innerText.toLowerCase(),
      categories,
      uniqueIcons: new Set(categories.map((item) => item.icon)).size,
      sideWidth: box('.settings-side').width,
      cardRadius: style.borderRadius,
      cardPadding: style.padding,
      rowHeight: row.height,
      controlGap: Math.round(cardBox.right - control.right),
      labelGap: Math.round(control.left - copy.right),
      segmentedHeight: segmented.height,
      thumbDelta: Math.round(thumbDelta * 10) / 10
    }
  })
  const settingsGatePassed =
    settingsGate.titles.join(',') === 'cleanup,appearance,about,data' &&
    settingsGate.forbidden.length === 0 &&
    !settingsGate.unknown &&
    settingsGate.buildStamp === 0 &&
    settingsGate.buildRow.includes('1a2b3c4') &&
    settingsGate.categories.length === 4 &&
    settingsGate.categories.every((item) => Math.abs(item.height - 40) < 1) &&
    settingsGate.uniqueIcons === 4 &&
    Math.abs(settingsGate.sideWidth - 240) < 1 &&
    settingsGate.cardRadius === '16px' &&
    settingsGate.cardPadding === '24px' &&
    settingsGate.rowHeight >= 64 &&
    settingsGate.controlGap >= 24 && settingsGate.controlGap <= 25 &&
    settingsGate.labelGap >= 16 &&
    settingsGate.segmentedHeight === 30 &&
    settingsGate.thumbDelta <= 1
  console.log(`settings gate: ${settingsGatePassed ? 'PASS' : 'FAIL'} ${JSON.stringify(settingsGate)}`)
  assert.ok(settingsGatePassed, 'settings gate must pass')

  await page.getByRole('tab', { name: 'delete' }).click()
  await page.waitForFunction(() => window.__state.saved?.ReviewItems === 'delete')
  const launcherRow = page.locator('[data-setting-row="launcher"]')
  await launcherRow.getByRole('button', { name: 'install' }).click()
  await page.waitForFunction(() => document.querySelector('[data-setting-row="launcher"] .status-chip')?.textContent.includes('installed'))
  assert.match(await launcherRow.innerText(), /installed/, 'the launcher chip must flip at once')

  const overflow = {}
  for (const [width, height] of [[1180, 760], [920, 600]]) {
    await page.setViewportSize({ width, height })
    overflow[`${width}x${height}`] = await page.evaluate(() => ({
      page: document.documentElement.scrollWidth - innerWidth,
      main: (() => {
        const main = document.querySelector('[data-settings-scroll]')
        return main.scrollWidth - main.clientWidth
      })()
    }))
  }
  await page.setViewportSize({ width: 1180, height: 760 })
  assert.ok(Object.values(overflow).every((entry) => entry.page <= 0 && entry.main <= 0), `settings overflow: ${JSON.stringify(overflow)}`)
  console.log(`settings overflow: PASS ${JSON.stringify(overflow)}`)

  await page.getByRole('button', { name: 'settings' }).click()
  await page.getByRole('tab', { name: 'status' }).click()
  try {
    await page.waitForSelector('[data-process-row]', { timeout: 5000 })
  } catch (error) {
    console.log('STATUS DEBUG', JSON.stringify({ pageErrors, body: await page.locator('body').innerText() }))
    throw error
  }
  await page.waitForFunction(() => document.querySelectorAll('[data-process-row]').length === 3)
  const statusGate = await page.evaluate(() => {
    const rows = [...document.querySelectorAll('[data-process-row]')]
    const names = rows.map((row) => row.getAttribute('data-process-row'))
    const iconOk = rows.every((row) => {
      const img = row.querySelector('.process-icon img')
      const svg = row.querySelector('.process-icon svg')
      return (img && img.naturalWidth > 0) || svg
    })
    const iconCount = rows.filter((row) => row.querySelector('.process-icon img, .process-icon svg')).length
    const heavy = rows.find((row) => row.getAttribute('data-process-row') === 'Firefox')
    const tick = heavy.querySelector('.heavy-tick')
    const bar = heavy.querySelector('.cpu-bar')
    const barFill = heavy.querySelector('.cpu-bar > span')
    const barBox = bar.getBoundingClientRect()
    const value = heavy.querySelector('.process-cpu > span:last-child')
    const number = document.querySelector('.status-value strong')
    const unit = document.querySelector('.status-value span')
    const baselineOf = (element) => {
      const probe = document.createElement('span')
      probe.style.cssText = 'display:inline-block;width:0;height:0;vertical-align:baseline'
      element.appendChild(probe)
      const value = probe.getBoundingClientRect().bottom
      probe.remove()
      return value
    }
    const unitBaselineDelta = Math.abs(baselineOf(unit) - baselineOf(number))
    const tint = getComputedStyle(document.querySelector('.app-window')).backgroundImage
    return {
      rowCount: rows.length,
      uniqueNames: new Set(names).size === names.length,
      names,
      iconOk,
      iconCount,
      headerLabels: [...document.querySelectorAll('.process-panel thead th')].map((th) => th.innerText.trim().toLowerCase()).filter(Boolean),
      rowHeight: rows[0].getBoundingClientRect().height,
      bar: [barBox.width, barBox.height],
      tick: tick ? getComputedStyle(tick).backgroundColor : '',
      barColor: getComputedStyle(barFill).backgroundColor,
      valueColor: getComputedStyle(value).color,
      unitBaselineDelta: Number(unitBaselineDelta.toFixed(2)),
      unitFontSize: getComputedStyle(unit).fontSize,
      black: tint.includes('linear-gradient') && !tint.includes('rgb(43, 40, 21)') && !tint.includes('rgb(28, 26, 12)')
    }
  })
  const statusGatePassed =
    statusGate.rowCount === 3 &&
    statusGate.uniqueNames &&
    statusGate.iconOk &&
    statusGate.iconCount === 3 &&
    ['name', 'mem', '% cpu', 'pid'].every((label) => statusGate.headerLabels.some((header) => header.startsWith(label))) &&
    Math.abs(statusGate.rowHeight - 34) < 1 &&
    statusGate.bar[0] === 36 && statusGate.bar[1] === 4 &&
    statusGate.tick === 'rgb(229, 83, 75)' &&
    statusGate.barColor === 'rgb(229, 83, 75)' &&
    statusGate.unitBaselineDelta <= 2 &&
    statusGate.unitFontSize === '14px' &&
    statusGate.black
  console.log(`status gate: ${statusGatePassed ? 'PASS' : 'FAIL'} ${JSON.stringify(statusGate)}`)
  assert.ok(statusGatePassed, 'status gate must pass')

  const backgroundGates = {}
  for (const screen of ['clean', 'apps', 'status', 'analyze', 'packages', 'history', 'settings']) {
    if (screen === 'history' || screen === 'settings') await page.getByRole('button', { name: screen }).click()
    else await page.getByRole('tab', { name: screen }).click()
    await delay(350)
    const file = `/tmp/arch-clear-bg-${screen}.png`
    await page.screenshot({ path: file })
    const measured = JSON.parse(execFileSync('python3', ['../tools/pngpixel.py', file], { cwd, encoding: 'utf8' }))
    const scrollbar = await page.evaluate(() => {
      const scrollers = [...document.querySelectorAll('*')].filter((node) => {
        const style = getComputedStyle(node)
        return (style.overflowY === 'auto' || style.overflowY === 'scroll') && node.offsetHeight > 0
      })
      const gutter = scrollers.map((node) => node.offsetWidth - node.clientWidth)
      let checked = 0
      const violations = []
      for (const node of scrollers) {
        const edge = node.getBoundingClientRect().right - (node.offsetWidth - node.clientWidth)
        for (const child of node.querySelectorAll('*')) {
          if (!child.textContent.trim()) continue
          checked += 1
          if (child.getBoundingClientRect().right > edge - 12) {
            violations.push(`${child.tagName.toLowerCase()}.${String(child.className).split(' ')[0] || ''}`)
          }
        }
      }
      const thumb = scrollers.length ? getComputedStyle(scrollers[0], '::-webkit-scrollbar-thumb') : null
      return {
        scrollers: scrollers.length,
        gutter: [...new Set(gutter)],
        checked,
        violations: violations.slice(0, 5),
        thumbInset: thumb ? thumb.borderTopWidth : '',
        thumbWidth: thumb ? thumb.borderLeftWidth : ''
      }
    })
    const scrollbarPassed = scrollbar.gutter.every((value) => Math.abs(value - 8) <= 1) && scrollbar.violations.length === 0 &&
      (scrollbar.thumbInset === '' || scrollbar.thumbInset === '8px') && (scrollbar.thumbWidth === '' || scrollbar.thumbWidth === '2px')
    console.log(`scrollbar gate ${screen}: ${scrollbarPassed ? 'PASS' : 'FAIL'} ${JSON.stringify(scrollbar)}`)
    assert.ok(scrollbarPassed, `scrollbar gate failed on ${screen}`)
    const rootBackground = await page.evaluate(() => getComputedStyle(document.querySelector('.app-window')).backgroundImage)
    const radialCount = (rootBackground.match(/radial-gradient/g) || []).length
    const passed = measured.delta >= 12 && measured.corner_max <= 0x0c && measured.saturated === 0 && radialCount === 2
    backgroundGates[screen] = { ...measured, radialCount, passed }
    console.log(`background gate ${screen}: ${passed ? 'PASS' : 'FAIL'} delta=${measured.delta} corner=${measured.corner_max} saturated=${measured.saturated} radial=${radialCount}`)
  }
  assert.ok(backgroundGates.clean.passed && backgroundGates.apps.passed && backgroundGates.status.passed && backgroundGates.analyze.passed, 'the first three screens and analyze must pass the background gate')
  for (const [screen, result] of Object.entries(backgroundGates)) {
    assert.ok(result.passed, `background gate failed on ${screen}: ${JSON.stringify(result)}`)
  }

  const lockedPage = await browser.newPage({ viewport: { width: 1180, height: 760 } })
  await lockedPage.addInitScript(stubService, {
    cleanRows, apps, packages, analysis, status: statusFixture, fail: false,
    health: { PolkitAgent: 'running', Pkexec: 'found', PacmanLock: 'locked', GraphicsLibs: 'found', DesktopEntry: 'not installed' }
  })
  await lockedPage.goto('http://127.0.0.1:4173', { waitUntil: 'networkidle' })
  await lockedPage.waitForSelector('[data-clean-row]')
  await lockedPage.waitForFunction(() => window.__state.settings !== undefined)
  assert.equal(await lockedPage.locator('[data-clean-banner]').count(), 0, 'the clean route must not show a polkit or pacman banner')
  assert.equal(await lockedPage.locator('[data-journal-row]').count(), 0)
  await lockedPage.close()

  const manyPage = await browser.newPage({ viewport: { width: 1180, height: 760 } })
  await manyPage.addInitScript(stubService, { cleanRows, apps, packages: manyPackages, analysis, status: statusFixture, fail: false })
  await manyPage.goto('http://127.0.0.1:4173', { waitUntil: 'networkidle' })
  await manyPage.getByRole('tab', { name: 'packages' }).click()
  await manyPage.waitForSelector('[data-package-row]')
  const manyGate = await manyPage.evaluate(() => ({
    rows: document.querySelectorAll('[data-package-row]').length,
    spacer: Math.round(document.querySelector('.package-spacer')?.getBoundingClientRect().height || 0)
  }))
  assert.ok(manyGate.rows < 80 && manyGate.rows > 0, `3000 rows must virtualise, got ${manyGate.rows} dom rows`)
  assert.equal(manyGate.spacer, 3000 * 52, 'the spacer keeps the full scroll height')
  console.log(`virtualization gate: PASS rows=${manyGate.rows} spacer=${manyGate.spacer}`)
  await manyPage.close()

  const errorPage = await browser.newPage({ viewport: { width: 1180, height: 760 } })
  await errorPage.addInitScript(stubService, { cleanRows, apps, packages, analysis, status: statusFixture, fail: true })
  await errorPage.goto('http://127.0.0.1:4173', { waitUntil: 'networkidle' })
  await errorPage.waitForSelector('[data-clean-row]')
  await errorPage.locator('[data-clean-row]').first().locator('.row-copy').click()
  await errorPage.locator('.footer-action').click()
  await errorPage.waitForSelector('.confirm-action')
  await errorPage.locator('.confirm-action').click()
  await errorPage.waitForSelector('.confirm-error')
  const message = await errorPage.locator('.confirm-error').innerText()
  assert.match(message, /^permission denied/, 'execution errors must be visible and lowercase')
  await errorPage.waitForSelector('[data-toast="error"]')
  const errorToast = await errorPage.locator('[data-toast="error"]').first().innerText()
  assert.match(errorToast, /cleanup failed/, 'a failed cleanup must show an error notification')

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
