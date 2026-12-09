<script>
  import { onMount } from 'svelte'
  import { displaySize } from '../displaySize'
  import Icon from '../icons/Icon.svelte'
  import Confirm from '../parts/Confirm.svelte'

  export let service

  const sortOptions = [
    { key: 'name', label: 'name' },
    { key: 'size', label: 'app size' },
    { key: 'cache', label: 'cache' },
    { key: 'lastused', label: 'last used' },
    { key: 'installed', label: 'installed' }
  ]

  let applications = []
  let loading = true
  let error = ''
  let sortBy = 'name'
  let sortDescending = false
  let searchQuery = ''
  let expandedId = ''
  let selectedIds = new Set()
  let detailsById = new Map()
  let detail = null
  let detailLoading = false
  let ticked = new Set()
  let cacheSizes = null
  let cachePicks = []
  let selectingCaches = false
  let removalItems = []
  let notice = ''
  let removalOpen = false
  let removalBusy = false
  let removalRunning = false
  let removalError = ''
  let removalPreview = null

  $: visibleApps = applications.filter((app) =>
    !searchQuery || app.Name.toLowerCase().includes(searchQuery.toLowerCase())
  )
  $: sortedApps = [...visibleApps].sort((left, right) => {
    let order = 0
    if (sortBy === 'size') order = (left.Size || 0) - (right.Size || 0)
    else if (sortBy === 'lastused') order = (left.LastUsed || 0) - (right.LastUsed || 0)
    else if (sortBy === 'installed') order = (left.Installed || 0) - (right.Installed || 0)
    else if (sortBy === 'cache') order = ((cacheSizes?.[left.ID] || 0) - (cacheSizes?.[right.ID] || 0))
    else order = left.Name.localeCompare(right.Name)
    return sortDescending ? -order : order
  })
  $: selectedApps = applications.filter((app) => selectedIds.has(app.ID))
  $: selectedSize = selectedApps.reduce((total, app) => total + (app.Size || 0), 0)
  $: uninstallable = selectedApps.filter((app) => app.Package)
  $: tickedRows = detail ? detail.Rows.filter((row) => ticked.has(row.Path)) : []
  $: removesSize = tickedRows.reduce((total, row) => total + row.Size, 0)
  $: moreSize = detail ? detail.Rows.filter((row) => !ticked.has(row.Path)).reduce((total, row) => total + row.Size, 0) : 0
  $: headerParts = detail
    ? [detail.Version, detail.Size > 0 ? displaySize(detail.Size) : '', activeLabel(detail.Active)].filter(Boolean)
    : []

  function chooseSort(key) {
    if (sortBy === key) sortDescending = !sortDescending
    else {
      sortBy = key
      sortDescending = key === 'cache'
    }
  }

  function toggleSelected(id) {
    const next = new Set(selectedIds)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    selectedIds = next
    expandedId = next.has(id) ? id : ''
    notice = ''
  }

  async function expand(app) {
    if (expandedId === app.ID) {
      expandedId = ''
      return
    }
    expandedId = app.ID
    detail = detailsById.get(app.ID) || null
    if (!selectedIds.has(app.ID)) {
      const next = new Set(selectedIds)
      next.add(app.ID)
      selectedIds = next
    }
    notice = ''
    if (detail) {
      resetTicked()
      return
    }
    detailLoading = true
    try {
      if (!service?.AppDetails) throw new Error('the app details service is unavailable')
      detail = await service.AppDetails(app.ID)
      detailsById.set(app.ID, detail)
      resetTicked()
    } catch (cause) {
      notice = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      detailLoading = false
    }
  }

  function resetTicked() {
    ticked = new Set((detail?.Rows || []).filter((row) => row.Default).map((row) => row.Path))
  }

  function activeLabel(unix) {
    if (!unix) return ''
    const days = Math.floor((Date.now() / 1000 - unix) / 86400)
    if (days <= 0) return 'active today'
    return `active ${days} day${days === 1 ? '' : 's'} ago`
  }

  function toggleTick(path) {
    const next = new Set(ticked)
    if (next.has(path)) next.delete(path)
    else next.add(path)
    ticked = next
  }

  function headerState() {
    if (!detail) return 'off'
    const rows = detail.Rows.filter((row) => row.Tier !== 'speculative' && !row.NoAccess && !row.InUse)
    const on = rows.filter((row) => ticked.has(row.Path)).length
    if (on === 0) return 'off'
    return on === rows.length ? 'on' : 'mixed'
  }

  function uninstallRows() {
    if (!detail) return []
    return detail.Rows.filter((row) =>
      !row.NoAccess && !row.InUse && ['application', 'desktop entry', 'icon', 'autostart entry', 'systemd user unit'].includes(row.Label)
    )
  }

  function toggleHeader() {
    if (!detail) return
    const rows = uninstallRows()
    ticked = rows.length && rows.every((row) => ticked.has(row.Path)) ? new Set() : new Set(rows.map((row) => row.Path))
  }

  function cachesOnly() {
    if (!detail) return
    ticked = new Set(detail.Rows.filter((row) => row.Label === 'cache' && !row.NoAccess && !row.InUse).map((row) => row.Path))
  }

  $: onlyCaches = tickedRows.length > 0 && tickedRows.every((row) => row.Label === 'cache')
  $: pickedPaths = cachePicks.map((pick) => pick.path)
  $: pickedSize = cachePicks.reduce((sum, pick) => sum + pick.size, 0)
  $: cacheTotal = cacheSizes ? Object.values(cacheSizes).reduce((sum, size) => sum + size, 0) : 0

  function tickDataRows() {
    if (!detail) return
    const wanted = new Set(['config', 'cache', 'app data', 'logs', 'possible leftover'])
    const next = new Set(ticked)
    for (const row of detail.Rows) {
      if (wanted.has(row.Label) && !row.NoAccess && !row.InUse) next.add(row.Path)
    }
    ticked = next
  }

  function shortPath(path) {
    const home = detail?.Home || ''
    const shown = home && path.startsWith(home) ? `~${path.slice(home.length)}` : path
    return shown
  }

  function middleEllipsis(path, max = 64) {
    if (path.length <= max) return path
    return `${path.slice(0, 28)}…${path.slice(-32)}`
  }

  function rowSize(row) {
    if (row.Size > 0) return displaySize(row.Size)
    return row.Empty ? 'empty' : '?'
  }

  function clearSelection() {
    selectedIds = new Set()
    expandedId = ''
    ticked = new Set()
    cachePicks = []
    notice = ''
  }

  async function detailFor(id) {
    if (detailsById.has(id)) return detailsById.get(id)
    const loaded = await service.AppDetails(id)
    detailsById.set(id, loaded)
    return loaded
  }

  async function tickAppCache(app) {
    const loaded = await detailFor(app.ID)
    const cacheRows = loaded.Rows.filter((row) => row.Label === 'cache' && !row.InUse && !row.NoAccess)
    const already = cachePicks.some((pick) => pick.appId === app.ID)
    cachePicks = already
      ? cachePicks.filter((pick) => pick.appId !== app.ID)
      : [...cachePicks, ...cacheRows.map((row) => ({ appId: app.ID, path: row.Path, size: row.Size }))]
  }

  async function selectAllCaches() {
    if (!service?.AppDetails) return
    selectingCaches = true
    try {
      const picks = []
      for (const app of sortedApps) {
        const loaded = await detailFor(app.ID)
        for (const row of loaded.Rows) {
          if (row.Label === 'cache' && !row.InUse && !row.NoAccess) picks.push({ appId: app.ID, path: row.Path, size: row.Size })
        }
      }
      cachePicks = picks
    } catch (cause) {
      notice = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      selectingCaches = false
    }
  }

  async function requestRemoval() {
    if (expandedId && detail) {
      if (!tickedRows.length) return
      removalItems = tickedRows.map((row) => ({ path: row.Path, size: rowSize(row) }))
    } else {
      if (!cachePicks.length) return
      removalItems = cachePicks.map((pick) => ({ path: pick.path, size: displaySize(pick.size) }))
    }
    removalOpen = true
    removalRunning = false
    removalError = ''
  }

  async function confirmRemoval() {
    if (!tickedRows.length || removalRunning) return
    removalRunning = true
    removalError = ''
    const rows = expandedId && detail ? tickedRows : []
    const packages = [...new Set(rows.filter((row) => row.Kind === 'pacman' || row.Kind === 'flatpak').map((row) => row.Package))]
    const files = rows.length ? rows.filter((row) => row.Kind === 'file').map((row) => row.Path) : cachePicks.map((pick) => pick.path)
    try {
      if (packages.length) {
        const preview = await service.PreviewPackageRemoval(packages)
        await service.ExecutePackageRemoval(packages, preview.PlanHash)
      }
      if (files.length) {
        const preview = await service.PreviewLeftovers(files)
        await service.ExecuteLeftovers(files, preview.PlanHash)
      }
      await service.ForgetApp(expandedId)
      detailsById.delete(expandedId)
      removalOpen = false
      await load()
      if (expandedId) {
        detail = await service.AppDetails(expandedId)
        detailsById.set(expandedId, detail)
        resetTicked()
      }
    } catch (cause) {
      removalError = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      removalRunning = false
    }
  }

  async function load() {
    try {
      if (!service?.Applications) throw new Error('the applications service is unavailable')
      applications = (await service.Applications()) || []
      service.AppCacheSizes?.().then((sizes) => (cacheSizes = sizes)).catch(() => (cacheSizes = {}))
    } catch (cause) {
      error = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      loading = false
    }
  }

  onMount(load)
