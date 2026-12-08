<script>
  import { onMount } from 'svelte'
  import { displaySize } from '../displaySize'
  import Sparkline from '../parts/Sparkline.svelte'

  export let service

  let entries = []
  let loading = true
  let error = ''

  $: freedSeries = [...entries].reverse().map((entry) => entry.Bytes || 0)

  onMount(async () => {
    try {
      if (!service?.History) throw new Error('the history service is unavailable')
      entries = (await service.History()) || []
    } catch (cause) {
      error = (cause instanceof Error ? cause.message : String(cause)).toLowerCase()
    } finally {
      loading = false
    }
  })
</script>

<section class="history-screen" aria-label="operation history" data-history-screen>
  <header class="history-heading">
    <h1>operation history</h1>
    <span>{entries.length} recorded</span>
  </header>

  {#if error}
    <p class="history-state" role="alert">{error}</p>
  {:else if loading}
    <p class="history-state" role="status">reading the operations log…</p>
  {:else if entries.length}
    <div class="history-chart" aria-label="freed size per run">
      <Sparkline values={freedSeries} height={40} label="freed size per run" />
    </div>
    <ol class="history-list">
      {#each entries as entry, index (index)}
        <li class="history-entry" data-history-entry>
          <time>{entry.Time.slice(0, 16).replace('T', ' ')}</time>
          <strong>{entry.Action}</strong>
          <code>{entry.Detail}</code>
          <span class="history-bytes">{entry.Bytes ? displaySize(entry.Bytes) : '·'}</span>
          <span class="history-result" class:ok={entry.Result === 'removed'}>{entry.Result}</span>
        </li>
      {/each}
    </ol>
  {:else}
    <p class="history-state">no operations yet.</p>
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
    height: 48px;
    padding: 4px 8px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: var(--ink-card);
  }

  .history-list {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .history-entry {
    display: grid;
    grid-template-columns: 120px 84px minmax(0, 1fr) 90px 80px;
    align-items: center;
    gap: 12px;
    min-height: 40px;
    padding: 0 14px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: var(--ink-card);
  }

  .history-entry time,
  .history-entry code,
  .history-bytes {
    overflow: hidden;
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .history-entry strong {
    color: var(--ink-text);
    font: 500 12px var(--font-ui);
    text-transform: lowercase;
  }

  .history-bytes {
    text-align: right;
  }

  .history-result {
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
    text-align: right;
    text-transform: lowercase;
  }

  .history-result.ok {
    color: var(--ok);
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
