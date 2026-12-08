import assert from 'node:assert/strict'
import { existsSync, readFileSync } from 'node:fs'
import { setTimeout as delay } from 'node:timers/promises'
import { chromium } from 'playwright'
import { startHarness, chromiumOptions } from './harness.mjs'

const CONTROL_SELECTOR = 'button, [role=button], [role=tab], a[href], input[type=checkbox], select, [data-action]'
const SCREENS = [
  { name: 'clean', open: async (page) => page.getByRole('tab', { name: 'clean' }).click() },
  { name: 'apps', open: async (page) => page.getByRole('tab', { name: 'apps' }).click() },
  { name: 'status', open: async (page) => page.getByRole('tab', { name: 'status' }).click() },
  { name: 'analyze', open: async (page) => page.getByRole('tab', { name: 'analyze' }).click() },
  { name: 'packages', open: async (page) => page.getByRole('tab', { name: 'packages' }).click() },
  { name: 'history', open: async (page) => page.getByRole('button', { name: 'history' }).click() },
  { name: 'settings', open: async (page) => page.getByRole('button', { name: 'settings' }).click() }
]

const harness = await startHarness({ port: 4175 })
let browser
try {
  browser = await chromium.launch(chromiumOptions())
  const page = await browser.newPage({ viewport: { width: 1180, height: 760 } })
  const pageErrors = []
  page.on('pageerror', (error) => pageErrors.push(error.message))
  await page.addInitScript(() => {
    window.__bridgeCalls = 0
    const original = window.fetch
    window.fetch = (...args) => {
      window.__bridgeCalls += 1
      return original(...args)
    }
  })
  await page.goto(harness.url, { waitUntil: 'networkidle' })
  await delay(1200)

  const dead = []
  const checked = []

  async function reset(page) {
    await page.keyboard.press('Escape')
    const cancel = page.locator('.confirm-cancel, .dialog-close')
    if (await cancel.count()) await cancel.first().click().catch(() => {})
    const dialogCancel = page.locator('.confirm-dialog .confirm-cancel')
    if (await dialogCancel.count()) await dialogCancel.first().click().catch(() => {})
  }

  for (const screen of SCREENS) {
    await reset(page)
    await screen.open(page)
    await delay(500)
    const controls = page.locator(CONTROL_SELECTOR)
    const count = await controls.count()
    for (let index = 0; index < count; index += 1) {
      const control = controls.nth(index)
      if (!(await control.isVisible())) continue
      const enabled = await control.isEnabled()
      const tag = (await control.evaluate((node) => node.tagName.toLowerCase())).toLowerCase()
      const role = await control.getAttribute('role')
      const label = ((await control.getAttribute('aria-label')) || (await control.innerText().catch(() => '')) || tag).trim().toLowerCase().slice(0, 40)
      const selector = `${screen.name}: ${tag}${role ? `[role=${role}]` : ''} "${label}"`
      checked.push(selector)
      if (!enabled) {
        const title = await control.getAttribute('title')
        if (!title) dead.push(`${selector} (disabled without a title reason)`)
        continue
      }
      const cursor = await control.evaluate((node) => getComputedStyle(node).cursor)
      if (cursor !== 'pointer') dead.push(`${selector} (cursor ${cursor})`)
      if ((await control.getAttribute('aria-selected')) === 'true') continue

      const before = await page.evaluate(() => ({
        calls: window.__bridgeCalls,
        active: document.activeElement?.outerHTML?.slice(0, 120) || '',
        url: location.href,
        html: document.body.innerHTML.length
      }))
      await page.evaluate(() => {
        window.__mutations = 0
        window.__observer?.disconnect()
        window.__observer = new MutationObserver((records) => (window.__mutations += records.length))
        window.__observer.observe(document.body, { subtree: true, childList: true, attributes: true, characterData: true })
      })
      await control.click({ timeout: 3000 }).catch(() => {})
      await delay(250)
      const after = await page.evaluate(() => ({
        calls: window.__bridgeCalls,
        active: document.activeElement?.outerHTML?.slice(0, 120) || '',
        url: location.href,
        mutations: window.__mutations,
        html: document.body.innerHTML.length
      }))
      const effect =
        after.calls > before.calls ||
        after.active !== before.active ||
        after.url !== before.url ||
        after.mutations > 0 ||
        after.html !== before.html
      if (!effect) dead.push(selector)
      await reset(page)
      await screen.open(page)
      await delay(200)
    }
  }

  // dialog pass: the confirm dialog controls must act too
  await reset(page)
  await page.getByRole('tab', { name: 'clean' }).click()
  await delay(300)
  await page.locator('[data-clean-row] .row-copy').first().click()
  await page.locator('.footer-action').click()
  await page.waitForSelector('.confirm-dialog')
  const dialogBefore = await page.evaluate(() => document.body.innerHTML.length)
  await page.locator('.confirm-dialog .confirm-cancel').click()
  await delay(200)
  const dialogClosed = (await page.locator('.confirm-dialog').count()) === 0
  if (!dialogClosed) dead.push('dialog: cancel')
  checked.push('dialog: cancel')
  await page.locator('.footer-action').click()
  await page.waitForSelector('.confirm-dialog')
  await page.locator('.confirm-dialog .confirm-action').click()
  await delay(800)
  const dialogRan = (await page.locator('.confirm-dialog').count()) === 0
  if (!dialogRan) dead.push('dialog: remove')
  checked.push('dialog: remove')
  void dialogBefore

  console.log(JSON.stringify({ checked: checked.length, dead }, null, 2))
  assert.equal(dead.length, 0, `dead controls: ${dead.join(' | ')}`)
  assert.equal(pageErrors.length, 0, `page errors: ${pageErrors.join('; ')}`)
  await page.close()
} finally {
  await browser?.close()
  await harness.stop()
}
