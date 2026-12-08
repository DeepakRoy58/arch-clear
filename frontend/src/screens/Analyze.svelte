<script>
  import { onDestroy, onMount } from 'svelte'
  import { displaySize } from '../displaySize'
  import Icon from '../icons/Icon.svelte'
  import Confirm from '../parts/Confirm.svelte'

  export let service

  const STRATA = 6
  const SESSION_TTL = 5 * 60 * 1000

  let history = []
  let loading = false
  let error = ''
  let selected = new Set()
  let expanded = new Set()
  let hovered = ''
  let menu = null
  let requestID = 0
  let sessionCache = new Map()
  let confirmOpen = false
  let confirmBusy = false
  let confirmRunning = false
  let confirmError = ''
  let confirmPreview = null
  let mapElement

  $: current = history[history.length - 1] || null
  $: entries = current?.Entries || []
  $: total = entries.reduce((sum, entry) => sum + entry.Size, 0)
  $: fileCount = entries.reduce((sum, entry) => sum + entry.Files, 0)
  $: ranked = [...entries].filter((entry) => entry.Size > 0).sort((a, b) => b.Size - a.Size)
  $: visible = ranked.slice(0, STRATA)
  $: smallLimit = total * 0.015
  $: smallEntries = ranked.slice(STRATA).filter((entry) => entry.Size < smallLimit)
  $: otherEntries = ranked.slice(STRATA).filter((entry) => entry.Size >= smallLimit)
  $: otherSize = otherEntries.reduce((sum, entry) => sum + entry.Size, 0)
  $: segments = buildSegments(current, visible, otherSize)
  $: mapItems = buildMapItems(visible, smallEntries, otherEntries, expanded)
  $: tiles = mapItems.length ? squarify(mapItems, 0, 0, 1000, 620) : []
  $: selectedSize = entries.filter((entry) => selected.has(entry.Path)).reduce((sum, entry) => sum + entry.Size, 0)
  $: confirmItems = (confirmPreview?.Items || []).map((item) => ({ path: item.Path, size: displaySize(item.Size) }))

  function colorFor(index) {
    return `var(--strata-${(index % STRATA) + 1})`
  }

  function buildSegments(current, visible, otherSize) {
    const used = total
    const free = Math.max(0, current?.FreeBytes || 0)
    const all = used + free || 1
    const list = visible.map((entry, index) => ({ key: entry.Path, label: entry.Name, size: entry.Size, color: colorFor(index), kind: 'entry' }))
    if (otherSize > 0) list.push({ key: 'other', label: 'other', size: otherSize, color: '#8A7566', kind: 'other' })
    if (free > 0) list.push({ key: 'free', label: 'free', size: free, color: 'transparent', kind: 'free' })
    return list.map((segment) => ({ ...segment, width: Math.max(0.2, (segment.size / all) * 100) }))
  }

  function buildMapItems(visible, smallEntries, otherEntries, expanded) {
    const items = visible.map((entry, index) => ({
      key: entry.Path,
      label: entry.Name,
      size: entry.Size,
      color: colorFor(index),
      entry,
      merged: false
    }))
    if (smallEntries.length) {
      items.push({
        key: 'merged',
        label: `${smallEntries.length} items`,
        size: smallEntries.reduce((sum, entry) => sum + entry.Size, 0),
        color: '#8A7566',
        merged: true
      })
    }
    for (const entry of otherEntries) {
      items.push({ key: entry.Path, label: entry.Name, size: entry.Size, color: '#8A7566', entry, merged: false })
    }
    if (expanded.has('merged')) {
      const index = items.findIndex((item) => item.key === 'merged')
      const spread = smallEntries.map((entry, offset) => ({
        key: entry.Path,
        label: entry.Name,
        size: entry.Size,
        color: colorFor(STRATA + offset),
        entry,
        merged: false
      }))
      items.splice(index, 1, ...spread)
    }
    return items.filter((item) => item.size > 0)
  }

  function squarify(items, x, y, width, height) {
    const totalValue = items.reduce((sum, item) => sum + item.size, 0)
    if (!totalValue || width <= 0 || height <= 0) return []
    const scale = (width * height) / totalValue
    let nodes = items.map((item) => ({ ...item, area: item.size * scale }))
    const result = []
    let rx = x
    let ry = y
    let rw = width
    let rh = height

    const worst = (row, side) => {
      if (!row.length || side <= 0) return Infinity
      const sum = row.reduce((acc, node) => acc + node.area, 0)
      const max = Math.max(...row.map((node) => node.area))
      const min = Math.min(...row.map((node) => node.area))
      return Math.max((side * side * max) / (sum * sum), (sum * sum) / (side * side * min))
    }

    while (nodes.length) {
      const shortSide = Math.min(rw, rh)
      const row = [nodes[0]]
      let index = 1
      while (index < nodes.length && worst([...row, nodes[index]], shortSide) <= worst(row, shortSide)) {
        row.push(nodes[index])
        index += 1
      }
      nodes = nodes.slice(row.length)
      const rowArea = row.reduce((acc, node) => acc + node.area, 0)
      if (rw >= rh) {
        const rowWidth = rowArea / rh
        let oy = ry
        for (const node of row) {
          const nodeHeight = node.area / rowWidth
          result.push({ ...node, x: rx, y: oy, w: rowWidth, h: nodeHeight })
          oy += nodeHeight
        }
        rx += rowWidth
        rw -= rowWidth
      } else {
        const rowHeight = rowArea / rw
        let ox = rx
        for (const node of row) {
          const nodeWidth = node.area / rowHeight
          result.push({ ...node, x: ox, y: ry, w: nodeWidth, h: rowHeight })
          ox += nodeWidth
        }
        ry += rowHeight
        rh -= rowHeight
      }
    }
    return result
  }

  function tileStyle(tile) {
    const light = `color-mix(in srgb, ${tile.color} 90%, white)`
    return `left: calc(${tile.x / 10}% + 2px); top: calc(${tile.y / 6.2}% + 2px); width: calc(${tile.w / 10}% - 4px); height: calc(${tile.h / 6.2}% - 4px); background: linear-gradient(135deg, ${light}, ${tile.color});`
  }

  function tileFont(tile) {
    const area = (tile.w / 10) * (tile.h / 6.2)
    return Math.max(13, Math.min(20, Math.round(13 + area * 0.035)))
  }

  function share(tile) {
    return total > 0 ? ((tile.size / total) * 100).toFixed(1) : '0.0'
  }

  async function load(path) {
    const cached = sessionCache.get(path)
    if (cached && Date.now() - cached.at < SESSION_TTL) {
      pushReport(cached.report)
      return
    }
    loading = true
    error = ''
    const id = ++requestID
    try {
      if (!service?.AnalyzeFolder) throw new Error('the disk analysis service is unavailable')
      const report = await service.AnalyzeFolder(path)
      if (id !== requestID) return
      sessionCache.set(path, { report, at: Date.now() })
      pushReport(report)
      if (cached) load(path)
    } catch (cause) {
      if (id === requestID) error = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      if (id === requestID) loading = false
    }
  }

  function pushReport(report) {
    const existing = history.findIndex((entry) => entry.Path === report.Path)
    if (existing >= 0) history = history.slice(0, existing + 1)
    else history = [...history, report]
    selected = new Set()
    expanded = new Set()
    menu = null
  }

  function goUp() {
    if (history.length > 1) history = history.slice(0, -1)
    selected = new Set()
    expanded = new Set()
  }

  function goRoot() {
    if (history.length > 1) {
      history = [history[0]]
      selected = new Set()
      expanded = new Set()
    }
  }

  function descend(path) {
    load(path)
  }

  function cancel() {
    requestID += 1
    loading = false
  }

  function toggleMark(entry) {
    if (!entry || entry.Protected) return
    const next = new Set(selected)
    if (next.has(entry.Path)) next.delete(entry.Path)
    else next.add(entry.Path)
    selected = next
  }

  function openMenu(event, entry) {
    event.preventDefault()
    menu = { x: event.clientX, y: event.clientY, entry }
  }

  function closeMenu() {
    menu = null
  }

  async function openInFileManager(entry) {
    try {
      await service.OpenPath(entry.Path)
    } catch (cause) {
      error = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    }
  }

  async function copyPath(entry) {
    try {
      await navigator.clipboard.writeText(entry.Path)
    } catch {
      error = 'clipboard is unavailable'
    }
  }

  function onKeydown(event) {
    if (['input', 'textarea'].includes(document.activeElement?.tagName?.toLowerCase())) return
    if (event.key === 'Backspace' || (event.altKey && event.key === 'ArrowLeft')) {
      event.preventDefault()
      goUp()
    }
    if (event.key === 'Escape' && menu) menu = null
  }

  function onMapKey(event, tile) {
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault()
      if (tile.merged) {
        const next = new Set(expanded)
        next.add('merged')
        expanded = next
      } else if (tile.entry) {
        if (event.key === ' ') toggleMark(tile.entry)
        else descend(tile.entry.Path)
      }
    }
  }

  async function requestRemoval() {
    if (!selected.size || !service) return
    confirmOpen = true
    confirmBusy = true
    confirmError = ''
    confirmPreview = null
    try {
      confirmPreview = await service.PreviewCleanup([...selected])
    } catch (cause) {
      confirmError = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      confirmBusy = false
    }
  }

  async function confirmRemoval() {
    if (!confirmPreview || confirmRunning) return
    confirmRunning = true
    confirmError = ''
    const removed = new Set([...selected])
    try {
      const result = await service.ExecuteCleanup([...selected], confirmPreview.PlanHash)
      if (!result.Finished) throw new Error('removal did not finish')
      confirmOpen = false
      selected = new Set()
      sessionCache.delete(current.Path)
      await load(current.Path)
      if (result.Steps?.some((step) => step.Status === 'failed')) {
        error = 'some items could not be removed'
      }
    } catch (cause) {
      confirmError = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      confirmRunning = false
    }
  }

  onMount(() => {
    window.addEventListener('keydown', onKeydown)
    window.addEventListener('click', closeMenu)
    load('')
  })

  onDestroy(() => {
    window.removeEventListener('keydown', onKeydown)
    window.removeEventListener('click', closeMenu)
  })
