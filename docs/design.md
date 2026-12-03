design tokens
=============

tokens are put in one theme.go, no hardcoded colors anywhere else:

- bg0 #0B0C0E window, bg1 #121316 panels, surface #17181C rows, raised #1D1F24 hover, line rgba(255,255,255,0.06).
- text #E8E6E1 (warm bone), dim #8C8A85, faint #5A5955.
- accent sodium #F2B544 (selection, progress, the stamp), danger #E5534B (risk tier only), ok #7DB88A (done states only).
- paper #ECE8DF, ink #1A1A18 (receipt only).
- radius 8, 12, 18. spacing scale 4, 8, 12, 16, 24, 32, 48.
- fonts embedded with go:embed, both open licensed: inter tight for ui,
  jetbrains mono for numbers and the receipt. all digits tabular so numbers never jitter.
- texture: a precomputed 128 by 128 noise tile at 3 percent opacity over bg0
  for a faint film grain. only linear gradients (gio native). no blur shaders.

motion
------

120 ms for hover, 200 ms for expand and tab slide, 320 ms for the receipt.
easing cubic-bezier(.2,.8,.2,1). respect reduced motion (env
ARCH_CLEAR_REDUCE_MOTION=1 and the freedesktop setting if readable). zero
redraws while idle: the event loop only invalidates when something animates.

window and chrome
-----------------

default size 1120 by 720, minimum 880 by 560, corner radius 14. undecorated,
with our own top bar (use gio's decoration controls and move action so it drags
and resizes on wayland and x11). app id arch-clear so hyprland window rules can
target it.

top bar, 44 px tall, bg1, 1 px bottom line. left: the 18 px logo mark and the
lowercase wordmark arch-clear in jetbrains mono 13 px. center left: five text
tabs: reclaim, packages, apps, strata, pulse. the active tab is bone colored,
the others dim, and a 2 px sodium underline glides between tabs in 200 ms. right:
a search field 220 px wide that expands to 360 on focus (key /), then a small
? key map button, then window controls drawn as three quiet 10 px outlines
(no traffic light colors).

while scanning, a 1 px sodium line sweeps under the top bar. results stream in:
each row fades in over 120 ms with a 12 px upward slide, staggered 20 ms, max
ten at a time.

screen: reclaim (home)
~~~~~~~~~~~~~~~~~~~~~~~

a two column layout, left 62 percent, right 38 percent, 24 px gutter, 32 px
outer padding.

left column, top to bottom:

1. caption reclaimable in dim 12 px. below it the big number, for example 18.4,
   inter tight semibold 64 px, with the unit gib in dim 22 px baseline aligned.
   below, one line in dim 14 px: across 9 sources. nothing has been touched.

2. the tier bar: 6 px tall, full width, rounded, divided into segments
   proportional to each category size. unselected segments are bone at 18
   percent, selected segments turn sodium. hovering a segment highlights its
   group below.

3. groups in order safe, review, risk. each group header is a small caps style
   label in lowercase mono 11 px with a one line explanation in faint (for
   example safe: rebuilds on its own) and a group toggle on the right.

4. rows are 52 px tall on surface, radius 12, 8 px gap. contents left to right:
   custom 18 px rounded checkbox (bone outline, bone 2 px check stroke when on,
   sodium fill when on in the safe tier), label 15 px, below it a 12 px dim
   subline (path or reason), then right aligned mono 13 px size, then a chevron.
   hover raises to raised. expanding shows child paths indented 28 px, each with
   its own checkbox and size.

5. rows locked by a running process show a small lock glyph and dim text with
   the reason, and cannot be ticked.

right column: the receipt, sticky.

- a thermal paper strip, 340 px wide, color paper, text ink, height grows with
  content up to the column then scrolls inside. the top and bottom edges are
  perforated: a row of triangular teeth 8 px wide. a faint grain on the paper.
- header: arch-clear and reclaim receipt in mono 12 px, date and time and
  hostname below, then a dashed rule.
