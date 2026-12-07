<script>
  import { onDestroy, onMount } from 'svelte'
  import NavPill from './parts/NavPill.svelte'
  import Analyze from './screens/Analyze.svelte'
  import { displaySize } from './displaySize'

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
  let activeTab = 'clean'
  let startupError = ''
  let confirmOpen = false
  let cleanupBusy = false
  let cleanupError = ''
  let cleanupPreview = null
  let cleanupResult = null
  let cleanupRunning = false
  let progressSteps = []
  let confirmAcknowledged = false
  let selectedPaths = []
  let stopProgressListener = null

  $: groups = [
    { title: 'safe to clear', tier: 0, items: items.filter((item) => item.tier === 0) },
    { title: 'review first', tier: 1, items: items.filter((item) => item.tier === 1) },
    { title: 'higher risk', tier: 2, items: items.filter((item) => item.tier === 2) }
  ]
  $: totalRows = items.length
  $: selectedItems = items.filter((item) => selectedPaths.includes(item.path))
  $: selectedSize = selectedItems.reduce((total, item) => total + item.size, 0)
  $: reclaimableParts = displaySize(items.reduce((total, item) => total + item.size, 0)).split(' ')

  function toggleSelection(path) {
    selectedPaths = selectedPaths.includes(path)
      ? selectedPaths.filter((selectedPath) => selectedPath !== path)
      : [...selectedPaths, path]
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
  <meta name="description" content="A light and fast cleaner for Arch Linux.">
</svelte:head>

{#if startupError}
  <main class="startup-error" role="alert">
    <p class="eyebrow">startup stopped</p>
    <h1>arch-clear could not start</h1>
    <pre>{startupError}</pre>
  </main>
{:else}
  <div class="window-shell">
    <header class="titlebar">
      <span class="window-mark" aria-hidden="true"></span>
      <span class="window-title">arch-clear</span>
      <span class="window-caption">a quiet look at what can go</span>
    </header>

    <NavPill {demoMode} {activeTab} onSelect={(tab) => (activeTab = tab)} />

    <main class="screen" class:clean-screen={activeTab === 'clean'}>
      {#if activeTab === 'clean'}
        <section class="clean-content" aria-labelledby="clean-heading">
          <div class="screen-heading">
            <div>
              <p class="eyebrow">read only scan</p>
              <h1 id="clean-heading">A little room to breathe.</h1>
            </div>
            <span class="scan-state"><span></span> scan ready</span>
          </div>

          <section class="reclaim-card" aria-label="reclaimable space">
            <p>reclaimable</p>
            <strong>{reclaimableParts[0]} <span>{reclaimableParts[1]}</span></strong>
            <span class="reclaim-note">{totalRows} items found · nothing has been changed</span>
          </section>

          <div class="groups">
            {#each groups as group (group.tier)}
              {#if group.items.length}
                <section class="item-group" aria-labelledby={`group-${group.tier}`}>
                  <div class="group-heading">
                    <h2 id={`group-${group.tier}`}>{group.title}</h2>
                    <span>{group.items.length} {group.items.length === 1 ? 'item' : 'items'}</span>
                  </div>
                  <div class="item-list" role="list">
                    {#each group.items as item (item.path)}
                      <label class="clean-row" class:selected={selectedPaths.includes(item.path)} data-clean-row role="listitem">
                        <input
                          class="selection-input"
                          type="checkbox"
                          aria-label={`Select ${item.name || item.path}`}
                          checked={selectedPaths.includes(item.path)}
                          on:change={() => toggleSelection(item.path)}
                        />
                        <span class="row-indicator" aria-hidden="true"></span>
                        <div class="row-copy">
                          <strong>{item.name || item.path}</strong>
                          <span>{item.reason}</span>
                        </div>
                        <span class="row-size">{displaySize(item.size)}</span>
                      </label>
                    {/each}
                  </div>
                </section>
              {/if}
            {/each}
          </div>
        </section>
      {:else if activeTab === 'analyze'}
        <Analyze />
      {:else}
        <section class="other-screen">
          <p class="eyebrow">arch-clear</p>
          <h1>{activeTab}</h1>
          <p>This view is ready for its next scan.</p>
        </section>
      {/if}
    </main>

    <footer class="screen-footer">
      <span>scan results are read only</span>
      {#if activeTab === 'clean'}
        <button class="footer-action" disabled={!selectedItems.length || !service} on:click={requestCleanup}>
          {selectedItems.length ? `review ${selectedItems.length} · ${displaySize(selectedSize)}` : 'select items to review'}
        </button>
      {/if}
    </footer>

    {#if confirmOpen}
      <div class="dialog-backdrop">
        <dialog open class="confirm-card" aria-modal="true" aria-labelledby="confirm-title">
          <p class="eyebrow">review selected items</p>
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

  .window-shell {
    min-height: 100vh;
    display: flex;
    flex-direction: column;
    background: linear-gradient(160deg, var(--tint-clean-top), var(--tint-clean-bottom) 74%);
  }

  .titlebar {
    height: 40px;
    display: flex;
    align-items: center;
    gap: var(--space-8);
    padding: 0 var(--space-24);
    border-bottom: 1px solid var(--ink-hairline);
    color: var(--ink-text-dim);
    font-size: 12px;
    letter-spacing: var(--font-letter-spacing);
    --wails-draggable: drag;
  }

  .window-mark {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background: var(--tint-clean-accent);
  }

  .window-title {
    color: var(--ink-text);
    font-family: var(--font-mono);
  }

  .window-caption {
    margin-left: auto;
  }

  .screen {
    width: min(100% - var(--space-48), 960px);
    margin: 0 auto;
    flex: 1;
    padding: var(--space-24) 0 var(--space-32);
  }

  .screen-heading {
    display: flex;
    justify-content: space-between;
    align-items: end;
    margin-bottom: var(--space-24);
  }

  .eyebrow {
    margin: 0 0 var(--space-8);
    color: var(--ink-text-dim);
    font-size: 12px;
    letter-spacing: var(--font-letter-spacing);
    text-transform: uppercase;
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

  .scan-state {
    display: inline-flex;
    align-items: center;
    gap: var(--space-8);
    color: var(--ink-text-dim);
    font-size: 13px;
  }

  .scan-state span {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--ok);
  }

  .reclaim-card {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    margin-bottom: var(--space-24);
    padding: var(--space-24) var(--space-32);
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-card);
    background: var(--ink-card);
  }

  .reclaim-card p,
  .reclaim-note {
    margin: 0;
    color: var(--ink-text-dim);
    font-size: 13px;
  }

  .reclaim-card strong {
    margin: var(--space-8) 0;
    font-family: var(--font-mono);
    font-size: 56px;
    font-weight: 400;
    letter-spacing: -0.06em;
    line-height: 1.1;
  }

  .reclaim-card strong span {
    color: var(--tint-clean-accent);
    font-size: 22px;
    letter-spacing: 0;
  }

  .groups {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--space-16);
  }

  .item-group {
    min-width: 0;
  }

  .group-heading {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: var(--space-8);
  }

  .group-heading h2 {
    margin: 0;
    color: var(--ink-text-dim);
    font-size: 13px;
    font-weight: 500;
  }

  .group-heading > span {
    color: var(--ink-text-faint);
    font-size: 12px;
  }

  .item-list {
    display: grid;
    gap: var(--space-8);
  }

  .clean-row {
    display: flex;
    align-items: center;
    gap: var(--space-12);
    min-height: 56px;
    padding: var(--space-8) var(--space-12);
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-row-hover);
    background: var(--ink-card);
    cursor: pointer;
    transition: background var(--motion-hover) var(--easing), border-color var(--motion-hover) var(--easing);
  }

  .clean-row:hover,
  .clean-row:focus-within {
    border-color: var(--tint-clean-accent);
    background: var(--ink-card-raised);
  }

  .clean-row.selected {
    border-color: var(--tint-clean-accent);
  }

  .selection-input {
    width: 18px;
    height: 18px;
    flex: 0 0 auto;
    margin: 0;
    accent-color: var(--tint-clean-accent);
    cursor: pointer;
  }

  .row-indicator {
    width: 10px;
    height: 10px;
    flex: 0 0 auto;
    border: 2px solid var(--tint-clean-accent);
    border-radius: 50%;
  }

  .row-copy {
    display: grid;
    flex: 1;
    gap: var(--space-4);
    min-width: 0;
  }

  .row-copy strong {
    overflow: hidden;
    color: var(--ink-text);
    font-size: 13px;
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .row-copy span,
  .row-size {
    color: var(--ink-text-dim);
    font-size: 12px;
  }

  .row-size {
    flex: 0 0 auto;
    font-family: var(--font-mono);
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

  .startup-error {
    width: min(100% - var(--space-48), 680px);
    margin: 10vh auto;
    padding: var(--space-32);
    border: 1px solid var(--tier-risk);
    border-radius: var(--radius-card);
    background: var(--tint-history-settings-top);
  }

  .startup-error pre {
    overflow-wrap: anywhere;
    color: var(--ink-text-dim);
    white-space: pre-wrap;
  }

  .other-screen {
    padding: var(--space-48) 0;
  }

  .other-screen p:last-child {
    color: var(--ink-text-dim);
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

  .startup-error :global(h1) {
    margin-bottom: var(--space-16);
  }

  @media (max-width: 760px) {
    .screen {
      width: calc(100% - var(--space-24));
    }

    .groups {
      grid-template-columns: 1fr;
    }

    .screen-heading {
      align-items: flex-start;
      gap: var(--space-12);
      flex-direction: column;
    }

    .reclaim-card {
      padding: var(--space-16);
    }

    .reclaim-card strong {
      font-size: 48px;
    }
  }
</style>
