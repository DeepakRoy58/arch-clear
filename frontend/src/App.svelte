<div class="app-root">
  <nav>
    <NavPill />
  </nav>
  <main>
    <slot />
  </main>
</div>

<style>
.app-root {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  font-family: Inter, system-ui, sans-serif;
}
</style>
