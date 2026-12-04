<script>
  export let value = 0
  export let label = 'progress'
  export let freed = ''
  $: percent = Math.max(0, Math.min(100, value))
</script>

<div class="progress" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow={percent} aria-valuetext={label}>
  <div class="progress-bar" style={`width: ${percent}%`}></div>
</div>
<div class="progress-label">{label}{freed ? `: ${freed}` : ''}</div>
