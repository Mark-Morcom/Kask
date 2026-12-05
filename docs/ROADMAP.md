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

- **Task notes** — a lightweight scratchpad field for instructions-to-self,
  separate from description and subtasks.
- **Postpone/snooze** — move a task's due date forward with one click; no
  dialog, no decisions. Critical for low-capacity days.
- **Undo** for complete and delete (the schema already keeps `deleted_at`).
- **Saved filters / pinned "today's plan"**.

## v0.5.0 — Fatigue & accessibility deepening

- **Reduced information density** option — larger rows, more whitespace,
  fewer competing elements.
- **Full keyboard workflows** and visible focus states (accessibility audit).
- **`prefers-reduced-motion` support** — disable non-essential animation.

## Polish backlog (any milestone)

- Empty states that guide ("nothing due — capture something?")
- Focus indicator on tasks in list rows
- Window title reflects current view
- Window frame colour follows theme toggle
- Rebuild `.deb`/AppImage; add a `release` task that builds all artifacts
  from `VERSION`

## Explicitly out of scope (per mission brief)

Cloud sync, accounts, AI, external services, time tracking, recurring-task
machinery, gamification, productivity scores. Gentle review prompts are in
scope; recurring task scheduling is not (flagged for re-review at v1.0).
