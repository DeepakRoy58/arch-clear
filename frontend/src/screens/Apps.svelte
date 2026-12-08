<script>
  import { onMount } from 'svelte'
  import { displaySize } from '../displaySize'
  import Icon from '../icons/Icon.svelte'
  import Confirm from '../parts/Confirm.svelte'

  export let service

  const sortOptions = [
    { key: 'name', label: 'name' },
    { key: 'size', label: 'app size' },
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
  let checkedRows = new Set()
  let alsoData = false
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
    else order = left.Name.localeCompare(right.Name)
    return sortDescending ? -order : order
  })
  $: selectedApps = applications.filter((app) => selectedIds.has(app.ID))
  $: selectedSize = selectedApps.reduce((total, app) => total + (app.Size || 0), 0)
  $: uninstallable = selectedApps.filter((app) => app.Package && app.Source === 'pacman')
  $: removalItems = (removalPreview?.Packages || []).map((pkg) => ({ path: pkg.Name, size: displaySize(pkg.Size) }))

  function chooseSort(key) {
    if (sortBy === key) sortDescending = !sortDescending
    else {
      sortBy = key
      sortDescending = false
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

  function expand(app) {
    expandedId = expandedId === app.ID ? '' : app.ID
    if (!selectedIds.has(app.ID)) {
      const next = new Set(selectedIds)
      next.add(app.ID)
      selectedIds = next
    }
    notice = ''
  }

  function clearSelection() {
    selectedIds = new Set()
    expandedId = ''
    checkedRows = new Set()
    notice = ''
  }

  function removalRows(app) {
    const rows = []
    if (app.DesktopFile) {
      rows.push({ key: 'desktop', label: 'desktop entry', path: app.DesktopFile, size: 'file' })
    }
    if (app.Package) {
      rows.push({ key: 'package', label: 'package files', path: app.Package, size: displaySize(app.Size || 0) })
    }
    if (alsoData && app.Package) {
      rows.push({ key: 'data', label: 'application data', path: `${app.Package} data`, size: 'varies' })
    }
    return rows
  }

  function rowKey(app, row) {
    return `${app.ID}:${row.key}`
  }

  function rowChecked(app, row) {
    return checkedRows.has(rowKey(app, row))
  }

  function toggleRow(app, row) {
    const key = rowKey(app, row)
    const next = new Set(checkedRows)
    if (next.has(key)) next.delete(key)
    else next.add(key)
    checkedRows = next
  }

  async function requestRemoval() {
    if (!selectedIds.size) return
    const names = [...new Set(uninstallable.map((app) => app.Package))]
    if (!names.length) {
      notice = 'no pacman package is attached to this selection'
      return
    }
    removalOpen = true
    removalBusy = true
    removalRunning = false
    removalError = ''
    removalPreview = null
    notice = selectedIds.size > names.length ? `${selectedIds.size - names.length} apps have no pacman package` : ''
    try {
      if (!service?.PreviewPackageRemoval) throw new Error('the package removal service is unavailable')
      removalPreview = await service.PreviewPackageRemoval(names)
    } catch (cause) {
      removalError = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      removalBusy = false
    }
  }

  async function confirmRemoval() {
    if (!removalPreview || removalRunning) return
    removalRunning = true
    removalError = ''
    const names = removalPreview.Packages.map((pkg) => pkg.Name)
    const count = names.length
    try {
      const result = await service.ExecutePackageRemoval(names, removalPreview.PlanHash)
      if (result.PlanHash !== removalPreview.PlanHash) throw new Error('the package selection changed, review it again')
      if (!result.Finished) throw new Error('package removal did not finish')
      const skipped = result.Steps?.[0]?.Status === 'skipped'
      removalOpen = false
      removalPreview = null
      clearSelection()
      await load()
      notice = skipped ? 'demo mode, nothing is removed' : `removed ${count} ${count === 1 ? 'package' : 'packages'}`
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
    <span>{sortedApps.length} apps · {displaySize(applications.reduce((total, app) => total + (app.Size || 0), 0))}</span>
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
                <span>{app.Version || 'version unknown'} · {app.Size ? displaySize(app.Size) : 'size unavailable'}</span>
              </span>
            </button>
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
              <p class="removes-line">
                removes {app.Size ? displaySize(app.Size) : 'unknown'} · {Math.max(0, removalRows(app).length - 1)} more to review
              </p>
              <p class="ready-line">ready to remove</p>
              {#each removalRows(app) as row (row.key)}
                <label class="removal-row" data-removal-row={row.key}>
                  <input
                    type="checkbox"
                    checked={rowChecked(app, row)}
                    on:change={() => toggleRow(app, row)}
                  />
                  <span class="removal-label">{row.label}</span>
                  <code>{row.path}</code>
                  <span class="removal-size">{row.size}</span>
                </label>
              {/each}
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
    <label class="also-data">
      <input type="checkbox" bind:checked={alsoData} />
      also remove data
    </label>
    <button type="button" class="clear-selection" on:click={clearSelection} disabled={!selectedIds.size}>clear selection</button>
    <button type="button" class="remove-pill" on:click={requestRemoval} disabled={!selectedIds.size}>remove {selectedIds.size}</button>
  </footer>

  {#if removalOpen}
    <Confirm
      items={removalItems}
      totalSize={displaySize(removalPreview?.TotalSize || 0)}
      action={`remove ${removalPreview?.Packages.length || 0} packages`}
      busy={removalBusy || removalRunning}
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
    padding: 14px 16px;
    border: 1px solid var(--ink-hairline);
    border-radius: 12px;
    background: rgba(255, 255, 255, 0.05);
  }

  .removes-line {
    margin: 0 0 10px;
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
  }

  .ready-line {
    margin: 0 0 6px;
    color: var(--ink-text);
    font: 500 11px var(--font-ui);
    text-transform: lowercase;
  }

  .removal-row {
    display: grid;
    grid-template-columns: 18px 128px minmax(0, 1fr) auto;
    align-items: center;
    gap: 12px;
    min-height: 34px;
    border-top: 1px solid var(--ink-hairline);
    cursor: pointer;
  }

  .removal-row input {
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--pill-white);
  }

  .removal-label {
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
  }

  .removal-row code {
    overflow: hidden;
    color: var(--ink-text);
    font: 11px var(--font-num);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .removal-size {
    color: var(--ink-text-dim);
    font: 10px var(--font-num);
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

  .also-data {
    display: flex;
    align-items: center;
    gap: 7px;
    margin-left: auto;
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
    cursor: pointer;
  }

  .also-data input {
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--pill-white);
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
