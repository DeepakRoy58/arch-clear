<script>
  import { onMount } from 'svelte'
  import { displaySize } from '../displaySize'
  import Icon from '../icons/Icon.svelte'
  import Confirm from '../parts/Confirm.svelte'

  export let service

  const filters = [
    { key: 'all', label: 'all packages' },
    { key: 'updates', label: 'updates' },
    { key: 'orphans', label: 'orphans' }
  ]

  let packages = []
  let loading = true
  let error = ''
  let filter = 'all'
  let search = ''
  let selectedId = ''
  let preview = null
  let previewError = ''
  let previewTimer = null
  let previewKey = ''
  let confirmOpen = false
  let confirmBusy = false
  let health = null
  let lockReason = ''
  let notice = ''
  let acked = false
  let markChip = ''
  let missingName = ''

  function selectByName(name) {
    const clean = String(name).replace(/[<>=].*$/, '').trim()
    if (!clean) return
    if (packages.some((pkg) => pkg.Name === clean)) {
      selectedId = clean
      missingName = ''
    } else {
      missingName = clean
    }
  }

  async function markReason() {
    if (!selectedPackage || !service?.MarkPackage) return
    const asDependency = selectedPackage.InstallReason === 'explicit'
    markChip = ''
    try {
      await service.MarkPackage(selectedPackage.Name, asDependency)
      packages = packages.map((pkg) => pkg.Name === selectedPackage.Name
        ? { ...pkg, InstallReason: asDependency ? 'dependency' : 'explicit' }
        : pkg)
      markChip = 'done'
    } catch (cause) {
      markChip = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    }
  }
  let sortKey = 'name'
  let sortDir = 1
  let fileCounts = {}
  let fileTimer = null
  const ROW_HEIGHT = 52
  let listElement
  let scrollTop = 0
  let viewportHeight = 600

  $: windowStart = Math.max(0, Math.floor(scrollTop / ROW_HEIGHT) - 4)
  $: windowCount = Math.ceil(viewportHeight / ROW_HEIGHT) + 9
  $: windowEnd = Math.min(sortedPackages.length, windowStart + windowCount)
  $: windowRows = sortedPackages.slice(windowStart, windowEnd)

  function loadFileCount(name) {
    if (!name || fileCounts[name] !== undefined || !service?.PackageFiles) return
    if (fileTimer) clearTimeout(fileTimer)
    fileTimer = setTimeout(async () => {
      try {
        fileCounts = { ...fileCounts, [name]: await service.PackageFiles(name) }
      } catch {
        fileCounts = { ...fileCounts, [name]: -1 }
      }
    }, 200)
  }

  const protectedNames = new Set(['base', 'linux', 'linux-lts', 'pacman', 'glibc', 'systemd', 'filesystem', 'coreutils', 'bash', 'polkit'])

  $: orphanNames = packages.filter((pkg) => pkg.Orphan).map((pkg) => pkg.Name)
  $: previewNames = filter === 'orphans' ? orphanNames : selectedPackage ? [selectedPackage.Name] : []
  $: schedulePreview(previewNames.join('|'))
  $: protectedPackage = selectedPackage ? isProtected(selectedPackage) : false
  $: removeDisabled = protectedPackage || Boolean(lockReason) || !previewNames.length

  function isProtected(pkg) {
    return protectedNames.has(pkg.Name) || pkg.Name.startsWith('linux')
  }

  function schedulePreview(key) {
    if (key === previewKey) return
    previewKey = key
    if (previewTimer) clearTimeout(previewTimer)
    if (!key) {
      preview = null
      return
    }
    previewTimer = setTimeout(loadPreview, 300)
  }

  async function loadPreview() {
    previewError = ''
    notice = ''
    const names = previewNames
    if (!names.length) return
    try {
      preview = await service.PreviewPackageRemoval(names)
    } catch (cause) {
      preview = null
      previewError = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    }
  }

  function openConfirm() {
    if (removeDisabled) return
    acked = false
    confirmOpen = true
  }

  async function runRemoval() {
    if (!preview || !acked || confirmBusy) return
    confirmBusy = true
    const names = preview.Packages.map((pkg) => pkg.Name)
    try {
      const result = await service.ExecutePackageRemoval(names, preview.PlanHash)
      if (!result.Finished) throw new Error('removal did not finish')
      confirmOpen = false
      preview = null
      previewKey = ''
      selectedId = ''
      await loadPackages()
    } catch (cause) {
      previewError = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      confirmBusy = false
    }
  }

  function warningLines() {
    if (!preview) return []
    const lines = []
    const removed = new Set(preview.Packages.map((pkg) => pkg.Name))
    let explicit = 0
    for (const pkg of packages) {
      if (removed.has(pkg.Name)) continue
      if (pkg.InstallReason !== 'explicit') continue
      if (pkg.RequiredBy?.some((name) => removed.has(name))) explicit += 1
    }
    if (explicit) lines.push(`needed by ${explicit} explicit packages`)
    if (preview.Packages.some((pkg) => packages.find((item) => item.Name === pkg.Name)?.Group?.includes('base-devel'))) lines.push('member of base-devel')
    return lines
  }

  async function loadHealth() {
    try {
      health = await service.HealthReport()
    } catch {
      health = null
    }
    lockReason = ''
    if (health) {
      if (health.PolkitAgent !== 'running') lockReason = 'no polkit agent is running'
      else if (health.Pkexec !== 'found') lockReason = 'pkexec is missing'
      else if (health.PacmanLock !== 'free') lockReason = 'pacman is busy'
    }
  }

  $: sortedPackages = sortRows(filteredPackages, sortKey, sortDir)
  $: whyChain = selectedPackage ? whyInstalled(selectedPackage, packages) : { chain: [], note: '' }
  $: loadFileCount(selectedPackage?.Name || '')

  $: filteredPackages = packages.filter((pkg) => {
    const matchesFilter =
      filter === 'all' ||
      (filter === 'updates' && pkg.UpdateAvailable) ||
      (filter === 'orphans' && pkg.Orphan)
    const query = search.trim().toLowerCase()
    return matchesFilter && (!query || `${pkg.Name} ${pkg.Description}`.toLowerCase().includes(query))
  })
  $: selectedPackage = filteredPackages.find((pkg) => pkg.Name === selectedId) || filteredPackages[0] || null
  $: filterCount = (key) => key === 'all'
    ? packages.length
    : packages.filter((pkg) => key === 'updates' ? pkg.UpdateAvailable : pkg.Orphan).length

  async function loadPackages() {
    loading = true
    error = ''
    try {
      if (!service?.Packages) throw new Error('The pacman package database is unavailable.')
      packages = await service.Packages()
      await loadHealth()
      selectedId = packages[0]?.Name || ''
    } catch (cause) {
      error = cause instanceof Error ? cause.message : String(cause)
    } finally {
      loading = false
    }
  }

  function sortRows(list, sortKey, sortDir) {
    const sorted = [...list]
    sorted.sort((left, right) => {
      let order = 0
      if (sortKey === 'size') order = left.Size - right.Size
      else if (sortKey === 'needed') order = (left.RequiredBy?.length || 0) - (right.RequiredBy?.length || 0)
      else order = left.Name.localeCompare(right.Name)
      return order * sortDir
    })
    return sorted
  }

  function setSort(key) {
    if (sortKey === key) sortDir = -sortDir
    else {
      sortKey = key
      sortDir = key === 'name' ? 1 : -1
    }
  }

  function whyInstalled(target, list) {
    const byName = new Map(list.map((pkg) => [pkg.Name, pkg]))
    if (target.InstallReason === 'explicit') return { chain: [target.Name], note: 'installed by you' }
    const queue = [{ name: target.Name, path: [target.Name] }]
    const seen = new Set([target.Name])
    while (queue.length) {
      const current = queue.shift()
      const pkg = byName.get(current.name)
      for (const parent of pkg?.RequiredBy || []) {
        const next = byName.get(parent)
        if (!next || seen.has(parent)) continue
        const path = [...current.path, parent]
        if (next.InstallReason === 'explicit') return { chain: path, note: '' }
        seen.add(parent)
        queue.push({ name: parent, path })
      }
    }
    return { chain: [target.Name], note: 'nothing needs it' }
  }

  onMount(loadPackages)
