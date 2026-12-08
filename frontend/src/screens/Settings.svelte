<script>
  import { onMount } from 'svelte'

  export let service = null

  let trashReviewItems = true
  let reduceMotion = false
  let sessionThreshold = 90
  let buildLine = ''

  onMount(async () => {
    try {
      buildLine = (await service?.BuildInfo?.()) || ''
    } catch {
      buildLine = ''
    }
  })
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
    <div class="setting-row" data-build-info><span>about</span><span>{buildLine || 'arch-clear'}</span></div>
  </div>
</section>