- line items grouped by tier: label, a leader of dots, size. only ticked items
  appear. lines enter with a 120 ms slide so the receipt visibly builds as i tick.
- below the items: subtotal, free before, free after (est), then the total in
  mono bold 28 px, then a bar of thin vertical stripes generated deterministically
  from the plan hash (looks like a barcode) with the first 8 hex characters
  under it. this is the same hash the helper verifies.
- the single action, at the bottom of the receipt: a dashed outlined area
  labelled hold to reclaim 18.4 gib. press and hold (mouse, touch, or the enter
  and space keys) for 900 ms. a sodium fill sweeps left to right while held,
  releasing early cancels with a soft snap back. if the plan has any risk item,
  the hold is 1400 ms and the label also says how many risk items are in it,
  in danger color.
- on completion: the receipt tears along the dashed line (two halves separate
  and slide apart over 260 ms), then each line is struck through in order while
  the freed counter counts up, with a live status line for the current step.
  finally a rotated stamp reclaimed in sodium appears over the receipt (rotated
  minus 6 degrees, alpha 0.9) and a ghost button scan again shows.
- if nothing is ticked, the receipt shows nothing selected and the action is
  disabled and dim.
- this hold gesture is the only confirmation in the whole app. do not add a
  second dialog.

screen: strata (disk explorer, our own visual)
~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~

metaphor: geology. the disk is rock, folders are layers. no circles, no
treemap.

- a vertical core column, 56 px wide, left side. it is a tall rounded bar
  standing for the current folder. it shows the path as nested notches: each
  level you descend adds a 6 px indent and a tiny label. clicking a notch goes
  back up to that level.
- to the right, the current folder is a stack of full width horizontal bands,
  one per child, largest on top. band thickness follows the square root of size,
  clamped between 30 px and 30 percent of the available height, normalized to
  fill the pane. children under 1.5 percent merge into one dust band with a
  dotted texture.
- each band is a flat fill from a monochrome ramp (darker for smaller, lighter
  bone for larger). its top edge is a gently irregular 1 px line generated
  deterministically from the folder name hash, plus a few faint horizontal grain
  lines, so it reads like sediment. label at the left in 15 px, size right
  aligned in mono. on hover the band lifts to raised and a sodium 2 px bar
  appears on its left edge.
- click or enter descends: the band grows to fill the pane over 220 ms and splits
  into its own sub bands. backspace or clicking the core goes up.
- space marks a band for removal: it gets a sodium hatch overlay and joins the
  receipt on the right, same receipt component as reclaim, same hold to confirm.
- folders under protected paths cannot be marked and show a lock.
- scanning is incremental and cancelable. show a live file count and bytes in
  dim mono at the bottom. skip pseudo filesystems, other mounts by default, and
  never follow symlinks.

screen: packages
~~~~~~~~~~~~~~~~

- left: a table of packages: name, version, size, install date, a badge
  (explicit, dependency, foreign, orphan), count of packages requiring it.
  filter chips at the top: orphans, foreign, large, explicit. sortable headers.
  40 px rows, virtualized, must scroll smoothly with 3000 entries.
- right: the detail pane for the selected package: description, installed files
  count, required by list, and a live removal preview: the exact packages that
  would go, total freed size, and any warnings in danger color. an add to receipt
  button moves it into the same receipt component at the right (the receipt is
  shared across tabs, so the user can mix packages and caches in one action).

screen: apps
~~~~~~~~~~~~

- two panes. left: unified app list with icons loaded from .desktop entries and
  icon themes, with source badges (pacman, aur, flatpak, appimage). right: the
  selected app with its leftover tree, tiers and checkboxes as in section 9,
  and an add to receipt button. a footer line shows permanent in plain words,
  because i value honesty.

screen: pulse (build last, keep tiny)
~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~

read /proc and /sys only. cpu, memory, disk usage, temperatures, battery, top
five processes by memory. rendered as thin mono rows with 60 sample tick
sparklines (vertical hairline ticks, not area charts). refresh at 1 hz only
while this tab is visible, otherwise zero work.