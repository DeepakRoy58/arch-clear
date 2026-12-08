<script>
  import { onDestroy, onMount } from 'svelte'
  import Icon from '../icons/Icon.svelte'
  import Confirm from '../parts/Confirm.svelte'

  export let service

  const categories = [
    { key: 'cleanup', label: 'cleanup', group: 'cleanup' },
    { key: 'system', label: 'system', group: 'system' },
    { key: 'appearance', label: 'appearance', group: 'appearance' },
    { key: 'about', label: 'about', group: 'about' }
  ]

  let current = null
  let health = null
  let stateInfo = null
  let license = 'mit'
  let buildLine = ''
  let category = 'cleanup'
  let query = ''
  let loading = true
  let error = ''
  let chips = {}
  let busy = {}
  let openDropdown = ''
  let confirmAction = null
  let confirmBusy = false
  let confirmError = ''
  let rightColumn
  let searchInput
  let saveTimer = null
  let pendingSave = null

  $: visibleGroups = filterGroups(current, query)
  $: projectRoots = current?.ProjectRoots || []

  function filterGroups(settings, text) {
    const needle = text.trim().toLowerCase()
    return groupList(settings)
      .map((group) => ({
        ...group,
        rows: group.rows.filter((row) => {
          if (!needle) return true
          const labels = (row.options || []).map((option) => option.label).join(' ')
          return `${row.title} ${row.description || ''} ${labels}`.toLowerCase().includes(needle)
        })
      }))
      .filter((group) => group.rows.length > 0)
  }

  function groupList(settings) {
    if (!settings) return []
    return [
      {
        key: 'cleanup',
        title: 'cleanup',
        icon: 'package',
        description: 'what the scanners offer and how review items are removed',
        rows: [
          { key: 'reviewItems', title: 'review items', description: 'where items in the review tier go', kind: 'segmented', options: [{ value: 'trash', label: 'trash' }, { value: 'delete', label: 'delete' }] },
          { key: 'aiSessionDays', title: 'ai tool sessions', description: 'older sessions are offered for removal', kind: 'dropdown', options: [30, 60, 90, 180].map((days) => ({ value: days, label: `${days} days` })) },
          { key: 'packageCacheKeep', title: 'package cache', description: 'newest versions kept in the pacman cache', kind: 'dropdown', options: [1, 2, 3, 5].map((count) => ({ value: count, label: `keep ${count}` })) },
          { key: 'projectRoots', title: 'project roots', description: 'folders scanned for build artifacts', kind: 'roots' }
        ]
      },
      {
        key: 'system',
        title: 'system',
        icon: 'cpu',
        description: 'read only checks of the tools cleanup needs',
        rows: [
          { key: 'polkitAgent', title: 'polkit agent', description: 'asks for your password when root is needed', kind: 'health', status: health?.PolkitAgent },
          { key: 'pkexec', title: 'pkexec', description: 'runs the privileged steps', kind: 'health', status: health?.Pkexec },
          { key: 'pacmanLock', title: 'pacman lock', description: 'another package operation holds the database lock', kind: 'health', status: health?.PacmanLock },
          { key: 'graphicsLibs', title: 'graphics libraries', description: 'webkit and gtk libraries for this window', kind: 'health', status: health?.GraphicsLibs },
          { key: 'desktopEntry', title: 'desktop entry', description: 'menu entry in your applications folder', kind: 'desktop', status: health?.DesktopEntry },
          { key: 'checkAgain', title: 'check again', description: 'rerun the checks above', kind: 'check' }
        ]
      },
      {
        key: 'appearance',
        title: 'appearance',
        icon: 'layers',
        description: 'how this window moves',
        rows: [
          { key: 'reduceMotion', title: 'reduce motion', description: 'follows your desktop by default', kind: 'segmented', options: [{ value: 'system', label: 'system' }, { value: 'on', label: 'on' }, { value: 'off', label: 'off' }] }
        ]
      },
      {
        key: 'about',
        title: 'about',
        icon: 'home',
        description: 'this build and where it keeps its files',
        rows: [
          { key: 'version', title: 'version', description: '', kind: 'value', value: buildLine ? buildLine.split(' ')[1] || '0.2.3' : '0.2.3' },
          { key: 'build', title: 'build', description: 'short sha and build time', kind: 'value', value: buildLine, mono: true },
          { key: 'license', title: 'license', description: '', kind: 'value', value: license },
          { key: 'dataFolder', title: 'data folder', description: 'settings, log and operations', kind: 'folder', value: stateInfo?.Operations || '' },
          { key: 'operationLog', title: 'operation log', description: 'one line per finished step', kind: 'value', value: stateInfo ? `${stateInfo.Log} · ${stateInfo.LogSize} bytes` : '', mono: true }
        ]
      }
    ]
  }

  function rowVisible(key) {
    return visibleGroups.some((group) => group.rows.some((row) => row.key === key))
  }

  function scheduleSave(changes) {
    pendingSave = { ...(pendingSave || {}), ...changes }
    if (saveTimer) clearTimeout(saveTimer)
    saveTimer = setTimeout(saveNow, 200)
  }

  async function saveNow() {
    saveTimer = null
    if (!pendingSave || !service?.SaveSettings) return
    const next = { ...current, ...pendingSave }
    pendingSave = null
    try {
      current = await service.SaveSettings(next)
      error = ''
    } catch (cause) {
      error = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    }
  }

  const fieldFor = {
    reviewItems: 'ReviewItems',
    aiSessionDays: 'AISessionDays',
    packageCacheKeep: 'PackageCacheKeep',
    projectRoots: 'ProjectRoots',
    reduceMotion: 'ReduceMotion'
  }

  function valueOf(key) {
    return current?.[fieldFor[key]]
  }

  function setValue(key, value) {
    const field = fieldFor[key]
    if (!field) return
    current = { ...current, [field]: value }
    scheduleSave({ [field]: value })
    if (field === 'ReduceMotion') applyMotion(value)
  }

  function applyMotion(value) {
    if (typeof document === 'undefined') return
    const on = value === 'on' || (value === 'system' && window.matchMedia?.('(prefers-reduced-motion: reduce)').matches)
    document.documentElement.classList.toggle('reduce-motion', Boolean(on))
  }

  async function runAction(key, action) {
    busy = { ...busy, [key]: true }
    chips = { ...chips, [key]: '' }
    try {
      const result = await action()
      if (typeof result === 'string') chips = { ...chips, [key]: result }
      else chips = { ...chips, [key]: 'done' }
    } catch (cause) {
      chips = { ...chips, [key]: (cause instanceof Error ? cause.message : String(cause)).toLowerCase() }
    } finally {
      busy = { ...busy, [key]: false }
    }
  }

  function refreshHealth() {
    return runAction('checkAgain', async () => {
      health = await service.HealthReport()
      return 'checked'
    })
  }

  function toggleDesktopEntry() {
    const install = health?.DesktopEntry !== 'installed'
    return runAction('desktopEntry', async () => {
      const status = await service.InstallDesktopEntry(install)
      health = await service.HealthReport()
      return status
    })
  }

  async function addRoot() {
    if (!service?.PickFolder) return
    try {
      const folder = await service.PickFolder()
      if (!folder) return
      const roots = [...projectRoots, folder]
      setValue('projectRoots', roots)
    } catch (cause) {
      error = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    }
  }

  function removeRoot(root) {
    setValue('projectRoots', projectRoots.filter((item) => item !== root))
  }

  function middleEllipsis(path) {
    if (path.length <= 42) return path
    return `${path.slice(0, 20)}…${path.slice(-20)}`
  }

  function askConfirm(action) {
    confirmAction = action
    confirmError = ''
  }

  async function runConfirm() {
    if (!confirmAction) return
    confirmBusy = true
    confirmError = ''
    try {
      current = await confirmAction.run()
      confirmAction = null
    } catch (cause) {
      confirmError = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      confirmBusy = false
    }
  }

  function scrollToGroup(key) {
    category = key
    const target = rightColumn?.querySelector(`[data-group="${key}"]`)
    target?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }

  function onRightScroll() {
    if (!rightColumn) return
    const top = rightColumn.getBoundingClientRect().top + 24
    let active = category
    for (const node of rightColumn.querySelectorAll('[data-group]')) {
      if (node.getBoundingClientRect().top <= top) active = node.getAttribute('data-group')
    }
    category = active
  }

  function onKeydown(event) {
    if (event.key === '/' && document.activeElement !== searchInput && !['input', 'textarea'].includes(document.activeElement?.tagName?.toLowerCase())) {
      event.preventDefault()
      searchInput?.focus()
    }
  }

  function onDropdownKey(event, key) {
    if (event.key === 'Escape') openDropdown = ''
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp' || event.key === 'Enter') event.preventDefault()
  }

  onMount(async () => {
    document.addEventListener('keydown', onKeydown)
    try {
      if (!service) throw new Error('the settings service is unavailable')
      current = await service.Settings()
      health = await service.HealthReport()
      stateInfo = await service.StateInfo()
      license = (await service.License()) || 'mit'
      buildLine = (await service.BuildInfo()) || ''
      applyMotion(current.ReduceMotion)
    } catch (cause) {
      error = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      loading = false
    }
  })

  onDestroy(() => {
    document.removeEventListener('keydown', onKeydown)
    if (saveTimer) clearTimeout(saveTimer)
  })
