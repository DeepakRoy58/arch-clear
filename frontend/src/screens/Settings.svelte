<script>
  let trashReviewItems = true
  let reduceMotion = false
  let sessionThreshold = 90
</script>

<section class="settings-screen">
  <h1>settings</h1>
  <div class="settings-list">
    <label class="setting-row">
      <span>trash review items</span>
      <input type="checkbox" bind:checked={trashReviewItems} />
    </label>
    <label class="setting-row">
      <span>AI session threshold (days)</span>
      <input type="number" bind:value={sessionThreshold} min="1" max="365" />
    </label>
    <div class="setting-row">
      <span>project roots</span>
      <button type="button">add root</button>
    </div>
    <label class="setting-row">
      <span>reduce motion</span>
      <input type="checkbox" bind:checked={reduceMotion} />
    </label>
    <div class="setting-row"><span>install desktop entry</span><button type="button">install</button></div>
    <div class="setting-row"><span>about</span><span>arch-clear v0.1.0</span></div>
  </div>
</section>
