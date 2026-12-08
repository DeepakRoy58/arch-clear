<script>
  import { onDestroy, onMount } from 'svelte'
  import { displaySize } from '../displaySize'
  import Icon from '../icons/Icon.svelte'

  export let service

  let snapshot = null
  let error = ''
  let loading = true
  let refreshTimer
  let sortKey = 'mem'
  let sortDesc = true
  let menuOpen = ''
  let menuNotice = ''
  let histories = {
    cpu: [],
    memory: [],
    swap: [],
    disk: [],
    load: [],
    uptime: [],
    processes: [],
    network: []
  }

  $: memoryPercent = percentage(snapshot?.MemoryUsedBytes, snapshot?.MemoryTotalBytes)
  $: swapPercent = percentage(snapshot?.SwapUsedBytes, snapshot?.SwapTotalBytes)
  $: diskPercent = percentage(snapshot?.DiskUsedBytes, snapshot?.DiskTotalBytes)
  $: metrics = snapshot ? [
    {
      key: 'cpu',
      label: 'cpu',
      value: snapshot.CPUPercent.toFixed(1),
      unit: '%',
      meta: `${snapshot.CPUCores} cores`,
      detail: `load ${snapshot.LoadAverage.map((value) => value.toFixed(2)).join(' · ')}`,
      trend: histories.cpu
    },
    {
      key: 'memory',
      label: 'memory',
      value: memoryPercent.toFixed(1),
      unit: '%',
      meta: 'ram',
      detail: `${displaySize(snapshot.MemoryUsedBytes)} used · ${displaySize(snapshot.MemoryTotalBytes)} total`,
      trend: histories.memory
    },
    {
      key: 'swap',
      label: 'swap',
      value: snapshot.SwapTotalBytes ? swapPercent.toFixed(1) : '—',
      unit: snapshot.SwapTotalBytes ? '%' : 'not configured',
      meta: snapshot.SwapTotalBytes ? 'swap space' : 'no swap',
      detail: snapshot.SwapTotalBytes
        ? `${displaySize(snapshot.SwapUsedBytes)} used · ${displaySize(snapshot.SwapTotalBytes)} total`
        : 'No swap space is configured.',
      trend: histories.swap
    },
    {
      key: 'disk',
      label: 'home volume',
      value: diskPercent.toFixed(1),
      unit: '% used',
      meta: 'filesystem',
      detail: `${displaySize(snapshot.DiskUsedBytes)} used · ${displaySize(snapshot.DiskTotalBytes)} total`,
      trend: histories.disk
    },
    {
      key: 'load',
      label: 'load average',
      value: snapshot.LoadAverage[0].toFixed(2),
      unit: '1 min',
      meta: `5m ${snapshot.LoadAverage[1].toFixed(2)}`,
      detail: `15 minute average ${snapshot.LoadAverage[2].toFixed(2)}`,
      trend: histories.load
    },
    {
      key: 'uptime',
      label: 'uptime',
      value: formatUptime(snapshot.UptimeSeconds),
      unit: 'system',
      meta: 'since boot',
      detail: `collected ${new Date(snapshot.CollectedAt).toLocaleTimeString()}`,
      trend: histories.uptime
    },
    {
      key: 'processes',
      label: 'processes',
      value: String(snapshot.ProcessCount),
      unit: 'running',
      meta: 'procfs',
      detail: `${snapshot.AppGroups?.length || 0} apps grouped from ${snapshot.ProcessCount} processes`,
      trend: histories.processes
    },
    {
      key: 'network',
      label: 'network',
      value: (snapshot.NetworkRxKiBPerSecond + snapshot.NetworkTxKiBPerSecond).toFixed(1),
      unit: 'KiB/s',
      meta: 'all interfaces',
      detail: `↑ ${snapshot.NetworkTxKiBPerSecond.toFixed(1)} · ↓ ${snapshot.NetworkRxKiBPerSecond.toFixed(1)} KiB/s`,
      trend: histories.network
    }
  ] : []
  $: groups = sortGroups(snapshot?.AppGroups || [])

  function sortGroups(list) {
    const sorted = [...list].sort((left, right) => {
      let order = 0
      if (sortKey === 'name') order = left.Name.localeCompare(right.Name)
      else if (sortKey === 'cpu') order = left.CPUPercent - right.CPUPercent
      else order = left.MemoryBytes - right.MemoryBytes
      return sortDesc ? -order : order
    })
    return sorted.slice(0, 15)
  }

  function setSort(key) {
    if (sortKey === key) sortDesc = !sortDesc
    else {
      sortKey = key
      sortDesc = key !== 'name'
    }
  }

  function formatMemory(bytes) {
    if (bytes >= 1024 ** 3) return `${(bytes / 1024 ** 3).toFixed(1)} gib`
    if (bytes >= 1024 ** 2) return `${(bytes / 1024 ** 2).toFixed(1)} mib`
    return `${Math.round(bytes / 1024)} kib`
  }

  async function copyText(text) {
    try {
      await navigator.clipboard.writeText(text)
      menuNotice = 'copied'
    } catch {
      menuNotice = 'clipboard is unavailable'
    }
    setTimeout(() => (menuNotice = ''), 2000)
  }

  async function openFolder(path) {
    try {
      if (!path) throw new Error('no executable path')
      await service.OpenPath(path)
    } catch (cause) {
      menuNotice = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
      setTimeout(() => (menuNotice = ''), 3000)
    }
  }

  function percentage(used = 0, total = 0) {
    return total > 0 ? Math.min(100, (used / total) * 100) : 0
  }

  function formatUptime(seconds) {
    const days = Math.floor(seconds / 86400)
    const hours = Math.floor((seconds % 86400) / 3600)
    const minutes = Math.floor((seconds % 3600) / 60)
    if (days) return `${days}d ${hours}h`
    if (hours) return `${hours}h ${minutes}m`
    return `${minutes}m`
  }

  function recordHistory(current) {
    const values = {
      cpu: current.CPUPercent,
      memory: percentage(current.MemoryUsedBytes, current.MemoryTotalBytes),
      swap: percentage(current.SwapUsedBytes, current.SwapTotalBytes),
      disk: percentage(current.DiskUsedBytes, current.DiskTotalBytes),
      load: current.LoadAverage[0],
      uptime: current.UptimeSeconds,
      processes: current.ProcessCount,
      network: current.NetworkRxKiBPerSecond + current.NetworkTxKiBPerSecond
    }
    histories = Object.fromEntries(Object.entries(histories).map(([key, samples]) => [
      key,
      [...samples, values[key]].slice(-24)
    ]))
  }

  async function refresh() {
    if (typeof document !== 'undefined' && document.visibilityState !== 'visible') return
    try {
      if (!service?.SystemStatus) throw new Error('The system status service is unavailable.')
      const current = await service.SystemStatus()
      recordHistory(current)
      snapshot = current
      error = ''
    } catch (cause) {
      error = cause instanceof Error ? cause.message : String(cause)
    } finally {
      loading = false
    }
  }

  function sparkPoints(values) {
    if (values.length < 2) return ''
    const min = Math.min(...values)
    const range = Math.max(...values) - min || 1
    return values.map((value, index) => {
      const x = (index / (values.length - 1)) * 100
      const y = 28 - ((value - min) / range) * 22
      return `${x},${y}`
    }).join(' ')
  }

  function sparkCurrent(values) {
    if (!values.length) return { x: 0, y: 16 }
    const min = Math.min(...values)
    const range = Math.max(...values) - min || 1
    return {
      x: values.length === 1 ? 50 : 100,
      y: 28 - ((values[values.length - 1] - min) / range) * 22
    }
  }

  onMount(() => {
    refresh()
    refreshTimer = setInterval(refresh, 1000)
  })

  onDestroy(() => clearInterval(refreshTimer))
