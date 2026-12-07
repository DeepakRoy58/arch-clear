<script>
  export let demoMode = false
  export let activeTab = 'clean'
  export let tabs = ['clean']
  export let onSelect = () => {}
</script>

<nav class="nav-pill" aria-label="main navigation">
  <button class="brand" type="button" aria-label="clean" on:click={() => onSelect('clean')}>
    <span class="logo-disc" aria-hidden="true">
      <svg width="16" height="16" viewBox="0 0 256 256">
        <rect x="56" y="70" width="144" height="28" rx="14" fill="var(--logo-bone)" />
        <rect x="56" y="114" width="100" height="28" rx="14" fill="var(--logo-bone)" />
        <rect x="56" y="158" width="56" height="28" rx="14" fill="var(--logo-accent)" />
      </svg>
    </span>
    {#if demoMode}
      <span class="demo-chip">demo</span>
    {/if}
  </button>
  <div class="nav-tabs" role="tablist" aria-label="views">
    {#each tabs as tab}
      <button
        type="button"
        class="nav-tab"
        class:active={activeTab === tab}
        role="tab"
        aria-selected={activeTab === tab}
        on:click={() => onSelect(tab)}
      >{tab}</button>
    {/each}
  </div>
</nav>

<style>
  .nav-pill {
    position: absolute;
    top: 16px;
    left: 50%;
    display: flex;
    align-items: center;
    gap: 8px;
    width: max-content;
    max-width: calc(100vw - 220px);
    height: 48px;
    padding: 4px;
    border: 1px solid var(--ink-hairline);
    border-radius: 28px;
    background: rgba(255, 255, 255, 0.045);
    transform: translateX(-50%);
    --wails-draggable: no-drag;
  }

  .brand {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 0;
    border: 0;
    background: transparent;
    cursor: pointer;
    white-space: nowrap;
  }

  .logo-disc {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    border-radius: 50%;
    background: var(--pill-white);
  }

  .demo-chip {
    padding: 4px 8px;
    border-radius: var(--radius-pill);
    background: var(--screen-accent);
    color: var(--pill-text);
    font: 10px var(--font-mono);
    font-weight: 700;
  }

  .nav-tabs {
    display: flex;
    align-items: center;
    gap: 3px;
  }

  .nav-tab {
    min-height: 34px;
    padding: 0 12px;
    border: 0;
    border-radius: var(--radius-pill);
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font: 13px var(--font-mono);
    text-transform: lowercase;
    transition: background var(--motion-hover) var(--easing), color var(--motion-hover) var(--easing);
  }

  .nav-tab.active {
    background: var(--pill-white);
    color: var(--pill-text);
  }

  .nav-tab:focus-visible,
  .brand:focus-visible {
    outline: 2px solid var(--screen-accent);
    outline-offset: 2px;
  }
</style>
