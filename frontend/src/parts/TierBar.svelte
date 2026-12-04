<script>
  export let selected = 'safe'

  const tiers = ['safe', 'review', 'risk']
</script>

<div class="tier-bar" role="group" aria-label="risk tier">
  {#each tiers as tier}
    <button
      type="button"
      class="tier"
      class:selected={selected === tier}
      aria-pressed={selected === tier}
      on:click={() => (selected = tier)}
    >{tier}</button>
  {/each}
</div>

<style>
  .tier-bar {
    display: flex;
    gap: var(--space-8);
  }

  .tier {
    padding: var(--space-8) var(--space-12);
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-pill);
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    text-transform: lowercase;
  }

  .tier.selected {
    border-color: var(--tint-clean-accent);
    color: var(--ink-text);
  }
</style>
