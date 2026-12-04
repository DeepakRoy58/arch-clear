safety model
============

this documents the guard, tiers, helper, trash, and log systems in arch-clear.

guard
-----

path safety is enforced by the guard package. every path undergoes the following
checks:

- resolve symlinks with filepath.EvalSymlinks and clean the path
- reject paths that escape allowed roots (per-category allowlist, never "anything
  under home")
- protected forever, no override: /, /usr, /etc (except listed pacnew files),
  /boot, /var/lib/pacman, home itself, ~/.ssh, ~/.gnupg, keyrings and wallets,
  browser profile data (cookies, logins, bookmarks, history), ~/.config as a
  whole (only named cache subfolders inside app folders may be touched), game
  saves, any .git folder

- skip items held open by a running process (scans /proc/*/exe, /proc/*/cmdline,
  /proc/*/fd)
- re-validate each path immediately before deleting it (defends against races)
- use lstat, never follow symlinks while deleting

tiers
-----

used everywhere with own names and colors:

- safe: regenerates by itself (caches, temp files). selected by default.
- review: harmless but not self-rebuilding (old sessions, stale installers).
  not selected by default.
- risk: packages and anything hard to reverse. never selected by default, needs
  the hold gesture to confirm.

helper
------

privileged actions run through pkexec calling the same binary with helper.
inside an appimage the fuse mount is not visible to root, so invoke it as
pkexec env APPIMAGE_EXTRACT_AND_RUN=1 "$APPIMAGE" helper.

protocol: one json request on stdin, ndjson progress on stdout, versioned.
typed operations only, never shell strings, never sh -c. build argv arrays.
clean the environment and set LC_ALL=C.

operations allowed (allowlist, nothing else):

- pacman_remove{names}
- pacman_cache_clean{keep}
- journal_vacuum{max_bytes}
- coredump_clear
- system_path_remove{path} (only inside a fixed system allowlist)

the helper never trusts the ui. it recomputes the plan itself, hashes it, and
refuses to run if the hash differs from the one the user confirmed. it runs
pacman -Rns --print first and aborts if the target list changed.

refuse any pacman removal that would hit the critical set: base, linux*, pacman,
glibc, systemd, filesystem, coreutils, bash, polkit, the running kernel, and
anything in the transitive dependency closure of base. warn (not block) on
base-devel members and on anything that other explicit packages depend on.

the helper itself is tested with a fake root via an env var that redirects every
system path into a temp folder.

trash
-----

user space deletes of the "review" tier go to the freedesktop trash (implement
the trash spec yourself, small and tested). "safe" tier items that regenerate
are deleted directly. a setting flips this.

append every action to
~/.local/state/arch-clear/operations.log as json lines (time, action, path,
bytes, result). arch-clear history reads it.

log
---

every action appended to
~/.local/state/arch-clear/operations.log as json lines:

{"time":"2024-01-15T10:30:00Z","action":"/home/exampleuser/.cache","tier":"review","bytes":1073741824,"result":"success"}

arch-clear history reads it.