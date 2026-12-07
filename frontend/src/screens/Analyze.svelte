<script>
  import { onMount } from 'svelte'
  import { displaySize } from '../displaySize'

  const previewReport = {
    TotalBytes: 1024 ** 4,
    UsedBytes: 683 * 1024 ** 3,
    AvailableBytes: 341 * 1024 ** 3,
    Entries: [
      { Name: '.cache', Kind: 'directory', Size: 42.6 * 1024 ** 3, Files: 18342 },
      { Name: 'Projects', Kind: 'directory', Size: 28.1 * 1024 ** 3, Files: 14280 },
      { Name: 'Downloads', Kind: 'directory', Size: 13.4 * 1024 ** 3, Files: 893 },
      { Name: 'Pictures', Kind: 'directory', Size: 6.8 * 1024 ** 3, Files: 1240 },
      { Name: 'Documents', Kind: 'directory', Size: 2.2 * 1024 ** 3, Files: 416 }
    ],
    TotalEntries: 5,
    ScannedEntries: 35171,
    SkippedMounts: 0,
    Partial: false,
    Truncated: false
  }

  let report = typeof window !== 'undefined' && window.runtime ? null : previewReport
  let selectedName = ''
  let loading = false
  let error = ''
  $: entries = report?.Entries || []
  $: selectedEntry = entries.find((entry) => entry.Name === selectedName) || entries[0] || null
  $: maxEntrySize = Math.max(...entries.map((entry) => entry.Size), 1)
  $: usedPercent = report?.TotalBytes > 0
    ? Math.min(100, (report.UsedBytes / report.TotalBytes) * 100)
    : 0

  async function analyzeHome() {
    loading = true
    error = ''
    try {
      if (typeof window === 'undefined' || !window.runtime) {
        report = previewReport
        return
      }
      report = null
      selectedName = ''
      const service = window.go?.api?.Service
      if (!service?.AnalyzeHome) throw new Error('The disk analysis service is unavailable.')
      report = await service.AnalyzeHome()
    } catch (cause) {
      error = cause instanceof Error ? cause.message : String(cause)
    } finally {
      loading = false
    }
  }

  function segmentCount(size) {
    return Math.max(1, Math.round((size / maxEntrySize) * 12))
  }

  function tileSpan(size) {
    return Math.min(6, Math.max(2, Math.round((size / maxEntrySize) * 6)))
  }

  function entryShare(size) {
    return report?.TotalBytes > 0
      ? `${((size / report.TotalBytes) * 100).toFixed(1)}%`
      : '0%'
  }

  onMount(analyzeHome)
</script>

