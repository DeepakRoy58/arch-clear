<script>
  export let values = []
  export let width = 100
  export let height = 32
  export let stroke = 'var(--screen-accent)'
  export let fill = true
  export let dot = true
  export let label = 'recent trend'

  let id = `spark-${Math.random().toString(36).slice(2, 9)}`

  $: points = scale(values, width, height)
  $: line = smooth(points)
  $: area = points.length ? `${line} L ${points.at(-1).x} ${height} L ${points[0].x} ${height} Z` : ''
  $: last = points.at(-1) || { x: 0, y: height / 2 }

  function scale(list, w, h) {
    if (!list.length) return []
    const min = Math.min(...list)
    const max = Math.max(...list)
    const range = max - min || 1
    const padY = 4
    const padX = 14
    const innerW = Math.max(1, w - padX * 2)
    return list.map((value, index) => ({
      x: list.length === 1 ? w / 2 : padX + (index / (list.length - 1)) * innerW,
      y: h - padY - ((value - min) / range) * (h - padY * 2)
    }))
  }

  function smooth(list) {
    if (!list.length) return ''
    if (list.length === 1) return `M ${list[0].x} ${list[0].y}`
    let path = `M ${list[0].x} ${list[0].y}`
    for (let index = 0; index < list.length - 1; index += 1) {
      const current = list[index]
      const next = list[index + 1]
      const midX = (current.x + next.x) / 2
      path += ` C ${midX} ${current.y}, ${midX} ${next.y}, ${next.x} ${next.y}`
    }
    return path
  }
</script>

<svg class="sparkline" viewBox={`0 0 ${width} ${height}`} preserveAspectRatio="none" role="img" aria-label={label}>
  <defs>
    <linearGradient id={id} x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%" stop-color={stroke} stop-opacity="0.25" />
      <stop offset="100%" stop-color={stroke} stop-opacity="1" />
    </linearGradient>
  </defs>
  {#if fill && area}
    <path class="area" d={area} fill={stroke} />
  {/if}
  {#if line}
    <path class="line" d={line} stroke={`url(#${id})`} pathLength="1" />
  {/if}
  {#if dot && points.length}
    <circle cx={last.x} cy={last.y} r="1.8" fill={stroke} />
  {/if}
</svg>

<style>
  .sparkline {
    display: block;
    width: 100%;
    height: 100%;
    overflow: hidden;
  }

  .line {
    fill: none;
    stroke-linecap: round;
    stroke-linejoin: round;
    stroke-width: 1.6;
    stroke-dasharray: 1;
    stroke-dashoffset: 1;
    animation: draw 600ms var(--easing) forwards;
    vector-effect: non-scaling-stroke;
  }

  .area {
    opacity: 0.12;
  }

  @keyframes draw {
    to { stroke-dashoffset: 0; }
  }

  @media (prefers-reduced-motion: reduce) {
    .line {
      animation: none;
      stroke-dashoffset: 0;
    }
  }
</style>
