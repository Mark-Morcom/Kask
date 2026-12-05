# Roadmap

Ordered by impact on the founding mission (see `docs/MISSION.md`).
Each milestone is a shippable `0.x.0` version; patches become `0.x.y`.

## v0.3.0 — Gentle prompts & polish

- **Native OS notifications** — the last open item in the mission spec.
  Linux is viable via `org.freedesktop.Notifications` (already declared in
  the Flatpak manifest); investigate Wails v3's story on Windows/macOS and
  document platform limitations honestly rather than claiming parity.
- **Gentle prompts** — "anything to remember?", "continue your previous
  task?", "review today's tasks?" — user-controlled frequency, globally
  disableable, non-repetitive, never interrupting an active task.
- **Restore last view on startup** — the `last_view` setting is already in
  the schema; wire it so reopening returns the user to where they were.
- **Focus from list rows** — mark/unmark focus directly in TaskList, not
  only via the detail panel.

## v0.4.0 — Richer task support

- **Postpone/snooze** — one-click +1 day / +1 week (detail panel) and a
  "Tomorrow →" button on overdue items. Done.
- **Undo** — 9-second undo toast for complete and delete; subtree-restoring
  `RestoreDeleted` in the backend. Done.
- **Task notes** — folded into the description field (relabelled as
  "Notes, instructions to yourself, context…") rather than a separate field;
  one scratchpad is enough for now. Done.
- **Saved filters / pinned "today's plan"** — deferred; needs a design
  decision on what "saved" means before building it.

## v0.5.0 — Fatigue & accessibility deepening

- **Reduced information density** option — "Spacious" spacing mode in
  Settings (larger rows, more whitespace, narrower content). Done.
- **Keyboard support** — visible `:focus-visible` rings everywhere and
  Escape backs out of panels and Focus Mode. Done. (Full keyboard
  task-management workflows remain open — arrow-key task navigation.)
- **`prefers-reduced-motion`** — all transitions/animations collapse to
  near-instant when the OS requests it. Done.
- **Theme-aware window frame** — native window background follows the
  light/dark toggle. Done.

## Polish backlog (any milestone)

- Empty states that guide ("nothing due — capture something?")
- Window title reflects current view
- Arrow-key task navigation (full keyboard workflows)
- Rebuild `.deb`/AppImage; add a `release` task that builds all artifacts
  from `VERSION`

## Explicitly out of scope (per mission brief)

Cloud sync, accounts, AI, external services, time tracking, recurring-task
machinery, gamification, productivity scores. Gentle review prompts are in
scope; recurring task scheduling is not (flagged for re-review at v1.0).
