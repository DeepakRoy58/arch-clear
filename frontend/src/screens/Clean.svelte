<script>
  import { displaySize } from '../displaySize'
  import Icon from '../icons/Icon.svelte'
  import Dropdown from '../parts/Dropdown.svelte'

  export let service = null
  export let items = []
  export let selectedPaths = []
  export let totalSize = 0
  export let onToggle = () => {}
  export let onRescan = async () => {}

  let settings = null
  let journalSize = 0
  let journalLabel = ''
  let banner = null
  let rootLocked = false
  let rescanning = false

  const aiOptions = [30, 60, 90, 180].map((days) => ({ value: days, label: `${days} days` }))
  const keepOptions = [1, 2, 3, 5].map((count) => ({ value: count, label: `keep ${count}` }))

  $: hasAISessions = items.some((item) => /ai session/i.test(item.reason || ''))
  $: hasPackageCache = items.some((item) => /package cache/i.test(item.reason || ''))
  $: rootItemsLocked = (path) => rootLocked && path.startsWith('/var/')

  let metaLoaded = false
  $: if (service && !metaLoaded) {
    metaLoaded = true
    loadMeta()
  }

  async function loadMeta() {
    try {
      settings = await service.Settings()
      const report = await service.HealthReport()
      updateBanner(report)
      journalSize = await service.JournalSize()
      journalLabel = journalSize > 0 ? displaySize(journalSize) : 'unavailable'
    } catch (cause) {
      journalLabel = 'unavailable'
    }
  }

  function updateBanner(report) {
    if (!report) {
      banner = null
      rootLocked = false
      return
    }
    const failures = []
    if (report.PolkitAgent !== 'running') failures.push(['no polkit agent is running, root items are locked', 'start a polkit authentication agent such as polkit-gnome'])
    if (report.Pkexec !== 'found') failures.push(['pkexec is missing, root items are locked', 'install polkit, it provides pkexec'])
    if (report.PacmanLock !== 'free') failures.push(['pacman is busy, package removals are locked', 'wait for the running pacman transaction to finish'])
    if (report.GraphicsLibs !== 'found') failures.push(['graphics libraries are missing, the window may not render', 'install webkit2gtk-4.1 and gtk3'])
    banner = failures[0] ? { line: failures[0][0], hint: failures[0][1] } : null
    rootLocked = Boolean(banner)
  }

  async function checkAgain() {
    if (!service) return
    try {
      updateBanner(await service.HealthReport())
    } catch (cause) {
      updateBanner({ PolkitAgent: 'missing', Pkexec: 'missing', PacmanLock: 'locked', GraphicsLibs: 'missing' })
    }
  }

  async function changeSetting(key, value) {
    if (!settings) return
    settings = { ...settings, [key]: value }
    rescanning = true
    try {
      await service.SaveSettings(settings)
      await onRescan()
    } finally {
      rescanning = false
    }
  }

  const groupDefinitions = [
    { key: 'safe', title: 'safe', tier: 0 },
    { key: 'review', title: 'review', tier: 1 },
    { key: 'risk', title: 'risk', tier: 2 }
  ]

  let expandedPaths = []
  let shownSize = 0
  let animationFrame = 0

  $: groups = groupDefinitions.map((group) => ({
    ...group,
    items: items.filter((item) => item.tier === group.tier)
  }))
  $: tierTotals = groupDefinitions.map((group) =>
    items.filter((item) => item.tier === group.tier)
      .reduce((total, item) => total + item.size, 0)
  )
  $: tierWidths = tierTotals.map((size) =>
    totalSize > 0 ? `${(size / totalSize) * 100}%` : '33.333%'
  )
  $: animateTo(totalSize)
  $: reclaimableParts = displaySize(shownSize).split(' ')

  function animateTo(target) {
    if (typeof window === 'undefined') {
      shownSize = target
      return
    }
    cancelAnimationFrame(animationFrame)
    const reduce = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches || document.documentElement.classList.contains('reduce-motion')
    if (reduce) {
      shownSize = target
      return
    }
    const from = shownSize
    const delta = target - from
    if (!delta) return
    const start = performance.now()
    const step = (now) => {
      const progress = Math.min(1, (now - start) / 600)
      const eased = 1 - (1 - progress) ** 3
      shownSize = from + delta * eased
      if (progress < 1) animationFrame = requestAnimationFrame(step)
      else shownSize = target
    }
    animationFrame = requestAnimationFrame(step)
  }

  function iconFor(item) {
    const text = `${item.name || ''} ${item.path || ''} ${item.reason || ''}`.toLowerCase()
    if (/chrom|brave|firefox|mozilla|wasm|browser/.test(text)) return 'network'
    if (/pip|python|npm|yarn|cargo|gradle|package/.test(text)) return 'package'
    if (/go-build|go build|golang/.test(text)) return 'layers'
    if (/ai session|claude|codex|cursor|session/.test(text)) return 'cpu'
    if (/pacman/.test(text)) return 'package'
    return 'layers'
  }

  function toggleExpanded(path) {
    expandedPaths = expandedPaths.includes(path)
      ? expandedPaths.filter((expandedPath) => expandedPath !== path)
      : [...expandedPaths, path]
  }
