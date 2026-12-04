arch-clear: a light and fast cleaner and uninstaller for arch linux

## try it



Try the application in different modes:



- **Browser preview with fake data**: `cd frontend && npm install && npm run dev` serves the UI on `127.0.0.1:5173` (vite). The frontend automatically uses a fixture API client with invented data when the wails runtime is not available, so the whole UI works in a normal browser without a backend. Detect this at startup by checking whether the wails runtime object exists.



- **Native window in demo mode**: `timeout 180 scripts/demo.sh` runs arch-clear in demo mode with `ARCH_CLEAR_DEMO=1`. Scanning is real and read-only, no deletions occur, and a small "demo" chip shows next to the logo in the nav pill.



- **Native window for real use**: `wails dev -tags webkit2_41` opens the real native window with live reload and the real Go backend. Install the Wails CLI first: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`

why
disks fill up fast. running `pacman -Sc`, `sudo pacman -Scc`, `rm -rf` by hand is slow and risky. arch-clear replaces all of it. tick what you want gone, press one button, see one plain confirmation listing exactly what will be removed, confirm, done. never touch a terminal.

install
download the appimage. chmod +x. double click or run. the window opens. first run shows a welcome card with a start first scan button.

usage
the window has tabs: clean, packages, apps, analyze, status, history, settings.
each screen has a tint, a pill navigation at top, one white pill action at bottom right.
see each screen in the section "screens" below.

safety model in plain words
-scans read only, never write to /opt
-helper runs via pkexec, never asks for password in the app
-every removal has one confirmation dialog
-risk items need an extra acknowledgment
-operation log stays local in ~/.local/state/arch-clear/operations.log
-nothing is sent over the network

build from source
clone the repo. pacman -Sy go nodejs npm webkit2gtk-4.1 gtk3. cd arch-clear. wails build -tags webkit2_41. the binary opens a window. npm ci && npm run build builds the frontend.

license
mit

screens
clean (teal tint): reclaimable items grouped by safe/review/risk. footer pill: clean up · 18.4 gib. confirm dialog: one centered dialog listing exactly what will go.

packages (blue slate tint): virtualized app table. select an app, see preview, add to shared selection, footer pill.

apps (wine tint): unified list with real icons. expand an app, see removable leftovers in tiers proven/probable/speculative. footer: 3 apps · 3.61 gib, remove 3.

analyze (espresso tint): left column: folder list. main area: breadcrumb, used/total bar, strata bands (geology metaphor, no treemap). bands: thickness by square root of size, clamped 40px-30%. click to descend, backspace to go up. checkbox or space to mark for removal. protected paths show a lock.

status (olive tint): 8 cards health/cpu/gpu/memory/battery/disk/network/fan. each: mono label, chip, big 32px value, sparkline of 60 thin bars. below: process table top 15 by memory, read-only from /proc.

history (graphite tint): card list of past runs from operation log: date, items, freed, result, expandable.

settings (graphite tint): trash or delete for review items, ai session threshold 90 days selectable, project roots for artifact scans, reduce motion toggle, install desktop entry, about line with version.

welcome (first run): centered card: what the app does, first scan reads only, nothing is touched. white pill: start first scan.

logo and icon
a rounded square 256x256 filled #121316. inside three left-aligned bars at x=56 height 28 radius 14 at y=70,114,158 widths 144 (bone #E8E6E1), 100 (bone at 55%), 56 (accent #F2B544). end of top bar has small triangular notch. svg written by hand, rasterized 256 and 64 px pngs with python tool in tools/. listed under explicit ! in .gitignore.

no cli
the only command line surface left is `arch-clear --version` and the hidden `arch-clear helper` that pkexec starts. all checks that used to run through cli subcommands now run as go tests and shell scripts. no feature may exist only in the cli.
