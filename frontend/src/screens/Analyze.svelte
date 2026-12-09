<script>
  import { onDestroy, onMount, tick } from 'svelte'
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
  let mapSize = { w: 1000, h: 620 }
  let dustOpen = false
  let mapObserver
  let pulseKey = ''
  let tip = null
  let places = null
  let placesOpen = false
  let pathField = false
  let pathInput = ''
  let pathError = ''
  let pathFieldInput
  let placeName = 'home'
  let saveTimer = null
  let unreadable = 0
  let pollTimer = 0
  let currentMtime = 0
  let progressTimer = 0
  let requestPath = ''

  $: current = history[history.length - 1] || null
  $: entries = current?.Entries || []
  $: total = entries.reduce((sum, entry) => sum + entry.Size, 0)
  $: fileCount = entries.reduce((sum, entry) => sum + entry.Files, 0)
  $: ranked = [...entries].sort((a, b) => b.Size - a.Size)
  $: dustEntries = ranked.filter((entry) => entry.Size <= 0 || entry.Size < total * 0.015)
  $: majorEntries = ranked.filter((entry) => entry.Size > 0 && entry.Size >= total * 0.015)
  $: mapItems = buildMapItems(majorEntries, dustEntries, total)
  $: tiles = layout(mapItems, mapSize)
  $: segments = buildSegments(tiles)
  $: diskUsed = current ? Math.max(0, (current.VolumeTotal || 0) - (current.FreeBytes || 0)) : 0
  $: homePath = history[0]?.Path || ''
  $: pathParts = buildParts(current?.Path || '')
  $: unreadable = current?.Unreadable || 0
  $: dustTile = tiles.find((tile) => tile.dust)
  $: dustList = dustTile ? [...(dustTile.entries || [])].sort((a, b) => b.Size - a.Size) : []
  $: selectedSize = entries.filter((entry) => selected.has(entry.Path)).reduce((sum, entry) => sum + entry.Size, 0)
  $: confirmItems = (confirmPreview?.Items || []).map((item) => ({ path: item.Path, size: displaySize(item.Size) }))

  function colorFor(index) {
    return `var(--strata-${(index % STRATA) + 1})`
  }

  function buildMapItems(major, dust, totalSize) {
    const items = major.map((entry, index) => ({
      key: entry.Path,
      label: entry.Mount ? 'mount' : entry.Name,
      size: entry.Size,
      weight: Math.max(entry.Size, totalSize * 0.03),
      color: colorFor(index),
      entry
    }))
    if (dust.length) {
      const dustSize = dust.reduce((sum, entry) => sum + entry.Size, 0)
      items.push({
        key: 'dust',
        label: `${dust.length} items`,
        size: dustSize,
        weight: Math.max(dustSize, totalSize * 0.15),
        color: '#8A7566',
        dust: true,
        entries: dust
      })
    }
    const sum = items.reduce((acc, item) => acc + item.weight, 0)
    const floor = sum * 0.035
    for (const item of items) item.weight = Math.max(item.weight, floor)
    if (items.length >= 3) {
      const capped = items.reduce((acc, item) => acc + item.weight, 0)
      for (const item of items) item.weight = Math.min(item.weight, capped * 0.6)
    }
    return items
  }

  let layoutDebug = ''
  function layout(items, size) {
    let current = items
    for (let pass = 0; pass < 3; pass += 1) {
      const laid = squarify(current, 0, 0, 1000, 620)
      if (laid.length <= 1) return laid
      const minWidth = ((112 + 4) / Math.max(1, size.w)) * 1000
      const minHeight = ((72 + 4) / Math.max(1, size.h)) * 620
      const small = laid.filter((tile) => tile.w < minWidth || tile.h < minHeight)
      if (!small.length) return laid
      const previousDust = current.find((item) => item.key === 'dust')
      const merged = new Map((previousDust?.entries || []).map((entry) => [entry.Path, entry]))
      for (const tile of small) {
        if (tile.dust) for (const entry of tile.entries || []) merged.set(entry.Path, entry)
        else if (tile.entry) merged.set(tile.entry.Path, tile.entry)
      }
      const dustEntries = [...merged.values()]
      const dustSize = dustEntries.reduce((sum, entry) => sum + entry.Size, 0)
      const rest = current.filter((item) => item.key !== 'dust' && !small.some((tile) => tile.key === item.key))
      const restWeight = rest.reduce((sum, item) => sum + item.weight, 0)
      current = [...rest, {
        key: 'dust',
        label: `${dustEntries.length} items`,
        size: dustSize,
        weight: Math.max(dustSize, restWeight * 0.25, previousDust?.weight || 0),
        color: '#8A7566',
        dust: true,
        entries: dustEntries
      }]
    }
    return squarify(dedupe(current), 0, 0, 1000, 620)
  }

  function dedupe(items) {
    const byKey = new Map()
    for (const item of items) {
      const existing = byKey.get(item.key)
      if (!existing || item.weight > existing.weight) byKey.set(item.key, item)
    }
    return [...byKey.values()]
  }

  function buildSegments(tiles) {
    const weightSum = tiles.reduce((sum, tile) => sum + tile.weight, 0) || 1
    return tiles.map((tile) => ({
      key: tile.key,
      label: tile.dust ? 'other' : tile.label,
      size: tile.size,
      color: tile.color,
      width: (tile.weight / weightSum) * 100,
      dust: Boolean(tile.dust)
    }))
  }

  function iconFor(entry) {
    const name = entry.Name.toLowerCase()
    if (!entry.IsDir) {
      const extension = name.includes('.') ? name.split('.').pop() : ''
      if (['png', 'jpg', 'jpeg', 'webp', 'gif', 'svg', 'bmp'].includes(extension)) return 'memory-card'
      if (['mp4', 'mkv', 'webm', 'mov', 'avi', 'mp3', 'flac', 'wav', 'ogg', 'm4a'].includes(extension)) return 'volume'
      if (['zip', 'tar', 'gz', 'zst', 'xz', '7z', 'rar'].includes(extension)) return 'package'
      if (['iso', 'img'].includes(extension)) return 'disk'
      if (['js', 'ts', 'py', 'go', 'rs', 'c', 'cpp', 'java', 'json', 'toml', 'yaml', 'md', 'sh'].includes(extension)) return 'layers'
      if (['pdf', 'txt', 'doc', 'docx', 'odt'].includes(extension)) return 'gauge'
      return 'file'
    }
    if (entry.Path === homePath) return 'home'
    if (name === 'downloads') return 'network'
    if (name === 'documents') return 'gauge'
    if (name === 'pictures') return 'memory-card'
    if (name === 'music' || name === 'videos') return 'volume'
    if (name === 'desktop') return 'layers'
    if (name === '.config') return 'cpu'
    if (name === '.cache') return 'layers'
    if (name === '.local' || name === 'node_modules') return 'package'
    if (name === '.git') return 'layers'
    if (name === 'trash' || name === '.trash' || name === '.trash-1000') return 'alarm-clock'
    return 'folder'
  }

  function squarify(items, x, y, width, height) {
    const totalValue = items.reduce((sum, item) => sum + item.weight, 0)
    if (!totalValue || width <= 0 || height <= 0) return []
    const scale = (width * height) / totalValue
    let nodes = items.map((item) => ({ ...item, area: item.weight * scale })).sort((a, b) => b.area - a.area)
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

  async function load(path, quiet = false) {
    const cached = sessionCache.get(path)
    if (cached && Date.now() - cached.at < SESSION_TTL) {
      pushReport(cached.report)
      return true
    }
    loading = true
    error = ''
    requestPath = path
    const id = ++requestID
    clearInterval(progressTimer)
    progressTimer = setInterval(() => pollProgress(id), 250)
    try {
      if (!service?.AnalyzeFolder) throw new Error('the disk analysis service is unavailable')
      const report = await service.AnalyzeFolder(path)
      if (id !== requestID) return false
      sessionCache.set(path, { report, at: Date.now() })
      pushReport(report)
      if (cached) load(path)
      return true
    } catch (cause) {
      if (id === requestID && !quiet) error = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
      return false
    } finally {
      if (id === requestID) {
        loading = false
        clearInterval(progressTimer)
      }
    }
  }

  async function pollProgress(id) {
    if (id !== requestID || !loading || !service?.AnalyzeProgress) return
    try {
      const partial = await service.AnalyzeProgress()
      if (id !== requestID || !loading || !partial?.Running) return
      if (requestPath && partial.Path !== requestPath) return
      mergeProgress(partial)
    } catch {
      // progress is best effort
    }
  }

  function mergeProgress(partial) {
    if (!history.length || history[history.length - 1].Path !== partial.Path) {
      if (history.length) return
      history = [{ ...partial }]
      return
    }
    history = [...history.slice(0, -1), { ...partial }]
  }

  function pushReport(report) {
    const existing = history.findIndex((entry) => entry.Path === report.Path)
    if (existing >= 0) history = [...history.slice(0, existing), report]
    else history = [...history, report]
    selected = new Set()
    expanded = new Set()
    menu = null
    dustOpen = false
    currentMtime = 0
    placeName = report.Path === '/' ? 'filesystem' : report.Path.split('/').filter(Boolean).at(-1) || 'home'
    persistPlace(report.Path)
  }

  function persistPlace(path) {
    if (!service?.SaveSettings) return
    if (saveTimer) clearTimeout(saveTimer)
    saveTimer = setTimeout(async () => {
      try {
        const saved = await service.Settings()
        await service.SaveSettings({ ...saved, LastPath: path, LastPlace: path === '/' ? 'filesystem' : path.split('/').filter(Boolean).at(-1) || 'home' })
      } catch {
        // a failed preference save never blocks navigation
      }
    }, 400)
  }

  function buildParts(path) {
    const parts = []
    let acc = ''
    for (const name of path.split('/').filter(Boolean)) {
      acc += `/${name}`
      parts.push({ name, path: acc })
    }
    return parts
  }

  async function goToPath(path) {
    if (!path) return
    pathError = ''
    const ok = await load(path, true)
    if (!ok) pathError = 'no such folder'
    else {
      pathError = ''
      pathField = false
    }
  }

  function openPathField() {
    pathField = true
    pathInput = current?.Path || ''
    pathError = ''
    tick().then(() => pathFieldInput?.focus())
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
    service?.CancelAnalyze?.()
  }

  async function pollMtime() {
    if (!current || loading || pathField || placesOpen || document.visibilityState !== 'visible') return
    try {
      const mtime = await service.FolderMtime(current.Path)
      if (currentMtime && mtime !== currentMtime) {
        sessionCache.delete(current.Path)
        await load(current.Path)
      }
      currentMtime = mtime
    } catch {
      // a folder that vanished is handled by the next navigation
    }
  }

  function toggleMark(entry) {
    if (!entry || !entry.CanMark) return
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
    if (event.key === 'l' && event.ctrlKey) {
      event.preventDefault()
      openPathField()
      return
    }
    if (event.key === 'Escape' && pathField) {
      pathField = false
      pathError = ''
      return
    }
    if (event.key === 'Escape' && placesOpen) {
      placesOpen = false
      return
    }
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
      if (tile.dust) {
        dustOpen = true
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

  onMount(async () => {
    window.addEventListener('keydown', onKeydown)
    window.addEventListener('click', closeMenu)
    try {
      const saved = await service?.Settings?.()
      if (saved?.LastPath) await load(saved.LastPath, true)
      else await load('')
      places = (await service?.Places?.()) || null
    } catch {
      await load('')
    }
    if (typeof ResizeObserver !== 'undefined' && mapElement) {
      mapObserver = new ResizeObserver(measureMap)
      mapObserver.observe(mapElement)
    }
    requestAnimationFrame(measureMap)
    window.addEventListener('resize', measureMap)
    pollTimer = setInterval(pollMtime, 3000)
  })

  function measureMap() {
    if (mapElement && mapElement.clientWidth > 0) {
      mapSize = { w: mapElement.clientWidth, h: mapElement.clientHeight }
    }
  }

  onDestroy(() => {
    window.removeEventListener('keydown', onKeydown)
    window.removeEventListener('click', closeMenu)
    window.removeEventListener('resize', measureMap)
    mapObserver?.disconnect()
    if (saveTimer) clearTimeout(saveTimer)
    clearInterval(pollTimer)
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
            <span class="folder-icon" aria-hidden="true" data-folder-icon={entry.Mount ? 'drive' : entry.NoAccess ? 'lock' : iconFor(entry)}>
              <Icon name={entry.Mount ? 'drive' : entry.NoAccess ? 'lock' : iconFor(entry)} size={18} />
            </span>
            <span class="folder-copy">
              <strong>{entry.Name}</strong>
              <span>{entry.NoAccess ? '?' : entry.Mount ? 'mount' : displaySize(entry.Size)}</span>
            </span>
            <span class="folder-chevron" aria-hidden="true">›</span>
          </button>
          {#if hovered === entry.Path}
            <span class="folder-actions">
              <button type="button" aria-label={`Open ${entry.Name} in file manager`} on:click={() => openInFileManager(entry)}><Icon name="package" size={12} /></button>
              <button type="button" aria-label={`Mark ${entry.Name} for removal`} disabled={!entry.CanMark} title={entry.CanMark ? 'mark for removal' : entry.MarkReason} on:click={() => toggleMark(entry)}>
                {#if entry.CanMark}<Icon name="layers" size={12} />{:else}<Icon name="lock" size={12} />{/if}
              </button>
            </span>
          {/if}
          {#if !entry.CanMark}<span class="folder-lock" title={entry.MarkReason} aria-label={entry.MarkReason}>lock</span>{/if}
          {#if entry.NoAccess}<span class="folder-lock" title="no access" aria-label="no access">?</span>{/if}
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
      <button type="button" class="places-button" aria-haspopup="dialog" aria-expanded={placesOpen} on:click={() => (placesOpen = !placesOpen)}>
        <Icon name="home" size={12} />
        {placeName}
        <span aria-hidden="true">⌄</span>
      </button>
      {#if pathField}
        <input
          class="path-field"
          bind:this={pathFieldInput}
          bind:value={pathInput}
          aria-label="path"
          spellcheck="false"
          on:keydown={(event) => {
            if (event.key === 'Enter') goToPath(pathInput)
            if (event.key === 'Escape') { pathField = false; pathError = '' }
          }}
        />
        {#if pathError}<span class="path-error" role="alert">{pathError}</span>{/if}
      {:else}
        <button type="button" class="crumb" on:click={() => goToPath('/')}>/</button>
        {#each pathParts as part (part.path)}
          <span aria-hidden="true">›</span>
          <button type="button" class="crumb" on:click={() => goToPath(part.path)}>{part.name}</button>
        {/each}
      {/if}
      <button type="button" class="up-button" aria-label="go up" disabled={history.length <= 1} title={history.length <= 1 ? 'already at the top folder' : 'go up one folder'} on:click={goUp}>↑</button>
      <span class="breadcrumb-spacer"></span>
      <span class="disk-meter" title="disk usage of this volume">
        <span class="disk-meter-track" aria-hidden="true"><span style={`width: ${current?.VolumeTotal ? Math.min(100, (diskUsed / current.VolumeTotal) * 100) : 0}%`}></span></span>
        <code>{displaySize(diskUsed)} / {displaySize(current?.VolumeTotal || 0)} used</code>
      </span>
      <button type="button" class="refresh-button" aria-label="refresh folder" on:click={() => load(current.Path)}>
        {#if loading}<span class="spinner" aria-hidden="true"></span>{:else}⟳{/if}
      </button>
      <button type="button" class="cancel-button" aria-label="cancel scan" disabled={!loading} title={loading ? 'cancel this scan' : 'nothing is scanning'} on:click={cancel}>✕</button>
    </div>

    {#if placesOpen && places}
      <div class="places-popover" role="dialog" aria-label="places" data-places-popover>
        {#each [{ title: 'places', rows: places.Places }, { title: 'folders', rows: places.Folders }, { title: 'drives', rows: places.Drives }, { title: 'system folders', rows: places.System }] as group (group.title)}
          {#if group.rows?.length}
            <p class="places-group">{group.title}</p>
            {#each group.rows as place (place.Path)}
              <button type="button" class="places-row" on:click={() => { placesOpen = false; goToPath(place.Path) }} on:keydown={(event) => {
                if (event.key === 'ArrowDown') { event.preventDefault(); event.currentTarget.nextElementSibling?.focus() }
                if (event.key === 'ArrowUp') { event.preventDefault(); event.currentTarget.previousElementSibling?.focus() }
                if (event.key === 'Enter') { placesOpen = false; goToPath(place.Path) }
              }}>
                <Icon name={place.Kind === 'drive' ? 'drive' : place.Kind === 'system' ? 'lock' : 'folder'} size={13} />
                <span class="places-label">{place.Label}</span>
                {#if place.Kind === 'drive' && place.Total}
                  <span class="drive-mini" aria-hidden="true"><span style={`width: ${Math.min(100, (place.Used / place.Total) * 100)}%`}></span></span>
                  <code>{displaySize(place.Used)} / {displaySize(place.Total)}</code>
                {/if}
              </button>
            {/each}
          {/if}
        {/each}
      </div>
    {/if}

    <div class="distribution" data-distribution>
      <div class="distribution-bar" role="img" aria-label="folder distribution by size">
        {#each segments as segment (segment.key)}
          <button
            type="button"
            class="distribution-segment"
            class:hovered={hovered === segment.key}
            style={`width: max(12px, ${segment.width}%); background: ${segment.color};`}
            aria-label={`${segment.label}, ${displaySize(segment.size)}`}
            on:mouseenter={() => (hovered = segment.key)}
            on:mouseleave={() => (hovered = '')}
            on:click={() => {
              if (segment.dust) dustOpen = true
              else {
                const entry = majorEntries.find((item) => item.Path === segment.key)
                if (entry) descend(entry.Path)
              }
            }}
          ></button>
        {/each}
      </div>
      <div class="distribution-legend">
        {#each segments as segment (segment.key)}
          <span class="legend-item" class:hovered={hovered === segment.key} on:mouseenter={() => (hovered = segment.key)} on:mouseleave={() => (hovered = '')}>
            <span class="legend-dot" style={`background: ${segment.color};`}></span>
            <span class="legend-name">{segment.label}</span>
            <code>{displaySize(segment.size)}</code>
          </span>
        {/each}
      </div>
    </div>

    <div class="treemap" bind:this={mapElement} data-treemap data-map-size={`${Math.round(mapSize.w)}x${Math.round(mapSize.h)}`} data-layout-debug={layoutDebug}>
      {#if dustOpen && dustTile}
        <div class="dust-list" data-dust-list>
          <header>
            <button type="button" class="dust-back" on:click={() => (dustOpen = false)}>← back</button>
            <strong>{dustList.length} items · {displaySize(dustTile.size)}</strong>
          </header>
          <div class="dust-rows">
            {#each dustList as entry (entry.Path)}
              <button type="button" class="dust-row" on:click={() => entry.IsDir ? descend(entry.Path) : toggleMark(entry)}>
                <Icon name={iconFor(entry)} size={14} />
                <span>{entry.Name}</span>
                <code>{displaySize(entry.Size)}</code>
              </button>
            {/each}
          </div>
        </div>
      {:else if tiles.length}
        {#each tiles as tile (tile.key)}
          <button
            type="button"
            class="tile"
            class:dust={tile.dust}
            class:marked={tile.entry && selected.has(tile.entry.Path)}
            class:hovered={hovered === tile.key}
            style={tileStyle(tile)}
            data-tile={tile.key}
            data-tile-size={tile.size}
            aria-label={`${tile.label}, ${displaySize(tile.size)}, ${share(tile)} percent`}
            on:mouseenter={(event) => {
              hovered = tile.key
              tip = {
                x: event.clientX + 14, y: event.clientY + 14,
                text: `${tile.label} · ${displaySize(tile.size)} · ${share(tile)}%${tile.entry ? ` · ${tile.entry.Files} files` : ''}`
              }
            }}
            on:mousemove={(event) => { if (tip) tip = { ...tip, x: event.clientX + 14, y: event.clientY + 14 } }}
            on:mouseleave={() => { hovered = ''; tip = null }}
            on:click={() => {
              if (tile.dust) dustOpen = true
              else if (tile.entry) descend(tile.entry.Path)
            }}
            on:keydown={(event) => onMapKey(event, tile)}
          >
            {#if tile.entry && tile.entry.Protected}
              <span class="tile-lock" title={tile.entry.Reason} aria-label="protected lock">lock</span>
            {:else if tile.dust}
              <span class="tile-grid" aria-hidden="true">▦</span>
            {:else if tile.entry}
              <Icon name={tile.entry.Mount ? 'drive' : tile.entry.NoAccess ? 'lock' : iconFor(tile.entry)} size={16} />
            {/if}
            {#if (tile.w / 10) * (tile.h / 6.2) > 2.2}
              <strong style={`font-size: ${tileFont(tile)}px`}>{tile.label}</strong>
              <code>{displaySize(tile.size)} · {share(tile)}%</code>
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

    <p class="live-line">{fileCount.toLocaleString()} files · {displaySize(total)} measured{#if unreadable} · {unreadable} folders not readable{/if}</p>

    {#if selected.size}
      <footer class="analyze-footer" data-analyze-footer>
        <span class="selection-line">{selected.size} selected · {displaySize(selectedSize)}</span>
        <button type="button" class="remove-pill" on:click={requestRemoval}>remove {selected.size}</button>
      </footer>
    {/if}
  </div>

  {#if tip}
    <span class="hover-tip" role="tooltip" style={`left: ${tip.x}px; top: ${tip.y}px;`}>{tip.text}</span>
  {/if}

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
    padding-right: 16px;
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
  .places-button {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    height: 32px;
    padding: 0 12px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: var(--ink-card);
    color: var(--ink-text);
    cursor: pointer;
    font: 12px var(--font-ui);
    text-transform: lowercase;
  }
  .crumb {
    flex: 0 1 auto;
    min-width: 0;
    max-width: 220px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .places-button {
    flex: 0 1 auto;
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
  }
  .path-field {
    flex: 1;
    max-width: 620px;
    height: 32px;
    padding: 0 10px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: rgba(255, 255, 255, 0.06);
    color: var(--ink-text);
    font: 12px var(--font-ui);
    outline: none;
  }
  .path-field:focus {
    border-color: var(--screen-accent);
  }
  .path-error {
    padding: 3px 8px;
    border-radius: 8px;
    background: rgba(229, 83, 75, 0.16);
    color: var(--tier-risk);
    font: 11px var(--font-ui);
    text-transform: lowercase;
  }
  .places-popover {
    position: absolute;
    top: 74px;
    left: 32px;
    z-index: 10;
    width: 320px;
    max-height: 60vh;
    padding: 6px;
    overflow-y: auto;
    border: 1px solid var(--ink-hairline);
    border-radius: 12px;
    background: #141516;
    box-shadow: 0 18px 40px rgba(0, 0, 0, 0.45);
  }
  .places-group {
    margin: 8px 8px 4px;
    color: var(--ink-text-faint);
    font: 10px var(--font-ui);
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .places-row {
    display: grid;
    grid-template-columns: 16px minmax(0, 1fr) auto;
    align-items: center;
    gap: 10px;
    width: 100%;
    height: 32px;
    padding: 0 8px;
    border: 0;
    border-radius: 8px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 12px var(--font-ui);
    text-align: left;
  }
  .places-row:hover,
  .places-row:focus-visible {
    background: rgba(255, 255, 255, 0.07);
    color: var(--ink-text);
    outline: none;
  }
  .places-label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .places-row code {
    color: var(--ink-text-faint);
    font: 10px var(--font-num);
    white-space: nowrap;
  }
  .drive-mini {
    display: block;
    width: 40px;
    height: 4px;
    border-radius: 2px;
    background: rgba(255, 255, 255, 0.1);
    overflow: hidden;
  }
  .drive-mini > span {
    display: block;
    height: 100%;
    background: var(--screen-accent);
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
    height: 16px;
    padding: 0;
    border: 1px solid var(--ink-hairline);
    border-radius: 8px;
    background: rgba(255, 255, 255, 0.08);
    overflow: hidden;
  }
  .distribution-segment {
    flex: 0 0 auto;
    height: 100%;
    padding: 0;
    border: 0;
    cursor: pointer;
    opacity: 0.92;
    transition: opacity 120ms var(--easing);
  }
  .distribution-segment.hovered {
    opacity: 1;
    outline: 1px solid var(--ink-text);
    outline-offset: -1px;
  }
  .distribution-legend {
    display: flex;
    flex-wrap: nowrap;
    align-items: center;
    gap: 10px;
    min-width: 0;
    overflow: hidden;
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
  }
  .legend-name {
    overflow: hidden;
    max-width: 44px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .legend-item {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    min-width: 0;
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
  .legend-item code {
    color: var(--ink-text-dim);
    font: 10px var(--font-num);
    white-space: nowrap;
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
    animation: tile-grow 220ms var(--easing);
  }

  @keyframes tile-grow {
    from {
      opacity: 0;
      transform: scale(0.96);
    }
    to {
      opacity: 1;
      transform: scale(1);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .tile {
      animation: none;
    }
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
    min-height: 48px;
    padding: 8px 16px;
    border: 1px solid var(--ink-hairline);
    border-radius: 14px;
    background: rgba(255, 255, 255, 0.03);
  }
  .live-line {
    margin: 0;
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
  .hover-tip {
    position: fixed;
    z-index: 30;
    max-width: 320px;
    padding: 5px 9px;
    border: 1px solid var(--ink-hairline);
    border-radius: 8px;
    background: #16181b;
    color: var(--ink-text);
    font: 11px var(--font-num);
    pointer-events: none;
    white-space: nowrap;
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

  @media (max-width: 1000px) {
  .disk-meter {
      display: none;
    }
  }
  .disk-meter {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    margin-right: 8px;
  }
  .disk-meter-track {
    display: block;
    width: 160px;
    height: 6px;
    border-radius: 3px;
    background: rgba(255, 255, 255, 0.08);
    overflow: hidden;
  }
  .disk-meter-track > span {
    display: block;
    height: 100%;
    border-radius: 3px;
    background: var(--screen-accent);
  }
  .disk-meter code {
    color: var(--ink-text-dim);
    font: 10px var(--font-num);
    white-space: nowrap;
  }
  .dust-list {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    border: 1px solid var(--ink-hairline);
    border-radius: 14px;
    background: rgba(10, 10, 11, 0.96);
  }
  .dust-list header {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 40px;
    padding: 0 12px;
    border-bottom: 1px solid var(--ink-hairline);
  }
  .dust-back {
    height: 28px;
    padding: 0 10px;
    border: 1px solid var(--ink-hairline);
    border-radius: 8px;
    background: transparent;
    color: var(--ink-text);
    cursor: pointer;
    font: 11px var(--font-ui);
  }
  .dust-list header strong {
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
  }
  .dust-rows {
    min-height: 0;
    padding: 6px;
    overflow-y: auto;
  }
  .dust-row {
    display: grid;
    grid-template-columns: 18px minmax(0, 1fr) auto;
    align-items: center;
    gap: 10px;
    width: 100%;
    height: 32px;
    padding: 0 8px;
    border: 0;
    border-radius: 8px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 12px var(--font-ui);
    text-align: left;
  }
  .dust-row:hover {
    background: rgba(255, 255, 255, 0.06);
    color: var(--ink-text);
  }
  .dust-row span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .dust-row code {
    font: 11px var(--font-num);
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
