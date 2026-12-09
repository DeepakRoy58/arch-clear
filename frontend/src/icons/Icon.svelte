<!-- Icon.svelte - vendorized kubai icon set, inlined as currentColor paths -->
<!-- Usage: <Icon name="cpu" /> -->
<script>
  export let name = 'package'
  export let size = 16

  const icons = {
    cpu: [
      'M9 3v2M15 3v2M9 19v2M15 19v2M3 9h2M3 15h2M19 9h2M19 15h2',
      'M6 6h12v12H6z',
      'M9.5 9.5h5v5h-5z'
    ],
    memory: ['M4 8h16v8H4z', 'M8 8v8M12 8v8M16 8v8', 'M6 16v2M18 16v2'],
    swap: ['M4 8h13l-3-3M20 16H7l3 3'],
    home: ['M3 11l9-7 9 7', 'M5 10v10h14V10', 'M10 20v-6h4v6'],
    layers: ['M12 2 2 7l10 5 10-5-10-5z', 'M2 12l10 5 10-5', 'M2 17l10 5 10-5'],
    'alarm-clock': ['M12 7v5l3 2', 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z', 'M5 3 2 6M19 3l3 3'],
    volume: ['M4 10v4h4l5 4V6L8 10H4z', 'M16 9a4 4 0 0 1 0 6', 'M18.5 6.5a8 8 0 0 1 0 11'],
    load: ['M4 18a8 8 0 1 1 16 0', 'M12 18l4-6', 'M12 18h.01'],
    uptime: ['M12 7v5l3 2', 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z'],
    processes: ['M8 6h12M8 12h12M8 18h12', 'M4 6h.01M4 12h.01M4 18h.01'],
    network: ['M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z', 'M3 12h18', 'M12 3c3 3 3 15 0 18', 'M12 3c-3 3-3 15 0 18'],
    package: ['M12 3l8 4v10l-8 4-8-4V7l8-4z', 'M4 7l8 4 8-4M12 11v10'],
    disk: ['M4 6h16v12H4z', 'M8 10h8M8 14h5'],
    lock: ['M7 11V8a5 5 0 0 1 10 0v3', 'M5 11h14v9H5z'],
    drive: ['M4 7h16v10H4z', 'M7 13h.01M10 13h6'],
    'chevron-right': ['m9 6 6 6-6 6'],
    check: ['m5 13 4 4L19 7'],
    'shield-check': ['M12 3l7 3v5c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V6l7-3z', 'm9 11.5 2 2 4-4'],
    'triangle-alert': ['M12 4 2.5 20h19L12 4z', 'M12 10v4', 'M12 17h.01'],
    skull: ['M12 3a7 7 0 0 0-7 7c0 2.6 1.4 4.4 3 5.4V19h8v-3.6c1.6-1 3-2.8 3-5.4a7 7 0 0 0-7-7z', 'M9.5 11h.01M14.5 11h.01', 'M10 16h4'],
    folder: ['M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7z'],
    file: ['M6 3h8l4 4v14H6z', 'M14 3v5h4'],
    'icon-neutral': ['M12 3l8 4v10l-8 4-8-4V7l8-4z', 'M4 7l8 4 8-4M12 11v10']
  }

  $: paths = icons[name] || icons['icon-neutral']
</script>

<svg
  role="img"
  aria-hidden="true"
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width="1.6"
  stroke-linecap="round"
  stroke-linejoin="round"
>
  {#each paths as path}
    <path d={path} />
  {/each}
</svg>
