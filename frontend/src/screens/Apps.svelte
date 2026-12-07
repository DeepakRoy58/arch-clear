<script>
  import { onMount } from 'svelte'
  import { displaySize } from '../displaySize'

  export let service

  const categories = ['all', 'updates', 'startup']
  const sortOptions = [
    { key: 'name', label: 'name' },
    { key: 'size', label: 'package size' }
  ]

  let applications = []
  let loading = true
  let error = ''
  let category = 'all'
  let sortBy = 'name'
  let sortDescending = false
  let selectedId = ''

  $: visibleApps = applications.filter((app) =>
    category === 'all' ||
    (category === 'updates' && app.UpdateAvailable) ||
    (category === 'startup' && app.Startup)
  )
  $: sortedApps = [...visibleApps].sort((left, right) => {
    let order = 0
    if (sortBy === 'size') {
      const leftSize = left.Size || Number.MAX_SAFE_INTEGER
      const rightSize = right.Size || Number.MAX_SAFE_INTEGER
      order = leftSize - rightSize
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

  onMount(loadApplications)
</script>

<section class="apps-screen" aria-label="apps screen" data-apps-screen>
  <div class="apps-toolbar">
    <div class="segments" role="group" aria-label="application filters">
      {#each categories as option}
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
        >{option.label}{sortBy === option.key ? (sortDescending ? ' ↓' : ' ↑') : ''}</button>
      {/each}
    </div>
  </div>

  <div class="apps-summary">
    <strong>{category === 'all' ? 'installed applications' : category}</strong>
    <span>{visibleApps.length} applications · {sizedApplicationCount} package sizes available</span>
  </div>

  {#if error}
    <p class="apps-state" role="alert">{error}</p>
  {:else if loading}
    <p class="apps-state" role="status">Reading desktop applications…</p>
  {:else}
    <div class="app-list">
      {#each sortedApps as app (app.ID)}
        <article class="application-entry" class:selected={selectedId === app.ID} data-app-row={app.ID}>
          <button
            type="button"
            class="app-row"
            aria-expanded={selectedId === app.ID}
            aria-label={`${app.Name}, ${app.Source}`}
            on:click={() => (selectedId = selectedId === app.ID ? '' : app.ID)}
          >
            <span class="app-icon" aria-hidden="true">{app.Name.slice(0, 1).toUpperCase()}</span>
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
  {/if}
</section>

<style>
  .apps-screen {
    display: flex;
    flex-direction: column;
    gap: 12px;
    width: 100%;
  }

  .apps-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-height: 40px;
    gap: 20px;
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

  .segments button,
  .sort-labels button {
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
    padding: 4px 0;
    background: transparent;
    color: var(--ink-text-faint);
  }

  .sort-labels button.active {
    color: var(--ink-text);
  }

  .apps-summary {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 24px;
    color: var(--ink-text-dim);
    font: 11px var(--font-mono);
  }

  .apps-summary strong {
    color: var(--ink-text);
    font-weight: 500;
    text-transform: lowercase;
  }

  .app-list {
    display: flex;
    flex-direction: column;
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
    min-height: 64px;
    padding: 8px 12px;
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
    border-radius: 11px;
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
