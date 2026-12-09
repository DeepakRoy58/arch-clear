<p align="center">
  <img src="frontend/src/icons/logo.svg" width="128" alt="arch-clear logo">
</p>

<h1 align="center">arch-clear</h1>

<p align="center">
  arch-clear scans the caches, leftover data and packages on your arch linux system, shows every item with its real size and risk, and removes only what you tick and confirm once. it is one appimage with its own window and it never sends anything over the network.
</p>

<p align="center">
  <a href="#why-this-exists"><b>why this exists</b></a> |
  <a href="#screenshots"><b>screenshots</b></a> |
  <a href="#what-it-does"><b>what it does</b></a> |
  <a href="#installation"><b>installation</b></a> |
  <a href="#why-it-is-different"><b>why it is different</b></a> |
  <a href="#is-arch-clear-safe"><b>is arch-clear safe</b></a> |
  <a href="#build-it"><b>build it</b></a> |
  <a href="#contributing"><b>contributing</b></a> |
  <a href="#license"><b>license</b></a>
</p>

## Why this exists

finding out what eats your disk on arch usually means opening a disk analyzer, reading folder sizes, walking into folders, and then running `rm -rf`, `sudo pacman -Sc`, `sudo pacman -Scc` and `sudo pacman -Rns` by hand. it is slow, it is easy to delete the wrong thing, and nothing tells you what is safe.

arch-clear changes that:

- one scan groups every item by risk (safe, review, risk) with its real size.
- one confirmation lists exactly what will be removed, and the plan you see is the plan that runs.
- no terminal is needed to find or remove anything.

## Screenshots

|  |  |
| --- | --- |
| <a href="docs/assets/clean.png"><img src="docs/assets/clean.png" width="420" alt="the clean screen"></a><br><sub>clean: reclaimable space grouped by risk</sub> | <a href="docs/assets/apps.png"><img src="docs/assets/apps.png" width="420" alt="the apps screen"></a><br><sub>apps: installed applications and their leftovers</sub> |
| <a href="docs/assets/status.png"><img src="docs/assets/status.png" width="420" alt="the status screen"></a><br><sub>status: live resources and processes by app</sub> | <a href="docs/assets/analyze.png"><img src="docs/assets/analyze.png" width="420" alt="the analyze screen"></a><br><sub>analyze: a treemap of any folder</sub> |
| <a href="docs/assets/packages.png"><img src="docs/assets/packages.png" width="420" alt="the packages screen"></a><br><sub>packages: the pacman inventory with a removal preview</sub> | <a href="docs/assets/settings.png"><img src="docs/assets/settings.png" width="420" alt="the settings screen"></a><br><sub>settings: cleanup, appearance, about and data</sub> |

## What it does

- **clean** - scans package, browser and developer caches and old ai sessions, grouped by risk tier.
- **apps** - lists desktop applications, splits their leftover data into cache, workspace, settings and sign in rows, and can uninstall the app or clean `only caches` and keep it.
- **status** - shows live cpu, memory, swap, disk, load, uptime and network, with processes grouped per app.
- **analyze** - browses any folder or drive with places, a distribution bar and a treemap.
- **packages** - the full pacman inventory with filters, a removal preview and confirmed removal.
- **history** - the operations log, one card per run.
- **settings** - cleanup, appearance, about and data, saved at once.

## Installation

| system | file |
| --- | --- |
| any linux, x86_64 | `arch-clear-x86_64.AppImage` |
| | one file, nothing to install, needs the host libraries below |
| checksum | `arch-clear-x86_64.AppImage.sha256` |
| arch linux, from source | `packaging/PKGBUILD` |
| | build it locally with makepkg, it is not published on the aur |

### Quick install

```
curl -fsSL https://raw.githubusercontent.com/DeepakRoy58/arch-clear/main/scripts/install.sh | bash
```

it downloads the newest release, checks its checksum, installs it for your user only in `~/.local/bin`, adds a menu entry, and never uses root.

read it before you run it:

```
curl -fsSL https://raw.githubusercontent.com/DeepakRoy58/arch-clear/main/scripts/install.sh -o install.sh
less install.sh
bash install.sh
```

