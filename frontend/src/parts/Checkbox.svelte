<div class="checkbox" role="checkbox" aria-checked={$checked} tabindex=0>
  <svg width="18" height="18" viewBox="0 0 18 18">
    <rect x="2" y="2" width="14" height="14" rx="2" fill="none" stroke="#8DB4E6" stroke-width="2"/>
    <path fill="#FFF" d="M6,10 L9,13 L14,4"/>
  </svg>
  <label>{$label}</label>
</div>
<script>
  let checked = false;
  let label = "safe";
  on click { checked = !checked }
</script>