<section class="analysis-screen" aria-label="home folder analysis" data-analysis-screen>
  <header class="analysis-toolbar">
    <div class="analysis-root">
      <span class="root-mark" aria-hidden="true">/</span>
      <span>home folder</span>
      <span class="read-only-label">read only</span>
    </div>
    <div class="analysis-actions">
      {#if report}
        <span>{report.ScannedEntries} entries scanned</span>
      {/if}
      <button type="button" aria-label="rescan home folder" disabled={loading} on:click={analyzeHome}>
        {loading ? 'scanning…' : 'rescan'}
      </button>
    </div>
  </header>

  {#if error}
    <p class="analysis-error" role="alert">{error}</p>
  {:else if loading && !report}
    <p class="analysis-state" role="status">Scanning the home folder…</p>
  {:else if report}
    <section class="volume-summary" aria-label="volume summary">
      <div class="volume-stat">
        <span>used</span>
        <strong>{displaySize(report.UsedBytes)}</strong>
      </div>
      <div class="volume-stat">
        <span>available</span>
        <strong>{displaySize(report.AvailableBytes)}</strong>
      </div>
      <div class="volume-stat">
        <span>volume</span>
        <strong>{displaySize(report.TotalBytes)}</strong>
      </div>
      <div class="volume-strata" role="img" aria-label={`${Math.round(usedPercent)} percent of volume used`}>
        {#each Array.from({ length: 12 }, (_, index) => index) as segment}
          <span class:filled={segment < Math.round((usedPercent / 100) * 12)}></span>
        {/each}
      </div>
    </section>

    {#if entries.length && selectedEntry}
      <div class="analysis-layout" data-analysis-layout>
        <aside class="analysis-strata" aria-label="largest entries">
          <header class="strata-heading">
            <h2>largest strata</h2>
            <span>{entries.length} shown</span>
          </header>
          <div class="strata-list">
            {#each entries as entry, index (entry.Name)}
              <button
                type="button"
                class="strata-row"
                class:selected={selectedEntry.Name === entry.Name}
                aria-pressed={selectedEntry.Name === entry.Name}
                aria-label={`${entry.Name}, ${displaySize(entry.Size)}`}
                data-strata-row
                on:click={() => (selectedName = entry.Name)}
              >
                <span class="strata-index">{String(index + 1).padStart(2, '0')}</span>
                <span class="strata-copy">
                  <strong>{entry.Name}</strong>
                  <small>{entry.Kind} · {entry.Files} files</small>
                </span>
                <strong class="strata-size">{displaySize(entry.Size)}</strong>
                <span class="strata-band" aria-label={`${segmentCount(entry.Size)} of 12 size segments`}>
                  {#each Array.from({ length: 12 }, (_, segment) => segment) as segment}
                    <i class:filled={segment < segmentCount(entry.Size)} data-strata-segment></i>
                  {/each}
                </span>
              </button>
            {/each}
          </div>
        </aside>

        <section class="analysis-detail" aria-label="selected entry details" data-analysis-detail>
          <header class="detail-heading">
            <div>
              <span>selected entry</span>
              <h2>{selectedEntry.Name}</h2>
              <small>{selectedEntry.Kind} · {selectedEntry.Files} files</small>
            </div>
            <strong>{displaySize(selectedEntry.Size)}</strong>
          </header>

          <div class="detail-facts">
            <div><span>volume share</span><strong>{entryShare(selectedEntry.Size)}</strong></div>
            <div><span>scan rank</span><strong>{entries.findIndex((entry) => entry.Name === selectedEntry.Name) + 1} / {report.TotalEntries}</strong></div>
            <div><span>scan scope</span><strong>read only</strong></div>
          </div>

          <section class="space-map" aria-label="relative entry sizes">
            <header>
              <h3>space strata</h3>
              <span>relative size by entry</span>
            </header>
            <div class="map-grid">
              {#each entries as entry (entry.Name)}
                <button
                  type="button"
                  class="map-cell"
                  class:selected={selectedEntry.Name === entry.Name}
                  style={`grid-column: span ${tileSpan(entry.Size)}; --tile-share: ${Math.max(14, (entry.Size / maxEntrySize) * 52)}%`}
                  aria-label={`Select ${entry.Name}, ${displaySize(entry.Size)}`}
                  data-space-cell
                  on:click={() => (selectedName = entry.Name)}
                >
                  <strong>{entry.Name}</strong>
                  <span>{displaySize(entry.Size)}</span>
                </button>
              {/each}
            </div>
          </section>

          <footer class="analysis-footnote">
            <span>{report.ScannedEntries} entries checked</span>
            <span>{report.Partial ? 'partial result' : 'read-only result'}</span>
          </footer>

          {#if report.Partial}
            <p class="scan-warning" role="status">Scan limit reached; listed sizes may be partial.</p>
          {/if}
          {#if report.Truncated}
            <p class="scan-warning" role="status">The list is limited to the largest entries.</p>
          {/if}
          {#if report.SkippedMounts > 0}
            <p class="scan-warning" role="status">{report.SkippedMounts} nested mounts were skipped.</p>
          {/if}
        </section>
      </div>
    {:else}
      <p class="analysis-state">No readable entries were found in the home folder.</p>
    {/if}
  {/if}
</section>

<style>
  .analysis-screen {
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-height: 100%;
    padding-top: 8px;
  }

  .analysis-toolbar,
  .analysis-root,
  .analysis-actions,
  .volume-summary,
  .strata-heading,
  .detail-heading,
  .detail-facts,
  .space-map > header,
  .analysis-footnote {
    display: flex;
    align-items: center;
  }

  .analysis-toolbar,
  .strata-heading,
  .detail-heading,
  .space-map > header,
  .analysis-footnote {
    justify-content: space-between;
  }

  .analysis-toolbar {
    min-height: 36px;
    gap: 16px;
  }

  .analysis-root,
  .analysis-actions {
    gap: 10px;
    color: var(--ink-text-dim);
    font: 11px var(--font-mono);
  }

  .root-mark {
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    border: 1px solid var(--ink-hairline);
    border-radius: 7px;
    color: var(--screen-accent);
    font: 15px var(--font-mono);
  }

  .read-only-label {
    padding-left: var(--space-8);
    border-left: 1px solid var(--ink-hairline);
    color: var(--screen-accent);
    text-transform: lowercase;
  }

  .analysis-actions button {
    min-height: 32px;
    padding: 0 12px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-pill);
    background: var(--ink-card);
    color: var(--ink-text);
    cursor: pointer;
    font: 11px var(--font-mono);
  }

  .analysis-actions button:disabled {
    cursor: wait;
    opacity: 0.6;
  }

  .volume-summary {
    min-height: 74px;
    gap: 24px;
    padding: 12px 16px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-card);
    background: var(--ink-card);
  }

  .volume-stat {
    display: grid;
    gap: 4px;
    min-width: 100px;
  }

  .volume-stat span,
  .strata-heading > span,
  .strata-copy small,
  .detail-heading small,
  .detail-facts span,
  .space-map > header span,
  .analysis-footnote,
  .analysis-state,
  .scan-warning {
    color: var(--ink-text-dim);
    font: 10px var(--font-mono);
  }

  .volume-stat strong {
    color: var(--ink-text);
    font: 15px var(--font-mono);
    font-weight: 400;
  }

  .volume-strata {
    display: grid;
    flex: 1;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    gap: 4px;
    height: 20px;
  }

  .volume-strata span,
  .strata-band i {
    border-radius: 3px;
    background: var(--ink-card-raised);
  }

  .volume-strata span.filled,
  .strata-band i.filled {
    background: var(--screen-accent);
  }

  .analysis-layout {
    display: grid;
    flex: 1 1 auto;
    grid-template-columns: minmax(280px, 0.38fr) minmax(0, 1fr);
    gap: 12px;
    min-height: 0;
  }

  .analysis-strata,
  .analysis-detail {
    min-width: 0;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-card);
    background: var(--ink-card);
  }

  .analysis-strata {
    overflow: hidden;
    padding: 12px;
  }

  .strata-heading {
    min-height: 28px;
    margin-bottom: 8px;
  }

  .strata-heading h2,
  .detail-heading h2,
  .space-map h3 {
    margin: 0;
    color: var(--ink-text);
    font-size: 13px;
    font-weight: 500;
  }

  .strata-list {
    display: grid;
    gap: 6px;
  }

  .strata-row {
    display: grid;
    grid-template-columns: 24px minmax(0, 1fr) auto;
    align-items: center;
    gap: 4px 8px;
    min-height: 60px;
    padding: 8px;
    border: 1px solid transparent;
    border-radius: var(--radius-row-hover);
    background: transparent;
    color: var(--ink-text);
    cursor: pointer;
    text-align: left;
    transition: background var(--motion-hover) var(--easing), border-color var(--motion-hover) var(--easing);
  }

  .strata-row:hover,
  .strata-row.selected {
    border-color: var(--ink-hairline);
    background: var(--ink-card-raised);
  }

  .strata-index {
    grid-row: span 2;
    color: var(--screen-accent);
    font: 10px var(--font-mono);
  }

  .strata-copy {
    display: grid;
    gap: 3px;
    min-width: 0;
  }

  .strata-copy strong,
  .strata-size {
    overflow: hidden;
    color: var(--ink-text);
    font: 11px var(--font-mono);
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .strata-copy small {
    font-size: 9px;
  }

  .strata-size {
    color: var(--ink-text-dim);
    font-size: 10px;
  }

  .strata-band {
    display: grid;
    grid-column: 2 / 4;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    gap: 3px;
    height: 5px;
  }

  .strata-band i {
    display: block;
  }

  .analysis-detail {
    display: flex;
    flex-direction: column;
    gap: 16px;
    overflow: hidden;
    padding: 16px;
  }

  .detail-heading {
    align-items: flex-start;
    gap: 12px;
  }

  .detail-heading > div {
    display: grid;
    gap: 5px;
  }

  .detail-heading > div > span {
    color: var(--screen-accent);
    font: 10px var(--font-mono);
  }

  .detail-heading h2 {
    font-size: 20px;
    font-weight: 500;
  }

  .detail-heading > strong {
    color: var(--ink-text);
    font: 16px var(--font-mono);
    font-weight: 400;
  }

  .detail-facts {
    gap: 24px;
    padding: 12px 0;
    border-top: 1px solid var(--ink-hairline);
    border-bottom: 1px solid var(--ink-hairline);
  }

  .detail-facts > div {
    display: grid;
    gap: 6px;
  }

  .detail-facts strong {
    color: var(--ink-text);
    font: 12px var(--font-mono);
    font-weight: 400;
  }

  .space-map {
    display: grid;
    gap: 12px;
  }

  .space-map > header {
    min-height: 24px;
  }

  .space-map h3 {
    font-size: 11px;
  }

  .map-grid {
    display: grid;
    grid-template-columns: repeat(6, minmax(0, 1fr));
    grid-auto-rows: 72px;
    gap: 8px;
  }

  .map-cell {
    display: grid;
    align-content: space-between;
    min-width: 0;
    padding: 12px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-row-hover);
    background: color-mix(in srgb, var(--screen-accent) var(--tile-share), var(--ink-card));
    color: var(--ink-text);
    cursor: pointer;
    text-align: left;
  }

  .map-cell.selected {
    border-color: var(--screen-accent);
  }

  .map-cell strong {
    overflow: hidden;
    font: 11px var(--font-mono);
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .map-cell span {
    color: var(--ink-text-dim);
    font: 9px var(--font-mono);
  }

  .analysis-footnote {
    gap: 12px;
    margin-top: auto;
    padding-top: 12px;
    border-top: 1px solid var(--ink-hairline);
  }

  .analysis-error,
  .analysis-state,
  .scan-warning {
    padding: 16px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-card);
    background: var(--ink-card);
  }

  .analysis-error {
    border-color: var(--tier-risk);
    color: var(--ink-text);
  }

  .scan-warning {
    margin: 0;
    border-color: var(--tier-review);
  }

  @media (max-width: 980px) {
    .analysis-layout {
      grid-template-columns: minmax(240px, 0.42fr) minmax(0, 1fr);
    }

    .volume-summary {
      gap: 12px;
    }
  }
</style>
