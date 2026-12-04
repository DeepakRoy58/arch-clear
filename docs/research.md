# research notes

## source

public readme of the reference project at https://github.com/exampleuser/mole, read for workflow structure only. no code, strings, branding, names, assets, or license text are reused. reimplementation is from scratch under mit.

## what the reference covers

- one cleanup surface combining caches, logs, temporary files, app leftovers, and system junk, with previews, protected items, history, and explicit confirmation.
- smart app removal that pairs an installed app with matching support files, offers per-path review, keeps shared data when needed, and can trash or permanently remove selected pieces.
- disk exploration that navigates folders, reports sizes, finds large files, marks incomplete scans, skips unsafe locations, and separates inspection from deletion.
- rebuildable project artifact cleanup grouped by project, including dependency folders and build outputs, with recent work unticked and path review before removal.
- installer discovery across known locations, with rechecks at the deletion boundary.
- read-only system monitoring for cpu, memory, disk, network, power, thermals, uptime, processes, and overall health.
- careful admin handling without running the whole app as root, clear dry-run behavior, protected locations, and an operation log.

## what arch-clear takes

- grouped reclaimable items with risk tiers, per-item review, exact plans, a single confirmation, progress, and results.
- app removal with leftover evidence and confidence, per-path selection, and honest permanence warnings.
- a disk view, but not the reference visual style; arch-clear uses its own strata layout.
- safety defaults: protected paths, revalidation, process checks, local logging, no network telemetry, and no hidden shell strings.
- status monitoring from local system files, read-only.

## what arch-clear does not take

- proprietary apps, source code, generated assets, names, wording, icons, colors, mascots, or visual identity.
- macos or windows behaviors that do not translate to arch linux.
- any claim that reimplementation of a workflow makes the original ideas exclusively ours; the point is independent structure, not copied ownership.