</script>

<section class="apps-screen" aria-label="apps screen" data-apps-screen>
  <header class="apps-toolbar">
    <div class="sort-labels" aria-label="sort applications">
      {#each sortOptions as option}
        <button
          type="button"
          class:active={sortBy === option.key}
          aria-label={`Sort by ${option.label}`}
          on:click={() => chooseSort(option.key)}
        >
          {option.label}{sortBy === option.key ? (sortDescending ? ' ↓' : ' ↑') : ''}
        </button>
      {/each}
    </div>
    <div class="search-field" role="search" aria-label="search apps">
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <circle cx="10.8" cy="10.8" r="6.8"></circle>
        <path d="m16 16 5 5"></path>
      </svg>
      <input aria-label="search apps" bind:value={searchQuery} placeholder="search apps" class="search-input" />
    </div>
  </header>

  <div class="apps-summary">
    <strong>installed apps</strong>
    <span>{sortedApps.length} apps · {displaySize(applications.reduce((total, app) => total + (app.Size || 0), 0))}{cacheSizes ? ` · ${displaySize(cacheTotal)} in caches` : ''}</span>
    <button type="button" class="select-caches" disabled={selectingCaches} on:click={selectAllCaches}>
      select all caches
      {#if selectingCaches}<span class="spinner" aria-hidden="true"></span>{/if}
    </button>
  </div>

  {#if error}
    <p class="apps-state" role="alert">{error}</p>
  {:else if loading}
    <p class="apps-state" role="status">reading installed applications…</p>
  {:else}
    <div class="app-list">
      {#each sortedApps as app (app.ID)}
        <article class="app-entry" class:selected={selectedIds.has(app.ID)} data-app-row={app.ID}>
          <div class="app-row">
            <button
              type="button"
              class="app-main"
              aria-expanded={expandedId === app.ID}
              aria-label={`${app.Name}, ${app.Source}`}
              on:click={() => expand(app)}
            >
              <span class="app-icon" aria-hidden="true">
                {#if app.Icon && app.Icon.startsWith('data:')}
                  <img src={app.Icon} alt="" />
                {:else}
                  <Icon name="icon-neutral" size={22} />
                {/if}
              </span>
              <span class="app-copy">
                <strong>{app.Name}</strong>
                <span>{[app.Version, app.Size ? displaySize(app.Size) : ''].filter(Boolean).join(' · ') || app.Source}</span>
              </span>
            </button>
            {#if cacheSizes === null}
              <span class="cache-pill busy" title="computing cache size"><span class="spinner" aria-hidden="true"></span></span>
            {:else if (cacheSizes[app.ID] || 0) > 1048576}
              <button type="button" class="cache-pill" title="tick only the cache rows of this app" on:click={() => tickAppCache(app)}>cache {displaySize(cacheSizes[app.ID])}</button>
            {/if}
            <input
              type="checkbox"
              class="app-checkbox"
              aria-label={`Select ${app.Name}`}
              checked={selectedIds.has(app.ID)}
              on:change={() => toggleSelected(app.ID)}
            />
          </div>

          {#if expandedId === app.ID}
            <div class="app-expanded" data-app-expanded>
              {#if detailLoading}
                <p class="expanded-state">reading application files…</p>
              {:else if detail}
                <header class="expanded-header">
                  <span class="expanded-icon" aria-hidden="true">
                    {#if app.Icon && app.Icon.startsWith('data:')}
                      <img src={app.Icon} alt="" />
                    {:else}
                      <Icon name="icon-neutral" size={22} />
                    {/if}
                  </span>
                  <span class="expanded-copy">
                    <strong>{detail.Name}</strong>
                    {#if headerParts.length}<span>{headerParts.join(' · ')}</span>{/if}
                  </span>
                  <span class="expanded-removes">
                    removes {displaySize(removesSize)}{moreSize > 0 ? ` · ${displaySize(moreSize)} more to review` : ''}
                  </span>
                  <button type="button" class="caches-only" on:click={cachesOnly}>caches only</button>
                  <button type="button" class="expanded-caret" aria-label="collapse" on:click={() => (expandedId = '')}>⌃</button>
                  <input
                    type="checkbox"
                    class="expanded-checkbox"
                    aria-label={`Select removable rows for ${detail.Name}`}
                    checked={headerState() === 'on'}
                    indeterminate={headerState() === 'mixed'}
                    on:change={toggleHeader}
                  />
                </header>

                <div class="leftover-scroll">
                  <p class="row-caption">ready to remove</p>
                  {#each detail.Rows.filter((row) => row.Tier !== 'speculative') as row (row.Path)}
                    <label class="leftover-row" data-leftover-row={row.Path}>
                      <input
                        type="checkbox"
                        checked={ticked.has(row.Path)}
                        disabled={row.NoAccess || Boolean(row.InUse)}
                        title={row.NoAccess ? 'no access' : row.InUse ? `in use by ${row.InUse}` : undefined}
                        on:change={() => toggleTick(row.Path)}
                      />
                      <span class="leftover-label">{row.Label}</span>
                      <code class="leftover-path" title={row.Path}>{middleEllipsis(shortPath(row.Path))}</code>
                      <span class="leftover-size">{rowSize(row)}</span>
                    </label>
                  {/each}
                  {#if detail.Rows.some((row) => row.Tier === 'speculative')}
                    <p class="row-caption">more to review</p>
                    {#each detail.Rows.filter((row) => row.Tier === 'speculative') as row (row.Path)}
                      <label class="leftover-row" data-leftover-row={row.Path}>
                        <input type="checkbox" checked={ticked.has(row.Path)} on:change={() => toggleTick(row.Path)} />
                        <span class="leftover-label">{row.Label}</span>
                        <code class="leftover-path" title={row.Path}>{middleEllipsis(shortPath(row.Path))}</code>
                        <span class="leftover-size">{rowSize(row)}</span>
                      </label>
                    {/each}
                  {/if}
                </div>

                <p class="expanded-note">permanent: files are removed, not trashed</p>
              {:else}
                <p class="expanded-state">{notice || 'no details'}</p>
              {/if}
            </div>
          {/if}
        </article>
      {/each}
      {#if !sortedApps.length}
        <p class="apps-state">no installed applications match this search.</p>
      {/if}
    </div>
  {/if}

  <footer class="apps-footer">
    <span class="mini-icons" aria-hidden="true">
      {#each selectedApps.slice(0, 5) as app (app.ID)}
        <span class="mini-app-icon">
          {#if app.Icon && app.Icon.startsWith('data:')}
            <img src={app.Icon} alt="" />
          {:else}
            <Icon name="icon-neutral" size={12} />
          {/if}
        </span>
      {/each}
    </span>
    <span class="apps-count">{selectedIds.size} apps · {displaySize(selectedSize)}</span>
    {#if notice}
      <span class="apps-notice" role="status">{notice}</span>
    {/if}
    {#if cachePicks.length && !(expandedId && detail)}
      <span class="cache-count">{cachePicks.length} caches · {displaySize(pickedSize)}</span>
    {/if}
    {#if expandedId && detail}
      <label class="also-data">
        <input type="checkbox" on:change={tickDataRows} />
        also remove data
      </label>
    {/if}
    <button type="button" class="clear-selection" on:click={clearSelection} disabled={!selectedIds.size && !cachePicks.length} title={selectedIds.size || cachePicks.length ? 'clear the selection' : 'nothing is selected'}>clear selection</button>
    {#if expandedId && tickedRows.length}
      <button type="button" class="remove-pill" on:click={requestRemoval} title="review the ticked rows">{onlyCaches ? `clean up · ${displaySize(removesSize)}` : `remove ${tickedRows.length}`}</button>
    {:else if cachePicks.length}
      <button type="button" class="remove-pill" on:click={requestRemoval} title="review the ticked caches">clean up · {displaySize(pickedSize)}</button>
    {:else}
      <button type="button" class="remove-pill" on:click={requestRemoval} disabled={!selectedIds.size} title={selectedIds.size ? 'review the selected packages' : 'nothing is selected'}>remove {selectedIds.size}</button>
    {/if}
  </footer>

  {#if removalOpen}
    <Confirm
      items={removalItems}
      totalSize={`${removalItems.length} items`}
      action={`remove ${removalItems.length}`}
      busy={removalRunning}
      error={removalError}
      onCancel={() => (removalOpen = false)}
      onConfirm={confirmRemoval}
    />
  {/if}
</section>

<style>
  .apps-screen {
    display: flex;
    flex-direction: column;
    gap: 12px;
    width: 100%;
    min-height: 100%;
    padding: 0 32px 96px;
    font-family: var(--font-ui);
  }

  .apps-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 20px;
    min-height: 44px;
  }

  .sort-labels {
    display: flex;
    align-items: center;
    gap: 20px;
  }

  .sort-labels button {
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 13px var(--font-ui);
    text-transform: lowercase;
  }

  .sort-labels button.active {
    color: var(--ink-text);
  }

  .sort-labels button:focus-visible {
    outline: 2px solid var(--screen-accent);
    outline-offset: 4px;
  }

  .search-field {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 220px;
    padding: 0 12px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-pill);
    background: var(--ink-card);
    color: var(--ink-text-dim);
  }

  .search-field svg {
    width: 14px;
    height: 14px;
    flex: 0 0 auto;
    fill: none;
    stroke: currentColor;
    stroke-linecap: round;
    stroke-width: 1.7;
  }

  .search-field input {
    width: 100%;
    padding: 9px 0;
    border: 0;
    outline: 0;
    background: transparent;
    color: var(--ink-text);
    font: 13px var(--font-ui);
  }

  .search-field input::placeholder {
    color: var(--ink-text-faint);
  }

  .apps-summary {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 24px;
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
  }

  .apps-summary strong {
    color: var(--ink-text);
    font: 500 12px var(--font-ui);
    text-transform: lowercase;
  }

  .app-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .app-entry {
    overflow: hidden;
    border: 1px solid transparent;
    border-radius: var(--radius-card);
    transition: background var(--motion-hover) var(--easing), border-color var(--motion-hover) var(--easing);
  }

  .app-entry.selected {
    border-color: var(--ink-hairline);
    background: var(--ink-card-raised);
  }

  .app-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 20px;
    align-items: center;
    gap: 16px;
    min-height: 70px;
    padding: 0 20px;
  }

  .app-main {
    display: grid;
    grid-template-columns: 40px minmax(0, 1fr);
    align-items: center;
    gap: 16px;
    min-height: 70px;
    padding: 0;
    border: 0;
    background: transparent;
    color: inherit;
    cursor: pointer;
    text-align: left;
  }

  .app-main:focus-visible {
    outline: 2px solid var(--screen-accent);
    outline-offset: -2px;
  }

  .app-icon {
    display: grid;
    place-items: center;
    width: 40px;
    height: 40px;
    overflow: hidden;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: var(--ink-card);
    color: var(--screen-accent);
  }

  .app-icon img {
    width: 32px;
    height: 32px;
    object-fit: contain;
  }

  .app-copy {
    display: grid;
    gap: 4px;
    min-width: 0;
  }

  .app-copy strong {
    overflow: hidden;
    color: var(--ink-text);
    font: 600 14px var(--font-ui);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .app-copy span {
    overflow: hidden;
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .cache-pill {
    flex: 0 0 auto;
    min-width: 74px;
    height: 28px;
    padding: 0 10px;
    border: 1px solid rgba(227, 145, 127, 0.3);
    border-radius: 10px;
    background: transparent;
    color: var(--screen-accent);
    font: 11px var(--font-num);
    text-transform: lowercase;
    white-space: nowrap;
  }

  .cache-pill.busy {
    display: inline-grid;
    place-items: center;
    border-color: var(--ink-hairline);
    color: var(--ink-text-faint);
  }

  .select-caches {
    margin-left: auto;
    height: 26px;
    padding: 0 10px;
    border: 0;
    border-radius: 8px;
    background: transparent;
    color: var(--screen-accent);
    cursor: pointer;
    font: 11px var(--font-ui);
    text-transform: lowercase;
  }

  .select-caches:hover {
    background: rgba(227, 145, 127, 0.12);
  }

  .cache-count {
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
  }

  .spinner {
    width: 10px;
    height: 10px;
    border: 2px solid currentColor;
    border-top-color: transparent;
    border-radius: 50%;
    animation: spin 700ms linear infinite;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }

  .app-checkbox {
    width: 20px;
    height: 20px;
    margin: 0;
    border-radius: 5px;
    accent-color: var(--pill-white);
    cursor: pointer;
  }

  .app-expanded {
    margin: 0 12px 12px;
    padding: 16px 24px;
    border-radius: 16px;
    background: rgba(255, 255, 255, 0.06);
    animation: expand 200ms var(--easing);
  }

  @keyframes expand {
    from {
      opacity: 0;
      transform: translateY(-4px);
    }
  }

  .expanded-state {
    margin: 0;
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
  }

  .expanded-header {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 48px;
  }

  .expanded-icon {
    display: grid;
    place-items: center;
    flex: 0 0 auto;
    width: 40px;
    height: 40px;
    overflow: hidden;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: var(--ink-card);
    color: var(--screen-accent);
  }

  .expanded-icon img {
    width: 32px;
    height: 32px;
    object-fit: contain;
  }

  .expanded-copy {
    display: grid;
    gap: 2px;
    min-width: 0;
  }

  .expanded-copy strong {
    color: var(--ink-text);
    font: 600 15px var(--font-ui);
  }

  .expanded-copy span {
    overflow: hidden;
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .expanded-removes {
    margin-left: auto;
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
    white-space: nowrap;
  }

  .caches-only {
    height: 26px;
    padding: 0 10px;
    border: 1px solid rgba(227, 145, 127, 0.35);
    border-radius: 8px;
    background: transparent;
    color: var(--screen-accent);
    cursor: pointer;
    font: 11px var(--font-ui);
    text-transform: lowercase;
  }

  .caches-only:hover {
    background: rgba(227, 145, 127, 0.12);
  }

  .expanded-caret {
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    border: 0;
    border-radius: 6px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 14px var(--font-ui);
  }

  .expanded-caret:hover {
    background: rgba(255, 255, 255, 0.08);
    color: var(--ink-text);
  }

  .expanded-checkbox {
    width: 20px;
    height: 20px;
    margin: 0;
    accent-color: var(--screen-accent);
    cursor: pointer;
  }

  .leftover-scroll {
    max-height: 432px;
    margin-top: 12px;
    padding-right: 16px;
    overflow-y: auto;
  }

  .row-caption {
    margin: 8px 0 4px;
    color: var(--ink-text);
    font: 600 14px var(--font-ui);
    text-transform: lowercase;
  }

  .leftover-row {
    display: grid;
    grid-template-columns: 16px 160px minmax(0, 1fr) 96px;
    align-items: center;
    gap: 12px;
    height: 36px;
    border-top: 1px solid var(--ink-hairline);
    cursor: pointer;
  }

  .leftover-row input {
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--screen-accent);
    cursor: pointer;
  }

  .leftover-row input:disabled {
    cursor: not-allowed;
    opacity: 0.5;
  }

  .leftover-label {
    color: var(--ink-text);
    font: 600 13px var(--font-ui);
    text-transform: lowercase;
  }

  .leftover-path {
    overflow: hidden;
    color: var(--ink-text-dim);
    font: 12px var(--font-num);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .leftover-size {
    color: var(--ink-text);
    font: 11px var(--font-num);
    text-align: right;
  }

  .expanded-note {
    margin: 12px 0 0;
    color: var(--ink-text-faint);
    font: 11px var(--font-ui);
  }

  .also-data {
    display: flex;
    align-items: center;
    gap: 7px;
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
    cursor: pointer;
  }

  .also-data input {
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--screen-accent);
  }

  .apps-footer {
    position: sticky;
    bottom: 0;
    display: flex;
    align-items: center;
    gap: 16px;
    min-height: 64px;
    margin-top: 12px;
    padding: 12px 20px;
    border: 1px solid var(--ink-hairline);
    border-radius: 16px;
    background: rgba(20, 12, 13, 0.92);
    backdrop-filter: blur(18px);
  }

  .mini-icons {
    display: flex;
    align-items: center;
  }

  .mini-app-icon {
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    margin-left: -6px;
    overflow: hidden;
    border: 1px solid var(--ink-hairline);
    border-radius: 7px;
    background: var(--ink-card);
    color: var(--screen-accent);
  }

  .mini-app-icon:first-child {
    margin-left: 0;
  }

  .mini-app-icon img {
    width: 18px;
    height: 18px;
    object-fit: contain;
  }

  .apps-count {
    color: var(--ink-text);
    font: 11px var(--font-num);
  }

  .apps-notice {
    color: var(--screen-accent);
    font: 11px var(--font-ui);
    text-transform: lowercase;
  }

  .clear-selection,
  .remove-pill {
    border-radius: var(--radius-pill);
    cursor: pointer;
    text-transform: lowercase;
  }

  .clear-selection {
    padding: 8px 12px;
    border: 1px solid var(--ink-hairline);
    background: transparent;
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
  }

  .remove-pill {
    min-width: 96px;
    padding: 9px 18px;
    border: 0;
    background: var(--pill-white);
    color: var(--pill-text);
    font: 600 12px var(--font-ui);
  }

  .clear-selection:disabled,
  .remove-pill:disabled {
    cursor: default;
    opacity: 0.45;
  }

  .apps-state {
    padding: 20px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-card);
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
    text-transform: lowercase;
  }
</style>
