import { spawn, execFileSync } from 'node:child_process'
import { existsSync } from 'node:fs'
import { setTimeout as delay } from 'node:timers/promises'

const root = new URL('..', import.meta.url)
const repo = new URL('../..', import.meta.url)
export const cwd = decodeURIComponent(root.pathname.replace(/\/$/, ''))
export const repoDir = decodeURIComponent(repo.pathname.replace(/\/$/, ''))

export function run(command, args, options = {}) {
  return execFileSync(command, args, { cwd, encoding: 'utf8', ...options })
}

export async function startHarness({ port = 4174 } = {}) {
  const sandbox = JSON.parse(run('go', ['run', '-tags', 'e2e', './internal/e2e/server', '-setup-sandbox'], { cwd: repoDir }))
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
  if (buildExit !== 0) throw new Error(`e2e frontend build failed:\n${buildOutput}`)

  const preview = spawn('npx', ['vite', 'preview', '--outDir', 'dist-e2e', '--host', '127.0.0.1', '--port', String(port), '--strictPort'], {
    cwd,
    stdio: ['ignore', 'pipe', 'pipe']
  })
  let previewOutput = ''
  preview.stdout.on('data', (chunk) => (previewOutput += chunk))
  preview.stderr.on('data', (chunk) => (previewOutput += chunk))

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
  if (!bridge) throw new Error(`e2e server did not start:\n${serverOutput}`)

  let previewReady = false
  for (let attempt = 0; attempt < 100; attempt += 1) {
    try {
      const response = await fetch(`http://127.0.0.1:${port}`)
      if (response.ok) {
        previewReady = true
        break
      }
    } catch {
      await delay(100)
    }
  }
  if (!previewReady) throw new Error(`vite preview did not start:\n${previewOutput}`)

  return {
    sandbox,
    bridge,
    url: `http://127.0.0.1:${port}/?bridge=${bridge.port}&token=${bridge.token}`,
    async stop() {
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
  }
}

export function chromiumOptions() {
  const options = { headless: true }
  if (existsSync('/usr/bin/chromium')) options.executablePath = '/usr/bin/chromium'
  return options
}
