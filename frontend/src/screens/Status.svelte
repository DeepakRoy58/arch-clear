<script>
  const metrics = [
    { key: 'health', label: 'health', value: '98', unit: 'score', meta: 'stable', detail: 'all checks passed', trend: [48, 52, 50, 58, 55, 62, 60, 67, 64, 72, 70, 76] },
    { key: 'cpu', label: 'cpu', value: '23', unit: '%', meta: '46°C', detail: 'load 4.1 · 8 cores', trend: [18, 30, 24, 55, 48, 43, 38, 42, 34, 30, 28, 23] },
    { key: 'gpu', label: 'gpu', value: '4', unit: '%', meta: '41°C', detail: 'idle · 6 graphics cores', trend: [8, 8, 9, 8, 8, 8, 7, 7, 6, 5, 5, 4] },
    { key: 'memory', label: 'memory', value: '64', unit: '%', meta: 'pressure 18%', detail: '10.2 GiB used · 5.8 GiB free', trend: [56, 58, 59, 57, 60, 61, 60, 63, 62, 64, 63, 64] },
    { key: 'battery', label: 'battery', value: '86', unit: '%', meta: 'healthy', detail: 'plugged in · 52 cycles', trend: [90, 90, 89, 89, 88, 88, 87, 87, 86, 86, 86, 86] },
    { key: 'disk', label: 'disk', value: '214', unit: 'GiB free', meta: '1 TiB', detail: '72% used · primary volume', trend: [70, 69, 69, 68, 68, 67, 67, 67, 66, 66, 65, 64] },
    { key: 'network', label: 'network', value: '12', unit: 'KiB/s', meta: 'connected', detail: '↑ 9 KiB/s · ↓ 3 KiB/s', trend: [22, 24, 23, 28, 25, 30, 28, 26, 32, 29, 34, 31] },
    { key: 'fan', label: 'fan', value: '720', unit: 'rpm', meta: 'quiet', detail: 'automatic cooling', trend: [34, 36, 36, 40, 39, 43, 42, 44, 43, 41, 40, 39] }
  ]

  const processes = [
    { name: 'web-runtime', memory: '1.4 GiB', cpu: 18.2, power: '9.4 W', pid: 2481 },
    { name: 'desktop-shell', memory: '612 MiB', cpu: 8.6, power: '4.1 W', pid: 1062 },
    { name: 'text-editor', memory: '488 MiB', cpu: 4.8, power: '2.7 W', pid: 3914 },
    { name: 'file-indexer', memory: '320 MiB', cpu: 2.4, power: '1.6 W', pid: 1873 },
    { name: 'sync-worker', memory: '244 MiB', cpu: 1.7, power: '1.1 W', pid: 2160 },
    { name: 'search-service', memory: '192 MiB', cpu: 1.2, power: '0.8 W', pid: 1204 },
    { name: 'audio-service', memory: '128 MiB', cpu: 0.6, power: '0.4 W', pid: 934 },
    { name: 'update-checker', memory: '84 MiB', cpu: 0.2, power: '0.1 W', pid: 3028 }
  ]

  function sparkPoints(values) {
    const min = Math.min(...values)
    const range = Math.max(...values) - min || 1
    return values.map((value, index) => {
      const x = (index / (values.length - 1)) * 100
      const y = 28 - ((value - min) / range) * 22
      return `${x},${y}`
    }).join(' ')
  }
</script>

<section class="status-screen" aria-label="system status" data-status-screen>
  <div class="status-grid" data-status-grid>
    {#each metrics as metric (metric.key)}
      <article class="status-card" data-status-card={metric.key}>
        <header class="status-card-heading">
          <span class="status-indicator" aria-hidden="true"></span>
          <h2>{metric.label}</h2>
          <span class="status-meta">{metric.meta}</span>
        </header>
        <div class="status-value">
          <strong>{metric.value}</strong>
          <span>{metric.unit}</span>
        </div>
        <svg class="status-sparkline" viewBox="0 0 100 32" preserveAspectRatio="none" role="img" aria-label={`${metric.label} recent trend`}>
          <polyline points={sparkPoints(metric.trend)} />
        </svg>
        <p>{metric.detail}</p>
      </article>
    {/each}
  </div>

  <section class="process-panel" aria-label="process table" data-process-table>
    <header class="process-heading">
      <div>
        <h2>processes</h2>
        <span>{processes.length} active</span>
      </div>
      <span class="process-snapshot">demo snapshot</span>
    </header>
    <table>
      <thead>
        <tr>
          <th scope="col">name</th>
          <th scope="col">memory</th>
          <th scope="col">% cpu</th>
          <th scope="col">power</th>
          <th scope="col">pid</th>
        </tr>
      </thead>
      <tbody>
        {#each processes as process (process.pid)}
          <tr data-process-row={process.name}>
            <th scope="row">
              <span class="process-dot" aria-hidden="true"></span>
              {process.name}
            </th>
            <td>{process.memory}</td>
            <td class="process-cpu">
              <span>{process.cpu.toFixed(1)}%</span>
              <span class="process-meter" aria-hidden="true">
                <span style={`width: ${process.cpu}%`}></span>
              </span>
            </td>
            <td>{process.power}</td>
            <td>{process.pid}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </section>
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

  .status-indicator,
  .process-dot {
    flex: 0 0 auto;
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--screen-accent);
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
    display: inline-block;
    width: 6px;
    height: 6px;
    margin-right: 8px;
    vertical-align: 1px;
    opacity: 0.75;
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
