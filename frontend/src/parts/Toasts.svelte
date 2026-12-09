<script>
  export let toasts = []
  export let onDismiss = () => {}
</script>

<div class="toast-stack" aria-live="polite" aria-relevant="additions" data-toast-stack>
  {#each toasts as toast (toast.id)}
    <div class="toast {toast.kind}" role="status" data-toast={toast.kind}>
      <span class="toast-icon" aria-hidden="true">
        {#if toast.kind === 'success'}
          <svg viewBox="0 0 24 24"><path d="m5 13 4 4L19 7" /></svg>
        {:else if toast.kind === 'error'}
          <svg viewBox="0 0 24 24"><path d="M6 6l12 12M18 6L6 18" /></svg>
        {:else}
          <span class="toast-dot"></span>
        {/if}
      </span>
      <span class="toast-copy">
        <strong>{toast.title}</strong>
        {#if toast.detail}<span>{toast.detail}</span>{/if}
      </span>
      <button type="button" class="toast-close" aria-label="dismiss notification" on:click={() => onDismiss(toast.id)}>×</button>
    </div>
  {/each}
</div>

<style>
  .toast-stack {
    position: fixed;
    right: 20px;
    bottom: 20px;
    z-index: 80;
    display: flex;
    flex-direction: column-reverse;
    gap: 8px;
    pointer-events: none;
  }

  .toast {
    display: grid;
    grid-template-columns: 22px minmax(0, 1fr) 20px;
    align-items: center;
    gap: 10px;
    min-width: 280px;
    max-width: 400px;
    padding: 12px 14px;
    border: 1px solid var(--ink-hairline);
    border-radius: 12px;
    background: var(--surface-toast);
    box-shadow: 0 12px 30px rgba(0, 0, 0, 0.35);
    pointer-events: auto;
    animation: toast-in 240ms var(--easing) both;
  }

  .toast.success {
    border-color: rgba(125, 184, 138, 0.35);
  }

  .toast.error {
    border-color: rgba(229, 83, 75, 0.4);
  }

  .toast-icon {
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    border-radius: 50%;
    color: var(--ink-text-dim);
    background: rgba(255, 255, 255, 0.06);
  }

  .toast.success .toast-icon {
    color: var(--ok);
    background: rgba(125, 184, 138, 0.14);
  }

  .toast.error .toast-icon {
    color: var(--tier-risk);
    background: rgba(229, 83, 75, 0.14);
  }

  .toast-icon svg {
    width: 14px;
    height: 14px;
    fill: none;
    stroke: currentColor;
    stroke-linecap: round;
    stroke-linejoin: round;
    stroke-width: 2;
  }

  .toast-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: currentColor;
  }

  .toast-copy {
    display: grid;
    gap: 2px;
    min-width: 0;
  }

  .toast-copy strong {
    overflow: hidden;
    color: var(--ink-text);
    font: 500 12px var(--font-ui);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .toast-copy span {
    overflow: hidden;
    color: var(--ink-text-dim);
    font: 11px var(--font-num);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .toast-close {
    display: grid;
    place-items: center;
    width: 20px;
    height: 20px;
    padding: 0;
    border: 0;
    border-radius: 6px;
    background: transparent;
    color: var(--ink-text-faint);
    cursor: pointer;
    font: 14px var(--font-ui);
  }

  .toast-close:hover {
    background: rgba(255, 255, 255, 0.08);
    color: var(--ink-text);
  }

  @keyframes toast-in {
    from {
      opacity: 0;
      transform: translateY(10px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .toast {
      animation: none;
    }
  }
</style>
