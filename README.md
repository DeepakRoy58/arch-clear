arch-clear: a light and fast cleaner and uninstaller for arch linux

what it is
----------

arch-clear is a command-line and graphical tool that replaces the manual
process of cleaning an arch linux system. instead of opening a disk analyzer,
reading folder sizes, walking into each folder, and running rm -rf, pacman -Sc,
pacman -Scc, pacman -Rns by hand, arch-clear does it all with one scan and
one confirmation.

the problem it solves
~~~~~~~~~~~~~~~~~~~~

today i open a disk analyzer, read folder sizes, walk into each folder, then
run rm -rf, sudo pacman -Sc, sudo pacman -Scc, sudo pacman -Rns by hand.
that is slow and risky. arch-clear replaces all of it with a button. i select
what i want gone, press one button, see exactly one confirmation that lists
what will be removed, confirm, done.

why use it
~~~~~~~~~~

- one scan, one list of everything reclaimable, grouped by risk
- one confirmation per action, never a chain of dialogs
- the plan is shown exactly as it will run. no surprises.
- uninstalling an app removes the app and its leftovers in one go
- the ui is custom and does not look like stock tools

installation
~~~~~~~~~~~~

download the appimage from the github releases page, make it executable:

    chmod +x arch-clear-*.appimage

run it:

    ./arch-clear-*.appimage

the first run offers to install the desktop entry in ~/.local/share/applications.

usage
-----

cli commands:

  arch-clear scan              scan the system for reclaimable items
  arch-clear clean             clean according to the plan
  arch-clear uninstall <name>  uninstall an application
  arch-clear packages          manage pacman packages
  arch-clear strata            disk explorer view
  arch-clear pulse             system status
  arch-clear doctor            check system health

flags:

  --dry-run    show what would be removed without actually removing
  --json       output results as JSON
  --yes        skip confirmation and proceed with cleanup

ui
~~

when opened without arguments, arch-clear presents a custom terminal-free ui
with the following screens:

- reclaim: the home screen showing reclaimable space grouped by risk tier
- strata: a geology-themed disk explorer with vertical column and horizontal bands
- packages: a table of pacman packages with filtering and sorting
- apps: a unified app list with leftover analysis
- strata: geology-themed disk explorer
- pulse: thin system status rows with sparklines

the ui uses a dark graphite theme with a single warm accent (sodium #F2B544)
and a bright paper receipt as the focal point. no emojis, no gradient blobs,
no glassmorphism, no treemaps, no sunbursts.

safety model
~~~~~~~~~~~~

every path is resolved with filepath.EvalSymlinks and cleaned. protected roots
(/usr, /etc, /boot, /var/lib/pacman, home dot-files, .ssh, .gnupg, browser
profiles) can never be removed. risk-tier items require a hold gesture. safe
tier items delete directly; review-tier items go to freedesktop trash. every
action is logged to ~/.local/state/arch-clear/operations.log.

building from source
~~~~~~~~~~~~~~~~~~~

    go build -o arch-clear ./cmd/arch-clear/

packaging
~~~~~~~~~

see the packaging/ directory for the appimage build script, desktop file,
icons, and PKGBUILD.

license
~~~~~~~

mit