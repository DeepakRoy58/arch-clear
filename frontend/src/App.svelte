<script>
  import { onDestroy, onMount } from 'svelte'
  import NavPill from './parts/NavPill.svelte'
  import Confirm from './parts/Confirm.svelte'
  import Toasts from './parts/Toasts.svelte'
  import CleanScreen from './screens/Clean.svelte'
  import AppsScreen from './screens/Apps.svelte'
  import StatusScreen from './screens/Status.svelte'
  import AnalyzeScreen from './screens/Analyze.svelte'
  import PackagesScreen from './parts/PackagesPart.svelte'
  import History from './screens/History.svelte'
  import Settings from './screens/Settings.svelte'
  import { displaySize } from './displaySize'

  const primaryTabs = ['clean', 'apps', 'status', 'analyze', 'packages']
  let items = []
  let service = null
  let activeTab = 'clean'
  let startupError = ''
  let confirmOpen = false
  let cleanupBusy = false
  let cleanupError = ''
  let cleanupPreview = null
  let cleanupResult = null
  let cleanupRunning = false
  let progressSteps = []
  let selectedPaths = []
  let stopProgressListener = null
  let buildLabel = ''
  let toasts = []
  let toastSeq = 0
  let toastTimers = new Map()
  let cleanupCategories = new Map()
  let sandboxPath = ''

  $: selectedItems = items.filter((item) => selectedPaths.includes(item.path))
  $: selectedSize = selectedItems.reduce((total, item) => total + item.size, 0)
  $: totalSize = items.reduce((total, item) => total + item.size, 0)
  $: confirmItems = (cleanupPreview?.Items || []).map((item) => ({
    path: item.Path,
    size: displaySize(item.Size)
  }))

  function toggleSelection(path) {
    selectedPaths = selectedPaths.includes(path)
      ? selectedPaths.filter((selectedPath) => selectedPath !== path)
      : [...selectedPaths, path]
  }

  function selectUtility(tab) {
    activeTab = activeTab === tab ? 'clean' : tab
  }

  function reportScreenError(error) {
    console.error('screen failed:', error)
  }

  function handleStartupError(event) {
    startupError = event?.reason?.message || event?.message || String(event)
  }

  async function initialize() {
    if (typeof window === 'undefined') return
    window.addEventListener('error', handleStartupError)
    window.addEventListener('unhandledrejection', handleStartupError)

    try {
      service = null
      if (import.meta.env.VITE_E2E) {
        const { createHttpService } = await import('./api/http')
        service = createHttpService()
      }
      if (!service) service = window.runtime ? window.go?.api?.Service : null
      if (!service) throw new Error('The Wails backend API is unavailable.')
      sandboxPath = (await service.SandboxPath?.()) || ''
      if (typeof window.runtime?.EventsOn === 'function') {
        const unsubscribe = window.runtime.EventsOn('cleanup-progress', recordProgress)
        if (typeof unsubscribe === 'function') stopProgressListener = unsubscribe
      }
      await service.FrontendReady()
      await rescan()
    } catch (error) {
      startupError = error instanceof Error ? error.message : String(error)
    }
  }

  async function rescan() {
    const scanItems = await service.Scan()
    items = scanItems.map((item) => ({
      path: item.Path,
      name: item.Path.split('/').filter(Boolean).at(-1) || item.Description || item.Path,
      reason: item.Reason,
      size: Number(item.Size) || 0,
      tier: item.Tier
    }))
  }

  function recordProgress(step) {
    const duplicate = progressSteps.some((existing) =>
      existing.Index === step.Index &&
      existing.Total === step.Total &&
      existing.Status === step.Status &&
      existing.Message === step.Message
    )
    if (!duplicate) {
      progressSteps = [...progressSteps, step]
      trackCleanupStep(step)
    }
  }

  function notify({ id = `toast-${++toastSeq}`, kind = 'info', title, detail = '', ttl = 3000 }) {
    if (toastTimers.has(id)) clearTimeout(toastTimers.get(id))
    const toast = { id, kind, title, detail }
    const existing = toasts.findIndex((item) => item.id === id)
    if (existing >= 0) toasts = toasts.map((item, index) => (index === existing ? toast : item))
    else toasts = [...toasts, toast]
    if (ttl) toastTimers.set(id, setTimeout(() => dismissToast(id), ttl))
    return id
  }

  function dismissToast(id) {
    if (toastTimers.has(id)) {
      clearTimeout(toastTimers.get(id))
      toastTimers.delete(id)
    }
    toasts = toasts.filter((toast) => toast.id !== id)
  }

  function categoryOf(item) {
    const text = `${item.Reason || ''} ${item.Description || ''} ${item.Path || ''}`.toLowerCase()
    if (/browser|chrom|firefox|brave|mozilla/.test(text)) return 'browser cache'
    if (/npm|yarn/.test(text)) return 'npm cache'
    if (/pip|uv cache|python/.test(text)) return 'pip cache'
    if (/cargo|gradle/.test(text)) return 'cargo cache'
    if (/go build|go-build/.test(text)) return 'go build cache'
    if (/package cache|pacman/.test(text)) return 'package cache'
    if (/ai session|claude|codex|cursor|session/.test(text)) return 'ai sessions'
    return 'files'
  }

  function trackCleanupStep(step) {
    const item = cleanupPreview?.Items?.[step.Index - 1]
    if (!item) return
    const category = categoryOf(item)
    const state = cleanupCategories.get(category) || { size: 0, failed: 0, skipped: 0 }
    if (step.Status === 'removed' || step.Status === 'trashed') state.size += Number(item.Size) || 0
    else if (step.Status === 'failed') state.failed += 1
    else state.skipped += 1
    cleanupCategories.set(category, state)
    if (step.Status === 'failed') {
      notify({ id: `clean-${category}`, kind: 'error', title: `${category} could not be removed`, detail: (step.Message || 'failed').toLowerCase(), ttl: 4000 })
    } else {
      notify({ id: `clean-${category}`, kind: 'info', title: `cleaning ${category}…` })
    }
  }

  function summarizeCleanup() {
    const states = [...cleanupCategories.entries()]
    const freed = states.reduce((total, [, state]) => total + state.size, 0)
    const failed = states.reduce((total, [, state]) => total + state.failed, 0)
    let delay = 0
    for (const [category, state] of states) {
      const id = `clean-${category}`
      setTimeout(() => {
        if (state.failed) {
          notify({ id, kind: 'error', title: `${category} could not be fully removed`, detail: `${state.failed} failed`, ttl: 4000 })
        } else if (state.size > 0) {
          notify({ id, kind: 'success', title: `${displaySize(state.size)} cleaned successfully`, detail: category })
        } else {
          notify({ id, kind: 'info', title: `${category} skipped`, detail: 'nothing was removed' })
        }
      }, delay)
      delay += 220
    }
    if (freed > 0) {
      setTimeout(() => notify({ id: 'clean-summary', kind: 'success', title: `cleanup complete! you successfully freed ${displaySize(freed)} of disk space.`, ttl: 4500 }), delay)
    } else if (failed > 0) {
      setTimeout(() => notify({ id: 'clean-summary', kind: 'error', title: 'cleanup finished with errors', ttl: 4000 }), delay)
    } else {
      setTimeout(() => notify({ id: 'clean-summary', kind: 'info', title: 'nothing was removed', ttl: 3000 }), delay)
    }
  }

  async function confirmCleanup() {
    if (!cleanupPreview || cleanupRunning || !service) return
    cleanupRunning = true
    cleanupError = ''
    cleanupCategories = new Map()
    try {
      const result = await service.ExecuteCleanup([...selectedPaths], cleanupPreview.PlanHash)
      if (result.PlanHash !== cleanupPreview.PlanHash) {
        throw new Error('the cleanup plan changed, review it again.')
      }
      if (!result.Finished) throw new Error('cleanup did not finish.')
      for (const step of result.Steps || []) recordProgress(step)
      cleanupResult = result
      selectedPaths = []
      confirmOpen = false
      summarizeCleanup()
      await rescan()
    } catch (error) {
      cleanupError = (error instanceof Error ? error.message : String(error)).toLowerCase()
      notify({ id: 'clean-summary', kind: 'error', title: 'cleanup failed', detail: cleanupError, ttl: 4000 })
    } finally {
      cleanupRunning = false
    }
  }

  async function requestCleanup() {
    if (!selectedPaths.length || !service) return
    confirmOpen = true
    cleanupBusy = true
    cleanupError = ''
    cleanupPreview = null
    cleanupResult = null
    cleanupRunning = false
    progressSteps = []
    try {
      cleanupPreview = await service.PreviewCleanup([...selectedPaths])
    } catch (error) {
      cleanupError = (error instanceof Error ? error.message : String(error)).toLowerCase()
    } finally {
      cleanupBusy = false
    }
  }

  onDestroy(() => {
    stopProgressListener?.()
    for (const timer of toastTimers.values()) clearTimeout(timer)
  })

  onMount(initialize)
