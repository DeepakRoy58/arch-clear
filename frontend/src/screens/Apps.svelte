<script>
  import { onMount } from 'svelte'
  import { displaySize } from '../displaySize'

  export let service

  // App source types
  const sourceTypes = ['pacman', 'aur', 'flatpak', 'appimage']

  // Sort options
  const sortOptions = [
    { key: 'name', label: 'name' },
    { key: 'size', label: 'app size' },
    { key: 'lastused', label: 'last used' },
    { key: 'installed', label: 'installed' }
  ]

  let applications = []
  let loading = true
  let error = ''
  let category = 'all'
  let sortBy = 'name'
  let sortDescending = false
  let selectedId = ''
  let searchQuery = ''

  // State for expanded app
  let expandedId = null
  let expandedFiles = [] // { path, size, confidence, type, developerData }

  // Selection state
  let selectedApps = new Set() // Set of app IDs
  let selectedPaths = new Set() // Set of file paths

  $: visibleApps = applications.filter((app) =>
    category === 'all' || (app.Name && app.Name.toLowerCase().includes(searchQuery))
  )
  $: sortedApps = [...visibleApps].sort((left, right) => {
    let order = 0
    if (sortBy === 'size') {
      const leftSize = left.Size || Number.MAX_SAFE_INTEGER
      const rightSize = right.Size || Number.MAX_SAFE_INTEGER
      order = leftSize - rightSize
    } else if (sortBy === 'lastused') {
      const leftTime = left.LastUsed ? new Date(LastUsed).getTime() : 0
      const rightTime = right.LastUsed ? new Date(right.LastUsed).getTime() : 0
      order = leftTime - rightTime
    } else order = left.Name.localeCompare(right.Name)
    return sortDescending ? -order : order
  })
  $: sizedApplicationCount = visibleApps.filter((app) => app.Size > 0).length

  function chooseSort(key) {
    if (sortBy === key) sortDescending = !sortDescending
    else {
      sortBy = key
      sortDescending = false
    }
  }

  async function loadApplications() {
    loading = true
    error = ''
    try {
      if (!service?.Applications) throw new Error('The application inventory service is unavailable.')
      applications = await service.Applications()
      selectedId = applications[0]?.ID || ''
    } catch (cause) {
      error = cause instanceof Error ? cause.message : String(cause)
    } finally {
      loading = false
    }
  }

  async function loadFilesForApp(appId) {
    // Load files for the expanded app view
    try {
      if (!service?.Files) throw new Error('The file preview service is unavailable.')
      const result = await service.Files(appId)
      expandedFiles = result || []
    } catch (cause) {
      error = cause instanceof Error ? cause.message : String(cause)
      expandedFiles = []
    }
  }

  onMount(loadApplications)

  function toggleAppSelection(appId) {
    if (selectedApps.has(appId)) {
      selectedApps.delete(appId)
    } else {
      selectedApps.add(appId)
    }
  }

  function togglePathSelection(path) {
    if (selectedPaths.has(path)) {
      selectedPaths.delete(path)
    } else {
      selectedPaths.add(path)
    }
  }

  function clearAllSelection() {
    selectedApps.clear()
    selectedPaths.clear()
    expandedId = null
    expandedFiles = []
  }

  function getSourceChip(source) {
    if (sourceTypes.includes(source)) return source
    return 'unknown'
  }
</script>

