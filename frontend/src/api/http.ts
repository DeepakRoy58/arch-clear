// HTTP api client used only by the headless e2e preview when VITE_E2E is set.
// The release build replaces import.meta.env.VITE_E2E with false and drops it.

type Service = Record<string, (...args: unknown[]) => Promise<unknown>>

const METHODS = [
  'DemoMode', 'FrontendReady', 'Scan', 'PreviewCleanup', 'ExecuteCleanup',
  'Applications', 'Packages', 'SystemStatus', 'AnalyzeHome', 'AnalyzeFolder', 'AnalyzeProgress', 'AnalyzeCancel', 'History', 'Places', 'CancelAnalyze', 'FolderMtime',
  'Settings', 'SaveSettings', 'ResetSettings', 'ClearHistory',
  'HealthReport', 'InstallDesktopEntry', 'OpenStateFolder', 'StateInfo',
  'License', 'BuildInfo', 'SandboxPath', 'MarkPackage', 'OpenPath', 'PreviewPackageRemoval', 'ExecutePackageRemoval'
]

export function createHttpService(): Service | null {
  if (!import.meta.env.VITE_E2E) return null
  const params = new URLSearchParams(window.location.search)
  const port = params.get('bridge')
  const token = params.get('token')
  if (!port || !token) return null

  async function rpc(method: string, args: unknown[]): Promise<unknown> {
    const response = await fetch(`http://127.0.0.1:${port}/rpc`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-Arch-Token': token as string },
      body: JSON.stringify({ method, args })
    })
    const payload = await response.json()
    if (payload.error) throw new Error(payload.error)
    return payload.result
  }

  const service: Service = {}
  for (const method of METHODS) {
    service[method] = (...args: unknown[]) => rpc(method, args)
  }
  return service
}
