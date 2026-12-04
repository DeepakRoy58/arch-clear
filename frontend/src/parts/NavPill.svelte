<div class="nav-pill" role="navigation" aria-label="main navigation">
  <div class="nav-pill-logo">
    <svg width="28" height="28" viewBox="0 0 256 256">
      <rect x="56" y="70" height="28" rx="14" fill="#E8E6E1" />
      <rect x="56" y="114" height="114" width="144" fill="#E8E6E1" />
      <rect x="56" y="158" height="14" width="56" fill="#F2B544" />
      <polygon points="110,75 150,75 150,85 110,85" fill="#F2B544" />
    </svg>
    {#if demoMode}
    <span class="demo-chip">demo</span>
    {/if}
  </div>
  <div class="nav-pill-tabs">
    <span class="nav-tab active">clean</span>
    <span class="nav-tab">packages</span>
    <span class="nav-tab">apps</span>
    <span class="nav-tab">analyze</span>
    <span class="nav-tab">status</span>
  </div>
</div>

<style>
.nav-pill {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-start;
  min-width: 200px;
  padding: 8px 0;
  font-family: Inter, system-ui, sans-serif;
}

.nav-pill-logo {
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 8px;
  position: relative;
  width: 28px;
  height: 158px;
}

.demo-chip {
  position: absolute;
  bottom: -4px;
  left: 50%;
  transform: translateX(-50%);
  background: #F2B544;
  color: #1A1A1A;
  font-size: 10px;
  font-weight: bold;
  padding: 2px 6px;
  border-radius: 10px;
  white-space: nowrap;
}

.nav-pill-tabs {
  display: flex;
  gap: 12px;
  margin-top: 12px;
  width: 100%;
  justify-content: center;
}

.nav-tab {
  padding: 6px 12px;
  font-size: 14px;
  color: #6B7280;
  border-radius: 4px;
  cursor: pointer;
  transition: color 0.2s;
}

.nav-tab.active {
  color: #1F2937;
  background: #F3F4F6;
}
</style>
