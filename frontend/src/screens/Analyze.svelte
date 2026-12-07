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
  let loading = false
  let error = ''
  $: maxEntrySize = Math.max(...(report?.Entries || []).map((entry) => entry.Size), 1)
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
      const service = window.go?.api?.Service
      if (!service?.AnalyzeHome) throw new Error('The disk analysis service is unavailable.')
      report = await service.AnalyzeHome()
    } catch (cause) {
      error = cause instanceof Error ? cause.message : String(cause)
    } finally {
      loading = false
    }
  }

  onMount(analyzeHome)
</script>

<section class="analysis" aria-labelledby="analysis-heading">
  <header class="analysis-heading">
    <div>
      <p class="eyebrow">read only · home folder</p>
      <h1 id="analysis-heading">Where your space lives.</h1>
      <p class="analysis-note">Names and sizes stay on this machine. Nothing is changed.</p>
    </div>
    <button class="rescan" type="button" disabled={loading} on:click={analyzeHome}>
      {loading ? 'scanning…' : 'rescan'}
    </button>
  </header>

  {#if error}
    <p class="analysis-error" role="alert">{error}</p>
  {:else if loading && !report}
    <p class="empty-state" role="status">Measuring home-folder usage…</p>
  {:else if report}
    <section class="capacity-card" aria-label="filesystem capacity">
      <div class="capacity-values">
        <div><span>used</span><strong>{displaySize(report.UsedBytes)}</strong></div>
        <div><span>available</span><strong>{displaySize(report.AvailableBytes)}</strong></div>
        <div><span>filesystem</span><strong>{displaySize(report.TotalBytes)}</strong></div>
      </div>
      <div
        class="capacity-bar"
        role="progressbar"
        aria-label="filesystem used"
        aria-valuemin="0"
        aria-valuemax="100"
        aria-valuenow={Math.round(usedPercent)}
      >
        <span style={`width: ${usedPercent}%`}></span>
      </div>
    </section>

    <section class="usage-list" aria-labelledby="usage-heading">
      <div class="list-heading">
        <h2 id="usage-heading">Largest home entries</h2>
        <span>showing {report.Entries.length} of {report.TotalEntries} entries · {report.ScannedEntries} checked</span>
      </div>
      {#if report.Entries.length}
        <div class="entries">
          {#each report.Entries as entry (entry.Name)}
            <article class="usage-row" data-directory-row>
              <span class="entry-mark" aria-hidden="true"></span>
              <div class="entry-info">
                <div class="entry-title">
                  <strong>{entry.Name}</strong>
                  <span>{entry.Kind} · {entry.Files} {entry.Files === 1 ? 'file' : 'files'}</span>
                </div>
                <div class="entry-bar" aria-hidden="true">
                  <span style={`width: ${(entry.Size / maxEntrySize) * 100}%`}></span>
                </div>
              </div>
              <strong class="entry-size">{displaySize(entry.Size)}</strong>
            </article>
          {/each}
        </div>
      {:else}
        <p class="empty-state">No readable files were found in the home folder.</p>
      {/if}
      {#if report.Partial}
        <p class="scan-warning" role="status">Scan limit reached; listed directory sizes may be partial.</p>
      {/if}
      {#if report.Truncated}
        <p class="scan-warning" role="status">Showing the 20 largest entries.</p>
      {/if}
      {#if report.SkippedMounts > 0}
        <p class="scan-warning" role="status">{report.SkippedMounts} nested mount(s) were skipped.</p>
      {/if}
    </section>
  {/if}
</section>

<style>
  .analysis {
    padding: var(--space-16) 0 var(--space-32);
  }

  .analysis-heading,
  .list-heading,
  .capacity-values,
  .usage-row,
  .entry-title {
    display: flex;
    align-items: center;
  }

  .analysis-heading,
  .list-heading {
    justify-content: space-between;
    gap: var(--space-16);
  }

  .analysis-heading {
    margin-bottom: var(--space-24);
  }

  h1,
  h2,
  p {
    margin-top: 0;
  }

  h1 {
    margin-bottom: var(--space-8);
    font-size: 26px;
    font-weight: 500;
    letter-spacing: -0.02em;
  }

  h2 {
    margin-bottom: 0;
    color: var(--ink-text);
    font-size: 14px;
    font-weight: 500;
  }

  .eyebrow,
  .analysis-note,
  .capacity-values span,
  .list-heading > span,
  .entry-title > span,
  .empty-state,
  .scan-warning {
    color: var(--ink-text-dim);
    font-size: 12px;
  }

  .eyebrow {
    margin-bottom: var(--space-8);
    letter-spacing: var(--font-letter-spacing);
    text-transform: uppercase;
  }

  .analysis-note {
    margin-bottom: 0;
    font-size: 13px;
  }

  .rescan {
    flex: 0 0 auto;
    padding: var(--space-8) var(--space-16);
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-pill);
    background: var(--ink-card);
    color: var(--ink-text);
    cursor: pointer;
  }

  .rescan:disabled {
    cursor: wait;
    opacity: 0.6;
  }

  .capacity-card {
    margin-bottom: var(--space-24);
    padding: var(--space-24);
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-card);
    background: var(--ink-card);
  }

  .capacity-values {
    justify-content: space-between;
    gap: var(--space-16);
    margin-bottom: var(--space-16);
  }

  .capacity-values > div {
    display: grid;
    gap: var(--space-8);
  }

  .capacity-values strong {
    font-family: var(--font-mono);
    font-size: 19px;
    font-weight: 400;
  }

  .capacity-bar,
  .entry-bar {
    overflow: hidden;
    height: 8px;
    border-radius: var(--radius-pill);
    background: var(--ink-card-raised);
  }

  .capacity-bar > span,
  .entry-bar > span {
    display: block;
    height: 100%;
    border-radius: inherit;
    background: var(--tint-analyze-accent);
  }

  .list-heading {
    margin-bottom: var(--space-12);
  }

  .entries {
    display: grid;
    gap: var(--space-8);
  }

  .usage-row {
    gap: var(--space-12);
    min-height: 64px;
    padding: var(--space-12);
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-row-hover);
    background: var(--ink-card);
  }

  .entry-mark {
    width: 10px;
    height: 10px;
    flex: 0 0 auto;
    border-radius: 50%;
    background: var(--tint-analyze-accent);
  }

  .entry-info {
    display: grid;
    flex: 1;
    gap: var(--space-8);
    min-width: 0;
  }

  .entry-title {
    justify-content: space-between;
    gap: var(--space-12);
  }

  .entry-title strong {
    overflow: hidden;
    font-size: 13px;
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .entry-title > span {
    flex: 0 0 auto;
    font-size: 11px;
  }

  .entry-bar {
    height: 4px;
  }

  .entry-size {
    flex: 0 0 auto;
    font-family: var(--font-mono);
    font-size: 12px;
    font-weight: 400;
  }

  .analysis-error,
  .scan-warning {
    padding: var(--space-12);
    border: 1px solid var(--tier-risk);
    border-radius: var(--radius-row-hover);
    color: var(--ink-text);
  }

  .empty-state {
    padding: var(--space-24);
    text-align: center;
  }

  @media (max-width: 760px) {
    .analysis-heading {
      align-items: flex-start;
    }

    .capacity-card {
      padding: var(--space-16);
    }

    .capacity-values {
      align-items: flex-start;
      flex-direction: column;
      gap: var(--space-12);
    }
  }
</style>