</script>

<section class="status-screen" aria-label="system status" data-status-screen>
  {#if error && !snapshot}
    <p class="status-state" role="alert">{error}</p>
  {:else if loading && !snapshot}
    <p class="status-state" role="status">Reading live system status…</p>
  {:else if snapshot}
  {#if error}
    <p class="status-refresh-error" role="alert">{error}</p>
  {/if}
  <div class="status-grid" data-status-grid>
    {#each metrics as metric (metric.key)}
      <article class="status-card" data-status-card={metric.key}>
        <header class="status-card-heading">
          <span class="status-indicator" aria-hidden="true"><Icon name={metric.key} size={14} /></span>
          <h2>{metric.label}</h2>
          <span class="status-meta">{metric.meta}</span>
        </header>
        <div class="status-value">
          <strong>{metric.value}</strong>
          <span>{metric.unit}</span>
        </div>
        <svg class="status-sparkline" viewBox="0 0 100 32" preserveAspectRatio="none" role="img" aria-label={`${metric.label} recent trend`}>
          <polyline points={sparkPoints(metric.trend)} />
          {#if metric.trend.length}
            <circle cx={sparkCurrent(metric.trend).x} cy={sparkCurrent(metric.trend).y} r="1.8" />
          {/if}
        </svg>
        <p>{metric.detail}</p>
      </article>
    {/each}
  </div>

  <section class="process-panel" aria-label="process table" data-process-table>
    <header class="process-heading">
      <div>
        <h2>processes</h2>
        <span>{snapshot.ProcessCount} running · grouped by app</span>
      </div>
      <span class="process-snapshot">sampled {new Date(snapshot.CollectedAt).toLocaleTimeString()}</span>
    </header>
    <div class="process-scroll">
      <table>
        <thead>
          <tr>
            <th scope="col" class="sortable" aria-sort={sortKey === 'name' ? (sortDesc ? 'descending' : 'ascending') : 'none'}>
              <button type="button" on:click={() => setSort('name')}>name <span aria-hidden="true">{sortKey === 'name' ? (sortDesc ? '↓' : '↑') : ''}</span></button>
            </th>
            <th scope="col" class="sortable" aria-sort={sortKey === 'mem' ? (sortDesc ? 'descending' : 'ascending') : 'none'}>
              <button type="button" on:click={() => setSort('mem')}>mem <span aria-hidden="true">{sortKey === 'mem' ? (sortDesc ? '↓' : '↑') : ''}</span></button>
            </th>
            <th scope="col" class="sortable" aria-sort={sortKey === 'cpu' ? (sortDesc ? 'descending' : 'ascending') : 'none'}>
              <button type="button" on:click={() => setSort('cpu')}>% cpu <span aria-hidden="true">{sortKey === 'cpu' ? (sortDesc ? '↓' : '↑') : ''}</span></button>
            </th>
            <th scope="col">pid</th>
            <th scope="col"><span class="visually-hidden">row actions</span></th>
          </tr>
        </thead>
        <tbody>
          {#each groups as group (group.Key)}
            <tr data-process-row={group.Name} class:heavy-cpu={group.CPUPercent > 50} class:heavy-mem={group.MemoryBytes > 1073741824}>
              <td class="process-name">
                {#if group.CPUPercent > 50}<span class="heavy-tick red" aria-hidden="true"></span>{:else if group.MemoryBytes > 1073741824 || group.CPUPercent > 25}<span class="heavy-tick amber" aria-hidden="true"></span>{/if}
                <span class="process-icon" aria-hidden="true">
                  {#if group.Icon && group.Icon.startsWith('data:')}
                    <img src={group.Icon} alt="" />
                  {:else if group.Kind === 'kernel'}
                    <Icon name="load" size={12} />
                  {:else if group.Kind === 'process'}
                    <Icon name="processes" size={12} />
                  {:else}
                    <Icon name="icon-neutral" size={12} />
                  {/if}
                </span>
                <strong>{group.Name}</strong>
                {#if group.Count > 1}<span class="process-count">({group.Count})</span>{/if}
                {#if group.CPUPercent > 50}<span class="flame" title="high cpu" aria-hidden="true"><Icon name="load" size={11} /></span>{/if}
              </td>
              <td class="process-mem">{formatMemory(group.MemoryBytes)}</td>
              <td class="process-cpu">
                <span class="cpu-bar" aria-hidden="true"><span style={`width: ${Math.min(100, group.CPUPercent)}%`} class:hot={group.CPUPercent > 50}></span></span>
                <span class:hot={group.CPUPercent > 50}>{group.CPUPercent.toFixed(1)}%</span>
              </td>
              <td class="process-pid">{group.MainPID}</td>
              <td class="process-menu-cell">
                <button type="button" class="row-menu-button" aria-label={`Actions for ${group.Name}`} aria-expanded={menuOpen === group.Key} on:click={() => (menuOpen = menuOpen === group.Key ? '' : group.Key)}>
                  <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="6" cy="12" r="1.4" /><circle cx="12" cy="12" r="1.4" /><circle cx="18" cy="12" r="1.4" /></svg>
                </button>
                {#if menuOpen === group.Key}
                  <div class="row-menu" role="menu">
                    <button type="button" role="menuitem" on:click={() => { copyText(String(group.MainPID)); menuOpen = '' }}>copy pid</button>
                    <button type="button" role="menuitem" on:click={() => { copyText(group.Command || group.Name); menuOpen = '' }}>copy command line</button>
                    <button type="button" role="menuitem" on:click={() => { openFolder(group.Executable); menuOpen = '' }}>open app folder</button>
                  </div>
                {/if}
              </td>
            </tr>
          {/each}
          {#if !groups.length}
            <tr><td colspan="5">no readable processes.</td></tr>
          {/if}
        </tbody>
      </table>
    </div>
    {#if menuNotice}<p class="process-notice" role="status">{menuNotice}</p>{/if}
  </section>
  {/if}
</section>

<style>
  .status-screen {
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-height: 100%;
  }

  .status-grid {
    display: grid;
    flex: 0 0 auto;
    grid-template-columns: minmax(0, 1.5fr) repeat(3, minmax(0, 1fr));
    gap: 12px;
  }

  .status-card,
  .process-panel {
    overflow: hidden;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-card);
    background: var(--ink-card);
  }

  .status-card {
    display: grid;
    grid-template-rows: auto auto 24px auto;
    min-width: 0;
    min-height: 132px;
    padding: 16px 16px 12px;
  }

  .status-card-heading,
  .status-value {
    display: flex;
    align-items: center;
  }

  .status-card-heading {
    gap: 8px;
    min-width: 0;
  }

  .status-card-heading h2,
  .process-heading h2 {
    margin: 0;
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
    text-transform: lowercase;
  }

  .status-indicator {
    display: inline-flex;
    flex: 0 0 auto;
    align-items: center;
    justify-content: center;
    color: var(--screen-accent);
  }

  .process-dot {
    display: inline-flex;
    flex: 0 0 auto;
    align-items: center;
    color: var(--screen-accent);
  }

  .status-meta {
    overflow: hidden;
    margin-left: auto;
    padding: 4px 8px;
    border-radius: var(--radius-chip);
    background: var(--ink-card-raised);
    color: var(--ink-text-dim);
    font: 9px var(--font-ui);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .status-value {
    align-items: baseline;
    gap: 4px;
    min-height: 40px;
  }

  .status-value strong {
    color: var(--ink-text);
    font-size: 25px;
    font-weight: 500;
    letter-spacing: -0.04em;
  }

  .status-value span {
    align-self: baseline;
    color: var(--ink-text-dim);
    font: 14px var(--font-ui);
  }

  .status-sparkline {
    width: 100%;
    height: 24px;
    overflow: visible;
  }

  .status-sparkline polyline {
    fill: none;
    stroke: var(--screen-accent);
    stroke-linecap: round;
    stroke-linejoin: round;
    stroke-width: 1.5;
    vector-effect: non-scaling-stroke;
  }

  .status-sparkline circle {
    fill: var(--screen-accent);
  }

  .status-state,
  .status-refresh-error {
    padding: 16px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-card);
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
  }

  .status-refresh-error {
    margin: 0;
  }

  .status-card p {
    overflow: hidden;
    margin: 4px 0 0;
    color: var(--ink-text-dim);
    font: 10px var(--font-ui);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .process-panel {
    position: relative;
    flex: 1 1 auto;
    min-height: 0;
    padding: 0 12px 8px;
  }

  .process-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-height: 40px;
    border-bottom: 1px solid var(--ink-hairline);
  }

  .process-heading > div {
    display: flex;
    align-items: baseline;
    gap: 10px;
  }

  .process-heading > div span,
  .process-snapshot {
    color: var(--ink-text-faint);
    font: 10px var(--font-ui);
  }

  .process-snapshot {
    color: var(--screen-accent);
  }

  .process-scroll {
    max-height: calc(100vh - 420px);
    overflow-y: auto;
  }

  .process-panel table,
  .process-panel thead,
  .process-panel tbody {
    display: block;
    width: 100%;
  }

  .process-panel thead tr,
  .process-panel tbody tr {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 92px 130px 72px 40px;
    align-items: center;
    height: 34px;
  }

  .process-panel th,
  .process-panel td {
    display: flex;
    align-items: center;
    height: 34px;
    border-bottom: 1px solid var(--ink-hairline);
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
    white-space: nowrap;
  }

  .process-panel thead th {
    color: var(--ink-text-dim);
    font: 400 11px var(--font-ui);
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }

  .process-panel thead th:first-child {
    text-align: left;
  }

  .process-panel th:not(:first-child),
  .process-panel td:not(:first-child) {
    justify-content: flex-end;
  }

  .process-panel thead th button {
    padding: 0;
    border: 0;
    background: transparent;
    color: inherit;
    cursor: pointer;
    font: inherit;
    letter-spacing: inherit;
    text-transform: inherit;
  }

  .process-panel tbody tr:hover {
    background: rgba(255, 255, 255, 0.04);
    border-radius: 8px;
  }

  .process-name {
    display: flex;
    line-height: normal;
    align-items: center;
    gap: 8px;
    overflow: hidden;
    color: var(--ink-text);
    font: 600 13px var(--font-ui) !important;
    text-overflow: ellipsis;
  }

  .process-name strong {
    overflow: hidden;
    font-weight: 600;
    text-overflow: ellipsis;
  }

  .process-count {
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
  }

  .process-icon {
    display: grid;
    place-items: center;
    flex: 0 0 auto;
    width: 20px;
    height: 20px;
    overflow: hidden;
    border-radius: 5px;
    background: var(--ink-card);
    color: var(--screen-accent);
  }

  .process-icon img {
    width: 16px;
    height: 16px;
    object-fit: contain;
  }

  .heavy-tick {
    position: absolute;
    left: 0;
    width: 2px;
    height: 22px;
    border-radius: 2px;
  }

  .heavy-tick.red {
    background: #E5534B;
  }

  .heavy-tick.amber {
    background: #D9A441;
  }

  .flame {
    display: inline-flex;
    color: #E5534B;
  }

  .process-mem {
    padding-right: 10px;
  }

  .process-cpu {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
  }

  .cpu-bar {
    display: inline-block;
    width: 36px;
    height: 4px;
    border-radius: 2px;
    background: rgba(255, 255, 255, 0.08);
  }

  .cpu-bar > span {
    display: block;
    height: 100%;
    border-radius: 2px;
    background: var(--screen-accent);
  }

  .cpu-bar > span.hot {
    background: #E5534B;
  }

  .process-cpu > span.hot {
    color: #E5534B;
  }

  .process-pid {
    color: var(--ink-text-dim);
  }

  .process-menu-cell {
    position: relative;
    width: 40px;
  }

  .row-menu-button {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    margin-left: auto;
    border: 0;
    border-radius: 6px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
  }

  .row-menu-button:hover {
    background: rgba(255, 255, 255, 0.08);
    color: var(--ink-text);
  }

  .row-menu-button svg {
    width: 16px;
    height: 16px;
    fill: currentColor;
  }

  .row-menu {
    position: absolute;
    right: 0;
    z-index: 6;
    min-width: 170px;
    margin-top: 4px;
    padding: 4px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: #1e1f22;
  }

  .row-menu button {
    display: block;
    width: 100%;
    height: 30px;
    padding: 0 10px;
    border: 0;
    border-radius: 6px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 12px var(--font-ui);
    text-align: left;
    text-transform: lowercase;
  }

  .row-menu button:hover {
    background: rgba(255, 255, 255, 0.07);
    color: var(--ink-text);
  }

  .process-notice {
    position: absolute;
    right: 16px;
    bottom: 12px;
    margin: 0;
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
  }

  .visually-hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
  }

  @media (max-width: 1000px) {
    .status-card {
      padding-right: 12px;
      padding-left: 12px;
    }

    .process-panel thead th:first-child,
    .process-panel tbody th {
      width: 32%;
    }
  }
</style>
