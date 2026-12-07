<script>
  import { onDestroy, onMount } from 'svelte'
  import NavPill from './parts/NavPill.svelte'
  import CleanScreen from './screens/Clean.svelte'
  import AppsScreen from './screens/Apps.svelte'
  import StatusScreen from './screens/Status.svelte'
  import AnalyzeScreen from './screens/Analyze.svelte'
  import PackagesScreen from './parts/PackagesPart.svelte'
  import History from './screens/History.svelte'
  import Settings from './screens/Settings.svelte'
  import { displaySize } from './displaySize'

  let primaryTabs = ['clean']

  const fixtureItems = [
    { path: '/fixture/cache/pacman', name: 'pacman package cache', reason: 'older package versions', size: 8.2 * 1024 ** 3, tier: 0 },
    { path: '/fixture/cache/browser', name: 'browser cache', reason: 'regenerates when needed', size: 4.6 * 1024 ** 3, tier: 0 },
    { path: '/fixture/cache/developer', name: 'developer caches', reason: 'build and package caches', size: 3.1 * 1024 ** 3, tier: 0 },
    { path: '/fixture/data/application', name: 'old application data', reason: 'review before removing', size: 1.8 * 1024 ** 3, tier: 1 },
    { path: '/fixture/logs/system', name: 'system logs', reason: 'review before removing', size: 0.7 * 1024 ** 3, tier: 1 }
  ]

  const fixtureService = {
    DemoMode: async () => true,
    FrontendReady: async () => {},
    Scan: async () => fixtureItems.map((item) => ({
      Path: item.path,
      Description: item.name,
      Reason: item.reason,
      Size: item.size,
      Tier: item.tier
    })),
    PreviewCleanup: async (paths) => {
      const selected = paths.map((path) => fixtureItems.find((item) => item.path === path))
      if (selected.some((item) => !item) || new Set(paths).size !== paths.length) {
        throw new Error('The fixture selection is invalid.')
      }
      const items = selected.map((item) => ({
        Path: item.path,
        Description: item.name,
        Reason: item.reason,
        Size: item.size,
        Tier: item.tier
      }))
      return {
        PlanHash: `fixture:${items.map((item) => item.Path).join('|')}`,
        Items: items,
        TotalSize: items.reduce((total, item) => total + item.Size, 0)
      }
    },
    ExecuteCleanup: async (paths, planHash) => {
      const preview = await fixtureService.PreviewCleanup(paths)
      if (preview.PlanHash !== planHash) throw new Error('The fixture plan changed; review it again.')
      return {
        PlanHash: preview.PlanHash,
        Finished: true,
        Steps: preview.Items.map((item, index) => ({
          Index: index + 1,
          Total: preview.Items.length,
          Status: 'skipped',
          Message: 'demo mode, nothing is removed'
        }))
      }
    }
  }

  let items = fixtureItems
  let service = null
  let demoMode = false
  $: primaryTabs = demoMode
    ? ['clean', 'apps', 'status', 'analyze', 'packages']
    : ['clean', 'analyze']
  let activeTab = 'clean'
  let selectedApps = []
  let startupError = ''
  let confirmOpen = false
  let appsConfirmOpen = false
  let appsRemovalComplete = false
  let cleanupBusy = false
  let cleanupError = ''
  let cleanupPreview = null
  let cleanupResult = null
  let cleanupRunning = false
  let progressSteps = []
  let confirmAcknowledged = false
  let selectedPaths = []
  let stopProgressListener = null

  $: selectedItems = items.filter((item) => selectedPaths.includes(item.path))
  $: selectedSize = selectedItems.reduce((total, item) => total + item.size, 0)
  $: totalSize = items.reduce((total, item) => total + item.size, 0)
  $: if (!demoMode && ['apps', 'status', 'packages'].includes(activeTab)) activeTab = 'clean'

  function toggleSelection(path) {
    selectedPaths = selectedPaths.includes(path)
      ? selectedPaths.filter((selectedPath) => selectedPath !== path)
      : [...selectedPaths, path]
  }

  function selectUtility(tab) {
    activeTab = activeTab === tab ? 'clean' : tab
  }

  function requestAppRemoval() {
    if (!demoMode || !selectedApps.length) return
    appsConfirmOpen = true
    appsRemovalComplete = false
  }

  function completeDemoAppRemoval() {
    if (!demoMode) return
    appsRemovalComplete = true
  }

  function handleStartupError(event) {
    startupError = event?.reason?.message || event?.message || String(event)
  }

  async function initialize() {
    if (typeof window === 'undefined') return
    window.addEventListener('error', handleStartupError)
    window.addEventListener('unhandledrejection', handleStartupError)

    try {
      service = window.runtime ? window.go?.api?.Service : fixtureService
      if (!service) throw new Error('The Wails backend API is unavailable.')
      if (typeof window.runtime?.EventsOn === 'function') {
        const unsubscribe = window.runtime.EventsOn('cleanup-progress', recordProgress)
        if (typeof unsubscribe === 'function') stopProgressListener = unsubscribe
      }
      demoMode = await service.DemoMode()
      await service.FrontendReady()
      const scanItems = await service.Scan()
      items = scanItems.map((item) => ({
        path: item.Path,
        name: item.Path.split('/').filter(Boolean).at(-1) || item.Description || item.Path,
        reason: item.Reason,
        size: Number(item.Size) || 0,
        tier: item.Tier
      }))
    } catch (error) {
      startupError = error instanceof Error ? error.message : String(error)
    }
  }

  function recordProgress(step) {
    const duplicate = progressSteps.some((existing) =>
      existing.Index === step.Index &&
      existing.Total === step.Total &&
      existing.Status === step.Status &&
      existing.Message === step.Message
    )
    if (!duplicate) progressSteps = [...progressSteps, step]
  }

  async function confirmCleanup() {
    if (!cleanupPreview || !confirmAcknowledged || cleanupRunning || !service) return
    cleanupRunning = true
    cleanupError = ''
    try {
      const result = await service.ExecuteCleanup([...selectedPaths], cleanupPreview.PlanHash)
      if (result.PlanHash !== cleanupPreview.PlanHash) {
        throw new Error('The cleanup plan changed; review it again.')
      }
      if (!result.Finished) throw new Error('Cleanup did not finish.')
      for (const step of result.Steps || []) recordProgress(step)
      cleanupResult = result
    } catch (error) {
      cleanupError = error instanceof Error ? error.message : String(error)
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
    confirmAcknowledged = false
    try {
      cleanupPreview = await service.PreviewCleanup([...selectedPaths])
    } catch (error) {
      cleanupError = error instanceof Error ? error.message : String(error)
    } finally {
      cleanupBusy = false
    }
  }

  onDestroy(() => stopProgressListener?.())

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
    <div class="screen-tints" aria-hidden="true">
      <div class="screen-tint clean" class:active={activeTab === 'clean'}></div>
      <div class="screen-tint apps" class:active={activeTab === 'apps'}></div>
      <div class="screen-tint status" class:active={activeTab === 'status'}></div>
      <div class="screen-tint analyze" class:active={activeTab === 'analyze'}></div>
      <div class="screen-tint packages" class:active={activeTab === 'packages'}></div>
      <div class="screen-tint utility" class:active={activeTab === 'history' || activeTab === 'settings'}></div>
    </div>
    <header class="top-chrome">
      <div class="window-controls" aria-label="window controls">
        <span class="window-dot close"></span>
        <span class="window-dot minimize"></span>
        <span class="window-dot maximize"></span>
      </div>

      <NavPill {demoMode} {activeTab} tabs={primaryTabs} onSelect={(tab) => {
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
      {#if activeTab === 'clean'}
        <CleanScreen {items} {selectedPaths} {selectedSize} {totalSize} onToggle={toggleSelection} />
      {:else if activeTab === 'apps' && demoMode}
        <AppsScreen bind:selectedApps />
      {:else if activeTab === 'status' && demoMode}
        <StatusScreen />
      {:else if activeTab === 'analyze'}
        <AnalyzeScreen />
      {:else if activeTab === 'packages' && demoMode}
        <PackagesScreen />
      {:else if activeTab === 'history'}
        <History />
      {:else}
        <Settings />
      {/if}
    </main>

    {#if activeTab === 'clean'}
      <footer class="screen-footer">
        <span class="selection-count">{selectedPaths.length} selected</span>
        <button class="footer-action" disabled={!selectedItems.length || !service} on:click={requestCleanup}>
          clean up · {displaySize(selectedSize)}
        </button>
      </footer>
    {:else if activeTab === 'apps' && demoMode}
      <footer class="screen-footer">
        <div class="app-footer-selection">
          {#each selectedApps.slice(0, 3) as appId}
            <span class="mini-app-icon" aria-label={appId}>{appId.slice(0, 1)}</span>
          {/each}
          <span>{selectedApps.length} selected</span>
        </div>
        <button
          class="footer-action"
          disabled={!selectedApps.length || !demoMode}
          on:click={requestAppRemoval}
        >remove {selectedApps.length}</button>
      </footer>
    {/if}

    {#if confirmOpen}
      <div class="dialog-backdrop">
        <dialog open class="confirm-card" aria-modal="true" aria-labelledby="confirm-title">
          <p class="dialog-label">review selected items</p>
          <h2 id="confirm-title">Nothing changes without your confirmation.</h2>
          {#if cleanupBusy}
            <p role="status">Refreshing the selected items…</p>
          {:else if cleanupError}
            <p class="cleanup-error" role="alert">{cleanupError}</p>
          {:else if cleanupPreview}
            <p class="preview-summary">{cleanupPreview.Items.length} selected · {displaySize(cleanupPreview.TotalSize)}</p>
            <ul class="preview-items" data-cleanup-preview>
              {#each cleanupPreview.Items as item (item.Path)}
                <li>
                  <strong>{item.Description || item.Path.split('/').filter(Boolean).at(-1)}</strong>
                  <span>{item.Reason}</span>
                  <small>{displaySize(item.Size)}</small>
                </li>
              {/each}
            </ul>
            <label class="review-acknowledgement">
              <input type="checkbox" bind:checked={confirmAcknowledged} />
              I have reviewed these items.
            </label>
            {#if demoMode}
              <p class="demo-notice">Demo mode is read only; nothing is removed.</p>
            {/if}
            {#if progressSteps.length}
              <ol class="cleanup-progress" aria-label="cleanup progress">
                {#each progressSteps as step, index (`${step.Index}-${step.Status}`)}
                  <li data-cleanup-step={step.Status} role="status">
                    <strong>{step.Status}</strong>
                    <span>step {step.Index} of {step.Total}</span>
                    <small>{step.Message}</small>
                  </li>
                {/each}
              </ol>
            {/if}
          {/if}
          <div class="dialog-actions">
            <button class="dialog-close" disabled={cleanupRunning} on:click={() => (confirmOpen = false)}>close</button>
            {#if cleanupPreview}
              <button
                class="dialog-run"
                disabled={!confirmAcknowledged || cleanupBusy || cleanupRunning || cleanupResult?.Finished}
                on:click={confirmCleanup}
              >{cleanupRunning ? 'running…' : cleanupResult?.Finished ? 'finished' : demoMode ? 'run demo cleanup' : 'confirm cleanup'}</button>
            {/if}
          </div>
        </dialog>
      </div>
    {/if}

    {#if appsConfirmOpen}
      <div class="dialog-backdrop">
        <dialog open class="confirm-card" aria-modal="true" aria-labelledby="apps-confirm-title">
          <p class="dialog-label">review app removal</p>
          <h2 id="apps-confirm-title">Selected applications</h2>
          <p class="demo-notice">demo mode, nothing is removed</p>
          <ol class="cleanup-progress" aria-label="app removal steps">
            {#each selectedApps as appId, index (appId)}
              <li data-app-removal-step={appsRemovalComplete ? 'skipped' : 'pending'} role="status">
                <strong>{appsRemovalComplete ? 'skipped' : 'ready'}</strong>
                <span>step {index + 1} of {selectedApps.length} · {appId}</span>
                <small>{appsRemovalComplete ? 'demo mode, nothing is removed' : 'awaiting confirmation'}</small>
              </li>
            {/each}
          </ol>
          <div class="dialog-actions">
            <button class="dialog-close" on:click={() => (appsConfirmOpen = false)}>close</button>
            <button
              class="dialog-run"
              disabled={appsRemovalComplete || !demoMode}
              on:click={completeDemoAppRemoval}
            >{appsRemovalComplete ? 'finished' : 'run demo removal'}</button>
          </div>
        </dialog>
      </div>
    {/if}
  </div>
{/if}

<style>
  :global(*) {
    box-sizing: border-box;
  }

  :global(body) {
    margin: 0;
    background: var(--tint-clean-bottom);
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
    isolation: isolate;
    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100vh;
    min-height: 600px;
    overflow: hidden;
    background: var(--tint-clean-bottom);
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

  .screen-tints,
  .screen-tint {
    position: absolute;
    inset: 0;
  }

  .screen-tints {
    z-index: 0;
    overflow: hidden;
    pointer-events: none;
  }

  .screen-tint {
    opacity: 0;
    transition: opacity var(--motion-tint-crossfade) var(--easing);
  }

  .screen-tint.active {
    opacity: 1;
  }

  .screen-tint.clean {
    background: linear-gradient(160deg, var(--tint-clean-top), var(--tint-clean-bottom) 74%);
  }

  .screen-tint.apps {
    background: linear-gradient(160deg, var(--tint-apps-top), var(--tint-apps-bottom) 74%);
  }

  .screen-tint.status {
    background: linear-gradient(160deg, var(--tint-status-top), var(--tint-status-bottom) 74%);
  }

  .screen-tint.analyze {
    background: linear-gradient(160deg, var(--tint-analyze-top), var(--tint-analyze-bottom) 74%);
  }

  .screen-tint.packages {
    background: linear-gradient(160deg, var(--tint-packages-top), var(--tint-packages-bottom) 74%);
  }

  .screen-tint.utility {
    background: linear-gradient(160deg, var(--tint-history-settings-top), var(--tint-history-settings-bottom) 74%);
  }

  .top-chrome {
    position: relative;
    z-index: 1;
    flex: 0 0 80px;
    --wails-draggable: drag;
  }

  .window-controls {
    position: absolute;
    top: 50%;
    left: 32px;
    display: flex;
    align-items: center;
    gap: 7px;
    transform: translateY(-50%);
  }

  .window-dot {
    width: 11px;
    height: 11px;
    border-radius: 50%;
  }

  .window-dot.close {
    background: var(--window-dot-close);
  }

  .window-dot.minimize {
    background: var(--window-dot-minimize);
  }

  .window-dot.maximize {
    background: var(--window-dot-maximize);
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
    font: 12px var(--font-mono);
  }

  .app-footer-selection {
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--ink-text-dim);
    font: 12px var(--font-mono);
  }

  .mini-app-icon {
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    border: 1px solid var(--ink-hairline);
    border-radius: 6px;
    background: var(--ink-card-raised);
    color: var(--screen-accent);
    font-size: 11px;
  }

  .screen-footer .footer-action {
    min-width: 250px;
    min-height: 52px;
    padding: 0 24px;
    background: var(--pill-white);
    color: var(--pill-text);
    font: 13px var(--font-mono);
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
    font: 12px var(--font-mono);
    text-transform: lowercase;
  }

  .dialog-backdrop {
    z-index: 20;
  }

  @media (max-width: 760px) {
    .window-controls {
      left: 12px;
    }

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
