<script>
  export let items = []
  export let totalSize = ''
  export let action = ''
  export let onCancel = () => {}
  export let onConfirm = () => {}
  export let busy = false
  export let error = ''
  export let requireAck = false
  export let acked = false
  export let onAck = () => {}
</script>

<div class="confirm-backdrop">
  <dialog open class="confirm-dialog" aria-modal="true" aria-labelledby="confirm-title">
    <header>
      <h2 id="confirm-title">remove these items?</h2>
      <p>{items.length} items · {totalSize}</p>
    </header>

    <ul class="confirm-list" data-confirm-list>
      {#each items as item (item.path)}
        <li>
          <code>{item.path}</code>
          <span>{item.size}</span>
        </li>
      {/each}
    </ul>

    {#if requireAck}
      <label class="confirm-risk">
        <input type="checkbox" checked={acked} on:change={(event) => onAck(event.currentTarget.checked)} />
        i understand these are removed permanently
      </label>
    {/if}

    {#if error}
      <p class="confirm-error" role="alert">{error}</p>
    {/if}

    <footer>
      <button type="button" class="confirm-cancel" on:click={onCancel} disabled={busy}>cancel</button>
      <button type="button" class="confirm-action" on:click={onConfirm} disabled={busy || (requireAck && !acked)}>
        {busy ? 'removing…' : action || `remove ${totalSize}`}
      </button>
    </footer>
  </dialog>
</div>

<style>
  .confirm-backdrop {
    position: fixed;
    inset: 0;
    display: grid;
    place-items: center;
    background: rgba(0, 0, 0, 0.62);
    z-index: 50;
  }

  .confirm-dialog {
    position: relative;
    width: 560px;
    max-width: 92vw;
    max-height: 86vh;
    margin: 0;
    overflow: auto;
    padding: 24px;
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-window);
    background: var(--surface-dialog);
    color: var(--ink-text);
    font-family: var(--font-ui);
  }

  header h2 {
    margin: 0 0 6px;
    font-size: 22px;
    font-weight: 600;
    letter-spacing: -0.02em;
    text-transform: lowercase;
  }

  header p {
    margin: 0 0 16px;
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
  }

  .confirm-list {
    max-height: 320px;
    margin: 0 0 16px;
    padding: 0 16px 0 0;
    overflow-y: auto;
    list-style: none;
    border-top: 1px solid var(--ink-hairline);
  }

  .confirm-list li {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: 16px;
    padding: 10px 0;
    border-bottom: 1px solid var(--ink-hairline);
  }

  .confirm-list code {
    overflow: hidden;
    color: var(--ink-text);
    font: 11px var(--font-ui);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .confirm-list span {
    color: var(--ink-text-dim);
    font: 11px var(--font-ui);
  }

  .confirm-risk {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0 0 12px;
    padding: 10px 12px;
    border: 1px solid rgba(229, 83, 75, 0.5);
    border-radius: var(--radius-chip);
    background: rgba(229, 83, 75, 0.16);
    color: var(--tier-risk);
    font: 11px var(--font-ui);
    text-transform: lowercase;
  }

  .confirm-risk input {
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--tier-risk);
  }

  .confirm-error {
    margin: 0 0 12px;
    padding: 10px 12px;
    border: 1px solid var(--tier-risk);
    border-radius: var(--radius-chip);
    color: var(--tier-risk);
    font: 11px var(--font-ui);
    text-transform: lowercase;
  }

  footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    padding-top: 16px;
    border-top: 1px solid var(--ink-hairline);
  }

  button {
    padding: 10px 18px;
    border-radius: var(--radius-pill);
    cursor: pointer;
    text-transform: lowercase;
  }

  .confirm-cancel {
    border: 1px solid var(--ink-hairline);
    background: transparent;
    color: var(--ink-text-dim);
    font: 12px var(--font-ui);
  }

  .confirm-action {
    border: 0;
    background: var(--pill-white);
    color: var(--pill-text);
    font: 600 13px var(--font-ui);
  }

  button:disabled {
    cursor: default;
    opacity: 0.55;
  }
</style>
