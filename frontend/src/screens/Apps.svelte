<script>
  import { displaySize } from '../displaySize'

  export let selectedApps = []

  const appFixtures = [
    {
      id: 'firefox',
      name: 'Firefox',
      version: '132.0.2',
      size: 1.31 * 1024 ** 3,
      lastUsed: 'active 1 hour ago',
      lastUsedHours: 1,
      category: 'uninstall',
      icon: 'F',
      files: [
        { kind: 'application', path: '/usr/lib/firefox', size: 1.24 * 1024 ** 3 },
        { kind: 'temporary cache', path: '~/.cache/mozilla/firefox', size: 68 * 1024 ** 2 }
      ]
    },
    {
      id: 'chromium',
      name: 'Chromium',
      version: '130.0.6723.91',
      size: 742 * 1024 ** 2,
      lastUsed: 'active 3 hours ago',
      lastUsedHours: 3,
      category: 'uninstall',
      icon: 'C',
      files: [
        { kind: 'application', path: '/usr/lib/chromium', size: 711 * 1024 ** 2 },
        { kind: 'temporary cache', path: '~/.cache/chromium', size: 31 * 1024 ** 2 }
      ]
    },
    {
      id: 'visual-studio-code',
      name: 'Visual Studio Code',
      version: '1.95.3',
      size: 913.4 * 1024 ** 2,
      lastUsed: 'active 2 days ago',
      lastUsedHours: 48,
      category: 'uninstall',
      icon: 'V',
      files: [
        { kind: 'application', path: '/usr/lib/code', size: 913.4 * 1024 ** 2 },
        { kind: 'temporary cache', path: '~/.cache/Code/Cache', size: 3.1 * 1024 ** 2 },
        { kind: 'temporary cache', path: '~/.cache/Code/CachedData', size: 37 * 1024 },
        { kind: 'shared file list', path: '~/.local/share/recently-used.xbel', size: 9 * 1024 },
        { kind: 'electron cache', path: '~/.config/Code/GPUCache', size: 4 * 1024 ** 2 }
      ]
    },
    {
      id: 'gimp',
      name: 'GIMP',
      version: '3.0.0',
      size: 284 * 1024 ** 2,
      lastUsed: 'active yesterday',
      lastUsedHours: 24,
      category: 'updates',
      icon: 'G',
      files: [
        { kind: 'application', path: '/usr/lib/gimp', size: 284 * 1024 ** 2 }
      ]
    },
    {
      id: 'discord',
      name: 'Discord',
      version: '0.0.76',
      size: 188 * 1024 ** 2,
      lastUsed: 'active 5 days ago',
      lastUsedHours: 120,
      category: 'startup',
      icon: 'D',
      files: [
        { kind: 'application', path: '/opt/discord', size: 188 * 1024 ** 2 },
        { kind: 'startup entry', path: '~/.config/autostart/discord.desktop', size: 2 * 1024 }
      ]
    }
  ]

  const categories = ['uninstall', 'updates', 'startup']
  const sortOptions = [
    { key: 'name', label: 'name' },
    { key: 'size', label: 'app size' },
    { key: 'lastUsed', label: 'last used' }
  ]

  let category = 'uninstall'
  let sortBy = 'name'
  let sortDescending = false

  $: visibleApps = appFixtures.filter((app) => app.category === category)
  $: sortedApps = [...visibleApps].sort((left, right) => {
    let order = 0
    if (sortBy === 'size') order = left.size - right.size
    else if (sortBy === 'lastUsed') order = left.lastUsedHours - right.lastUsedHours
    else order = left.name.localeCompare(right.name)
    return sortDescending ? -order : order
  })
  $: totalSize = visibleApps.reduce((total, app) => total + app.size, 0)

  function chooseSort(key) {
    if (sortBy === key) sortDescending = !sortDescending
    else {
      sortBy = key
      sortDescending = false
    }
  }

  function toggleSelection(id) {
    selectedApps = selectedApps.includes(id)
      ? selectedApps.filter((selected) => selected !== id)
      : [...selectedApps, id]
  }
</script>

<section class="apps-screen" aria-label="apps screen" data-apps-screen>
  <div class="apps-toolbar">
    <div class="segments" role="group" aria-label="package groups">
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
    <strong>{category === 'uninstall' ? 'installed apps' : category}</strong>
    <span>{visibleApps.length} apps · {displaySize(totalSize)}</span>
  </div>

  <div class="app-list">
    {#each sortedApps as app (app.id)}
      <article class="application-entry" class:selected={selectedApps.includes(app.id)} data-app-row={app.id}>
        <div class="app-row">
          <div class="app-icon" data-app={app.id} aria-hidden="true">{app.icon}</div>
          <div class="app-copy">
            <strong>{app.name}</strong>
            <span>{app.version} · {displaySize(app.size)} · {app.lastUsed}</span>
          </div>
          <span class="app-sort-size">{displaySize(app.size)}</span>
          <label class="app-checkbox-wrap">
            <input
              type="checkbox"
              class="app-checkbox"
              aria-label={`Select ${app.name}`}
              checked={selectedApps.includes(app.id)}
              on:change={() => toggleSelection(app.id)}
            />
          </label>
        </div>

        {#if selectedApps.includes(app.id)}
          <div class="app-details">
            <header>
              <strong>ready to remove</strong>
              <span>{app.files.length} paths</span>
            </header>
            {#each app.files as file}
              <div class="removal-row" data-removal-row>
                <span class="removal-kind">{file.kind}</span>
                <code>{file.path}</code>
                <span class="removal-size">{displaySize(file.size)}</span>
              </div>
            {/each}
          </div>
        {/if}
      </article>
    {/each}
  </div>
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
    grid-template-columns: 40px minmax(0, 1fr) auto 16px;
    align-items: center;
    gap: 16px;
    min-height: 64px;
    padding: 8px 12px;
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

  .app-icon[data-app='firefox'] {
    background: var(--tint-apps-accent);
    color: var(--tint-apps-bottom);
  }

  .app-icon[data-app='chromium'] {
    background: var(--tint-packages-accent);
    color: var(--pill-text);
  }

  .app-icon[data-app='visual-studio-code'] {
    background: var(--tint-clean-accent);
    color: var(--pill-text);
  }

  .app-icon[data-app='gimp'] {
    background: var(--tier-review);
    color: var(--pill-text);
  }

  .app-icon[data-app='discord'] {
    background: var(--ok);
    color: var(--pill-text);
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
  .app-sort-size,
  .removal-size {
    color: var(--ink-text-dim);
    font: 11px var(--font-mono);
  }

  .app-checkbox-wrap {
    display: grid;
    place-items: center;
    width: 16px;
    height: 16px;
  }

  .app-checkbox {
    appearance: none;
    width: 16px;
    height: 16px;
    margin: 0;
    border: 1px solid var(--ink-text-faint);
    border-radius: 2px;
    background: transparent;
    cursor: pointer;
  }

  .app-checkbox:checked {
    border-color: var(--screen-accent);
    background: var(--screen-accent);
  }

  .app-checkbox:checked::after {
    display: block;
    color: var(--pill-text);
    content: '✓';
    font: 12px/14px var(--font-ui);
    text-align: center;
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

  .removal-row {
    display: grid;
    grid-template-columns: 112px minmax(0, 1fr) auto;
    align-items: center;
    gap: 12px;
    min-height: 32px;
    border-top: 1px solid var(--ink-hairline);
  }

  .removal-kind,
  .removal-row code {
    overflow: hidden;
    color: var(--ink-text-dim);
    font: 10px var(--font-mono);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

</style>
