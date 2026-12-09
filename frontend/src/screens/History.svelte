<script>
  import { onMount } from 'svelte'
  import { displaySize } from '../displaySize'
  import Sparkline from '../parts/Sparkline.svelte'

  export let service

  let runs = []
  let loading = true
  let error = ''
  let skipped = 0
  let expanded = new Set()

  function normalize(raw) {
    if (!raw || typeof raw !== 'object') return null
    return {
      time: String(raw.time ?? raw.Time ?? ''),
      action: String(raw.action ?? raw.Action ?? ''),
      path: String(raw.path ?? raw.detail ?? raw.Detail ?? raw.Path ?? ''),
      bytes: Number(raw.bytes ?? raw.Bytes ?? 0) || 0,
      result: String(raw.result ?? raw.Result ?? ''),
      run: String(raw.run ?? raw.Run ?? '')
    }
  }

  function groupRuns(lines) {
    const grouped = []
    for (const entry of lines) {
      const stamp = Date.parse(entry.time) || 0
      const last = grouped[grouped.length - 1]
      const sameRun = last && (
        (entry.run && entry.run === last.run) ||
        (!entry.run && !last.run && Math.abs(last.at - stamp) <= 60000)
      )
      if (sameRun) {
        last.lines.push(entry)
        last.at = stamp
        last.bytes += entry.bytes
        if (entry.result === 'failed') last.result = 'failed'
      } else {
        grouped.push({
          id: entry.run || `run-${grouped.length}`,
          run: entry.run,
          at: stamp,
          time: entry.time,
          lines: [entry],
          bytes: entry.bytes,
          result: entry.result
        })
      }
    }
    return grouped
  }

  function toggle(id) {
    const next = new Set(expanded)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    expanded = next
  }

  function shortDate(time) {
    const stamp = Date.parse(time)
    if (!stamp) return time
    return new Date(stamp).toLocaleString()
  }

  async function loadHistory() {
    loading = true
    error = ''
    try {
      if (!service?.History) throw new Error('the history service is unavailable')
      const raw = await service.History()
      const list = Array.isArray(raw) ? raw : []
      const mapped = list.map(normalize).filter(Boolean)
      skipped = list.length - mapped.length
      runs = groupRuns(mapped)
    } catch (cause) {
      error = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      loading = false
    }
  }

  onMount(loadHistory)
</script>

<section class="history-screen" aria-label="operation history" data-history-screen>
  <header class="history-heading">
    <h1>operation history</h1>
    <span>{runs.length} runs</span>
  </header>

  {#if error}
    <p class="history-state" role="alert">{error}</p>
  {:else if loading}
    <p class="history-state" role="status">reading the operations log…</p>
  {:else if runs.length}
    <div class="history-chart" aria-label="freed size per run">
      <Sparkline values={[...runs].reverse().map((run) => run.bytes)} height={40} label="freed size per run" />
    </div>
    <ol class="history-list">
      {#each runs as run (run.id + run.time)}
        <li class="history-card" data-history-run>
          <button type="button" class="run-head" aria-expanded={expanded.has(run.id)} on:click={() => toggle(run.id)}>
            <span class="run-date">{shortDate(run.time)}</span>
            <span class="run-items">{run.lines.length} items</span>
            <span class="run-size">{displaySize(run.bytes)}</span>
            <span class="run-result" class:ok={run.result === 'removed'} class:bad={run.result === 'failed'}>{run.result || 'logged'}</span>
          </button>
          {#if expanded.has(run.id)}
            <div class="run-lines">
              {#each run.lines as line, index (index)}
                <div class="run-line">
                  <time>{line.time.slice(11, 19)}</time>
                  <strong>{line.action}</strong>
                  <code>{line.path}</code>
                  <span>{line.bytes ? displaySize(line.bytes) : '·'}</span>
                  <span>{line.result}</span>
                </div>
              {/each}
            </div>
          {/if}
        </li>
      {/each}
    </ol>
  {:else}
    <p class="history-state">no cleanups yet</p>
  {/if}
  {#if skipped}
    <p class="history-state">{skipped} lines could not be read</p>
  {/if}
</section>

<style>
  .history-screen {
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-height: 100%;
    font-family: var(--font-ui);
  }

  .history-heading {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    min-height: 40px;
  }

  .history-heading h1 {
    margin: 0;
    font-size: 17px;
    font-weight: 600;
    text-transform: lowercase;
  }

  .history-heading span {
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
  }

  .history-chart {
    box-sizing: border-box;
    width: 100%;
    height: 72px;
    padding: 10px 14px;
    overflow: hidden;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: var(--ink-card);
  }

  .history-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .history-card {
    border: 1px solid var(--ink-hairline);
    border-radius: 12px;
    background: var(--ink-card);
  }

  .run-head {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 90px 100px 80px;
    align-items: center;
    gap: 12px;
    width: 100%;
    min-height: 44px;
    padding: 0 14px;
    border: 0;
    background: transparent;
    color: inherit;
    cursor: pointer;
    text-align: left;
  }

  .run-date {
    color: var(--ink-text);
    font: 12px var(--font-num);
  }

  .run-items,
  .run-size {
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
  }

  .run-result {
    justify-self: end;
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
    text-transform: lowercase;
  }

  .run-result.ok {
    color: var(--ok);
  }

  .run-result.bad {
    color: var(--tier-risk);
  }

  .run-lines {
    display: flex;
    flex-direction: column;
    padding: 4px 14px 10px;
    border-top: 1px solid var(--ink-hairline);
  }

  .run-line {
    display: grid;
    grid-template-columns: 70px 80px minmax(0, 1fr) 80px 70px;
    gap: 10px;
    align-items: center;
    min-height: 28px;
    color: var(--ink-text-dim);
    font: 10px var(--font-num);
  }

  .run-line code {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .history-state {
    padding: 20px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-card);
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
    text-transform: lowercase;
  }
</style>
