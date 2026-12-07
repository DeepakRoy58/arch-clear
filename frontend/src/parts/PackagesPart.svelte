<script>
  const packageFixtures = [
    {
      id: 'base-filesystem',
      name: 'base-filesystem',
      version: '2025.01-2',
      repository: 'core',
      group: 'base',
      size: 2.4 * 1024 ** 2,
      description: 'Core filesystem layout and shared system directories.',
      dependencies: ['glibc', 'bash', 'filesystem'],
      update: false,
      orphan: false
    },
    {
      id: 'kernel',
      name: 'kernel',
      version: '6.12.8-1',
      repository: 'core',
      group: 'system',
      size: 145.8 * 1024 ** 2,
      description: 'The Linux kernel and its standard modules.',
      dependencies: ['initramfs-tools', 'firmware'],
      update: true,
      orphan: false
    },
    {
      id: 'graphics-stack',
      name: 'graphics-stack',
      version: '24.3.4-1',
      repository: 'extra',
      group: 'graphics',
      size: 78.6 * 1024 ** 2,
      description: 'Open graphics drivers and rendering libraries.',
      dependencies: ['mesa-libs', 'vulkan-loader'],
      update: true,
      orphan: false
    },
    {
      id: 'audio-service',
      name: 'audio-service',
      version: '1.4.2-3',
      repository: 'extra',
      group: 'multimedia',
      size: 12.8 * 1024 ** 2,
      description: 'Audio routing and session management.',
      dependencies: ['alsa-lib', 'dbus'],
      update: false,
      orphan: false
    },
    {
      id: 'network-tools',
      name: 'network-tools',
      version: '3.2.1-1',
      repository: 'core',
      group: 'system',
      size: 8.2 * 1024 ** 2,
      description: 'Command-line utilities for network inspection.',
      dependencies: ['libnl', 'openssl'],
      update: false,
      orphan: false
    },
    {
      id: 'text-runtime',
      name: 'text-runtime',
      version: '22.14.0-1',
      repository: 'extra',
      group: 'development',
      size: 34.1 * 1024 ** 2,
      description: 'Runtime libraries used by installed text tools.',
      dependencies: ['icu', 'zlib'],
      update: false,
      orphan: false
    },
    {
      id: 'archive-utils',
      name: 'archive-utils',
      version: '3.7.7-1',
      repository: 'core',
      group: 'base',
      size: 5.3 * 1024 ** 2,
      description: 'Utilities for reading common archive formats.',
      dependencies: ['xz', 'zstd'],
      update: false,
      orphan: false
    },
    {
      id: 'legacy-fonts',
      name: 'legacy-fonts',
      version: '1.0.8-2',
      repository: 'extra',
      group: 'fonts',
      size: 1.8 * 1024 ** 2,
      description: 'Font compatibility files not required by other packages.',
      dependencies: [],
      update: false,
      orphan: true
    }
  ]

  const filters = [
    { key: 'all', label: 'all packages' },
    { key: 'updates', label: 'updates' },
    { key: 'orphans', label: 'orphans' }
  ]

  let filter = 'all'
  let search = ''
  let selectedId = 'base-filesystem'
  $: filteredPackages = packageFixtures.filter((pkg) => {
    const matchesFilter =
      filter === 'all' ||
      (filter === 'updates' && pkg.update) ||
      (filter === 'orphans' && pkg.orphan)
    const query = search.trim().toLowerCase()
    return matchesFilter && (!query || `${pkg.name} ${pkg.description}`.toLowerCase().includes(query))
  })
  $: selectedPackage = filteredPackages.find((pkg) => pkg.id === selectedId) || filteredPackages[0] || null
  $: filterCount = (key) => key === 'all'
    ? packageFixtures.length
    : packageFixtures.filter((pkg) => key === 'updates' ? pkg.update : pkg.orphan).length
  $: formatSize = (bytes) => bytes >= 1024 ** 2
    ? `${(bytes / 1024 ** 2).toFixed(1)} MiB`
    : `${(bytes / 1024).toFixed(1)} KiB`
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
    </div>
    <label class="package-search">
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <circle cx="10.8" cy="10.8" r="6.8"></circle>
        <path d="m16 16 5 5"></path>
      </svg>
      <input aria-label="Search packages" bind:value={search} placeholder="name or description">
    </label>
  </header>

  <div class="packages-layout" data-packages-layout>
    <aside class="package-list" aria-label="packages">
      <header class="package-list-heading">
        <span>{filteredPackages.length} packages</span>
        <span>name · version · size</span>
      </header>
      <div class="package-list-rows">
        {#each filteredPackages as pkg (pkg.id)}
          <button
            type="button"
            class="package-row"
            class:selected={selectedPackage?.id === pkg.id}
            aria-pressed={selectedPackage?.id === pkg.id}
            data-package-row={pkg.id}
            on:click={() => (selectedId = pkg.id)}
          >
            <span class="package-mark" aria-hidden="true"></span>
            <span class="package-name">
              <strong>{pkg.name}</strong>
              <small>{pkg.version} · {pkg.repository}</small>
            </span>
            <span class="package-row-size">{formatSize(pkg.size)}</span>
            {#if pkg.update}
              <span class="package-state update">update</span>
            {:else if pkg.orphan}
              <span class="package-state orphan">orphan</span>
            {/if}
          </button>
        {/each}
        {#if !filteredPackages.length}
          <p class="package-empty">No packages match this filter.</p>
        {/if}
      </div>
    </aside>

    {#if selectedPackage}
      <section class="package-detail" aria-label="package details" data-package-detail>
        <header class="package-detail-heading">
          <span class="package-repository">{selectedPackage.repository} · {selectedPackage.group}</span>
          <h2>{selectedPackage.name}</h2>
          <p>{selectedPackage.description}</p>
        </header>

        <div class="package-facts">
          <div><span>installed version</span><strong>{selectedPackage.version}</strong></div>
          <div><span>installed size</span><strong>{formatSize(selectedPackage.size)}</strong></div>
          <div><span>repository</span><strong>{selectedPackage.repository}</strong></div>
          <div><span>state</span><strong>{selectedPackage.update ? 'update available' : selectedPackage.orphan ? 'orphaned' : 'installed'}</strong></div>
        </div>

        <section class="package-dependencies" aria-label="dependencies">
          <header>
            <h3>dependencies</h3>
            <span>{selectedPackage.dependencies.length} listed</span>
          </header>
          {#if selectedPackage.dependencies.length}
            <div class="dependency-list">
              {#each selectedPackage.dependencies as dependency (dependency)}
                <span class="dependency-chip">{dependency}</span>
              {/each}
            </div>
          {:else}
            <p class="package-empty">No dependencies listed.</p>
          {/if}
        </section>

        <footer class="package-readonly-note">
          <span>{packageFixtures.length} package demo snapshot</span>
          <span>read only · no system changes</span>
        </footer>
      </section>
    {:else}
      <section class="package-detail package-empty-detail" data-package-detail>
        <p class="package-empty">Choose a package or change the search.</p>
      </section>
    {/if}
  </div>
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
    font: 10px var(--font-mono);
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
    font: 10px var(--font-mono);
  }

  .package-search input::placeholder {
    color: var(--ink-text-faint);
  }

  .packages-layout {
    display: grid;
    flex: 1 1 auto;
    grid-template-columns: minmax(340px, 0.9fr) minmax(0, 1.1fr);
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
    font: 9px var(--font-mono);
  }

  .package-list-rows {
    display: grid;
    align-content: start;
    gap: 4px;
    overflow-y: auto;
  }

  .package-row {
    position: relative;
    gap: 10px;
    min-height: 56px;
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

  .package-mark {
    width: 8px;
    height: 8px;
    flex: 0 0 auto;
    border-radius: 2px;
    background: var(--screen-accent);
  }

  .package-name {
    display: grid;
    flex: 1;
    gap: 4px;
    min-width: 0;
  }

  .package-name strong,
  .package-row-size {
    overflow: hidden;
    color: var(--ink-text);
    font: 10px var(--font-mono);
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .package-name small {
    color: var(--ink-text-dim);
    font: 9px var(--font-mono);
  }

  .package-row-size {
    color: var(--ink-text-dim);
    font-size: 9px;
    font-weight: 400;
  }

  .package-state {
    padding: 4px 8px;
    border-radius: var(--radius-pill);
    font: 8px var(--font-mono);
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
    font: 10px var(--font-mono);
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
    font: 9px var(--font-mono);
  }

  .package-facts strong {
    color: var(--ink-text);
    font: 11px var(--font-mono);
    font-weight: 400;
  }

  .package-dependencies {
    display: grid;
    gap: 12px;
  }

  .package-dependencies h3 {
    margin: 0;
    color: var(--ink-text);
    font: 11px var(--font-mono);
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
    font: 9px var(--font-mono);
  }

  .package-readonly-note {
    gap: 12px;
    margin-top: auto;
    padding-top: 12px;
    border-top: 1px solid var(--ink-hairline);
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