<section class="apps-screen" aria-label="apps screen" data-apps-screen>
  <!-- Window root with gradient and tint -->
  <div class="apps-root" style="background: linear-gradient(180deg, #2D1A1B 0%, #1F1112 100%);">
    <!-- Soft top radial glow -->
    <div class="apps-root-glow" style="position: absolute; top: 0; left: 32px; right: 32px; height: 64px; background: radial-gradient(circle at 50% 0%, rgba(227, 145, 127, 0.10) 0%, transparent 50%); pointer-events: none;"></div>
    </div>

    <!-- Nav pill -->
    <nav class="nav-pill" aria-label="main navigation">
      <button class="brand" type="button" aria-label="clean" on:click={() => onSelect('clean')}>
        <span class="logo-disc" aria-hidden="true">
          <svg width="28" height="28" viewBox="0 0 256 256" fill="currentColor">
            <rect x="56" y="70" width="144" height="28" rx="14" fill="var(--logo-bone)" />
            <rect x="56" y="114" width="100" height="28" rx="14" fill="var(--logo-bone)" />
            <rect x="56" y="158" width="56" height="28" rx="14" fill="var(--logo-accent)" />
          </svg>
        </span>
      </button>
      <div class="nav-tabs" role="tablist" aria-label="views">
        {#each tabs as tab}
          <button
            type="button"
            class="nav-tab"
            class:active={activeTab === tab}
            role="tab"
            aria-selected={activeTab === tab}
            on:click={() => onSelect(tab)}
          >{tab}</button>
        {/each}
      </div>
    </nav>

    <!-- Toolbar row: 32px below nav pill -->
    <div class="apps-toolbar" style="position: relative; top: 48px; left: 32px; right: 32px; padding-bottom: 24px;">
      <div class="segments" role="group" aria-label="application filters">
        {#each ['uninstall'] as option}
          <button
            type="button"
            class:active={category === option}
            aria-pressed={category === option}
            on:click={() => (category = option)}
          >{option}</button>
        {/each}
      </div>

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
        <input
          aria-label="search apps"
          bind:value={searchQuery}
          placeholder="search apps"
          class="search-input"
        />
      </div>
    </div>

    <div class="apps-summary" style="position: relative; top: 80px; left: 32px; right: 32px;">
      <strong>installed apps</strong>
      <span>{sizedApplicationCount} applications · {displaySize(18.3 * 1024)} available</span>
    </div>

    <div class="app-list" style="position: relative; top: 100px; left: 32px; right: 32px;">
      {#each sortedApps as app (app.ID)}
        <article class="application-entry" class:selected={selectedId === app.ID} data-app-row={app.ID}>
          <button
            type="button"
            class="app-row"
            aria-expanded={selectedId === app.ID}
            aria-label={`${app.Name}, ${app.Source}`}
            on:click={() => (selectedId = selectedId === app.ID ? '' : app.ID)}
          >
            <span class="app-icon" aria-hidden="true">
              <Icon name={app.Icon || 'package'} />
            </span>
            <span class="app-copy">
              <strong>{app.Name}</strong>
              <span>{app.Package ? `${app.Package} · ${app.Version}` : `${app.Source} · package unknown`}</span>
            </span>
            <span class="app-sort-size">{app.Size ? displaySize(app.Size) : 'size unavailable'}</span>
          </button>

          {#if selectedId === app.ID}
          <div class="app-details">
            <header>
              <strong>{app.Package || app.Source}</strong>
              <span>{app.UpdateAvailable ? 'update available' : 'installed'}</span>
            </header>
            <div class="app-details-row">
              <span>desktop file</span>
              <code>{app.DesktopFile}</code>
            </div>
            <div class="app-details-row">
              <span>launch command</span>
              <code>{app.Exec || 'D-Bus activation'}</code>
            </div>
            <div class="app-details-row">
              <span>categories</span>
              <code>{app.Categories?.join(' · ') || 'none listed'}</code>
            </div>
          </div>
          {/if}
        </article>
      {/each}
      {#if !sortedApps.length}
        <p class="apps-state">No installed desktop applications match this filter.</p>
      {/if}
    </div>
  </section>

<style>
  .apps-screen {
    display: flex;
    flex-direction: column;
    gap: 12px;
    width: 100%;
    min-height: 100%;
    font-family: var(--font-ui);
  }

  .apps-root {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    overflow: hidden;
  }

  .apps-root-glow {
    position: fixed;
    top: 0;
    left: 32px;
    right: 32px;
    height: 64px;
    pointer-events: none;
  }

  .nav-pill {
    position: absolute;
    top: 16px;
    left: 50%;
    display: flex;
    align-items: center;
    gap: 8px;
    width: max-content;
    max-width: calc(100vw - 220px);
    height: 48px;
    padding: 4px;
    border: 1px solid var(--ink-hairline);
    border-radius: 28px;
    background: rgba(255, 255, 255, 0.045);
    transform: translateX(-50%);
    --wails-draggable: no-drag;
  }

  .brand {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 0;
    border: 0;
    background: transparent;
    cursor: pointer;
    white-space: nowrap;
  }

  .logo-disc {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    border-radius: 50%;
    background: var(--pill-white);
  }

  .nav-tabs {
    display: flex;
    align-items: center;
    gap: 3px;
  }

  .nav-tab {
    min-height: 34px;
    padding: 0 12px;
    border: 0;
    border-radius: var(--radius-pill);
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 13px var(--font-mono);
    text-transform: lowercase;
    transition: background var(--motion-hover) var(--easing), color var(--motion-hover) var(--easing);
  }

  .nav-tab.active {
    background: var(--pill-white);
    color: var(--pill-text);
  }

  .nav-tab:focus-visible,
  .brand:focus-visible {
    outline: 2px solid var(--screen-accent);
    outline-offset: 2px;
  }

  .apps-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-height: 40px;
    gap: 20px;
    position: relative;
    top: 48px;
  }

  .segments,
  .sort-labels {
    display: flex;
    align-items: center;
  }

  .segments {
    gap: 3px;
    padding: 4px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-pill);
    background: var(--ink-card);
  }

  .segments button {
    border: 0;
    cursor: pointer;
    font: 12px var(--font-mono);
    text-transform: lowercase;
  }

  .segments button {
    min-height: 30px;
    padding: 0 12px;
    border-radius: var(--radius-pill);
    background: transparent;
    color: var(--ink-text-dim);
  }

  .segments button.active {
    background: var(--ink-card-raised);
    color: var(--ink-text);
  }

  .sort-labels {
    gap: 20px;
  }

  .sort-labels button {
    border: 0;
    cursor: pointer;
    font: 13px var(--font-mono);
    text-transform: lowercase;
  }

  .sort-labels button.active {
    color: var(--ink-text);
  }

  .sort-labels button:focus-visible {
    outline: 2px solid var(--screen-accent);
    outline-offset: 2px;
  }

  .search-field {
    display: flex;
    align-items: center;
    gap: 8px;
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
    border: 0;
    outline: 0;
    background: transparent;
    color: var(--ink-text);
    font: var(--font-ui);
    font-size: 13px;
  }

  .search-field input::placeholder {
    color: var(--ink-text-faint);
    font: var(--font-ui);
  }

  .apps-summary {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 24px;
    color: var(--ink-text-dim);
    font: 11px var(--font-mono);
    margin-top: 8px;
  }

  .apps-summary strong {
    color: var(--ink-text);
    font-weight: 500;
    text-transform: lowercase;
  }

  .apps-summary span {
    color: var(--ink-text-faint);
    font: 11px var(--font-num);
  }

  .app-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-top: 8px;
  }

  .application-entry {
    overflow: hidden;
    border: 1px solid transparent;
    border-radius: var(--radius-card);
    transition: background var(--motion-hover) var(--easing), border-color var(--motion-hover) var(--easing);
  }

  .application-entry.selected {
    border-color: var(--ink-hairline);
    background: var(--ink-card-raised);
  }

  .app-row {
    display: grid;
    grid-template-columns: 40px minmax(0, 1fr) auto;
    align-items: center;
    gap: 16px;
    width: 100%;
    min-height: 70px;
    padding: 0 32px;
    border: 0;
    background: transparent;
    color: inherit;
    cursor: pointer;
    text-align: left;
  }

  .app-row:focus-visible {
    outline: 2px solid var(--screen-accent);
    outline-offset: -2px;
  }

  .app-icon {
    display: grid;
    place-items: center;
    width: 40px;
    height: 40px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: var(--ink-card);
    color: var(--screen-accent);
    font: 600 16px var(--font-mono);
  }

  .app-copy {
    display: grid;
    gap: 4px;
    min-width: 0;
  }

  .app-copy strong {
    overflow: hidden;
    color: var(--ink-text);
    font-size: 13px;
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .app-copy span,
  .app-sort-size {
    color: var(--ink-text-dim);
    font: 11px var(--font-mono);
  }

  .app-details {
    padding: 0 12px 12px calc(12px + 40px + 16px);
  }

  .app-details > header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-height: 32px;
    color: var(--ink-text);
    font-size: 12px;
  }

  .app-details > header strong {
    font-weight: 500;
  }

  .app-details > header span {
    color: var(--ink-text-dim);
    font: 10px var(--font-mono);
  }

  .app-details-row {
    display: grid;
    grid-template-columns: 112px minmax(0, 1fr);
    align-items: center;
    gap: 12px;
    min-height: 32px;
    border-top: 1px solid var(--ink-hairline);
  }

  .app-details-row > span,
  .app-details-row code {
    overflow: hidden;
    color: var(--ink-text-dim);
    font: 10px var(--font-mono);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .apps-state {
    padding: 20px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-card);
    color: var(--ink-text-dim);
    font: 12px var(--font-mono);
  }
</style>