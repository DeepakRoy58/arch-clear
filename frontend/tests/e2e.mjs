import assert from 'node:assert/strict'
import { spawn, execFileSync } from 'node:child_process'
import { existsSync, readFileSync } from 'node:fs'
import { setTimeout as delay } from 'node:timers/promises'
import { chromium } from 'playwright'

const root = new URL('..', import.meta.url)
const repo = new URL('../..', import.meta.url)
const cwd = decodeURIComponent(root.pathname.replace(/\/$/, ''))
const repoDir = decodeURIComponent(repo.pathname.replace(/\/$/, ''))

function run(command, args, options = {}) {
  return execFileSync(command, args, { cwd: cwd, encoding: 'utf8', ...options })
}

const sandbox = JSON.parse(run('go', ['run', '-tags', 'e2e', './internal/e2e/server', '-setup-sandbox'], { cwd: repoDir }))
assert.equal(sandbox.folders.length, 6)
const operationsLog = `${sandbox.home}/.local/state/arch-clear/operations.log`
assert.equal(existsSync(operationsLog), false)

const server = spawn('go', ['run', '-tags', 'e2e', './internal/e2e/server'], {
  cwd: repoDir,
  env: { ...process.env, ARCH_CLEAR_HOME: sandbox.home, ARCH_CLEAR_DEMO: '' },
  stdio: ['ignore', 'pipe', 'pipe']
})
let serverOutput = ''
server.stdout.on('data', (chunk) => (serverOutput += chunk))
server.stderr.on('data', (chunk) => (serverOutput += chunk))

const build = spawn('npx', ['vite', 'build', '--outDir', 'dist-e2e'], {
  cwd,
  env: { ...process.env, VITE_E2E: '1' },
  stdio: ['ignore', 'pipe', 'pipe']
})
let buildOutput = ''
build.stdout.on('data', (chunk) => (buildOutput += chunk))
build.stderr.on('data', (chunk) => (buildOutput += chunk))
const buildExit = await new Promise((resolve) => build.once('exit', resolve))
assert.equal(buildExit, 0, `e2e frontend build failed:\n${buildOutput}`)

const preview = spawn('npx', ['vite', 'preview', '--outDir', 'dist-e2e', '--host', '127.0.0.1', '--port', '4174', '--strictPort'], {
  cwd,
  stdio: ['ignore', 'pipe', 'pipe']
})
let previewOutput = ''
preview.stdout.on('data', (chunk) => (previewOutput += chunk))
preview.stderr.on('data', (chunk) => (previewOutput += chunk))

let browser
try {
  let bridge = null
  for (let attempt = 0; attempt < 600; attempt += 1) {
    const match = serverOutput.match(/bridge (\d+) ([0-9a-f]+)/)
    if (match) {
      bridge = { port: match[1], token: match[2] }
      break
    }
    if (server.exitCode !== null) throw new Error(`e2e server exited early:\n${serverOutput}`)
    await delay(100)
  }
  assert.ok(bridge, `e2e server did not start:\n${serverOutput}`)

  let previewReady = false
  for (let attempt = 0; attempt < 100; attempt += 1) {
    try {
      const response = await fetch('http://127.0.0.1:4174')
      if (response.ok) {
        previewReady = true
        break
      }
    } catch {
      await delay(100)
    }
  }
  assert.ok(previewReady, `vite preview did not start:\n${previewOutput}`)

  const launchOptions = { headless: true }
  if (existsSync('/usr/bin/chromium')) launchOptions.executablePath = '/usr/bin/chromium'
  browser = await chromium.launch(launchOptions)
  const page = await browser.newPage({ viewport: { width: 1180, height: 760 } })
  const pageErrors = []
  page.on('pageerror', (error) => pageErrors.push(error.message))
  page.on('console', (message) => {
    if (message.type() === 'error') pageErrors.push(message.text())
  })

  await page.goto(`http://127.0.0.1:4174/?bridge=${bridge.port}&token=${bridge.token}`, { waitUntil: 'networkidle' })
  await page.waitForSelector('[data-clean-row]')
  for (const folder of sandbox.folders) {
    await page.waitForSelector(`[data-clean-row]:has-text("${folder.path.split('/').at(-1)}")`)
  }
  await delay(1200)

  const reclaimableBytes = async () => Number(await page.locator('[data-reclaimable-bytes]').getAttribute('data-reclaimable-bytes'))
  const beforeBytes = await reclaimableBytes()
  const removedSize = sandbox.folders.slice(0, 3).reduce((total, folder) => total + folder.size, 0)

  for (const folder of sandbox.folders.slice(0, 3)) {
    const row = page.locator(`[data-clean-row]:has-text("${folder.path.split('/').at(-1)}")`).first()
    await row.locator('.row-copy').click()
  }
  const footerLabel = (await page.locator('.footer-action').innerText()).trim()
  assert.equal(footerLabel, 'clean up · 6.0 kib', `footer label = ${footerLabel}`)
  assert.equal(await page.locator('.selection-count').innerText(), '3 selected')

  await page.locator('.footer-action').click()
  await page.waitForSelector('[data-confirm-list]')
  assert.equal(await page.locator('.confirm-dialog h2').innerText(), 'remove these items?')
  assert.equal(await page.locator('[data-confirm-list] li').count(), 3)
  assert.match(await page.locator('.confirm-action').innerText(), /^remove 6\.0 kib$/)
  await page.locator('.confirm-action').click()

  for (const folder of sandbox.folders.slice(0, 3)) {
    await page.waitForSelector(`[data-clean-row]:has-text("${folder.path.split('/').at(-1)}")`, { state: 'detached' })
  }
  await page.waitForFunction(
    (expected) => Number(document.querySelector('[data-reclaimable-bytes]').getAttribute('data-reclaimable-bytes')) === expected,
    beforeBytes - removedSize,
    { timeout: 5000 }
  )
  assert.equal(await page.locator('.selection-count').innerText(), '0 selected')
  assert.equal(await page.locator('.confirm-dialog').count(), 0)

  for (const [index, folder] of sandbox.folders.entries()) {
    if (index < 3) assert.equal(existsSync(folder.path), false, `removed folder still exists: ${folder.path}`)
    else assert.equal(existsSync(folder.path), true, `untouched folder is gone: ${folder.path}`)
  }
  const logLines = existsSync(operationsLog)
    ? readFileSync(operationsLog, 'utf8').trim().split('\n').filter(Boolean).length
    : 0
  assert.equal(logLines, 3, `operations log lines = ${logLines}`)
  assert.equal(pageErrors.length, 0, `e2e page errors: ${pageErrors.join('; ')}`)

  console.log(JSON.stringify({
    footerLabel,
    reclaimableBefore: beforeBytes,
    reclaimableAfter: beforeBytes - removedSize,
    removed: 3,
    remaining: 3,
    rowsGone: 3,
    operationsLogLines: logLines,
    pageErrors
  }, null, 2))
  await page.close()
} finally {
  await browser?.close()
  for (const child of [preview, server]) {
    if (child.exitCode === null) {
      child.kill('SIGTERM')
      await Promise.race([
        new Promise((resolve) => child.once('exit', resolve)),
        delay(3000)
      ])
      if (child.exitCode === null) child.kill('SIGKILL')
    }
  }
}
