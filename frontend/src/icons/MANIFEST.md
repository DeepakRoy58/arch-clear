# Kubai Icons Manifest

Vendorized from https://icons.kubai.design/ and inlined in `Icon.svelte` as
currentColor paths. Only `logo.svg` and `nav-disc.svg` remain as files, the ui
icons have no separate svg files. The component draws 1.6px strokes at a 24px grid and uses
the `--font-ui` interface scale.

| name | use |
| --- | --- |
| cpu | processor card and cpu labels |
| memory | memory card |
| swap | swap card |
| home | home volume card |
| volume | audio volume card |
| load | load average card |
| uptime | uptime card |
| processes | process cards and process rows |
| network | network card |
| package | package rows and generic fallback |
| disk | filesystem and disk rows |
| icon-neutral | fallback when no desktop icon resolves |

Names that kubai does not provide (shield-check, triangle-alert, skull, check,
chevron-right, lock, folder, file, drive, layers, alarm-clock) come from
lucide-svelte, imported one by one so only those components ship.

Application rows use the real desktop entry icon instead. Go resolves `Icon=`
through `hicolor`, the installed themes and `/usr/share/pixmaps`, then serves
the bytes as a data URI. `icon-neutral` is only the last resort.
