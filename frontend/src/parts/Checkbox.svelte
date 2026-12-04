<script>
  export let label = 'safe'
  export let checked = false
</script>

<label class="checkbox">
  <input type="checkbox" bind:checked />
  <span>{label}</span>
</label>

<style>
  .checkbox {
    display: inline-flex;
    align-items: center;
    gap: var(--space-8);
    color: var(--ink-text);
    cursor: pointer;
  }

  input {
    width: 16px;
    height: 16px;
    accent-color: var(--checkbox-accent);
  }
</style>
