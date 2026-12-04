<script>
  export let demoMode = false
  export let activeTab = 'clean'
  export let onSelect = () => {}

  const tabs = ['clean', 'packages', 'apps', 'analyze', 'status']
</script>

<nav class="nav-pill" aria-label="main navigation">
  <a class="brand" href="/" aria-label="arch-clear home">
    <svg width="28" height="28" viewBox="0 0 256 256" aria-hidden="true">
      <rect x="56" y="70" width="144" height="28" rx="14" fill="var(--logo-bone)" />
      <rect x="56" y="114" width="100" height="28" rx="14" fill="var(--logo-bone)" />
      <rect x="56" y="158" width="56" height="28" rx="14" fill="var(--logo-accent)" />
    </svg>
    <span class="brand-name">arch-clear</span>
    {#if demoMode}
      <span class="demo-chip">demo</span>
    {/if}
  </a>
  <div class="nav-tabs" role="tablist" aria-label="views">
    {#each tabs as tab}
      <button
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
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-16);
    padding: var(--space-12) max(var(--space-24), calc((100% - 960px) / 2));
    border-bottom: 1px solid var(--ink-hairline);
  }

  .brand {
    display: inline-flex;
    align-items: center;
    gap: var(--space-8);
    color: var(--ink-text);
    font-family: var(--font-mono);
    font-size: 13px;
    text-decoration: none;
    white-space: nowrap;
  }

  .demo-chip {
    padding: var(--space-4) var(--space-8);
    border-radius: var(--radius-chip);
    background: var(--logo-accent);
    color: var(--logo-text);
    font-family: var(--font-ui);
    font-size: 11px;
    font-weight: 700;
  }

  .nav-tabs {
    display: flex;
    align-items: center;
    gap: var(--space-4);
    padding: var(--space-4);
    border: 1px solid var(--ink-hairline);
    border-radius: var(--radius-pill);
    background: var(--ink-card);
  }

  .nav-tab {
    padding: var(--space-8) var(--space-12);
    border: 0;
    border-radius: var(--radius-pill);
    background: transparent;
    color: var(--ink-text-dim);
    cursor: pointer;
    font-size: 13px;
    text-transform: lowercase;
  }

  .nav-tab.active {
    background: var(--ink-card-raised);
    color: var(--ink-text);
  }

  @media (max-width: 760px) {
    .nav-pill {
      align-items: flex-start;
      flex-direction: column;
      gap: var(--space-12);
    }

    .nav-tabs {
      width: 100%;
      justify-content: space-between;
    }

    .nav-tab {
      padding: var(--space-8);
    }
  }
</style>
