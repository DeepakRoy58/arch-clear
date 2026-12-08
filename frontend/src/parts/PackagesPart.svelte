<script>
  import { onMount } from 'svelte'
  import { displaySize } from '../displaySize'
  import Icon from '../icons/Icon.svelte'
  import Confirm from '../parts/Confirm.svelte'

  export let service

  const filters = [
    { key: 'all', label: 'all' },
    { key: 'explicit', label: 'explicit' },
    { key: 'dependency', label: 'dependency' },
    { key: 'orphans', label: 'orphans' },
    { key: 'foreign', label: 'foreign' },
    { key: 'large', label: 'large' },
    { key: 'updates', label: 'updates' }
  ]

  const protectedNames = new Set(['base', 'linux', 'linux-lts', 'pacman', 'glibc', 'systemd', 'filesystem', 'coreutils', 'bash', 'polkit'])

  let packages = []
  let loading = true
  let error = ''
  let filter = 'all'
  let search = ''
  let selectedId = ''
  let ticked = new Set()
  let preview = null
  let previewError = ''
  let previewTimer = null
  let confirmOpen = false
  let confirmBusy = false

  $: filteredPackages = packages.filter((pkg) => {
    const matchesFilter =
      filter === 'all' ||
      (filter === 'explicit' && pkg.InstallReason === 'explicit') ||
      (filter === 'dependency' && pkg.InstallReason === 'dependency') ||
      (filter === 'orphans' && pkg.Orphan) ||
      (filter === 'foreign' && pkg.Foreign) ||
      (filter === 'large' && pkg.Size > 100 * 1024 * 1024) ||
      (filter === 'updates' && pkg.UpdateAvailable)
    const query = search.trim().toLowerCase()
    return matchesFilter && (!query || `${pkg.Name} ${pkg.Description}`.toLowerCase().includes(query))
  })
  $: selectedPackage = packages.find((pkg) => pkg.Name === selectedId) || filteredPackages[0] || null
  $: tickedPackages = packages.filter((pkg) => ticked.has(pkg.Name))
  $: tickedSize = tickedPackages.reduce((total, pkg) => total + pkg.Size, 0)
  $: confirmItems = (preview?.Packages || []).map((pkg) => ({ path: pkg.Name, size: displaySize(pkg.Size) }))

  function count(key) {
    if (key === 'all') return packages.length
    if (key === 'explicit') return packages.filter((pkg) => pkg.InstallReason === 'explicit').length
    if (key === 'dependency') return packages.filter((pkg) => pkg.InstallReason === 'dependency').length
    if (key === 'orphans') return packages.filter((pkg) => pkg.Orphan).length
    if (key === 'foreign') return packages.filter((pkg) => pkg.Foreign).length
    if (key === 'large') return packages.filter((pkg) => pkg.Size > 100 * 1024 * 1024).length
    return packages.filter((pkg) => pkg.UpdateAvailable).length
  }

  function isProtected(pkg) {
    return protectedNames.has(pkg.Name) || pkg.Name.startsWith('linux')
  }

  function toggleTick(name) {
    const next = new Set(ticked)
    if (next.has(name)) next.delete(name)
    else next.add(name)
    ticked = next
    schedulePreview()
  }

  function selectAllOrphans() {
    const next = new Set(ticked)
    for (const pkg of packages) {
      if (pkg.Orphan && !isProtected(pkg)) next.add(pkg.Name)
    }
    ticked = next
    schedulePreview()
  }

  function clearSelection() {
    ticked = new Set()
    preview = null
    previewError = ''
  }

  function schedulePreview() {
    if (previewTimer) clearTimeout(previewTimer)
    if (!ticked.size) {
      preview = null
      previewError = ''
      return
    }
    previewTimer = setTimeout(loadPreview, 300)
  }

  async function loadPreview() {
    previewError = ''
    try {
      preview = await service.PreviewPackageRemoval([...ticked])
    } catch (cause) {
      preview = null
      previewError = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    }
  }

  async function loadPackages() {
    loading = true
    error = ''
    try {
      if (!service?.Packages) throw new Error('the pacman package database is unavailable')
      packages = await service.Packages()
      selectedId = packages[0]?.Name || ''
    } catch (cause) {
      error = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      loading = false
    }
  }

  async function confirmRemoval() {
    if (!preview || confirmBusy) return
    confirmBusy = true
    const names = preview.Packages.map((pkg) => pkg.Name)
    try {
      const result = await service.ExecutePackageRemoval(names, preview.PlanHash)
      if (!result.Finished) throw new Error('removal did not finish')
      confirmOpen = false
      ticked = new Set()
      preview = null
      await loadPackages()
    } catch (cause) {
      previewError = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      confirmBusy = false
    }
  }

  function reasonChip(pkg) {
    return pkg.InstallReason === 'explicit' ? 'explicit' : pkg.InstallReason === 'dependency' ? 'dependency' : ''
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
        >{option.label}<span>{count(option.key)}</span></button>
      {/each}
      <button type="button" class="quiet-button" on:click={selectAllOrphans} disabled={!count('orphans')}>select all orphans</button>
    </div>
    <div class="package-search">
      <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10.8" cy="10.8" r="6.8"></circle><path d="m16 16 5 5"></path></svg>
      <input aria-label="Search packages" bind:value={search} placeholder="name or description" />
    </div>
  </header>

  {#if error}
    <p class="package-empty" role="alert">{error}</p>
  {:else if loading}
    <p class="package-empty" role="status">reading the pacman package database…</p>
  {:else}
    {#if filter === 'updates'}
      <p class="updates-note">based on the last sync</p>
    {/if}
    <div class="packages-layout" data-packages-layout>
      <aside class="package-list" aria-label="packages">
        <header class="package-list-heading">
          <span>{filteredPackages.length} packages</span>
          <span>name · version · size</span>
        </header>
        <div class="package-list-rows">
          {#each filteredPackages as pkg (pkg.Name)}
            <div class="package-row" class:selected={selectedPackage?.Name === pkg.Name} data-package-row={pkg.Name}>
              <input
                type="checkbox"
                class="package-check"
                aria-label={`Remove ${pkg.Name}`}
                checked={ticked.has(pkg.Name)}
                disabled={isProtected(pkg)}
                title={isProtected(pkg) ? 'protected, cannot be removed' : undefined}
                on:change={() => toggleTick(pkg.Name)}
              />
              <button type="button" class="package-select" on:click={() => (selectedId = pkg.Name)}>
                <span class="package-icon" aria-hidden="true"><Icon name="package" size={16} /></span>
                <span class="package-name">
                  <strong>{pkg.Name}</strong>
                  <small>{pkg.Version} · {displaySize(pkg.Size)}</small>
                </span>
                {#if reasonChip(pkg)}<span class="package-chip">{reasonChip(pkg)}</span>{/if}
                {#if pkg.Foreign}<span class="package-chip foreign">foreign</span>{/if}
                {#if pkg.Orphan}<span class="package-chip orphan">orphan</span>{/if}
                {#if isProtected(pkg)}<span class="package-lock" title="protected, cannot be removed">lock</span>{/if}
                <span class="package-row-size">{displaySize(pkg.Size)}</span>
              </button>
            </div>
          {/each}
          {#if !filteredPackages.length}
            <p class="package-empty">no packages match this filter.</p>
          {/if}
        </div>
      </aside>

      <div class="package-side">
        {#if selectedPackage}
          <section class="package-detail" aria-label="package details" data-package-detail>
            <header class="package-detail-heading">
              <span class="package-repository">{selectedPackage.Group || 'no package group'} · pacman</span>
              <h2>{selectedPackage.Name}</h2>
              <p>{selectedPackage.Description || 'no description is provided by the local database.'}</p>
            </header>
            <div class="package-facts">
              <div><span>version</span><strong>{selectedPackage.Version}</strong></div>
              <div><span>size</span><strong>{displaySize(selectedPackage.Size)}</strong></div>
              <div><span>reason</span><strong>{reasonChip(selectedPackage) || 'not reported'}</strong></div>
              <div><span>state</span><strong>{selectedPackage.UpdateAvailable ? `update to ${selectedPackage.UpdateVersion}` : selectedPackage.Orphan ? 'orphan' : selectedPackage.Foreign ? 'foreign' : 'installed'}</strong></div>
            </div>
            <section class="package-dependencies" aria-label="dependencies">
              <header><h3>depends on</h3><span>{selectedPackage.Dependencies.length} listed</span></header>
              {#if selectedPackage.Dependencies.length}
                <div class="dependency-list">
                  {#each selectedPackage.Dependencies as dependency (dependency)}
                    <button type="button" class="dependency-chip" on:click={() => (selectedId = dependency.replace(/[<>=].*$/, ''))}>{dependency}</button>
                  {/each}
                </div>
              {:else}
                <p class="package-empty">no dependencies listed.</p>
              {/if}
            </section>
          </section>
        {/if}

        {#if ticked.size}
          <section class="removal-preview" aria-label="removal preview" data-removal-preview>
            <header>
              <strong>removal preview</strong>
              <span>{displaySize(preview?.TotalSize || tickedSize)}</span>
            </header>
            {#if previewError}
              <p class="preview-error" role="alert">{previewError}</p>
            {:else if preview}
              <div class="preview-rows">
                {#each preview.Packages as pkg (pkg.Name)}
                  <div class="preview-row"><span>{pkg.Name}</span><code>{displaySize(pkg.Size)}</code></div>
                {/each}
              </div>
              {#if preview.Packages.some((pkg) => packages.find((item) => item.Name === pkg.Name)?.Foreign)}
                <p class="preview-warning">foreign packages are not in any repository</p>
              {/if}
              {#if preview.Packages.some((pkg) => pkg.Name === 'base-devel' || packages.find((item) => item.Name === pkg.Name)?.Group?.includes('base-devel'))}
                <p class="preview-warning">member of base-devel</p>
              {/if}
            {:else}
              <p class="package-empty">checking…</p>
            {/if}
          </section>
        {/if}
      </div>
    </div>

    {#if ticked.size}
      <footer class="packages-footer" data-packages-footer>
        <span>{ticked.size} packages · {displaySize(tickedSize)}</span>
        <button type="button" class="quiet-button" on:click={clearSelection}>clear selection</button>
        <button type="button" class="remove-pill" on:click={() => (confirmOpen = true)}>remove {ticked.size}</button>
      </footer>
    {/if}
  {/if}

  {#if confirmOpen}
    <Confirm
      items={confirmItems}
      totalSize={displaySize(preview?.TotalSize || tickedSize)}
      action={`remove ${ticked.size}`}
      busy={confirmBusy}
      error={previewError}
      onCancel={() => (confirmOpen = false)}
      onConfirm={confirmRemoval}
    />
  {/if}
</section>

<style>
  .packages-screen {
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-height: 100%;
    padding: 0 0 8px;
    font-family: var(--font-ui);
  }

  .packages-toolbar,
  .package-filters,
  .package-search,
  .package-list-heading,
  .package-row,
  .package-select,
  .package-facts,
  .package-dependencies > header {
    display: flex;
    align-items: center;
  }

  .packages-toolbar {
    justify-content: space-between;
    gap: 16px;
    min-height: 40px;
  }

  .package-filters {
    flex-wrap: wrap;
    gap: 4px;
  }

  .package-filters button {
    height: 30px;
    padding: 0 10px;
    border: 1px solid transparent;
    border-radius: 999px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 12px var(--font-ui);
    text-transform: lowercase;
  }

  .package-filters button span {
    margin-left: 6px;
    color: var(--ink-text-faint);
    font: 10px var(--font-num);
  }

  .package-filters button.active {
    border-color: var(--ink-hairline);
    background: var(--ink-card-raised);
    color: var(--ink-text);
  }

  .quiet-button {
    height: 30px;
    padding: 0 10px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: rgba(255, 255, 255, 0.05);
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 11px var(--font-ui);
    text-transform: lowercase;
  }

  .quiet-button:disabled {
    cursor: default;
    opacity: 0.5;
  }

  .package-search {
    gap: 8px;
    width: 220px;
    height: 36px;
    padding: 0 12px;
    border: 1px solid var(--ink-hairline);
    border-radius: 999px;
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
    font: 13px var(--font-ui);
  }

  .updates-note {
    margin: 0;
    color: var(--ink-text-faint);
    font: 11px var(--font-ui);
  }

  .packages-layout {
    display: grid;
    flex: 1 1 auto;
    grid-template-columns: minmax(360px, 0.9fr) minmax(0, 1.1fr);
    gap: 12px;
    min-height: 0;
  }

  .package-list,
  .package-detail,
  .removal-preview {
    min-width: 0;
    border: 1px solid var(--ink-hairline);
    border-radius: 16px;
    background: rgba(255, 255, 255, 0.045);
  }

  .package-list {
    display: flex;
    flex-direction: column;
    padding: 12px;
  }

  .package-list-heading {
    justify-content: space-between;
    min-height: 30px;
    padding: 0 8px;
    color: var(--ink-text-faint);
    font: 10px var(--font-ui);
  }

  .package-list-rows {
    display: grid;
    align-content: start;
    gap: 4px;
    padding-right: 16px;
    overflow-y: auto;
  }

  .package-row {
    gap: 10px;
    min-height: 52px;
    padding: 6px 8px;
    border: 1px solid transparent;
    border-radius: 12px;
    background: transparent;
  }

  .package-row:hover,
  .package-row.selected {
    border-color: var(--ink-hairline);
    background: var(--ink-card-raised);
  }

  .package-check {
    width: 18px;
    height: 18px;
    flex: 0 0 auto;
    margin: 0;
    accent-color: #8FA8DA;
    cursor: pointer;
  }

  .package-check:disabled {
    cursor: not-allowed;
    opacity: 0.45;
  }

  .package-select {
    gap: 10px;
    min-width: 0;
    flex: 1;
    padding: 0;
    border: 0;
    background: transparent;
    color: inherit;
    cursor: pointer;
    text-align: left;
  }

  .package-icon {
    display: grid;
    place-items: center;
    flex: 0 0 auto;
    width: 24px;
    height: 24px;
    border-radius: 6px;
    background: var(--ink-card);
    color: var(--screen-accent);
  }

  .package-name {
    display: grid;
    gap: 2px;
    min-width: 0;
    flex: 1;
  }

  .package-name strong {
    overflow: hidden;
    color: var(--ink-text);
    font: 600 14px var(--font-ui);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .package-name small {
    overflow: hidden;
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .package-chip {
    flex: 0 0 auto;
    padding: 2px 7px;
    border-radius: 999px;
    background: rgba(255, 255, 255, 0.07);
    color: var(--ink-text-dim);
    font: 10px var(--font-ui);
    text-transform: lowercase;
  }

  .package-chip.foreign {
    color: #D9A441;
  }

  .package-chip.orphan {
    color: #E5534B;
  }

  .package-lock,
  .package-row-size {
    flex: 0 0 auto;
    color: var(--ink-text-dim);
    font: 10px var(--font-num);
  }

  .package-row-size {
    min-width: 64px;
    text-align: right;
    font-size: 11px;
  }

  .package-side {
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-height: 0;
    padding-right: 16px;
    overflow-y: auto;
  }

  .package-detail {
    flex: 0 0 auto;
    width: 360px;
    max-width: 100%;
    padding: 16px;
  }

  .package-detail-heading h2 {
    margin: 4px 0 6px;
    font-size: 22px;
    font-weight: 600;
  }

  .package-detail-heading p {
    margin: 0 0 12px;
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
  }

  .package-repository {
    color: var(--ink-text-faint);
    font: 10px var(--font-num);
    text-transform: lowercase;
  }

  .package-facts {
    display: grid;
    gap: 6px;
    padding: 10px 0;
    border-top: 1px solid var(--ink-hairline);
    border-bottom: 1px solid var(--ink-hairline);
  }

  .package-facts div {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    font: 11px var(--font-ui);
  }

  .package-facts span {
    color: var(--ink-text-dim);
  }

  .package-facts strong {
    overflow: hidden;
    max-width: 200px;
    font-weight: 500;
    font-family: var(--font-num);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .package-dependencies {
    padding-top: 10px;
  }

  .package-dependencies > header {
    justify-content: space-between;
    margin-bottom: 8px;
  }

  .package-dependencies h3 {
    margin: 0;
    font: 500 12px var(--font-ui);
    text-transform: lowercase;
  }

  .package-dependencies header span {
    color: var(--ink-text-faint);
    font: 10px var(--font-num);
  }

  .dependency-list {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }

  .dependency-chip {
    padding: 3px 8px;
    border: 1px solid var(--ink-hairline);
    border-radius: 999px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 10px var(--font-num);
  }

  .dependency-chip:hover {
    color: var(--ink-text);
  }

  .removal-preview {
    padding: 14px 16px;
  }

  .removal-preview header {
    display: flex;
    justify-content: space-between;
    margin-bottom: 8px;
    font-size: 12px;
  }

  .removal-preview header span {
    font-family: var(--font-num);
  }

  .preview-rows {
    display: grid;
    gap: 2px;
    max-height: 180px;
    padding-right: 16px;
    overflow-y: auto;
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

  .preview-warning,
  .preview-error {
    margin: 8px 0 0;
    color: #E5534B;
    font: 11px var(--font-ui);
  }

  .packages-footer {
    display: flex;
    align-items: center;
    gap: 16px;
    min-height: 56px;
    margin-top: 8px;
    padding: 8px 16px;
    border: 1px solid var(--ink-hairline);
    border-radius: 14px;
    background: rgba(255, 255, 255, 0.03);
    font: 11px var(--font-num);
  }

  .packages-footer .quiet-button {
    margin-left: auto;
  }

  .remove-pill {
    min-width: 250px;
    height: 52px;
    padding: 0 20px;
    border: 0;
    border-radius: 999px;
    background: var(--pill-white);
    color: var(--pill-text);
    cursor: pointer;
    font: 600 13px var(--font-ui);
    text-transform: lowercase;
  }

  .package-empty {
    margin: 0;
    padding: 12px;
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
  }
</style>