</script>

<section class="settings-screen" aria-label="settings" data-settings-screen>
  <aside class="settings-side">
    <div class="settings-search">
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <circle cx="10.8" cy="10.8" r="6.8"></circle>
        <path d="m16 16 5 5"></path>
      </svg>
      <input aria-label="search settings" bind:this={searchInput} bind:value={query} placeholder="search settings" />
    </div>
    <nav class="settings-categories" aria-label="settings categories">
      {#each categories as item (item.key)}
        <button type="button" class:active={category === item.key} on:click={() => scrollToGroup(item.key)}>{item.label}</button>
      {/each}
    </nav>
  </aside>

  <div class="settings-main" bind:this={rightColumn} on:scroll={onRightScroll} data-settings-scroll>
    {#if error}
      <p class="settings-state" role="alert">{error}</p>
    {:else if loading}
      <p class="settings-state" role="status">reading settings…</p>
    {:else if current}
      {#each visibleGroups as group (group.key)}
        {#if !query || group.rows.length}
          <section class="settings-card" data-group={group.key} data-settings-card={group.key}>
            <header class="card-heading">
              <span class="card-icon" aria-hidden="true"><Icon name={group.icon} size={20} /></span>
              <div>
                <h2>{group.title}</h2>
                <p>{group.description}</p>
              </div>
            </header>

            {#each group.rows as row (row.key)}
              <div class="setting-row" data-setting-row={row.key}>
                <div class="setting-copy">
                  <strong>{row.title}</strong>
                  {#if row.description}<span>{row.description}</span>{/if}
                </div>

                <div class="setting-control">
                  {#if row.kind === 'segmented'}
                    <div class="segmented" role="tablist" aria-label={row.title}>
                      <span class="segmented-thumb" style={`--index: ${Math.max(0, row.options.findIndex((option) => option.value === valueOf(row.key)))}; --count: ${row.options.length}`}></span>
                      {#each row.options as option (option.value)}
                        <button
                          type="button"
                          role="tab"
                          aria-selected={valueOf(row.key) === option.value}
                          tabindex={valueOf(row.key) === option.value ? 0 : -1}
                          on:click={() => setValue(row.key, option.value)}
                          on:keydown={(event) => {
                            if (event.key !== 'ArrowRight' && event.key !== 'ArrowLeft') return
                            event.preventDefault()
                            const index = row.options.findIndex((item) => item.value === valueOf(row.key))
                            const next = (index + (event.key === 'ArrowRight' ? 1 : row.options.length - 1)) % row.options.length
                            setValue(row.key, row.options[next].value)
                          }}
                        >{option.label}</button>
                      {/each}
                    </div>
                  {:else if row.kind === 'dropdown'}
                    <div class="dropdown" class:open={openDropdown === row.key} on:keydown={(event) => onDropdownKey(event, row.key)}>
                      <button
                        type="button"
                        class="dropdown-pill"
                        aria-haspopup="listbox"
                        aria-expanded={openDropdown === row.key}
                        on:click={() => (openDropdown = openDropdown === row.key ? '' : row.key)}
                      >
                        {row.options.find((option) => option.value === valueOf(row.key))?.label || row.options[0].label}
                        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="m6 9 6 6 6-6" /></svg>
                      </button>
                      {#if openDropdown === row.key}
                        <ul class="dropdown-list" role="listbox" tabindex="-1">
                          {#each row.options as option (option.value)}
                            <li>
                              <button
                                type="button"
                                role="option"
                                aria-selected={valueOf(row.key) === option.value}
                                on:click={() => { setValue(row.key, option.value); openDropdown = '' }}
                              >
                                {option.label}
                                {#if valueOf(row.key) === option.value}<span aria-hidden="true">✓</span>{/if}
                              </button>
                            </li>
                          {/each}
                        </ul>
                      {/if}
                    </div>
                  {:else if row.kind === 'switch'}
                    <button
                      type="button"
                      class="switch"
                      role="switch"
                      aria-checked={Boolean(valueOf(row.key))}
                      aria-label={row.title}
                      on:click={() => setValue(row.key, !valueOf(row.key))}
                    ><span></span></button>
                  {:else if row.kind === 'roots'}
                    <div class="roots">
                      {#each projectRoots as root (root)}
                        <div class="root-row">
                          <Icon name="home" size={14} />
                          <code title={root}>{middleEllipsis(root)}</code>
                          <button type="button" class="icon-button" aria-label={`Remove ${root}`} on:click={() => removeRoot(root)}>
                            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18" /></svg>
                          </button>
                        </div>
                      {/each}
                      <button type="button" class="quiet-button" on:click={addRoot}>add folder</button>
                    </div>
                  {:else if row.kind === 'health'}
                    <div class="health-control">
                      <span class="status-chip" class:ok={['running', 'found', 'free'].includes(row.status)} class:bad={['missing', 'locked'].includes(row.status)}>
                        <span class="chip-dot" aria-hidden="true"></span>{row.status || 'unknown'}
                      </span>
                    </div>
                  {:else if row.kind === 'desktop'}
                    <div class="health-control">
                      <span class="status-chip" class:ok={row.status === 'installed'} class:bad={row.status !== 'installed'}>{row.status || 'unknown'}</span>
                      {#if chips.desktopEntry}<span class="result-chip">{chips.desktopEntry}</span>{/if}
                      <button type="button" class="quiet-button" disabled={busy.desktopEntry} on:click={toggleDesktopEntry}>
                        {busy.desktopEntry ? '' : health?.DesktopEntry === 'installed' ? 'remove' : 'install'}
                        {#if busy.desktopEntry}<span class="spinner" aria-hidden="true"></span>{/if}
                      </button>
                    </div>
                  {:else if row.kind === 'check'}
                    <button type="button" class="quiet-button" disabled={busy.checkAgain} on:click={refreshHealth}>
                      check again
                      {#if busy.checkAgain}<span class="spinner" aria-hidden="true"></span>{/if}
                    </button>
                  {:else if row.kind === 'folder'}
                    <div class="health-control">
                      <code class="path-value" title={row.value}>{middleEllipsis(row.value)}</code>
                      <button type="button" class="quiet-button" on:click={() => runAction('open', () => service.OpenStateFolder())}>open</button>
                    </div>
                  {:else}
                    <span class="value-text" class:mono={row.mono} title={row.value}>{row.value || '–'}</span>
                  {/if}
                </div>
              </div>
            {/each}
          </section>
        {/if}
      {/each}

      {#if !query}
        <section class="settings-card danger-card" data-settings-card="data">
          <header class="card-heading">
            <span class="card-icon danger" aria-hidden="true"><Icon name="alarm-clock" size={20} /></span>
            <div>
              <h2>data</h2>
              <p>these delete only arch-clear's own files</p>
            </div>
          </header>
          <div class="setting-row" data-setting-row="resetSettings">
            <div class="setting-copy">
              <strong>reset settings</strong>
              <span>restore every option to its default</span>
            </div>
            <div class="setting-control">
              <button type="button" class="danger-button" on:click={() => askConfirm({ title: 'reset settings?', items: [{ path: stateInfo?.Settings || 'settings.json', size: 'file' }], run: () => service.ResetSettings() })}>reset</button>
            </div>
          </div>
          <div class="setting-row" data-setting-row="clearHistory">
            <div class="setting-copy">
              <strong>clear history</strong>
              <span>delete the operations log</span>
            </div>
            <div class="setting-control">
              <button type="button" class="danger-button" on:click={() => askConfirm({ title: 'clear history?', items: [{ path: stateInfo?.Operations || 'operations.log', size: 'file' }], run: () => service.ClearHistory() })}>clear</button>
            </div>
          </div>
        </section>
      {/if}
    {/if}
  </div>

  {#if confirmAction}
    <Confirm
      items={confirmAction.items}
      totalSize="1 file"
      action="confirm"
      busy={confirmBusy}
      error={confirmError}
      onCancel={() => (confirmAction = null)}
      onConfirm={runConfirm}
    />
  {/if}
</section>

<style>
  .settings-screen {
    display: grid;
    grid-template-columns: 240px minmax(0, 1fr);
    gap: 24px;
    height: 100%;
    min-height: 0;
    padding: 0 32px 24px;
    font-family: var(--font-ui);
  }

  .settings-side {
    display: flex;
    flex-direction: column;
    gap: 16px;
    min-height: 0;
    overflow-y: auto;
  }

  .settings-search {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 36px;
    padding: 0 12px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: var(--ink-card);
    color: var(--ink-text-dim);
  }

  .settings-search svg {
    width: 16px;
    height: 16px;
    flex: 0 0 auto;
    fill: none;
    stroke: currentColor;
    stroke-linecap: round;
    stroke-width: 1.7;
  }

  .settings-search input {
    width: 100%;
    border: 0;
    outline: 0;
    appearance: none;
    background: transparent;
    color: var(--ink-text);
    font: 13px var(--font-ui);
  }

  .settings-search input::placeholder {
    color: var(--ink-text-faint);
  }

  .settings-categories {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .settings-categories button {
    display: flex;
    align-items: center;
    height: 40px;
    padding: 0 12px;
    border: 0;
    border-radius: 12px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 500 14px var(--font-ui);
    text-align: left;
    text-transform: lowercase;
  }

  .settings-categories button.active {
    background: var(--accent-soft);
    color: var(--ink-text);
  }

  .settings-main {
    display: flex;
    flex-direction: column;
    gap: 16px;
    min-height: 0;
    padding-right: 4px;
    overflow-y: auto;
  }

  .settings-card {
    padding: 24px;
    border: 1px solid var(--ink-hairline);
    border-radius: 16px;
    background: rgba(255, 255, 255, 0.045);
  }

  .card-heading {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    margin-bottom: 16px;
  }

  .card-icon {
    display: grid;
    place-items: center;
    flex: 0 0 auto;
    width: 20px;
    height: 20px;
    color: var(--screen-accent);
  }

  .card-icon.danger {
    color: var(--tier-risk);
  }

  .card-heading h2 {
    margin: 0 0 2px;
    font-size: 15px;
    font-weight: 600;
    text-transform: lowercase;
  }

  .card-heading p {
    margin: 0;
    color: var(--ink-text-dim);
    font-size: 13px;
  }

  .setting-row {
    display: flex;
    align-items: center;
    gap: 16px;
    min-height: 64px;
    border-top: 1px solid var(--ink-hairline);
  }

  .setting-copy {
    display: grid;
    gap: 3px;
    min-width: 0;
  }

  .setting-copy strong {
    font-size: 14px;
    font-weight: 500;
    text-transform: lowercase;
  }

  .setting-copy span {
    color: var(--ink-text-dim);
    font-size: 12px;
  }

  .setting-control {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
    min-width: 0;
    margin-left: auto;
  }

  .segmented {
    position: relative;
    display: inline-flex;
    align-items: center;
    height: 30px;
    padding: 3px;
    border-radius: 10px;
    background: rgba(255, 255, 255, 0.06);
  }

  .segmented-thumb {
    position: absolute;
    top: 3px;
    bottom: 3px;
    left: 3px;
    width: calc((100% - 6px) / var(--count));
    border-radius: 8px;
    background: rgba(255, 255, 255, 0.12);
    transform: translateX(calc(var(--index) * 100%));
    transition: transform 200ms var(--easing);
  }

  .segmented button {
    position: relative;
    z-index: 1;
    height: 24px;
    padding: 0 12px;
    border: 0;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 12px var(--font-ui);
    text-transform: lowercase;
  }

  .segmented button[aria-selected='true'] {
    color: var(--ink-text);
  }

  .dropdown {
    position: relative;
  }

  .dropdown-pill {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    height: 32px;
    padding: 0 12px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: rgba(255, 255, 255, 0.075);
    color: var(--ink-text);
    cursor: pointer;
    font: 12px var(--font-ui);
    text-transform: lowercase;
  }

  .dropdown-pill svg {
    width: 14px;
    height: 14px;
    fill: none;
    stroke: currentColor;
    stroke-linecap: round;
    stroke-width: 1.8;
  }

  .dropdown-list {
    position: absolute;
    right: 0;
    z-index: 5;
    min-width: 140px;
    margin: 6px 0 0;
    padding: 4px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: #1c1d22;
    list-style: none;
  }

  .dropdown-list button {
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    height: 32px;
    padding: 0 10px;
    border: 0;
    border-radius: 7px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 12px var(--font-ui);
    text-align: left;
    text-transform: lowercase;
  }

  .dropdown-list button:hover,
  .dropdown-list button[aria-selected='true'] {
    background: rgba(255, 255, 255, 0.07);
    color: var(--ink-text);
  }

  .switch {
    position: relative;
    width: 40px;
    height: 24px;
    padding: 0;
    border: 0;
    border-radius: 12px;
    background: rgba(255, 255, 255, 0.16);
    cursor: pointer;
    transition: background 200ms var(--easing);
  }

  .switch[aria-checked='true'] {
    background: var(--screen-accent);
  }

  .switch span {
    position: absolute;
    top: 3px;
    left: 3px;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background: #fff;
    transition: transform 200ms var(--easing);
  }

  .switch[aria-checked='true'] span {
    transform: translateX(16px);
  }

  .roots {
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-width: 260px;
    max-width: 360px;
  }

  .root-row {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 40px;
    padding: 0 8px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    color: var(--ink-text-dim);
  }

  .root-row code {
    overflow: hidden;
    flex: 1;
    font: 11px var(--font-num);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .icon-button {
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    border: 0;
    border-radius: 6px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
  }

  .icon-button:hover {
    background: rgba(255, 255, 255, 0.08);
    color: var(--ink-text);
  }

  .icon-button svg {
    width: 14px;
    height: 14px;
    fill: none;
    stroke: currentColor;
    stroke-linecap: round;
    stroke-width: 1.8;
  }

  .quiet-button,
  .danger-button {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 32px;
    padding: 0 12px;
    border: 0;
    border-radius: 10px;
    cursor: pointer;
    font: 12px var(--font-ui);
    text-transform: lowercase;
  }

  .quiet-button {
    background: rgba(255, 255, 255, 0.075);
    color: var(--ink-text);
  }

  .danger-button {
    background: rgba(229, 83, 75, 0.18);
    color: var(--tier-risk);
  }

  .quiet-button:disabled,
  .danger-button:disabled {
    cursor: default;
    opacity: 0.6;
  }

  .health-control {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .status-chip {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 24px;
    padding: 0 10px;
    border-radius: 10px;
    background: rgba(255, 255, 255, 0.07);
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
    text-transform: lowercase;
    white-space: nowrap;
  }

  .status-chip.ok {
    color: var(--ok);
  }

  .status-chip.bad {
    color: var(--tier-risk);
  }

  .chip-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: currentColor;
  }

  .result-chip {
    color: var(--ok);
    font: 11px var(--font-ui);
    text-transform: lowercase;
  }

  .path-value {
    overflow: hidden;
    max-width: 320px;
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .value-text {
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
  }

  .value-text.mono {
    font-family: var(--font-num);
    font-size: 11px;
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

  .danger-card {
    border-color: rgba(229, 83, 75, 0.24);
    background: rgba(229, 83, 75, 0.08);
  }

  .settings-state {
    padding: 20px;
    border: 1px solid var(--ink-hairline);
    border-radius: 16px;
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
  }

  :global(.reduce-motion *),
  :global(.reduce-motion *::before),
  :global(.reduce-motion *::after) {
    transition-duration: 0ms !important;
    animation-duration: 0ms !important;
  }
</style>
