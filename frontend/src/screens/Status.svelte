<script>
  import { onDestroy, onMount } from 'svelte'
  import { displaySize } from '../displaySize'
  import Icon from '../icons/Icon.svelte'

  export let service

  let snapshot = null
  let error = ''
  let loading = true
  let refreshTimer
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
      detail: `${snapshot.Processes.length} highest CPU samples shown`,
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
  $: processes = snapshot?.Processes || []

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
    refreshTimer = setInterval(refresh, 2500)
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
        <span>{snapshot.ProcessCount} running</span>
      </div>
      <span class="process-snapshot">sampled {new Date(snapshot.CollectedAt).toLocaleTimeString()}</span>
    </header>
    <table>
      <thead>
        <tr>
          <th scope="col">name</th>
          <th scope="col">memory</th>
          <th scope="col">% cpu</th>
          <th scope="col">pid</th>
        </tr>
      </thead>
      <tbody>
        {#each processes as process (process.PID)}
          <tr data-process-row={process.Name}>
            <th scope="row">
              <span class="process-dot" aria-hidden="true"><Icon name="processes" size={11} /></span>
              {process.Name}
            </th>
            <td>{displaySize(process.MemoryBytes)}</td>
            <td class="process-cpu">
              <span>{process.CPUPercent.toFixed(1)}%</span>
              <span class="process-meter" aria-hidden="true">
                <span style={`width: ${Math.min(100, process.CPUPercent)}%`}></span>
              </span>
            </td>
            <td>{process.PID}</td>
          </tr>
        {/each}
        {#if !processes.length}
          <tr><td colspan="4">No readable processes.</td></tr>
        {/if}
      </tbody>
    </table>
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
    font: 11px var(--font-mono);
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
    font: 9px var(--font-mono);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .status-value {
    gap: 6px;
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
    font: 10px var(--font-mono);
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
    font: 11px var(--font-mono);
  }

  .status-refresh-error {
    margin: 0;
  }

  .status-card p {
    overflow: hidden;
    margin: 4px 0 0;
    color: var(--ink-text-dim);
    font: 10px var(--font-mono);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .process-panel {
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
    font: 10px var(--font-mono);
  }

  .process-snapshot {
    color: var(--screen-accent);
  }

  .process-panel table {
    width: 100%;
    border-collapse: collapse;
    table-layout: fixed;
  }

  .process-panel th,
  .process-panel td {
    overflow: hidden;
    border-bottom: 1px solid var(--ink-hairline);
    color: var(--ink-text-dim);
    font: 10px var(--font-mono);
    text-align: right;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .process-panel thead th {
    height: 29px;
    color: var(--ink-text-faint);
    font-size: 9px;
    font-weight: 400;
    text-transform: lowercase;
  }

  .process-panel thead th:first-child,
  .process-panel tbody th {
    width: 38%;
    text-align: left;
  }

  .process-panel tbody th,
  .process-panel tbody td {
    height: 34px;
    font-weight: 400;
  }

  .process-panel tbody th {
    color: var(--ink-text);
  }

  .process-dot {
    display: inline-flex;
    width: auto;
    height: auto;
    margin-right: 8px;
    color: var(--screen-accent);
    vertical-align: -1px;
    opacity: 0.85;
  }

  .process-cpu {
    white-space: normal !important;
  }

  .process-cpu > span:first-child {
    display: inline-block;
    min-width: 40px;
    text-align: right;
    vertical-align: middle;
  }

  .process-meter {
    display: inline-block;
    width: 46%;
    height: 5px;
    margin-left: 8px;
    border-radius: var(--radius-pill);
    background: var(--ink-card-raised);
    vertical-align: middle;
  }

  .process-meter > span {
    display: block;
    height: 100%;
    border-radius: inherit;
    background: var(--screen-accent);
  }

  .process-panel tbody tr:last-child th,
  .process-panel tbody tr:last-child td {
    border-bottom: 0;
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
