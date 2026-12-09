<!-- Icon.svelte - vendorized kubai icon set, inlined as currentColor paths -->
<!-- Usage: <Icon name="cpu" /> -->
<script>
  import {
    ShieldCheck, TriangleAlert, Skull, Check, ChevronRight,
    Lock, Folder, File, HardDrive, Layers, Clock
  } from 'lucide-svelte'

  export let name = 'package'
  export let size = 16

  const lucide = {
    'shield-check': ShieldCheck,
    'triangle-alert': TriangleAlert,
    skull: Skull,
    check: Check,
    'chevron-right': ChevronRight,
    lock: Lock,
    folder: Folder,
    file: File,
    drive: HardDrive,
    layers: Layers,
    'alarm-clock': Clock
  }

  const icons = {
    cpu: [
      'M9 3v2M15 3v2M9 19v2M15 19v2M3 9h2M3 15h2M19 9h2M19 15h2',
      'M6 6h12v12H6z',
      'M9.5 9.5h5v5h-5z'
    ],
    memory: ['M4 8h16v8H4z', 'M8 8v8M12 8v8M16 8v8', 'M6 16v2M18 16v2'],
    swap: ['M4 8h13l-3-3M20 16H7l3 3'],
    home: ['M3 11l9-7 9 7', 'M5 10v10h14V10', 'M10 20v-6h4v6'],
    volume: ['M4 10v4h4l5 4V6L8 10H4z', 'M16 9a4 4 0 0 1 0 6', 'M18.5 6.5a8 8 0 0 1 0 11'],
    load: ['M4 18a8 8 0 1 1 16 0', 'M12 18l4-6', 'M12 18h.01'],
    uptime: ['M12 7v5l3 2', 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z'],
    processes: ['M8 6h12M8 12h12M8 18h12', 'M4 6h.01M4 12h.01M4 18h.01'],
    network: ['M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z', 'M3 12h18', 'M12 3c3 3 3 15 0 18', 'M12 3c-3 3-3 15 0 18'],
    package: ['M12 3l8 4v10l-8 4-8-4V7l8-4z', 'M4 7l8 4 8-4M12 11v10'],
    disk: ['M4 6h16v12H4z', 'M8 10h8M8 14h5'],
    'icon-neutral': ['M12 3l8 4v10l-8 4-8-4V7l8-4z', 'M4 7l8 4 8-4M12 11v10']
  }

  $: kubaiPaths = icons[name]
  $: LucideIcon = kubaiPaths ? null : (lucide[name] || null)
</script>

{#if kubaiPaths}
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
    {#each kubaiPaths as path}
      <path d={path} />
    {/each}
  </svg>
{:else if LucideIcon}
  <LucideIcon size={size} strokeWidth={1.5} />
{:else}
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
    {#each icons['icon-neutral'] as path}
      <path d={path} />
    {/each}
  </svg>
{/if}