</script>

<section class="analysis-screen" aria-label="home folder analysis" data-analysis-screen>
  <aside class="analyze-side">
    <p class="side-summary" data-side-summary>{entries.length} items, {displaySize(total)}</p>
    <p class="side-caption">current folder</p>
    <div class="folder-list" data-folder-list>
      {#each entries as entry (entry.Path)}
        <div class="folder-row" data-folder-row on:mouseenter={() => (hovered = entry.Path)} on:mouseleave={() => (hovered = '')} on:contextmenu={(event) => openMenu(event, entry)}>
          <button type="button" class="folder-main" on:click={() => descend(entry.Path)}>
            <span class="folder-icon" aria-hidden="true"><Icon name="home" size={18} /></span>
            <span class="folder-copy">
              <strong>{entry.Name}</strong>
              <span>{displaySize(entry.Size)}</span>
            </span>
            <span class="folder-chevron" aria-hidden="true">›</span>
          </button>
          {#if hovered === entry.Path}
            <span class="folder-actions">
              <button type="button" aria-label={`Open ${entry.Name} in file manager`} on:click={() => openInFileManager(entry)}><Icon name="package" size={12} /></button>
              <button type="button" aria-label={`Mark ${entry.Name} for removal`} disabled={entry.Protected} title={entry.Protected ? entry.Reason : 'mark for removal'} on:click={() => toggleMark(entry)}>
                {#if entry.Protected}<Icon name="alarm-clock" size={12} />{:else}<Icon name="layers" size={12} />{/if}
              </button>
            </span>
          {/if}
          {#if entry.Protected}<span class="folder-lock" title={entry.Reason} aria-label="protected">lock</span>{/if}
        </div>
      {/each}
      {#if !entries.length && !loading}
        <p class="analyze-state">this folder is empty or unreadable.</p>
      {/if}
    </div>
    <p class="side-hint">right click: open or mark</p>
  </aside>

  <div class="analyze-main">
    {#if error}
      <p class="analyze-error" role="alert">{error}</p>
    {/if}

    <div class="analyze-breadcrumb" data-breadcrumb>
      <button type="button" on:click={goRoot}>home</button>
      {#each history.slice(1) as crumb, index (crumb.Path)}
        <span aria-hidden="true">›</span>
        <button type="button" on:click={() => (history = history.slice(0, index + 2))}>{crumb.Path.split('/').filter(Boolean).at(-1)}</button>
      {/each}
      <button type="button" class="up-button" aria-label="go up" disabled={history.length <= 1} title={history.length <= 1 ? 'already at the top folder' : 'go up one folder'} on:click={goUp}>↑</button>
      <span class="breadcrumb-spacer"></span>
      <button type="button" class="refresh-button" aria-label="refresh folder" on:click={() => load(current.Path)}>
        {#if loading}<span class="spinner" aria-hidden="true"></span>{:else}⟳{/if}
      </button>
      <button type="button" class="cancel-button" aria-label="cancel scan" disabled={!loading} title={loading ? 'cancel this scan' : 'nothing is scanning'} on:click={cancel}>✕</button>
    </div>

    <div class="distribution" data-distribution>
      <div class="distribution-bar" role="img" aria-label="folder distribution by size">
        {#each segments as segment (segment.key)}
          <button
            type="button"
            class="distribution-segment"
            class:free={segment.kind === 'free'}
            class:hovered={hovered === segment.key}
            style={`width: ${segment.width}%; background: ${segment.kind === 'free' ? 'transparent' : segment.color};`}
            aria-label={`${segment.label}, ${displaySize(segment.size)}`}
            on:mouseenter={() => (hovered = segment.key)}
            on:mouseleave={() => (hovered = '')}
            on:click={() => {
              const entry = ranked.find((item) => item.Path === segment.key)
              if (entry) descend(entry.Path)
            }}
          ></button>
        {/each}
      </div>
      <div class="distribution-legend">
        <span class="used-line">used {displaySize(total)} / {displaySize(total + (current?.FreeBytes || 0))}</span>
        {#each segments as segment (segment.key)}
          <span class="legend-item" class:hovered={hovered === segment.key} on:mouseenter={() => (hovered = segment.key)} on:mouseleave={() => (hovered = '')}>
            <span class="legend-dot" class:free={segment.kind === 'free'} style={`background: ${segment.kind === 'free' ? 'transparent' : segment.color};`}></span>
            {segment.label}
            <code>{displaySize(segment.size)}</code>
          </span>
        {/each}
      </div>
    </div>

    <div class="treemap" bind:this={mapElement} data-treemap>
      {#if tiles.length}
        {#each tiles as tile (tile.key)}
          <button
            type="button"
            class="tile"
            class:merged={tile.merged}
            class:marked={tile.entry && selected.has(tile.entry.Path)}
            class:hovered={hovered === tile.key}
            style={tileStyle(tile)}
            data-tile={tile.key}
            data-tile-size={tile.size}
            aria-label={`${tile.label}, ${displaySize(tile.size)}, ${share(tile)} percent`}
            title={`${tile.label} · ${displaySize(tile.size)} · ${share(tile)}%${tile.entry ? ` · ${tile.entry.Files} files` : ''}`}
            on:mouseenter={() => (hovered = tile.key)}
            on:mouseleave={() => (hovered = '')}
            on:click={() => {
              if (tile.merged) {
                const next = new Set(expanded)
                next.add('merged')
                expanded = next
              } else if (tile.entry) descend(tile.entry.Path)
            }}
            on:keydown={(event) => onMapKey(event, tile)}
          >
            {#if tile.entry && tile.entry.Protected}
              <span class="tile-lock" title={tile.entry.Reason} aria-label="protected lock">lock</span>
            {:else if tile.merged}
              <span class="tile-grid" aria-hidden="true">▦</span>
            {:else}
              <Icon name="home" size={16} />
            {/if}
            {#if (tile.w / 10) * (tile.h / 6.2) > 2.2}
              <strong style={`font-size: ${tileFont(tile)}px`}>{tile.label}</strong>
              <code>{displaySize(tile.size)}</code>
            {/if}
            {#if tile.entry && selected.has(tile.entry.Path)}
              <span class="tile-hatch" aria-hidden="true"></span>
              <span class="tile-check" aria-hidden="true">✓</span>
            {:else if tile.entry}
              <span class="tile-mark" role="presentation" on:click|stopPropagation={() => toggleMark(tile.entry)}>mark</span>
            {/if}
          </button>
        {/each}
      {:else if !loading}
        <p class="analyze-state">no sized entries in this folder.</p>
      {/if}
    </div>

    <footer class="analyze-footer" data-analyze-footer>
      <span class="live-line">{fileCount.toLocaleString()} files · {displaySize(total)} measured</span>
      <span class="selection-line">{selected.size} selected · {displaySize(selectedSize)}</span>
      <button type="button" class="remove-pill" disabled={!selected.size} on:click={requestRemoval}>remove {selected.size}</button>
    </footer>
  </div>

  {#if menu}
    <div class="context-menu" style={`left: ${menu.x}px; top: ${menu.y}px;`} role="menu">
      <button type="button" role="menuitem" on:click={() => { openInFileManager(menu.entry); menu = null }}>open</button>
      <button type="button" role="menuitem" disabled={menu.entry.Protected} on:click={() => { toggleMark(menu.entry); menu = null }}>mark for removal</button>
      <button type="button" role="menuitem" on:click={() => { copyPath(menu.entry); menu = null }}>copy path</button>
    </div>
  {/if}

  {#if confirmOpen}
    <Confirm
      items={confirmItems}
      totalSize={displaySize(confirmPreview?.TotalSize || 0)}
      action={`remove ${displaySize(confirmPreview?.TotalSize || 0)}`}
      busy={confirmBusy || confirmRunning}
      error={confirmError}
      onCancel={() => (confirmOpen = false)}
      onConfirm={confirmRemoval}
    />
  {/if}
</section>

<style>
  .analysis-screen {
    display: grid;
    grid-template-columns: 270px minmax(0, 1fr);
    gap: 16px;
    height: 100%;
    min-height: 0;
    padding: 0 32px 24px;
    font-family: var(--font-ui);
  }

  .analyze-side {
    display: flex;
    flex-direction: column;
    min-height: 0;
    gap: 4px;
  }

  .side-summary {
    margin: 0;
    color: var(--ink-text);
    font: 12px var(--font-num);
  }

  .side-caption {
    margin: 16px 0 6px;
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
  }

  .folder-list {
    display: flex;
    flex-direction: column;
    min-height: 0;
    overflow-y: auto;
    flex: 1 1 auto;
  }

  .folder-row {
    position: relative;
    display: flex;
    align-items: center;
    min-height: 52px;
    border-radius: 10px;
  }

  .folder-row:hover {
    background: rgba(255, 255, 255, 0.05);
  }

  .folder-main {
    display: grid;
    grid-template-columns: 18px minmax(0, 1fr) 12px;
    align-items: center;
    gap: 10px;
    width: 100%;
    min-height: 52px;
    padding: 0 8px;
    border: 0;
    background: transparent;
    color: inherit;
    cursor: pointer;
    text-align: left;
  }

  .folder-icon {
    display: inline-flex;
    color: var(--screen-accent);
  }

  .folder-copy {
    display: grid;
    gap: 2px;
    min-width: 0;
  }

  .folder-copy strong {
    overflow: hidden;
    color: var(--ink-text);
    font: 600 14px var(--font-ui);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .folder-copy span {
    color: var(--ink-text-dim);
    font: 12px var(--font-num);
  }

  .folder-chevron {
    color: var(--ink-text-faint);
    font-size: 14px;
  }

  .folder-actions {
    position: absolute;
    right: 30px;
    display: flex;
    gap: 4px;
  }

  .folder-actions button {
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    border: 1px solid var(--ink-hairline);
    border-radius: 7px;
    background: rgba(20, 14, 10, 0.9);
    color: var(--ink-text);
    cursor: pointer;
  }

  .folder-lock {
    position: absolute;
    right: 8px;
    color: var(--ink-text-faint);
    font: 9px var(--font-num);
  }

  .side-hint {
    margin: 8px 0 0;
    color: var(--ink-text-faint);
    font: 11px var(--font-ui);
  }

  .analyze-main {
    display: flex;
    flex-direction: column;
    min-height: 0;
    gap: 16px;
  }

  .analyze-breadcrumb {
    display: flex;
    align-items: center;
    gap: 6px;
    min-height: 32px;
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
  }

  .analyze-breadcrumb button {
    padding: 2px 6px;
    border: 0;
    border-radius: 6px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: inherit;
  }

  .analyze-breadcrumb button:hover {
    background: rgba(255, 255, 255, 0.06);
    color: var(--ink-text);
  }

  .analyze-breadcrumb .up-button:disabled {
    opacity: 0.4;
  }

  .breadcrumb-spacer {
    flex: 1;
  }

  .refresh-button,
  .cancel-button {
    display: grid;
    place-items: center;
    width: 32px;
    height: 32px;
    border: 1px solid var(--ink-hairline);
    border-radius: 50%;
    background: var(--ink-card);
    color: var(--ink-text);
    cursor: pointer;
  }

  .cancel-button {
    border-radius: 10px;
  }

  .cancel-button:disabled {
    opacity: 0.4;
  }

  .spinner {
    width: 12px;
    height: 12px;
    border: 2px solid currentColor;
    border-top-color: transparent;
    border-radius: 50%;
    animation: spin 700ms linear infinite;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }

  .distribution {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .distribution-bar {
    display: flex;
    gap: 2px;
    width: 100%;
    height: 12px;
    border-radius: 6px;
    overflow: hidden;
  }

  .distribution-segment {
    height: 100%;
    padding: 0;
    border: 0;
    cursor: pointer;
    opacity: 0.9;
    transition: opacity 120ms var(--easing);
  }

  .distribution-segment.free {
    border: 1px solid var(--ink-hairline);
    border-radius: 2px;
  }

  .distribution-segment.hovered {
    opacity: 1;
    outline: 1px solid var(--ink-text);
  }

  .distribution-legend {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px;
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
  }

  .used-line {
    color: var(--ink-text);
    font: 11px var(--font-num);
  }

  .legend-item {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    cursor: default;
  }

  .legend-item.hovered {
    color: var(--ink-text);
  }

  .legend-dot {
    width: 8px;
    height: 8px;
    border-radius: 2px;
  }

  .legend-dot.free {
    border: 1px solid var(--ink-hairline);
  }

  .legend-item code {
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
  }

  .treemap {
    position: relative;
    flex: 1 1 auto;
    min-height: 320px;
    margin-bottom: 0;
    overflow: hidden;
  }

  .tile {
    position: absolute;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 2px;
    padding: 6px;
    border: 0;
    border-radius: 14px;
    color: #1A120B;
    cursor: pointer;
    overflow: hidden;
    text-align: center;
    transition: left 300ms var(--easing), top 300ms var(--easing), width 300ms var(--easing), height 300ms var(--easing), filter 120ms var(--easing);
  }

  .tile:hover,
  .tile.hovered {
    filter: brightness(1.08);
  }

  .tile strong {
    max-width: 100%;
    overflow-wrap: anywhere;
    font-weight: 600;
    text-align: center;
  }

  .tile code {
    max-width: 100%;
    overflow-wrap: anywhere;
    color: rgba(26, 18, 11, 0.78);
    font: 12px var(--font-num);
  }

  .tile svg {
    flex: 0 0 auto;
  }

  .tile-grid {
    font-size: 14px;
  }

  .tile-lock {
    font: 9px var(--font-num);
    text-transform: uppercase;
  }

  .tile-mark {
    position: absolute;
    right: 6px;
    top: 6px;
    padding: 1px 5px;
    border-radius: 6px;
    background: rgba(26, 18, 11, 0.14);
    font: 9px var(--font-ui);
    opacity: 0;
  }

  .tile:hover .tile-mark {
    opacity: 1;
  }

  .tile-hatch {
    position: absolute;
    inset: 0;
    background: repeating-linear-gradient(45deg, rgba(26, 18, 11, 0.16) 0 6px, transparent 6px 12px);
  }

  .tile-check {
    position: absolute;
    right: 6px;
    top: 6px;
    display: grid;
    place-items: center;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background: #1A120B;
    color: #F2F0EB;
    font-size: 11px;
  }

  .analyze-footer {
    display: flex;
    align-items: center;
    gap: 16px;
    min-height: 56px;
    padding: 10px 16px;
    border: 1px solid var(--ink-hairline);
    border-radius: 14px;
    background: rgba(20, 14, 10, 0.9);
  }

  .live-line {
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
  }

  .selection-line {
    margin-left: auto;
    color: var(--ink-text);
    font: 11px var(--font-num);
  }

  .remove-pill {
    min-width: 100px;
    padding: 8px 16px;
    border: 0;
    border-radius: 999px;
    background: var(--pill-white);
    color: var(--pill-text);
    cursor: pointer;
    font: 600 12px var(--font-ui);
    text-transform: lowercase;
  }

  .remove-pill:disabled {
    cursor: default;
    opacity: 0.45;
  }

  .context-menu {
    position: fixed;
    z-index: 20;
    min-width: 150px;
    padding: 4px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: #221812;
  }

  .context-menu button {
    display: block;
    width: 100%;
    height: 30px;
    padding: 0 10px;
    border: 0;
    border-radius: 6px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 12px var(--font-ui);
    text-align: left;
  }

  .context-menu button:hover {
    background: rgba(255, 255, 255, 0.07);
    color: var(--ink-text);
  }

  .context-menu button:disabled {
    opacity: 0.4;
  }

  .analyze-error,
  .analyze-state {
    padding: 12px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
  }
</style>