</script>

<section class="packages-screen" aria-label="package inventory" data-packages-screen>
  <header class="packages-toolbar">
    <div class="package-filters" role="group" aria-label="package filters">
      {#each filters as option (option.key)}
        <button
          type="button"
          class:active={filter === option.key}
          aria-pressed={filter === option.key}
          aria-label={option.label}
          on:click={() => (filter = option.key)}
        >{option.label}<span>{filterCount(option.key)}</span></button>
      {/each}
      {#if filter === 'orphans' && orphanNames.length}
        <button type="button" class="remove-orphans" disabled={Boolean(lockReason)} title={lockReason || 'remove every orphan package'} on:click={openConfirm}>remove all orphans · {orphanNames.length}</button>
      {/if}
    </div>

    <div class="package-search">
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <circle cx="10.8" cy="10.8" r="6.8"></circle>
        <path d="m16 16 5 5"></path>
      </svg>
      <input aria-label="Search packages" bind:value={search} placeholder="name or description">
    </div>
  </header>

  {#if error}
    <p class="package-empty" role="alert">{error}</p>
  {:else if loading}
    <p class="package-empty" role="status">Reading the pacman package database…</p>
  {:else}
  <div class="packages-layout" data-packages-layout>
    <aside class="package-list" aria-label="packages">
      <header class="package-list-heading">
        <span>{filteredPackages.length} packages</span>
        <span class="sort-headers" data-sort-headers>
          {#each [{ key: 'name', label: 'name' }, { key: 'size', label: 'size' }, { key: 'needed', label: 'needed by' }] as column (column.key)}
            <button type="button" class:active={sortKey === column.key} on:click={() => setSort(column.key)}>
              {column.label}{sortKey === column.key ? (sortDir === 1 ? ' ↑' : ' ↓') : ''}
            </button>
          {/each}
        </span>
      </header>
      <div class="package-list-rows" bind:this={listElement} on:scroll={(event) => (scrollTop = event.currentTarget.scrollTop)}>
        <div class="package-spacer" style={`height: ${sortedPackages.length * ROW_HEIGHT}px`}>
        <div class="package-window" style={`transform: translateY(${windowStart * ROW_HEIGHT}px);`}>
        {#each windowRows as pkg (pkg.Name)}
          <button
            type="button"
            class="package-row"
            class:selected={selectedPackage?.Name === pkg.Name}
            aria-pressed={selectedPackage?.Name === pkg.Name}
            data-package-row={pkg.Name}
            on:click={() => (selectedId = pkg.Name)}
          >
            <span class="package-icon" aria-hidden="true">
              <Icon name={pkg.Icon || 'package'} />
            </span>
            <span class="package-name">
              <strong>{pkg.Name}</strong>
              <small>{pkg.InstallReason || 'not reported'}</small>
            </span>
            <span class="package-needed" data-needed-by>needed by {pkg.RequiredBy?.length || 0}</span>
            <span class="package-row-size">{displaySize(pkg.Size)}</span>
            {#if pkg.UpdateAvailable}
              <span class="package-state update">update</span>
            {:else if pkg.Orphan}
              <span class="package-state orphan">orphan</span>
            {/if}
          </button>
        {/each}
        </div>
        </div>
        {#if !filteredPackages.length}
          <p class="package-empty">No packages match this filter.</p>
        {/if}
      </div>
    </aside>

    {#if selectedPackage}
      <section class="package-detail" aria-label="package details" data-package-detail>
        <header class="package-detail-heading">
          <div class="detail-top">
            <span class="package-repository">{selectedPackage.Group || 'no package group'} · pacman</span>
            <span class="detail-actions">
              <button type="button" class="mark-button" on:click={markReason}>{selectedPackage.InstallReason === 'explicit' ? 'mark as dependency' : 'mark as explicit'}</button>
              {#if markChip}<span class="mark-chip">{markChip}</span>{/if}
              <button type="button" class="remove-button" disabled={removeDisabled} title={protectedPackage ? 'protected, cannot be removed' : lockReason || 'remove this package'} on:click={openConfirm}>remove</button>
            </span>
          </div>
          {#if protectedPackage}<p class="protected-note">protected, cannot be removed</p>{:else if lockReason}<p class="protected-note">{lockReason}</p>{/if}
          <h2><button type="button" class="title-name" on:click={() => selectByName(selectedPackage.Name)}>{selectedPackage.Name}</button></h2>
          {#if missingName}
            <p class="missing-note" role="status">{missingName} is not installed</p>
          {/if}
          <p>{selectedPackage.Description || 'No package description is provided by the local database.'}</p>
        </header>

        <div class="package-facts">
          <div><span>installed version</span><strong>{selectedPackage.Version}</strong></div>
          <div><span>installed size</span><strong>{displaySize(selectedPackage.Size)}</strong></div>
          <div><span>files</span><strong>{fileCounts[selectedPackage.Name] === undefined ? '…' : fileCounts[selectedPackage.Name] < 0 ? 'no access' : fileCounts[selectedPackage.Name]}</strong></div>
          <div><span>install reason</span><strong>{selectedPackage.InstallReason || 'not reported'}</strong></div>
          <div><span>state</span><strong>{selectedPackage.UpdateAvailable ? `update to ${selectedPackage.UpdateVersion}` : selectedPackage.Orphan ? 'unrequired dependency' : 'installed'}</strong></div>
        </div>

        <section class="package-dependencies" aria-label="dependencies">
          <header>
            <h3>dependencies</h3>
            <span>{selectedPackage.Dependencies.length} listed</span>
          </header>
          {#if selectedPackage.Dependencies.length}
            <div class="dependency-list">
              {#each selectedPackage.Dependencies as dependency (dependency)}
                <button type="button" class="dependency-chip" on:click={() => selectByName(dependency)}>{dependency}</button>
              {/each}
            </div>
          {:else}
            <p class="package-empty">No dependencies listed.</p>
          {/if}
        </section>

        {#if selectedPackage.RequiredBy?.length}
          <section class="package-dependencies" aria-label="required by">
            <header><h3>required by</h3><span>{selectedPackage.RequiredBy.length} packages</span></header>
            <div class="dependency-list">
              {#each selectedPackage.RequiredBy as required (required)}
                <button type="button" class="dependency-chip" on:click={() => selectByName(required)}>{required}</button>
              {/each}
            </div>
          </section>
        {/if}

        <section class="package-dependencies" aria-label="why installed" data-why>
          <header><h3>why is this installed</h3>{#if whyChain.note}<span>{whyChain.note}</span>{/if}</header>
          <div class="dependency-list">
            {#each whyChain.chain as name, index (name)}
              <button type="button" class="dependency-chip" on:click={() => selectByName(name)}>{name}</button>
              {#if index < whyChain.chain.length - 1}<span class="why-arrow" aria-hidden="true">←</span>{/if}
            {/each}
          </div>
        </section>

        <section class="removal-preview" aria-label="removal preview" data-removal-preview>
          <header>
            <h3>removal preview</h3>
            {#if preview}<span class="frees">frees {displaySize(preview.TotalSize)}</span>{/if}
          </header>
          {#if previewError}
            <p class="preview-warning" role="alert">{previewError}</p>
          {:else if preview}
            <div class="preview-rows">
              {#each preview.Packages as pkg (pkg.Name)}
                <button type="button" class="preview-row" data-preview-row on:click={() => selectByName(pkg.Name)}><span>{pkg.Name}</span><code>{pkg.Kind === 'flatpak' || pkg.Size ? displaySize(pkg.Size) : 'package'}</code></button>
              {/each}
            </div>
            {#each warningLines() as line}
              <p class="preview-warning" data-preview-warning>{line}</p>
            {/each}
          {:else}
            <p class="package-empty">measuring the removal…</p>
          {/if}
          {#if notice}<p class="preview-warning">{notice}</p>{/if}
        </section>

        <footer class="package-readonly-note">
          <span>{packages.length} installed packages</span>
          <span>removal goes through pkexec after confirmation</span>
        </footer>
      </section>
    {:else}
      <section class="package-detail package-empty-detail" data-package-detail>
        <p class="package-empty">Choose a package or change the search.</p>
      </section>
    {/if}
  </div>
  {/if}

  {#if confirmOpen}
    <Confirm
      items={(preview?.Packages || []).map((pkg) => ({ path: pkg.Name, size: pkg.Size ? displaySize(pkg.Size) : 'package' }))}
      totalSize={displaySize(preview?.TotalSize || 0)}
      action={`remove ${preview?.Packages.length || 0}`}
      busy={confirmBusy}
      error={previewError}
      requireAck
      acked={acked}
      onAck={(value) => (acked = value)}
      onCancel={() => (confirmOpen = false)}
      onConfirm={runRemoval}
    />
  {/if}
</section>

<style>
  .packages-screen {
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-height: 100%;
    padding-top: 8px;
  }

  .packages-toolbar,
  .package-filters,
  .package-search,
  .package-list-heading,
  .package-row,
  .package-facts,
  .package-dependencies > header,
  .package-readonly-note {
    display: flex;
    align-items: center;
  }

  .packages-toolbar,
  .package-list-heading,
  .package-dependencies > header,
  .package-readonly-note {
    justify-content: space-between;
  }

  .packages-toolbar {
    min-height: 40px;
    gap: 16px;
  }

  .package-filters {
    gap: 4px;
    padding: 4px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-pill);
    background: var(--ink-card);
  }

  .package-filters button {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    min-height: 30px;
    padding: 0 12px;
    border: 0;
    border-radius: var(--radius-pill);
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 10px var(--font-ui);
    text-transform: lowercase;
  }

  .package-filters button.active {
    background: var(--ink-card-raised);
    color: var(--ink-text);
  }

  .package-filters button span {
    color: var(--screen-accent);
  }

  .package-search {
    gap: 8px;
    width: min(320px, 42%);
    min-height: 34px;
    padding: 0 12px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-pill);
    background: var(--ink-card);
    color: var(--ink-text-dim);
  }

  .package-search svg {
    width: 14px;
    height: 14px;
    flex: 0 0 auto;
    fill: none;
    stroke: currentColor;
    stroke-linecap: round;
    stroke-width: 1.7;
  }

  .package-search input {
    width: 100%;
    border: 0;
    outline: 0;
    background: transparent;
    color: var(--ink-text);
    font: var(--font-ui);
  }

  .package-search input::placeholder {
    color: var(--ink-text-faint);
    font: var(--font-ui);
  }

  .packages-layout {
    display: grid;
    flex: 1 1 auto;
    grid-template-columns: minmax(360px, 0.9fr) minmax(0, 1.1fr);
    gap: 12px;
    min-height: 0;
  }

  .package-list,
  .package-detail {
    min-width: 0;
    overflow: hidden;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-card);
    background: var(--ink-card);
  }

  .package-list {
    display: flex;
    flex-direction: column;
    padding: 12px;
  }

  .package-list-heading {
    min-height: 30px;
    padding: 0 8px;
    color: var(--ink-text-faint);
    font: 9px var(--font-ui);
  }

  .package-list-rows {
    display: grid;
    align-content: start;
    gap: 4px;
    padding-right: 16px;
    overflow-y: auto;
  }

  .package-row {
    position: relative;
    gap: 10px;
    min-height: 44px;
    padding: 8px;
    border: 1px solid transparent;
    border-radius: var(--radius-row-hover);
    background: transparent;
    color: var(--ink-text);
    cursor: pointer;
    text-align: left;
  }

  .package-row:hover,
  .package-row.selected {
    border-color: var(--ink-hairline);
    background: var(--ink-card-raised);
  }

  .package-icon {
    flex: 0 0 auto;
    width: 20px;
    height: 20px;
    margin-right: 8px;
    vertical-align: middle;
  }

  .package-name {
    display: grid;
    flex: 1;
    gap: 2px;
    min-width: 0;
  }

  .package-name strong,
  .sort-headers {
    display: inline-flex;
    gap: 10px;
  }

  .sort-headers button {
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--ink-text-faint);
    cursor: pointer;
    font: 10px var(--font-ui);
    text-transform: lowercase;
  }

  .sort-headers button.active {
    color: var(--ink-text);
  }

  .package-needed {
    flex: 0 0 auto;
    color: var(--ink-text-faint);
    font: 10px var(--font-num);
    white-space: nowrap;
  }

  .why-arrow {
    color: var(--ink-text-faint);
    font: 11px var(--font-num);
  }

  .package-row-size {
    overflow: hidden;
    color: var(--ink-text);
    font: 10px var(--font-ui);
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .package-name small {
    color: var(--ink-text-dim);
    font: 9px var(--font-ui);
  }

  .sort-headers {
    display: inline-flex;
    gap: 10px;
  }

  .sort-headers button {
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--ink-text-faint);
    cursor: pointer;
    font: 10px var(--font-ui);
    text-transform: lowercase;
  }

  .sort-headers button.active {
    color: var(--ink-text);
  }

  .package-needed {
    flex: 0 0 auto;
    color: var(--ink-text-faint);
    font: 10px var(--font-num);
    white-space: nowrap;
  }

  .why-arrow {
    color: var(--ink-text-faint);
    font: 11px var(--font-num);
  }

  .package-row-size {
    color: var(--ink-text-dim);
    font-size: 9px;
    font-weight: 400;
  }

  .package-state {
    padding: 4px 8px;
    border-radius: var(--radius-pill);
    font: 8px var(--font-ui);
    text-transform: lowercase;
  }

  .package-state.update {
    background: color-mix(in srgb, var(--screen-accent) 18%, transparent);
    color: var(--screen-accent);
  }

  .package-state.orphan {
    background: var(--ink-card-raised);
    color: var(--ink-text-dim);
  }

  .package-detail {
    display: flex;
    flex-direction: column;
    gap: 20px;
    padding: 24px;
  }

  .package-detail-heading {
    display: grid;
    gap: 8px;
  }

  .package-repository {
    color: var(--screen-accent);
    font: 10px var(--font-ui);
    text-transform: lowercase;
  }

  .package-detail-heading h2 {
    overflow: hidden;
    margin: 0;
    color: var(--ink-text);
    font-size: 22px;
    font-weight: 500;
    text-overflow: ellipsis;
  }

  .package-detail-heading p {
    margin: 0;
    color: var(--ink-text-dim);
    font-size: 12px;
    line-height: 1.5;
  }

  .package-facts {
    flex-wrap: wrap;
    gap: 16px 24px;
    padding: 16px 0;
    border-top: 1px solid var(--ink-hairline);
    border-bottom: 1px solid var(--ink-hairline);
  }

  .package-facts > div {
    display: grid;
    flex: 1 1 130px;
    gap: 8px;
  }

  .package-facts span,
  .package-dependencies > header span,
  .package-readonly-note {
    color: var(--ink-text-dim);
    font: 9px var(--font-ui);
  }

  .package-facts strong {
    color: var(--ink-text);
    font: 11px var(--font-ui);
    font-weight: 400;
  }

  .package-dependencies {
    display: grid;
    gap: 12px;
  }

  .package-dependencies h3 {
    margin: 0;
    color: var(--ink-text);
    font: 11px var(--font-ui);
    font-weight: 500;
  }

  .dependency-list {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .dependency-chip {
    padding: 8px 12px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-pill);
    background: var(--ink-card-raised);
    color: var(--ink-text-dim);
    font: 9px var(--font-ui);
  }

  .package-readonly-note {
    gap: 12px;
    margin-top: auto;
    padding-top: 12px;
    border-top: 1px solid var(--ink-hairline);
  }

  .detail-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .detail-actions {
    display: inline-flex;
    align-items: center;
    gap: 8px;
  }

  .mark-button {
    height: 30px;
    padding: 0 12px;
    border: 1px solid var(--ink-hairline);
    border-radius: 999px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 11px var(--font-ui);
    text-transform: lowercase;
  }

  .mark-button:hover {
    color: var(--ink-text);
  }

  .mark-chip {
    color: var(--ok);
    font: 10px var(--font-ui);
  }

  .remove-button,
  .remove-orphans {
    flex: 0 0 auto;
    height: 36px;
    padding: 0 16px;
    border: 1px solid var(--tier-risk);
    border-radius: 18px;
    background: transparent;
    color: var(--tier-risk);
    cursor: pointer;
    font: 12px var(--font-ui);
    text-transform: lowercase;
  }

  .remove-button:hover:not(:disabled),
  .remove-orphans:hover:not(:disabled) {
    background: var(--tier-risk);
    color: var(--pill-text);
  }

  .remove-button:disabled,
  .remove-orphans:disabled {
    cursor: default;
    opacity: 0.5;
  }

  .remove-orphans {
    margin-left: 8px;
  }

  .protected-note {
    margin: 6px 0 0;
    color: var(--tier-risk);
    font: 11px var(--font-ui);
  }

  .removal-preview {
    margin-top: 12px;
    padding-top: 10px;
    border-top: 1px solid var(--ink-hairline);
  }

  .removal-preview header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 8px;
  }

  .removal-preview h3 {
    margin: 0;
    font: 500 12px var(--font-ui);
    text-transform: lowercase;
  }

  .frees {
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
  }

  .preview-rows {
    display: grid;
    gap: 2px;
    max-height: 180px;
    padding-right: 16px;
    overflow-y: auto;
  }

  .title-name {
    padding: 0;
    border: 0;
    background: transparent;
    color: inherit;
    cursor: pointer;
    font: inherit;
  }

  .missing-note {
    margin: 0 0 8px;
    color: var(--tier-review);
    font: 11px var(--font-ui);
    text-transform: lowercase;
  }

  .preview-row {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    font: 11px var(--font-num);
  }

  .preview-row span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .preview-row code {
    color: var(--ink-text-dim);
  }

  .preview-warning {
    margin: 6px 0 0;
    color: var(--tier-risk);
    font: 11px var(--font-ui);
  }

  .package-empty {
    padding: 16px;
    color: var(--ink-text-dim);
    font-size: 11px;
    text-align: center;
  }

  .package-empty-detail {
    display: grid;
    place-items: center;
  }

  @media (max-width: 980px) {
    .packages-layout {
      grid-template-columns: minmax(280px, 0.95fr) minmax(0, 1.05fr);
    }

    .package-detail {
      padding: 16px;
    }
  }
</style>