</script>

<svelte:head>
  <title>arch-clear</title>
  <meta name="color-scheme" content="dark">
</svelte:head>

{#if startupError}
  <main class="app-error" role="alert">
    <h1>arch-clear could not start</h1>
    <pre>{startupError}</pre>
  </main>
{:else}
  <div class="app-window" data-screen={activeTab}>
    <header class="top-chrome">
      {#if sandboxPath}
        <span class="sandbox-chip" data-sandbox-chip title={sandboxPath}>sandbox</span>
      {/if}
      <NavPill {activeTab} tabs={primaryTabs} onSelect={(tab) => {
        if (primaryTabs.includes(tab)) activeTab = tab
      }} />

      <div class="header-actions">
        <button
          type="button"
          class:active={activeTab === 'history'}
          aria-label="history"
          title="history"
          on:click={() => selectUtility('history')}
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <circle cx="12" cy="12" r="8"></circle>
            <path d="M12 7v5l3 2"></path>
          </svg>
        </button>
        <button
          type="button"
          class:active={activeTab === 'settings'}
          aria-label="settings"
          title="settings"
          on:click={() => selectUtility('settings')}
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <circle cx="12" cy="12" r="3"></circle>
            <path d="M19 13.5v-3l-2-.7a6 6 0 0 0-.7-1.6l.9-1.9-2.1-2.1-1.9.9a6 6 0 0 0-1.6-.7L11 2.5h-3l-.7 1.9a6 6 0 0 0-1.6.7l-1.9-.9-2.1 2.1.9 1.9a6 6 0 0 0-.7 1.6L0 10.5v3l1.9.7a6 6 0 0 0 .7 1.6l-.9 1.9 2.1 2.1 1.9-.9a6 6 0 0 0 1.6.7l.7 1.9h3l.7-1.9a6 6 0 0 0 1.6-.7l1.9.9 2.1-2.1-.9-1.9a6 6 0 0 0 .7-1.6z" transform="translate(2 1) scale(.83)"></path>
          </svg>
        </button>
      </div>
    </header>

    <main class="app-main" data-main-content>
      <svelte:boundary onerror={reportScreenError}>
      {#if activeTab === 'clean'}
        <CleanScreen {service} {items} {selectedPaths} {selectedSize} {totalSize} onToggle={toggleSelection} onRescan={rescan} />
      {:else if activeTab === 'apps'}
        <AppsScreen {service} />
      {:else if activeTab === 'status'}
        <StatusScreen {service} />
      {:else if activeTab === 'analyze'}
        <AnalyzeScreen {service} />
      {:else if activeTab === 'packages'}
        <PackagesScreen {service} />
      {:else if activeTab === 'history'}
        <History {service} />
      {:else}
        <Settings {service} />
      {/if}
      {#snippet failed(screenError, reset)}
        <div class="screen-error" role="alert">
          <strong>this screen failed to load</strong>
          <pre>{screenError?.message || String(screenError)}</pre>
          <button type="button" on:click={reset}>try again</button>
        </div>
      {/snippet}
      </svelte:boundary>
    </main>

    {#if activeTab === 'clean'}
      <footer class="screen-footer">
        <span class="selection-count">{selectedPaths.length} selected</span>
        <button class="footer-action" disabled={!selectedItems.length || !service} title={selectedItems.length ? 'review the selected items' : 'select at least one item'} on:click={requestCleanup}>
          clean up · {displaySize(selectedSize)}
        </button>
      </footer>
    {/if}

    {#if confirmOpen}
      <Confirm
        items={confirmItems}
        totalSize={displaySize(cleanupPreview?.TotalSize || 0)}
        action={`remove ${displaySize(cleanupPreview?.TotalSize || 0)}`}
        busy={cleanupBusy || cleanupRunning}
        error={cleanupError}
        onCancel={() => (confirmOpen = false)}
        onConfirm={confirmCleanup}
      />
    {/if}

    <Toasts {toasts} onDismiss={dismissToast} />
  </div>
{/if}

<style>
  :global(*) {
    box-sizing: border-box;
  }

  :global(body) {
    margin: 0;
    background: #070708;
    color: var(--ink-text);
    font-family: var(--font-ui);
  }

  :global(button) {
    font: inherit;
  }

  h1,
  h2,
  p {
    margin-top: 0;
  }

  h1 {
    margin-bottom: 0;
    font-size: 26px;
    font-weight: 500;
    letter-spacing: -0.02em;
  }

  .screen-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: var(--space-16) max(var(--space-24), calc((100% - 960px) / 2));
    border-top: 1px solid var(--ink-hairline);
    color: var(--ink-text-dim);
    font-size: 12px;
  }

  .footer-action,
  .dialog-close,
  .dialog-run {
    min-height: 40px;
    padding: 0 var(--space-24);
    border: 0;
    border-radius: var(--radius-pill);
    background: var(--pill-white);
    color: var(--pill-text);
    cursor: pointer;
    font-weight: 600;
    transition: transform var(--motion-hover) var(--easing);
  }

  .footer-action:hover,
  .dialog-close:hover,
  .dialog-run:hover {
    transform: translateY(-1px);
  }

  .footer-action:disabled,
  .dialog-close:disabled,
  .dialog-run:disabled {
    cursor: not-allowed;
    opacity: 0.6;
  }

  .dialog-backdrop {
    position: fixed;
    inset: 0;
    display: grid;
    place-items: center;
    padding: var(--space-24);
    background: rgba(0, 0, 0, 0.62);
  }

  .confirm-card {
    width: min(100%, 520px);
    padding: var(--space-32);
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-card);
    background: var(--tint-history-settings-top);
    box-shadow: 0 24px 80px rgba(0, 0, 0, 0.35);
  }

  .confirm-card h2 {
    margin-bottom: var(--space-12);
    font-size: 22px;
    font-weight: 500;
  }

  .confirm-card > p:not(.eyebrow) {
    color: var(--ink-text-dim);
  }

  .preview-summary {
    color: var(--ink-text-dim);
  }

  .cleanup-error {
    color: var(--tier-risk);
  }

  .preview-items {
    display: grid;
    gap: var(--space-12);
    padding: 0;
    list-style: none;
  }

  .preview-items li {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: var(--space-4) var(--space-12);
    padding: var(--space-12);
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-row-hover);
  }

  .preview-items li span {
    grid-column: 1;
    color: var(--ink-text-dim);
  }

  .preview-items li small {
    grid-column: 2;
    grid-row: 1 / span 2;
    color: var(--ink-text-dim);
  }

  .review-acknowledgement {
    display: flex;
    align-items: center;
    gap: var(--space-8);
    margin-bottom: var(--space-16);
    color: var(--ink-text-dim);
    cursor: pointer;
  }

  .demo-notice {
    padding: var(--space-12);
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-row-hover);
  }

  .cleanup-progress {
    display: grid;
    gap: var(--space-8);
    padding: 0;
    list-style: none;
  }

  .cleanup-progress li {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: var(--space-4) var(--space-12);
    padding: var(--space-12);
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-row-hover);
  }

  .cleanup-progress li span,
  .cleanup-progress li small {
    color: var(--ink-text-dim);
  }

  .cleanup-progress li small {
    grid-column: 1 / -1;
  }

  .dialog-actions {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-8);
  }

  :global(body) {
    width: 100%;
    height: 100vh;
    overflow: hidden;
  }

  .app-window {
    position: relative;
    scrollbar-gutter: auto;
    isolation: isolate;
    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100vh;
    min-height: 600px;
    overflow: hidden;
    border-radius: var(--radius-window);
    background:
      radial-gradient(900px 520px at 50% -140px, rgba(255, 255, 255, 0.08), rgba(255, 255, 255, 0) 70%),
      radial-gradient(640px 420px at 100% 100%, rgba(255, 255, 255, 0.03), rgba(255, 255, 255, 0) 70%),
      linear-gradient(180deg, #0E0F11 0%, #08090A 40%, #070708 100%);
    color: var(--ink-text);
  }

  .app-window[data-screen='clean'] {
    --screen-accent: var(--tint-clean-accent);
  }

  .app-window[data-screen='apps'] {
    --screen-accent: var(--tint-apps-accent);
  }

  .app-window[data-screen='status'] {
    --screen-accent: var(--tint-status-accent);
  }

  .app-window[data-screen='analyze'] {
    --screen-accent: var(--tint-analyze-accent);
  }

  .app-window[data-screen='packages'] {
    --screen-accent: var(--tint-packages-accent);
  }

  .app-window[data-screen='history'],
  .app-window[data-screen='settings'] {
    --screen-accent: var(--tint-history-settings-accent);
  }

  .sandbox-chip {
    position: absolute;
    top: 22px;
    left: 20px;
    z-index: 2;
    padding: 4px 10px;
    border: 1px solid var(--ink-hairline);
    border-radius: 999px;
    background: rgba(221, 165, 92, 0.14);
    color: var(--tint-analyze-accent);
    font: 10px var(--font-num);
    text-transform: lowercase;
  }

  .top-chrome {
    position: relative;
    z-index: 1;
    flex: 0 0 80px;
    --wails-draggable: drag;
  }

  .screen-tint.clean {
    --screen-glow: var(--tint-clean-glow);
    --screen-background-top: var(--tint-clean-top);
    --screen-background-bottom: var(--tint-clean-bottom);
  }

  .screen-tint.apps {
    --screen-glow: var(--tint-apps-glow);
    --screen-background-top: var(--tint-apps-top);
    --screen-background-bottom: var(--tint-apps-bottom);
  }

  .screen-tint.status {
    --screen-glow: var(--tint-status-glow);
    --screen-background-top: var(--tint-status-top);
    --screen-background-bottom: var(--tint-status-bottom);
  }

  .screen-tint.analyze {
    --screen-glow: var(--tint-analyze-glow);
    --screen-background-top: var(--tint-analyze-top);
    --screen-background-bottom: var(--tint-analyze-bottom);
  }

  .screen-tint.packages {
    --screen-glow: var(--tint-packages-glow);
    --screen-background-top: var(--tint-packages-top);
    --screen-background-bottom: var(--tint-packages-bottom);
  }

  .screen-tint.utility {
    --screen-glow: var(--tint-history-settings-glow);
    --screen-background-top: var(--tint-history-settings-top);
    --screen-background-bottom: var(--tint-history-settings-bottom);
  }

  .header-actions {
    position: absolute;
    top: 50%;
    right: 32px;
    display: flex;
    gap: 8px;
    transform: translateY(-50%);
    --wails-draggable: no-drag;
  }

  .header-actions button {
    display: grid;
    place-items: center;
    width: 36px;
    height: 36px;
    padding: 0;
    border: 1px solid var(--ink-hairline);
    border-radius: 50%;
    background: var(--ink-card);
    color: var(--ink-text-dim);
    cursor: pointer;
  }

  .header-actions button.active,
  .header-actions button:hover {
    border-color: var(--screen-accent);
    color: var(--ink-text);
  }

  .header-actions svg {
    width: 16px;
    height: 16px;
    fill: none;
    stroke: currentColor;
    stroke-linecap: round;
    stroke-linejoin: round;
    stroke-width: 1.6;
  }

  .app-main {
    position: relative;
    z-index: 1;
    flex: 1 1 auto;
    min-height: 0;
    width: 100%;
    overflow: auto;
    padding: 0 32px 16px;
  }

  .screen-footer {
    position: relative;
    z-index: 1;
    flex: 0 0 72px;
    min-height: 72px;
    padding: 8px 32px;
    border-top: 1px solid var(--ink-hairline);
    color: var(--ink-text-dim);
  }

  .selection-count {
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
  }

  .screen-footer .footer-action {
    min-width: 250px;
    min-height: 52px;
    padding: 0 24px;
    background: var(--pill-white);
    color: var(--pill-text);
    font: 13px var(--font-ui);
    text-transform: lowercase;
  }

  .screen-footer .footer-action:disabled {
    opacity: 1;
  }

  .app-error {
    width: min(calc(100% - 64px), 720px);
    margin: 12vh auto 0;
    padding: 32px;
    border: 1px solid var(--tier-risk);
    border-radius: var(--radius-card);
    background: var(--tint-history-settings-top);
    color: var(--ink-text);
  }

  .app-error h1 {
    margin-bottom: 12px;
    font-size: 18px;
    font-weight: 500;
  }

  .app-error pre {
    overflow-wrap: anywhere;
    color: var(--ink-text-dim);
    white-space: pre-wrap;
  }

  .dialog-label {
    margin: 0 0 var(--space-8);
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
    text-transform: lowercase;
  }

  .dialog-backdrop {
    z-index: 20;
  }

  @media (max-width: 760px) {
    .header-actions {
      right: 12px;
    }

    .app-main {
      padding-right: 16px;
      padding-left: 16px;
    }

    .screen-footer {
      padding-right: 16px;
      padding-left: 16px;
    }
  }
</style>