</script>

<section class="clean-content" aria-label="clean screen" data-clean-screen>
  {#if banner}
    <div class="clean-banner" role="alert" data-clean-banner>
      <Icon name="alarm-clock" size={16} />
      <div class="banner-copy">
        <strong>{banner.line}</strong>
        <span>{banner.hint}</span>
      </div>
      <button type="button" class="banner-retry" on:click={checkAgain}>check again</button>
    </div>
  {/if}

  <div class="clean-meta">
    <div class="journal-row" data-journal-row>
      <Icon name="alarm-clock" size={14} />
      <span>journal</span>
      <code>{journalLabel || '…'}</code>
    </div>
    {#if settings && (hasAISessions || hasPackageCache)}
      <div class="clean-controls">
        {#if hasAISessions}
          <span class="control-label">ai tools</span>
          <Dropdown value={settings.AISessionDays} options={aiOptions} label="older than" onchange={(value) => changeSetting('AISessionDays', value)} />
        {/if}
        {#if hasPackageCache}
          <span class="control-label">package cache</span>
          <Dropdown value={settings.PackageCacheKeep} options={keepOptions} label="keep versions" onchange={(value) => changeSetting('PackageCacheKeep', value)} />
        {/if}
        {#if rescanning}<span class="rescanning">rescanning…</span>{/if}
      </div>
    {/if}
  </div>

  <header class="clean-summary">
    <div class="reclaimable">
      <p>reclaimable</p>
      <strong data-reclaimable-bytes={Math.round(shownSize)}>{reclaimableParts[0]} <span>{reclaimableParts.slice(1).join(' ')}</span></strong>
    </div>

    <div class="tier-bar" role="img" aria-label="safe, review, and risk space">
      {#each groupDefinitions as group, index}
        <span class={`tier-segment ${group.key}`} style={`width: ${tierWidths[index]}`}></span>
      {/each}
    </div>
  </header>

  <div class="groups">
    {#each groups as group (group.key)}
      <section class="item-group" data-clean-section={group.key} aria-label={group.key}>
        <header class="group-heading">
          <h2>{group.title}</h2>
          <span>{group.items.length}</span>
        </header>

        <div class="item-list">
          {#if group.items.length}
            {#each group.items as item, index (item.path)}
              <div class="clean-row" class:selected={selectedPaths.includes(item.path)} data-clean-row>
                <label class="row-main">
                  <input
                    class="selection-input"
                    type="checkbox"
                    aria-label={`Select ${item.name || item.path}`}
                    checked={selectedPaths.includes(item.path)}
                    disabled={rootItemsLocked(item.path)}
                    title={rootItemsLocked(item.path) ? banner?.line : undefined}
                    on:change={() => onToggle(item.path)}
                  />
                  <span class="row-icon" aria-hidden="true"><Icon name={iconFor(item)} size={16} /></span>
                  <span class="row-copy">
                    <strong>{item.name || item.path}</strong>
                    <span>{item.reason}</span>
                  </span>
                </label>
                <span class="row-size">{displaySize(item.size)}</span>
                <button
                  type="button"
                  class="path-toggle"
                  aria-label={`${expandedPaths.includes(item.path) ? 'Hide' : 'Show'} path for ${item.name || item.path}`}
                  aria-expanded={expandedPaths.includes(item.path)}
                  aria-controls={`child-path-${group.key}-${index}`}
                  on:click={() => toggleExpanded(item.path)}
                >{expandedPaths.includes(item.path) ? '−' : '+'}</button>
              </div>
              {#if expandedPaths.includes(item.path)}
                <div class="child-paths" id={`child-path-${group.key}-${index}`}>
                  <span>path</span>
                  <code>{item.path}</code>
                </div>
              {/if}
            {/each}
          {:else}
            <div class="empty-row">no items</div>
          {/if}
        </div>
      </section>
    {/each}
  </div>
</section>

<style>
  .clean-content {
    width: 100%;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .clean-banner {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 14px;
    border: 1px solid rgba(217, 164, 65, 0.35);
    border-radius: 12px;
    background: rgba(217, 164, 65, 0.1);
    color: var(--ink-text);
  }

  .clean-banner > :global(svg) {
    flex: 0 0 auto;
    color: #D9A441;
  }

  .banner-copy {
    display: grid;
    gap: 2px;
    min-width: 0;
  }

  .banner-copy strong {
    font: 500 12px var(--font-ui);
  }

  .banner-copy span {
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
  }

  .banner-retry {
    margin-left: auto;
    height: 28px;
    padding: 0 10px;
    border: 1px solid var(--ink-hairline);
    border-radius: 8px;
    background: rgba(255, 255, 255, 0.06);
    color: var(--ink-text);
    cursor: pointer;
    font: 11px var(--font-ui);
    text-transform: lowercase;
  }

  .clean-meta {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    min-height: 28px;
  }

  .journal-row {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
  }

  .journal-row code {
    color: var(--ink-text);
    font: 11px var(--font-num);
  }

  .clean-controls {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .control-label {
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
  }

  .rescanning {
    color: var(--ink-text-faint);
    font: 11px var(--font-ui);
  }

  .clean-summary {
    display: grid;
    gap: 12px;
  }

  .reclaimable p {
    margin: 0 0 4px;
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
    text-transform: lowercase;
  }

  .reclaimable strong {
    display: block;
    color: var(--ink-text);
    font: 400 56px/1 var(--font-ui);
    letter-spacing: -0.07em;
  }

  .reclaimable strong span {
    color: var(--ink-text-dim);
    font-size: 19px;
    letter-spacing: 0;
  }

  .tier-bar {
    display: flex;
    overflow: hidden;
    height: 6px;
    border-radius: var(--radius-pill);
    background: var(--ink-card-raised);
  }

  .tier-segment {
    height: 100%;
    transition: width var(--motion-expand-collapse) var(--easing);
  }

  .tier-segment {
    transition: width 600ms var(--easing);
  }

  .tier-segment.safe {
    background: var(--tier-safe-accent);
  }

  .tier-segment.review {
    background: var(--tier-review);
  }

  .tier-segment.risk {
    background: var(--tier-risk);
  }

  .groups {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .item-group {
    min-width: 0;
    padding: 0 16px;
    overflow: hidden;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-card);
    background: var(--ink-card);
  }

  .group-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-height: 34px;
    border-bottom: 1px solid var(--ink-hairline);
  }

  .group-heading h2 {
    margin: 0;
    color: var(--ink-text);
    font: 500 12px var(--font-ui);
    text-transform: lowercase;
  }

  .group-heading span,
  .row-size,
  .child-paths span {
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
  }

  .item-list {
    display: flex;
    flex-direction: column;
  }

  .clean-row {
    display: flex;
    align-items: center;
    gap: 14px;
    min-height: 62px;
    transition: background var(--motion-hover) var(--easing);
  }

  .clean-row:hover,
  .clean-row:focus-within,
  .clean-row.selected {
    background: var(--ink-card-raised);
  }

  .clean-row + .clean-row,
  .child-paths + .clean-row {
    border-top: 1px solid var(--ink-hairline);
  }

  .row-main {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 12px;
    min-width: 0;
    height: 62px;
    cursor: pointer;
  }

  .selection-input {
    width: 16px;
    height: 16px;
    flex: 0 0 auto;
    margin: 0;
    accent-color: var(--screen-accent);
    cursor: pointer;
  }

  .row-copy {
    display: grid;
    flex: 1;
    gap: 3px;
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

  .row-copy span {
    overflow: hidden;
    color: var(--ink-text-dim);
    font-size: 11px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .row-size {
    flex: 0 0 auto;
  }

  .row-icon {
    display: grid;
    place-items: center;
    flex: 0 0 auto;
    width: 26px;
    height: 26px;
    border-radius: 8px;
    background: rgba(255, 255, 255, 0.05);
    color: var(--screen-accent);
  }

  .path-toggle {
    position: relative;
    z-index: 1;
    display: grid;
    place-items: center;
    width: 32px;
    height: 32px;
    flex: 0 0 auto;
    border: 1px solid var(--ink-hairline);
    border-radius: 50%;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 18px/1 var(--font-ui);
    pointer-events: auto;
    transition: transform 120ms var(--easing), background 120ms var(--easing), border-color 120ms var(--easing), color 120ms var(--easing);
  }

  .path-toggle:hover {
    border-color: var(--screen-accent);
    background: rgba(255, 255, 255, 0.08);
    color: var(--ink-text);
  }

  .path-toggle:active {
    transform: scale(0.9);
    background: rgba(255, 255, 255, 0.12);
  }

  .path-toggle:focus-visible {
    outline: 2px solid var(--screen-accent);
    outline-offset: 2px;
  }

  .child-paths {
    display: grid;
    grid-template-columns: 44px minmax(0, 1fr);
    gap: 12px;
    padding: 0 0 12px 32px;
    overflow: hidden;
  }

  .child-paths code {
    overflow: hidden;
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .empty-row {
    display: flex;
    align-items: center;
    min-height: 62px;
    color: var(--ink-text-faint);
    font-size: 12px;
  }
</style>
