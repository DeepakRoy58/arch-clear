<script>
  export let title = 'remove these items?'
  export let sub = '3 items, 594.9 mib. this cannot be undone.'
  export let list = []
  export let action = 'remove 594.9 mib'
  export let onCancel = () => {}
  export let onConfirm = () => {}
  export let hasRiskItems = false
  export let tierGroups = [] // { key, label, items, count }
</script>

<dialog open class="confirm-dialog" aria-modal="true" aria-label={title}>
  <div class="confirm-dialog-bg" style="position: fixed; inset: 0; background: rgba(0,0,0,0.6); border-radius: var(--radius-window);"></div>
  <div class="confirm-dialog-box" style="position: fixed; width: 520px; left: 50%; top: 50%; transform: translate(-50%, -50%); background: var(--ink-card); border-radius: var(--radius-window); padding: 24px; box-sizing: border-box;">
    <header class="confirm-dialog-header">
      <h2 class="confirm-title" style="font: 22px var(--font-mono); font-weight: 600; letter-spacing: normal; color: var(--ink-text); line-height: 1.2; margin: 0 0 8px 0;">remove these items?</h2>
      <p class="confirm-sub" style="font: 13px var(--font-mono); color: var(--ink-text-dim); line-height: 1.4; margin: 0 0 16px 0;">{sub}</p>
    </header>

    <!-- Tier chips and scrolling list -->
    <div class="confirm-tier-chips" style="margin-bottom: 16px;">
      {#each tierGroups as group (group.key)}
        <div class="confirm-tier" style="margin-bottom: 8px;">
          <span class="confirm-tier-label" style="font: 11px var(--font-mono); text-transform: lowercase; color: var(--ink-text-dim); margin-right: 8px;">{group.label}{group.count > 0 ? ` (${group.count})` : ''}</span>
          <span class="confirm-tier-count" style="font: 11px var(--font-mono); color: var(--ink-text-dim); background: transparent; padding: 2px 6px; border-radius: 10px;">{group.count}</span>
        </div>
      {/each}
    </div>

    <ul class="confirm-list" style="max-height: 200px; overflow-y: auto; margin: 0 -24px 16px; padding: 0 24px; font: 11px var(--font-mono); line-height: 1.4;">
      {#each list as item}
        <li style="display: flex; justify-content: space-between; align-items: center; padding: 8px 0; border-bottom: 1px solid var(--ink-hairline); color: var(--ink-text);}>
          <span class="confirm-item-name" style="flex: 1; color: var(--ink-text); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; margin-right: 8px;">{item.name}</span>
          <span class="confirm-item-size" style="color: var(--ink-text-dim);">{item.size}</span>
        </li>
      {/each}
    </ul>

    {#if hasRiskItems}
    <!-- Red tinted block with checkbox -->
    <div class="confirm-risk-block" style="margin: 16px 0; padding: 12px 16px; background: color-mix(in srgb, var(--tier-risk) 30%, transparent); border-radius: var(--radius-chip); border: 1px solid var(--tier-risk);">
      <input
        type="checkbox"
        id="risk-agree"
        style="flex: 0 0 auto; width: 16px; height: 16px; margin-right: 8px; accent-color: var(--tier-risk); cursor: pointer;"
        bind:checked={riskAgreed}
        aria-label="i understand these are removed permanently"
      />
      <label for="risk-agree" style="font: 11px var(--font-mono); color: var(--tier-risk); cursor: pointer;">i understand these are removed permanently</label>
    </div>
    {/if}

    <footer class="confirm-footer" style="display: flex; justify-content: flex-end; gap: 8px; padding-top: 16px; border-top: 1px solid var(--ink-hairline);">
      <button class="confirm-cancel" type="button" style="flex: 0 0 auto; padding: 8px 16px; border: 1px solid var(--ink-hairline); border-radius: var(--radius-chip); background: transparent; color: var(--ink-text-dim); cursor: pointer;" on:click={onCancel}>cancel</button>
      <button class="confirm-action" type="button" style="flex: 0 0 auto; padding: 8px 16px; min-width: 120px; border: 0; border-radius: var(--radius-pill); background: var(--pill-white); color: var(--pill-text); font: 600 13px var(--font-mono); text-transform: lowercase; cursor: pointer;" disabled={!riskAgreed} on:click={onConfirm}>{action}</button>
    </footer>
  </div>
</dialog>

<style>
  .confirm-dialog {
    font-family: var(--font-ui);
  }

  .confirm-dialog-bg {
    inset: 0;
  }

  .confirm-dialog-box {
    max-width: 90%;
    max-height: 90%;
    top: 10%;
    transform: translate(-50%, 0);
  }

  .confirm-title {
    margin: 0 0 4px 0;
    font-size: 22px;
    font-weight: 600;
    color: var(--ink-text);
  }

  .confirm-sub {
    margin: 0 0 16px 0;
    font-size: 13px;
    color: var(--ink-text-dim);
  }

  .confirm-tier-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    margin-bottom: 16px;
  }

  .confirm-tier {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .confirm-tier-label {
    color: var(--ink-text-dim);
  }

  .confirm-tier-count {
    padding: 2px 6px;
    background: var(--ink-card-raised);
    border-radius: var(--radius-chip);
    color: var(--ink-text);
    min-width: 20px;
    text-align: center;
  }

  .confirm-list {
    margin: 0;
    padding: 0;
  }

  .confirm-list li {
    padding: 6px 0;
    border-bottom: 1px solid var(--ink-hairline);
  }

  .confirm-item-name {
    color: var(--ink-text);
    flex: 1;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .confirm-item-size {
    color: var(--ink-text-dim);
    margin-left: 12px;
  }

  .confirm-risk-block {
    margin: 16px 0;
    padding: 12px 16px;
    background: color-mix(in srgb, var(--tier-risk) 30%, transparent);
    border-radius: var(--radius-chip);
    border: 1px solid var(--tier-risk);
  }

  .confirm-risk-block input {
    width: 16px;
    height: 16px;
    margin-right: 8px;
    accent-color: var(--tier-risk);
    cursor: pointer;
  }

  .confirm-risk-block label {
    font: 11px var(--font-mono);
    color: var(--tier-risk);
    cursor: pointer;
  }

  .confirm-footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    padding-top: 16px;
    border-top: 1px solid var(--ink-hairline);
  }

  .confirm-cancel {
    padding: 8px 16px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-chip);
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
  }

  .confirm-action {
    padding: 8px 16px;
    min-width: 120px;
    border: 0;
    border-radius: var(--radius-pill);
    background: var(--pill-white);
    color: var(--pill-text);
    font: 600 13px var(--font-mono);
    text-transform: lowercase;
    cursor: pointer;
  }
</style>