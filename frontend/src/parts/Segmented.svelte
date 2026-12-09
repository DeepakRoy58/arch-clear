<script>
  import { onMount } from 'svelte'

  export let options = []
  export let value
  export let label = ''
  export let onchange = () => {}

  let control
  let thumbLeft = 0
  let thumbWidth = 0
  let ready = false

  function measure() {
    if (!control) return
    const button = [...control.querySelectorAll('button')].find((node) => node.getAttribute('aria-selected') === 'true')
    if (!button || button.offsetWidth === 0) {
      ready = false
      return
    }
    thumbLeft = button.offsetLeft
    thumbWidth = button.offsetWidth
    ready = true
  }

  function select(option) {
    if (option !== value) onchange(option)
    queueMicrotask(measure)
  }

  function onKeydown(event) {
    const index = options.findIndex((option) => option === value)
    if (event.key === 'ArrowRight' || event.key === 'ArrowDown') {
      event.preventDefault()
      select(options[(index + 1) % options.length])
    }
    if (event.key === 'ArrowLeft' || event.key === 'ArrowUp') {
      event.preventDefault()
      select(options[(index - 1 + options.length) % options.length])
    }
    if (event.key === ' ' || event.key === 'Enter') {
      event.preventDefault()
      select(value)
    }
  }

  onMount(() => {
    measure()
    document.fonts?.ready.then(measure)
    const observer = typeof ResizeObserver !== 'undefined' ? new ResizeObserver(measure) : null
    if (observer && control) observer.observe(control)
    return () => observer?.disconnect()
  })
</script>

<div class="segmented" role="tablist" tabindex="-1" aria-label={label} bind:this={control} on:keydown={onKeydown}>
  {#if ready}
    <span class="thumb" aria-hidden="true" style={`width: ${thumbWidth}px; transform: translateX(${thumbLeft}px);`}></span>
  {/if}
  {#each options as option (option)}
    <button
      type="button"
      role="tab"
      class:selected={option === value}
      aria-selected={option === value}
      tabindex={option === value ? 0 : -1}
      on:click={() => select(option)}
    >{option}</button>
  {/each}
</div>

<style>
  .segmented {
    position: relative;
    display: inline-flex;
    align-items: center;
    height: 30px;
    padding: 2px;
    border-radius: 10px;
    background: rgba(255, 255, 255, 0.06);
  }

  .thumb {
    position: absolute;
    top: 2px;
    bottom: 2px;
    left: 0;
    border-radius: 8px;
    background: var(--accent-soft);
    box-shadow: inset 0 0 0 1px var(--ink-hairline);
    transition: transform 200ms var(--easing), width 200ms var(--easing);
  }

  button {
    position: relative;
    z-index: 1;
    min-width: 56px;
    height: 26px;
    padding: 0 10px;
    border: 0;
    border-radius: 8px;
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 13px var(--font-ui);
    text-transform: lowercase;
  }

  button.selected {
    background: rgba(255, 255, 255, 0.1);
    color: var(--ink-text);
  }

  :global(.reduce-motion) .thumb {
    transition: none;
  }
</style>
