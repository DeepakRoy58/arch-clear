<script>
  import { onDestroy, onMount } from 'svelte'
  import Icon from '../icons/Icon.svelte'
  import Confirm from '../parts/Confirm.svelte'
  import { displaySize } from '../displaySize'

  export let service

  const categories = [
    { key: 'cleanup', label: 'cleanup', icon: 'package' },
    { key: 'appearance', label: 'appearance', icon: 'layers' },
    { key: 'about', label: 'about', icon: 'home' },
    { key: 'data', label: 'data', icon: 'alarm-clock' }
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
  let confirmAction = null
  let confirmBusy = false
  let confirmError = ''
  let rightColumn
  let searchInput
  let saveTimer = null
  let pendingSave = null

  $: version = buildLine.match(/v([\d.]+)/)?.[1] || ''
  $: sha = buildLine.match(/\(([0-9a-f]+)/)?.[1] || ''
  $: built = buildLine.match(/,\s*([^)]+)\)/)?.[1] || ''
  $: dataFolder = stateInfo?.Log ? stateInfo.Log.split('/').slice(0, -1).join('/') : ''
  $: matches = (text) => !query.trim() || text.toLowerCase().includes(query.trim().toLowerCase())

  function applyMotion(value) {
    if (typeof document === 'undefined') return
    const on = value === 'on' || (value === 'system' && window.matchMedia?.('(prefers-reduced-motion: reduce)').matches)
    document.documentElement.classList.toggle('reduce-motion', Boolean(on))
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

  function setValue(key, value) {
    current = { ...current, [key]: value }
    scheduleSave({ [key]: value })
    if (key === 'ReduceMotion') applyMotion(value)
  }

  async function run(key, action) {
    busy = { ...busy, [key]: true }
    chips = { ...chips, [key]: '' }
    try {
      await action()
      chips = { ...chips, [key]: 'done' }
    } catch (cause) {
      chips = { ...chips, [key]: (cause instanceof Error ? cause.message : String(cause)).toLowerCase() }
    } finally {
      busy = { ...busy, [key]: false }
    }
  }

  function toggleLauncher() {
    const install = health?.DesktopEntry !== 'installed'
    return run('launcher', async () => {
      await service.InstallDesktopEntry(install)
      health = await service.HealthReport()
    })
  }

  function scrollToGroup(key) {
    category = key
    rightColumn?.querySelector(`[data-group="${key}"]`)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }

  function onScroll() {
    if (!rightColumn) return
    const top = rightColumn.getBoundingClientRect().top + 24
    let active = category
    for (const node of rightColumn.querySelectorAll('[data-group]')) {
      if (node.getBoundingClientRect().top <= top) active = node.getAttribute('data-group')
    }
    category = active
  }

  function onKeydown(event) {
    if (event.key === '/' && document.activeElement !== searchInput) {
      event.preventDefault()
      searchInput?.focus()
    }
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
      <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10.8" cy="10.8" r="6.8"></circle><path d="m16 16 5 5"></path></svg>
      <input aria-label="search settings" bind:this={searchInput} bind:value={query} placeholder="search settings" />
    </div>
    <nav class="settings-categories" aria-label="settings categories">
      {#each categories as item (item.key)}
        <button type="button" class:active={category === item.key} on:click={() => scrollToGroup(item.key)}>
          <Icon name={item.icon} size={18} />
          {item.label}
        </button>
      {/each}
    </nav>
  </aside>

  <div class="settings-main" bind:this={rightColumn} on:scroll={onScroll} data-settings-scroll>
    {#if error}
      <p class="settings-state" role="alert">{error}</p>
    {:else if loading}
      <p class="settings-state" role="status">reading settings…</p>
    {:else if current}
      {#if matches('cleanup review items')}
        <section class="settings-card" data-group="cleanup" data-settings-card="cleanup">
          <header class="card-heading">
            <span class="card-icon" aria-hidden="true"><Icon name="package" size={20} /></span>
            <div><h2>cleanup</h2><p>how the cleaner treats what it finds</p></div>
          </header>
          <div class="setting-row" data-setting-row="reviewItems">
            <div class="setting-copy"><strong>review items</strong><span>where items in the review tier go</span></div>
            <div class="setting-control">
              <div class="segmented" role="tablist" aria-label="review items">
                <span class="segmented-thumb" style={`--index: ${current.ReviewItems === 'delete' ? 1 : 0}; --count: 2`}></span>
                {#each [{ value: 'trash', label: 'trash' }, { value: 'delete', label: 'delete' }] as option (option.value)}
                  <button type="button" role="tab" aria-selected={current.ReviewItems === option.value} tabindex={current.ReviewItems === option.value ? 0 : -1} on:click={() => setValue('ReviewItems', option.value)}>{option.label}</button>
                {/each}
              </div>
            </div>
          </div>
        </section>
      {/if}

      {#if matches('appearance reduce motion')}
        <section class="settings-card" data-group="appearance" data-settings-card="appearance">
          <header class="card-heading">
            <span class="card-icon" aria-hidden="true"><Icon name="layers" size={20} /></span>
            <div><h2>appearance</h2><p>how this window moves</p></div>
          </header>
          <div class="setting-row" data-setting-row="reduceMotion">
            <div class="setting-copy"><strong>reduce motion</strong><span>follows your desktop by default</span></div>
            <div class="setting-control">
              <div class="segmented" role="tablist" aria-label="reduce motion">
                <span class="segmented-thumb" style={`--index: ${['system', 'on', 'off'].indexOf(current.ReduceMotion)}; --count: 3`}></span>
                {#each [{ value: 'system', label: 'system' }, { value: 'on', label: 'on' }, { value: 'off', label: 'off' }] as option (option.value)}
                  <button type="button" role="tab" aria-selected={current.ReduceMotion === option.value} tabindex={current.ReduceMotion === option.value ? 0 : -1} on:click={() => setValue('ReduceMotion', option.value)}>{option.label}</button>
                {/each}
              </div>
            </div>
          </div>
        </section>
      {/if}

      {#if matches('about version build license data folder operation log launcher entry')}
        <section class="settings-card" data-group="about" data-settings-card="about">
          <header class="card-heading">
            <span class="card-icon" aria-hidden="true"><Icon name="home" size={20} /></span>
            <div><h2>about</h2><p>this build and where it keeps its files</p></div>
          </header>
          <div class="setting-row" data-setting-row="version">
            <div class="setting-copy"><strong>version</strong></div>
            <div class="setting-control"><span class="value-text">{version || '0.2.3'}</span></div>
          </div>
          <div class="setting-row" data-setting-row="build">
            <div class="setting-copy"><strong>build</strong><span>short sha and build time</span></div>
            <div class="setting-control"><span class="value-text mono">{sha || 'dev'}{built ? ` · ${built}` : ''}</span></div>
          </div>
          <div class="setting-row" data-setting-row="license">
            <div class="setting-copy"><strong>license</strong></div>
            <div class="setting-control"><span class="value-text">{license}</span></div>
          </div>
          <div class="setting-row" data-setting-row="dataFolder">
            <div class="setting-copy"><strong>data folder</strong><span>settings, log and operations</span></div>
            <div class="setting-control">
              <code class="path-value" title={dataFolder}>{dataFolder}</code>
              <button type="button" class="quiet-button" on:click={() => run('open', () => service.OpenStateFolder())}>open</button>
            </div>
          </div>
          <div class="setting-row" data-setting-row="operationLog">
            <div class="setting-copy"><strong>operation log</strong><span>one line per finished step</span></div>
            <div class="setting-control"><span class="value-text mono">{stateInfo?.Operations || ''} · {displaySize(stateInfo?.OperationsSize || 0)}</span></div>
          </div>
          <div class="setting-row" data-setting-row="launcher">
            <div class="setting-copy"><strong>launcher entry</strong><span>menu entry in your applications folder</span></div>
            <div class="setting-control">
              <span class="status-chip" class:ok={health?.DesktopEntry === 'installed'} class:bad={health?.DesktopEntry !== 'installed'}>{health?.DesktopEntry || 'not installed'}</span>
              {#if chips.launcher}<span class="result-chip">{chips.launcher}</span>{/if}
              <button type="button" class="quiet-button" disabled={busy.launcher} on:click={toggleLauncher}>
                {health?.DesktopEntry === 'installed' ? 'remove' : 'install'}
                {#if busy.launcher}<span class="spinner" aria-hidden="true"></span>{/if}
              </button>
            </div>
          </div>
        </section>
      {/if}

      {#if matches('data reset settings clear history')}
        <section class="settings-card danger-card" data-group="data" data-settings-card="data">
          <header class="card-heading">
            <span class="card-icon danger" aria-hidden="true"><Icon name="alarm-clock" size={20} /></span>
            <div><h2>data</h2><p>these delete only arch-clear's own files</p></div>
          </header>
          <div class="setting-row" data-setting-row="resetSettings">
            <div class="setting-copy"><strong>reset settings</strong><span>restore every option to its default</span></div>
            <div class="setting-control">
              {#if chips.reset}<span class="result-chip">{chips.reset}</span>{/if}
              <button type="button" class="danger-button" on:click={() => { confirmAction = { title: 'reset settings?', items: [{ path: stateInfo?.Settings || 'settings.json', size: 'file' }], run: async () => { current = await service.ResetSettings() } }; confirmError = '' }}>reset</button>
            </div>
          </div>
          <div class="setting-row" data-setting-row="clearHistory">
            <div class="setting-copy"><strong>clear history</strong><span>delete the operations log</span></div>
            <div class="setting-control">
              {#if chips.history}<span class="result-chip">{chips.history}</span>{/if}
              <button type="button" class="danger-button" on:click={() => { confirmAction = { title: 'clear history?', items: [{ path: stateInfo?.Operations || 'operations.log', size: 'file' }], run: async () => { await service.ClearHistory() } }; confirmError = '' }}>clear</button>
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
      onConfirm={async () => {
        confirmBusy = true
        confirmError = ''
        try {
          await confirmAction.run()
          chips = { ...chips, [confirmAction.title.startsWith('reset') ? 'reset' : 'history']: 'done' }
          confirmAction = null
        } catch (cause) {
          confirmError = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
        } finally {
          confirmBusy = false
        }
      }}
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
    padding-right: 16px;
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
    gap: 10px;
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
    padding-right: 16px;
    overflow-y: auto;
  }

  .settings-card {
    display: flex;
    flex-direction: column;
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
    background: var(--accent-soft);
    box-shadow: inset 0 0 0 1px var(--ink-hairline);
    transform: translateX(calc(var(--index) * 100%));
    transition: transform 200ms var(--easing);
  }

  .segmented button {
    position: relative;
    z-index: 1;
    flex: 1 1 0;
    min-width: 58px;
    height: 24px;
    padding: 0 10px;
    border: 0;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 12px var(--font-ui);
    text-align: center;
    text-transform: lowercase;
  }

  .segmented button[aria-selected='true'] {
    color: var(--ink-text);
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

  .result-chip {
    color: var(--ok);
    font: 11px var(--font-ui);
    text-transform: lowercase;
  }

  .path-value {
    overflow: hidden;
    max-width: 300px;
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
</style>
