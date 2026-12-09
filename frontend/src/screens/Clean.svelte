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

  function groupState(group, selected) {
    const count = group.items.filter((item) => selected.includes(item.path)).length
    if (count === 0) return 'empty'
    return count === group.items.length ? 'all' : 'some'
  }

  function toggleGroup(group) {
    const all = groupState(group, selectedPaths) === 'all'
    for (const item of group.items) {
      const selected = selectedPaths.includes(item.path)
      if ((all && selected) || (!all && !selected)) onToggle(item.path)
    }
  }

  const sectionDefaults = { safe: true, review: true, risk: true }
  let openSections = {}
  let hoveredSegment = ''
  let pulseKey = ''

  $: openState = buildOpenState(groups, openSections)

  function buildOpenState(list, stored) {
    return Object.fromEntries(list.map((group) => [
      group.key,
      group.key in stored ? stored[group.key] : readOpen(group)
    ]))
  }

  function readOpen(group) {
    if (!group.items.length) return false
    try {
      const stored = sessionStorage.getItem(`clean-section-${group.key}`)
      if (stored !== null) return stored === 'open'
    } catch {
      // session storage is optional
    }
    return sectionDefaults[group.key]
  }

  function isOpen(group) {
    return Boolean(openState[group.key]) && group.items.length > 0
  }

  function toggleSection(group) {
    if (!group.items.length) return
    const next = !isOpen(group)
    openSections = { ...openSections, [group.key]: next }
    try {
      sessionStorage.setItem(`clean-section-${group.key}`, next ? 'open' : 'closed')
    } catch {
      // session storage is optional
    }
  }

  function jumpTo(group) {
    openSections = { ...openSections, [group.key]: true }
    try {
      sessionStorage.setItem(`clean-section-${group.key}`, 'open')
    } catch {
      // session storage is optional
    }
    pulseKey = group.key
    setTimeout(() => (pulseKey = ''), 700)
    requestAnimationFrame(() => {
      document.querySelector(`[data-clean-section="${group.key}"]`)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    })
  }

  function sharePercent(size) {
    if (!totalSize || !size) return '0%'
    const percent = (size / totalSize) * 100
    return percent < 1 ? '<1%' : `${Math.round(percent)}%`
  }

  const categoryIcons = { safe: 'shield-check', review: 'triangle-alert', risk: 'skull' }
  let riskArmed = false

  function toggleRiskGroup(group) {
    if (groupState(group, selectedPaths) === 'all') {
      toggleGroup(group)
      riskArmed = false
      return
    }
    if (!riskArmed) {
      riskArmed = true
      setTimeout(() => (riskArmed = false), 4000)
      return
    }
    toggleGroup(group)
    riskArmed = false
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



    <div class="tier-graph" role="group" aria-label="reclaimable by category" data-tier-graph>
      {#each groupDefinitions as group, index}
        {#if tierTotals[index] > 0}
          <button
            type="button"
            class={`tier-segment ${group.key}`}
            class:dim={hoveredSegment && hoveredSegment !== group.key}
            style={`flex: ${tierTotals[index]} 1 0;`}
            aria-label={`${group.title}, ${displaySize(tierTotals[index])}, ${sharePercent(tierTotals[index]) === '<1%' ? 'under 1 percent' : sharePercent(tierTotals[index])}`}
            on:mouseenter={() => (hoveredSegment = group.key)}
            on:mouseleave={() => (hoveredSegment = '')}
            on:focus={() => (hoveredSegment = group.key)}
            on:blur={() => (hoveredSegment = '')}
            on:click={() => jumpTo(group)}
          ></button>
        {/if}
      {/each}
    </div>
    <ul class="tier-legend">
      {#each groupDefinitions as group, index}
        <li class={group.key}>
          <span class={`tier-tick ${group.key}`} aria-hidden="true"><Icon name={categoryIcons[group.key]} size={14} /></span>
          <span class="tier-title">{group.title}</span>
          <span class="tier-size">{displaySize(tierTotals[index])}</span>
          <span class="tier-share">{sharePercent(tierTotals[index])}</span>
        </li>
      {/each}
    </ul>
  </header>

  <div class="groups">
    {#each groups as group (group.key)}
      <section class="item-group" class:empty={!group.items.length} class:pulse={pulseKey === group.key} data-clean-section={group.key} aria-label={group.title}>
        <header
          class="group-heading"
          class:open={openState[group.key] && group.items.length > 0}
          role="button"
          tabindex={group.items.length ? 0 : -1}
          aria-expanded={openState[group.key] && group.items.length > 0}
          aria-controls={`clean-body-${group.key}`}
          aria-disabled={!group.items.length}
          on:click={() => toggleSection(group)}
          on:keydown={(event) => {
            if (event.target !== event.currentTarget) return
            if (event.key === 'Enter' || event.key === ' ') {
              event.preventDefault()
              toggleSection(group)
            }
          }}
        >
          <span class="chevron" class:open={openState[group.key] && group.items.length > 0} aria-hidden="true">
            <Icon name="chevron-right" size={16} />
          </span>

          <span class="group-check-wrap" role="presentation" on:click|stopPropagation={() => group.key === 'risk' ? toggleRiskGroup(group) : toggleGroup(group)}>
            <input
              type="checkbox"
              class="group-check"
              aria-label={`select all ${group.title} items`}
              checked={groupState(group, selectedPaths) === 'all'}
              disabled={!group.items.length}
              use:indeterminate={groupState(group, selectedPaths) === 'some'}
              on:change={() => group.key === 'risk' ? toggleRiskGroup(group) : toggleGroup(group)}
              on:click|stopPropagation
            />
            <span class="check-box" class:checked={groupState(group, selectedPaths) === 'all'} class:mixed={groupState(group, selectedPaths) === 'some'} aria-hidden="true">
              {#if groupState(group, selectedPaths) === 'all'}
                <Icon name="check" size={11} />
              {:else if groupState(group, selectedPaths) === 'some'}
                <span class="dash"></span>
              {/if}
            </span>
          </span>

          <span class={`group-icon ${group.key}`} aria-hidden="true"><Icon name={categoryIcons[group.key]} size={15} /></span>
          <h2>{group.title}</h2>
          <span class="group-count">{group.items.length}</span>
          {#if group.key === 'risk' && riskArmed}
            <span class="risk-arm">click again to select all risk items</span>
          {/if}
          <span class="visually-hidden">toggle {group.title} section</span>
          <span class="group-right">
            <span class="group-size">{displaySize(tierTotals[groupDefinitions.findIndex((definition) => definition.key === group.key)])}</span>
          </span>
        </header>

        <div class="group-body" class:open={openState[group.key] && group.items.length > 0} id={`clean-body-${group.key}`}>
          <div class="group-body-inner">
            {#if openState[group.key] && group.items.length > 0}
              <div class="item-list">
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
                    >{expandedPaths.includes(item.path) ? '−' : selectedPaths.includes(item.path) ? '✓' : '+'}</button>
                  </div>
                  {#if expandedPaths.includes(item.path)}
                    <div class="child-paths" id={`child-path-${group.key}-${index}`}>
                      <span>path</span>
                      <code>{item.path}</code>
                    </div>
                  {/if}
                {/each}
              </div>
            {/if}
          </div>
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

  .group-right {
    display: inline-flex;
    align-items: center;
    gap: 10px;
  }

  .group-count {
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
  }

  .group-check {
    position: absolute;
    width: 18px;
    height: 18px;
    margin: 0;
    opacity: 0;
    cursor: pointer;
  }

  .group-check:disabled {
    cursor: default;
  }

  .check-box {
    display: grid;
    place-items: center;
    width: 18px;
    height: 18px;
    border: 1.5px solid var(--ink-text-faint);
    border-radius: 5px;
    color: var(--pill-text);
    pointer-events: none;
    transition: background 120ms var(--easing), border-color 120ms var(--easing);
  }

  .group-check:hover + .check-box {
    border-color: var(--ink-text);
  }

  .check-box.checked,
  .check-box.mixed {
    border-color: var(--ink-text);
    background: var(--ink-text);
  }

  .check-box .dash {
    width: 8px;
    height: 2px;
    border-radius: 1px;
    background: var(--pill-text);
  }

  .group-check:focus-visible + .check-box {
    outline: 2px solid var(--screen-accent);
    outline-offset: 2px;
  }

  .risk-arm {
    color: var(--cat-risk);
    font: 10px var(--font-ui);
  }

  .tier-graph {
    display: flex;
    gap: 2px;
    overflow: hidden;
    height: 12px;
    border-radius: var(--radius-pill);
    background: var(--ink-card-raised);
  }

  .bar-tooltip {
    align-self: flex-start;
    padding: 4px 8px;
    border: 1px solid var(--ink-hairline);
    border-radius: 8px;
    background: var(--surface-popover);
    color: var(--ink-text);
    font: 11px var(--font-num);
    text-transform: lowercase;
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

  .tier-tick {
    display: inline-flex;
  }

  .tier-tick.safe { color: var(--cat-safe); }
  .tier-tick.review { color: var(--cat-review); }
  .tier-tick.risk { color: var(--cat-risk); }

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
    min-width: 6px;
    height: 100%;
    padding: 0;
    border: 0;
    cursor: pointer;
    transition: flex-grow 300ms var(--easing), opacity 120ms var(--easing);
  }

  .tier-segment.dim {
    opacity: 0.45;
  }

  .tier-segment.safe {
    background: var(--cat-safe);
  }

  .tier-segment.review {
    background: var(--cat-review);
  }

  .tier-segment.risk {
    background: var(--cat-risk);
  }

  .groups {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .item-group {
    min-width: 0;
    padding: 0;
    overflow: hidden;
    border: 1px solid var(--ink-hairline);
    border-radius: 14px;
    background: var(--ink-card);
  }

  .item-group.empty {
    opacity: 0.45;
  }

  .group-heading {
    display: flex;
    align-items: center;
    gap: 10px;
    min-height: 52px;
    padding: 0 14px 0 6px;
    cursor: pointer;
    outline: none;
    transition: background 120ms var(--easing);
  }

  .group-heading:hover {
    background: rgba(255, 255, 255, 0.04);
  }

  .group-heading.open {
    border-bottom: 1px solid rgba(255, 255, 255, 0.05);
  }

  .group-heading:focus-visible {
    outline: 2px solid var(--screen-accent);
    outline-offset: -2px;
  }

  .item-group.pulse .group-heading {
    animation: header-pulse 600ms var(--easing);
  }

  @keyframes header-pulse {
    0%, 100% { background: transparent; }
    30% { background: rgba(141, 180, 230, 0.16); }
  }

  .chevron {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    color: var(--ink-text-dim);
    transition: transform 180ms var(--easing);
  }

  .group-heading:hover .chevron {
    color: var(--ink-text);
  }

  .chevron.open {
    transform: rotate(90deg);
  }

  .chevron-slot {
    width: 28px;
  }

  .group-icon {
    display: inline-flex;
  }

  .group-icon.safe { color: var(--cat-safe); }
  .group-icon.review { color: var(--cat-review); }
  .group-icon.risk { color: var(--cat-risk); }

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

  .group-count {
    font: 11px var(--font-num);
  }

  .group-size {
    font: 11px var(--font-num);
    font-variant-numeric: tabular-nums;
  }

  .group-check-wrap {
    position: relative;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 18px;
    height: 18px;
    flex: 0 0 auto;
  }

  .group-body {
    display: grid;
    grid-template-rows: 0fr;
    overflow: hidden;
    transition: grid-template-rows 240ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .group-body-inner {
    opacity: 0;
    transition: opacity 200ms var(--easing) 40ms;
  }

  .group-body.open .group-body-inner {
    opacity: 1;
  }

  .group-body.open {
    grid-template-rows: 1fr;
  }

  .group-body-inner {
    min-height: 0;
    overflow: hidden;
  }

  .visually-hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
  }

  @media (prefers-reduced-motion: reduce) {
    .group-body,
    .chevron,
    .tier-segment {
      transition: none;
    }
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
