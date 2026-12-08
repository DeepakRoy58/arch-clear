# Kubai Icons Manifest

This file lists the vendorized icons from https://icons.kubai.design/icons/ used in arch-clear.

Icons are referenced by name and used via the Icon.svelte component with currentColor and 16px optical size.

Icon names and their usage:
- cpu: processor chip in status cards (16px, dim ink, accent when card is hot)
- memory: memory/ram chip in status cards (from memory-card.svg, 16px, dim ink, accent when card is hot)
- swap: two arrows exchanging (use layers.svg + list.svg combination, 16px, dim ink)
- home: hard drive/disk icon in status cards (from home.svg, 16px, dim ink, accent when card is hot)
- volume: speaker/audio icon in status cards (from volume.svg, 16px, dim ink, accent when card is hot)
- load: load average gauge in status cards (from gauge.svg, 16px, dim ink, accent when card is hot)
- uptime: clock icon in status cards (from alarm-clock.svg, 16px, dim ink, accent when card is hot)
- processes: list/layers icon in status cards and process table (from layers.svg, 20px, dim ink; use list.svg for process rows with desktop entry, otherwise generic process icon)
- network: wifi/globe icon in status cards (from network.svg, 16px, dim ink, accent when card is hot)
- packages: package/box icon at start of package rows (from package.svg, 20px, dim ink; use desktop entry icon if available)
- apps: app icons from desktop entries in app rows (40px rounded; read Icon= from .desktop, lookup in gtk theme hicolor, other installed themes, /usr/share/pixmaps; cache in memory; data URI to frontend; fallback to icon-neutral.svg)
- icon-neutral: generic package icon when no desktop entry icon exists (40px rounded tile, never a letter)

Each icon uses currentColor for tinting and has optical size adjustments for the UI.