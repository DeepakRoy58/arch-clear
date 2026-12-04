<script>
  export let title = 'example'
  export let size = '0 B'
  export let checked = false
</script>

<button class="row" type="button" aria-pressed={checked} on:click={() => (checked = !checked)}>
  <span class="checkbox-mark" class:checked aria-hidden="true"></span>
  <span class="row-content">
    <span class="row-title">{title}</span>
    <span class="row-size">{size}</span>
  </span>
  <span class="row-chevron" aria-hidden="true">›</span>
</button>

<style>
  .row {
    display: flex;
    align-items: center;
    gap: var(--space-12);
    width: 100%;
    padding: var(--space-12);
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-row-hover);
    background: var(--ink-card);
    color: var(--ink-text);
    cursor: pointer;
    text-align: left;
  }

  .checkbox-mark {
    width: 16px;
    height: 16px;
    border: 2px solid var(--checkbox-accent);
    border-radius: var(--radius-checkbox);
  }

  .checkbox-mark.checked {
    background: var(--checkbox-accent);
  }

  .row-content {
    display: flex;
    flex: 1;
    justify-content: space-between;
    gap: var(--space-12);
  }

  .row-size,
  .row-chevron {
    color: var(--ink-text-dim);
  }
</style>
