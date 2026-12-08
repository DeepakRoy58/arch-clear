# arch-clear

a desktop cleaner and uninstaller for arch linux, written in go and svelte and shipped as a single appimage.

## Why this exists

finding out what eats your disk on arch usually means stacking a pile of commands: `du -sh` everywhere, `pacman -Qdt`, `journalctl --disk-usage`, `df`, `find` over caches, and a file manager that tells you sizes one folder at a time. it is slow, it is easy to delete the wrong thing, and nothing tells you what is safe.

arch-clear puts the whole picture in one window: every reclaimable cache and session with its size and risk tier, the disk usage as a treemap, the packages you no longer need, and the running apps you can uninstall. you review, you select, you confirm. nothing is removed without an explicit confirmation of a freshly validated plan.

## What it does

- **clean** - scans pacman cache archives, browser caches, developer caches and old ai tool sessions. review-tier items go to the trash (freedesktop layout) or are deleted, following your setting. the confirm dialog lists every real path with its size.
- **apps** - installed desktop applications with their real icons from the icon themes. selected pacman packages are uninstalled through `pkexec pacman -Rns` after a hash-checked confirmation. critical packages are refused.
- **status** - live cpu, memory, swap, disk, load, uptime and network. processes are grouped per application by walking `/proc/<pid>/exe`, the command line and the parent chain, so browser children join their browser row.
- **analyze** - a folder browser with a 270 px list, breadcrumbs, places (home, filesystem, bookmarks, xdg folders, drives), a distribution bar and a squarified treemap. sizes come from a real walk that never follows symlinks or crosses into another mount.
- **packages** - the installed pacman inventory with version, size, dependencies, install reason, orphan and update state.
- **history** - the operations log, one line per finished step.
- **settings** - cleanup, system checks, appearance and about, saved at once to `$XDG_CONFIG_HOME/arch-clear/settings.json`.

## Install and run

download the appimage from the [releases page](https://github.com/DeepakRoy58/arch-clear/releases):

```
chmod +x arch-clear-x86_64.AppImage
./arch-clear-x86_64.AppImage
```

if your system lacks fuse, run it without mounting:

```
APPIMAGE_EXTRACT_AND_RUN=1 ./arch-clear-x86_64.AppImage
```

useful modes:

```
./arch-clear-x86_64.AppImage --version        # prints arch-clear v0.2.3 (sha, time)
ARCH_CLEAR_DEMO=1 ./arch-clear-x86_64.AppImage   # scans, removes nothing
ARCH_CLEAR_HOME=/tmp/arch-clear-sandbox ./arch-clear-x86_64.AppImage   # confined to a marked sandbox
```

`ARCH_CLEAR_HOME` is accepted only for a directory inside the system temp dir that contains the `.arch-clear-sandbox` marker file, so it can never point the app at your real home by accident.

## Build

requirements: go 1.23+, node 20+, `wails` v2, `appimagetool`, `rsvg-convert`, and the webkit2gtk-4.1 development files.

```
cd frontend && npm ci
cd .. && ./packaging/build-appimage.sh
```

the script runs `wails build` with a link-time stamp:

```
-X arch-clear/internal/buildinfo.SHA=<short sha>
-X arch-clear/internal/buildinfo.Built=<utc time>
```

so the binary, the settings about row and the bottom-left `build <sha>` stamp always tell you which commit you are running. the result is written to `dist/arch-clear-x86_64.AppImage` with a matching `.sha256`.

## Tests

```
go test ./...
cd frontend && npm run test:preview     # headless layout and behaviour gates
cd frontend && npm run test:e2e         # real go api over a tagged http bridge
cd frontend && npm run test:controls    # every visible control must act
```

the e2e harness builds `internal/e2e/server` with the `e2e` build tag: it serves the real `api.Service` over `127.0.0.1` on a random port with a random token, only inside a validated sandbox. it is not part of the release binary.

## Safety

- every path is checked by `internal/guard`: absolute, clean, no symlinks, inside an allowed root, not protected, and on the same mount.
- removal runs only after you confirm a plan that was just re-scanned and hashed; a changed plan is rejected.
- scanning and removal never follow symlinks.
- privileged work is limited to the pacman cache and package removal through `pkexec`.
- `ARCH_CLEAR_DEMO=1` replaces every destructive executor with a dry run.

## License

mit.