update, uninstall or purge:

```
curl -fsSL https://raw.githubusercontent.com/DeepakRoy58/arch-clear/main/scripts/install.sh | bash
curl -fsSL https://raw.githubusercontent.com/DeepakRoy58/arch-clear/main/scripts/install.sh | bash -s -- --uninstall
curl -fsSL https://raw.githubusercontent.com/DeepakRoy58/arch-clear/main/scripts/install.sh | bash -s -- --uninstall --purge
```

| option | what it does |
| --- | --- |
| `--version <tag>` | install a pinned release |
| `--stable` | only a non prerelease release |
| `--dry-run` | print what would happen |
| `--uninstall` | remove the installed files |
| `--purge` | with `--uninstall`, also remove config and state |

`releases/latest` skips prereleases, the script asks for the newest release instead. pin a version with `--version v0.2.0` when you want a specific one.

### Manual install

1. requirements:

```
sudo pacman -S webkit2gtk-4.1 gtk3
sudo pacman -S fuse2        # only to mount the appimage
```

`appimage_extract_and_run=1` avoids fuse. root items also need `pkexec` and a running polkit agent. without an agent, root items stay locked and the app says why.

2. download the AppImage and its checksum from the [releases page](https://github.com/DeepakRoy58/arch-clear/releases).

3. verify:

```
sha256sum -c arch-clear-x86_64.AppImage.sha256
```

4. run:

```
chmod +x arch-clear-x86_64.AppImage
./arch-clear-x86_64.AppImage
./arch-clear-x86_64.AppImage --version
```

or double click it.

5. launcher entry: settings, about, `launcher entry`, `install`. it writes `~/.local/share/applications/arch-clear.desktop`.

6. first run: the scan only reads, nothing is touched until you confirm.

7. try it without risk:

```
ARCH_CLEAR_DEMO=1 ./arch-clear-x86_64.AppImage
```

or in a sandbox:

```
mkdir -p /tmp/arch-clear-sandbox
touch /tmp/arch-clear-sandbox/.arch-clear-sandbox
ARCH_CLEAR_HOME=/tmp/arch-clear-sandbox ./arch-clear-x86_64.AppImage
```

the sandbox path is accepted only under the temp dir and only with its marker file.

8. updating: download the new file and replace the old one. the app never checks for updates.

9. uninstalling: delete the AppImage, remove the launcher entry from settings, and delete the data it created:

```
rm -rf ~/.config/arch-clear ~/.local/state/arch-clear
```

## Why it is different

the pieces exist separately, arch-clear puts them in one window with one plan.

| | arch-clear | paccache + pacman |
| --- | --- | --- |
| pacman cache with a version keep rule | yes | yes |
| orphan packages with a removal preview | yes | partly |
| user cache folders with sizes | yes | no |
| developer caches (npm, cargo, go, pip) | yes | no |
| ai tool sessions | yes | no |
| uninstall an app together with its leftovers | yes | no |
| disk usage map with places and drives | yes | no |
| risk tiers with a single confirmation | yes | no |
| privileged steps through polkit with a fixed allowlist | yes | not its job |
| no terminal needed | yes | no |

- **one window instead of five tools.** the scan, the sizes, the risk and the removal live together.
- **arch specific.** it reads the pacman database, refuses the critical packages and does not depend on paccache.
- **app removal separates data.** caches are regenerable, settings and sign in data need `also remove data` and a red acknowledgment.
- **the plan you confirm is the plan that runs.** it is re-scanned and hashed, and a changed plan is rejected.
- **nothing goes over the network.** there is no telemetry and no update check.

where the other tools are better: paccache is a single small command you can script, and dedicated analyzers (filelight, baobab, ncdu) render huge trees more smoothly than this first version. this table only compares what was checked this pass, other cleaners were not re-checked.

<details>
<summary>sources</summary>

- https://man.archlinux.org/man/paccache.8 and pacman(8), checked 2026-12-09
- the arch-clear repository itself, read on 2026-12-09

</details>

## Is arch-clear safe

arch-clear deletes files and removes packages, so it is built around never removing something you did not see and confirm.

- **nothing runs until you confirm the exact list.** one confirm dialog shows the items, the plan is re-scanned and hashed, and a plan that changed is rejected (`internal/api/service.go`).
- **every path is checked before it is touched.** absolute, clean, no symlinks, same mount, inside an allowed root, not protected (`internal/guard/guard.go`).
- **anything in use is skipped**, and the row says `in use by <name>` (`internal/pkgs/leftovers.go`).
- **three tiers.** regenerable caches are safe, review items go to the freedesktop trash or are deleted by your setting, packages and risky rows need an extra acknowledgment.
- **root work is small and typed.** it runs through `pkexec` with the password asked by polkit, never by the app. the helper accepts only a removal plan for the pacman cache, recomputes the plan and refuses a changed hash, and refuses protected paths (`internal/run/runner.go`).
- **critical packages are refused:** base, linux, linux-headers, pacman, glibc, systemd, filesystem, coreutils, bash, polkit, linux-firmware (`internal/guard/guard.go`).
- **things it never touches:** home itself, `~/.ssh`, `~/.gnupg`, keyrings, wallets, browser profiles, game saves, any `.git` folder and `~/.config` as a whole.
- **caches only means caches.** settings, workspace and sign in data need `also remove data` and a red acknowledgment.
- **nothing leaves your machine.** there is no network code in the release binary (verified by grep for `net/http`: only the tagged e2e server uses it).
- **you can rehearse.** `ARCH_CLEAR_DEMO=1` removes nothing, and `ARCH_CLEAR_HOME` confines everything to a marked temp folder.
- **every action is logged.** one line per step in the operations log, shown in history.
- **how it is tested.** go tests (89 test functions), the headless preview gates, a control detector, and an end to end test that runs the real go api in a sandbox and checks that the files are really gone. the native window itself is checked by hand by the author.

### What it cannot undo

pacman removals are not undone by the app, reinstall with `pacman -S`. direct deletes of caches bypass the trash. it runs as your user and only asks for root when needed.

### Reporting a problem

see [SECURITY.md](SECURITY.md).

### What this is built on

- [arch wiki: pacman](https://wiki.archlinux.org/title/Pacman), package database and cache layout.
- [arch wiki: pacman tips and tricks](https://wiki.archlinux.org/title/Pacman/Tips_and_tricks), orphan and cache cleanup.
- [freedesktop trash specification](https://www.freedesktop.org/wiki/Specifications/trash-spec/), the trash layout.
- [xdg base directory specification](https://specifications.freedesktop.org/basedir-spec/latest/), config, data and state paths.
- [polkit](https://www.freedesktop.org/software/polkit/docs/latest/) and [pkexec](https://www.freedesktop.org/software/polkit/docs/latest/pkexec.1.html), privileged steps.
- [appimage documentation](https://docs.appimage.org/), packaging and runtime variables.

## Build it

requirements: go 1.23+, node 20+, `wails` v2, `appimagetool`, `rsvg-convert`, and the webkit2gtk-4.1 development files.

```
cd frontend && npm ci
cd .. && ./packaging/build-appimage.sh
```

the stack split:

- **go** - the backend: scanners, guard, plan, executor, helper, adapters and the api. one static binary, no runtime for the ui.
- **typescript and svelte** - the window. small, quick to iterate, and it compiles into the binary.
- **shell** - packaging and checks, every step is a command you can read.
- **python, standard library only** - dev tooling such as the png pixel reader, never shipped.

the script stamps the build at link time:

```
-X arch-clear/internal/buildinfo.SHA=<short sha>
-X arch-clear/internal/buildinfo.Built=<utc time>
```

so `arch-clear --version` prints `arch-clear <version> (<sha>, <time>)` and settings shows the same.

tests:

```
go test ./...
cd frontend && npm run test:preview
cd frontend && npm run test:e2e
cd frontend && npm run test:controls
```

## Contributing

read [CONTRIBUTING.md](CONTRIBUTING.md) before a change, and report security issues through [SECURITY.md](SECURITY.md).

## License

arch-clear is released under the mit license. see [LICENSE](LICENSE).

third party licenses for the fonts and dependencies are listed in [THIRD_PARTY.md](THIRD_PARTY.md).
