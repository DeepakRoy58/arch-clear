<script>
  export let title = 'confirm cleanup'
  export let sub = ''
  export let list = []
  export let action = 'confirm'
  export let onCancel = () => {}
  export let onConfirm = () => {}
</script>

<section class="confirm-dialog" role="dialog" aria-modal="true" aria-label={title}>
  <header class="confirm-dialog-header">
    <h2 class="confirm-title">{title}</h2>
    <button class="confirm-close" type="button" aria-label="close" on:click={onCancel}>×</button>
  </header>
  <p class="confirm-sub">{sub}</p>
  <ul class="confirm-list">
    {#each list as item}
      <li>{item}</li>
    {/each}
  </ul>
  <footer class="confirm-footer">
    <button class="confirm-cancel" type="button" on:click={onCancel}>cancel</button>
    <button class="confirm-action" type="button" on:click={onConfirm}>{action}</button>
  </footer>
</section>
