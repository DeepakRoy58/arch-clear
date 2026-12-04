<div class="tier-bar" role="tablist">
  <span class="tier tier-safe" aria-checked={$safe}>safe</span>
  <span class="tier tier-review" aria-checked={$review}>review</span>
  <span class="tier tier-risk" aria-checked={$risk}>risk</span>
</div>
<script>
  let safe = false;
  let review = false;
  let risk = false;
  on click { 
    safe = !safe; review = !review; risk = !risk 
  }
</script>
