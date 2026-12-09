<script>
  export let value = null
  export let options = []
  export let label = ''
  export let onchange = () => {}

  let open = false
  let root

  $: selected = options.find((option) => option.value === value) || options[0]

  function choose(option) {
    open = false
    if (option.value !== value) onchange(option.value)
  }

  function keydown(event) {
    if (event.key === 'Escape') {
      open = false
      return
    }
    if (event.key === 'ArrowDown' || event.key === 'Enter' || event.key === ' ') {
      event.preventDefault()
      if (!open) {
        open = true
        return
      }
      const index = options.findIndex((option) => option.value === selected?.value)
      choose(options[(index + 1) % options.length])
    }
    if (event.key === 'ArrowUp' && open) {
      event.preventDefault()
      const index = options.findIndex((option) => option.value === selected?.value)
      choose(options[(index - 1 + options.length) % options.length])
    }
  }

  function onWindowPointer(event) {
    if (open && root && !root.contains(event.target)) open = false
  }
</script>

<svelte:window on:pointerdown={onWindowPointer} />

<div class="dropdown" class:open role="group" aria-label={label} bind:this={root} on:keydown={keydown}>
  <button
    type="button"
    class="dropdown-pill"
    aria-haspopup="listbox"
    aria-expanded={open}
    aria-label={label || selected?.label}
    on:click={() => (open = !open)}
  >
    {selected?.label}
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="m6 9 6 6 6-6" /></svg>
  </button>
  {#if open}
    <ul class="dropdown-list" role="listbox" aria-label={label}>
      {#each options as option (option.value)}
        <li>
          <button type="button" role="option" aria-selected={option.value === value} on:click={() => choose(option)}>
            {option.label}
            {#if option.value === value}<span aria-hidden="true">✓</span>{/if}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .dropdown {
    position: relative;
  }

  .dropdown-pill {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    height: 32px;
    padding: 0 12px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: rgba(255, 255, 255, 0.075);
    color: var(--ink-text);
    cursor: pointer;
    font: 12px var(--font-ui);
    text-transform: lowercase;
  }

  .dropdown-pill svg {
    width: 14px;
    height: 14px;
    fill: none;
    stroke: currentColor;
    stroke-linecap: round;
    stroke-width: 1.8;
  }

  .dropdown-list {
    position: absolute;
    right: 0;
    z-index: 12;
    min-width: 140px;
    margin: 6px 0 0;
    padding: 4px;
    border: 1px solid var(--ink-hairline);
    border-radius: 10px;
    background: var(--surface-popover-raised);
    list-style: none;
  }

  .dropdown-list button {
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    height: 32px;
    padding: 0 10px;
    border: 0;
    border-radius: 7px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 12px var(--font-ui);
    text-align: left;
    text-transform: lowercase;
  }

  .dropdown-list button:hover,
  .dropdown-list button[aria-selected='true'] {
    background: rgba(255, 255, 255, 0.07);
    color: var(--ink-text);
  }
</style>
