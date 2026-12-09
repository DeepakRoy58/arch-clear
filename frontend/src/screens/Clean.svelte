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
  let lockReason = ''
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
      updateLocks(await service.HealthReport())
    } catch (cause) {
      updateLocks(null)
    }
  }

  function updateLocks(report) {
    lockReason = ''
    if (report) {
      if (report.PolkitAgent !== 'running') lockReason = 'no polkit agent is running'
      else if (report.Pkexec !== 'found') lockReason = 'pkexec is missing'
      else if (report.PacmanLock !== 'free') lockReason = 'pacman is busy'
    }
    rootLocked = Boolean(lockReason)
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

  $: selectedCount = items.filter((item) => selectedPaths.includes(item.path)).length
  $: allSelected = items.length > 0 && selectedCount === items.length
  $: someSelected = selectedCount > 0 && !allSelected

  function indeterminate(node, value) {
    node.indeterminate = value
    return {
      update(value) {
        node.indeterminate = value
      }
    }
  }

  function toggleAll() {
    if (allSelected) {
      for (const item of items) if (selectedPaths.includes(item.path)) onToggle(item.path)
    } else {
      for (const item of items) if (!selectedPaths.includes(item.path)) onToggle(item.path)
    }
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
  <div class="clean-meta">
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

    <label class="select-all" title={allSelected ? 'clear every item' : 'select every safe, review and risk item'}>
      <input
        type="checkbox"
        checked={allSelected}
        use:indeterminate={someSelected}
        on:change={toggleAll}
        aria-label={allSelected ? 'clear all items' : 'select all items'}
      />
      <span>{allSelected ? 'clear' : 'select all'}</span>
      {#if selectedCount}
        <code>{selectedCount} / {items.length}</code>
      {/if}
    </label>

    <div class="tier-graph" role="img" aria-label={`safe ${displaySize(tierTotals[0])}, review ${displaySize(tierTotals[1])}, risk ${displaySize(tierTotals[2])}`}>
      {#each groupDefinitions as group, index}
        <span class={`tier-segment ${group.key}`} style={`width: ${tierWidths[index]}`} title={`${group.title} ${displaySize(tierTotals[index])}`}></span>
      {/each}
    </div>
    <ul class="tier-legend">
      {#each groupDefinitions as group, index}
        <li class={group.key}>
          <span class="tier-swatch"></span>
          <span class="tier-title">{group.title}</span>
          <span class="tier-size">{displaySize(tierTotals[index])}</span>
          <span class="tier-share">{totalSize ? Math.round((tierTotals[index] / totalSize) * 100) : 0}%</span>
        </li>
      {/each}
    </ul>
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
                    title={rootItemsLocked(item.path) ? `${lockReason}, root items are locked` : undefined}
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

  .clean-meta {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    min-height: 28px;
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

  .select-all {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    width: max-content;
    height: 30px;
    padding: 0 12px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    color: var(--ink-text);
    cursor: pointer;
    font: 12px var(--font-ui);
    text-transform: lowercase;
  }

  .select-all:hover {
    background: rgba(255, 255, 255, 0.06);
  }

  .select-all input {
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--screen-accent);
    cursor: pointer;
  }

  .select-all code {
    color: var(--ink-text-dim);
    font: 10px var(--font-num);
  }

  .tier-graph {
    display: flex;
    gap: 2px;
    overflow: hidden;
    height: 12px;
    border-radius: var(--radius-pill);
    background: var(--ink-card-raised);
  }

  .tier-legend {
    display: flex;
    flex-wrap: wrap;
    gap: 16px;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .tier-legend li {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
  }

  .tier-swatch {
    width: 8px;
    height: 8px;
    border-radius: 2px;
  }

  .tier-legend li.safe .tier-swatch { background: var(--tier-safe-accent); }
  .tier-legend li.review .tier-swatch { background: var(--tier-review); }
  .tier-legend li.risk .tier-swatch { background: var(--tier-risk); }

  .tier-title {
    text-transform: lowercase;
  }

  .tier-size {
    color: var(--ink-text);
    font: 11px var(--font-num);
  }

  .tier-share {
    color: var(--ink-text-faint);
    font: 10px var(--font-num);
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
