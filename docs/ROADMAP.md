# Roadmap

Ordered by impact on the founding mission (see `docs/MISSION.md`).
Each milestone is a shippable `0.x.0` version; patches become `0.x.y`.

## Workspace evolution — rolling check (2026-12-08)

Current source milestone: **0.14.0 — safety and adapter foundations**.
The application still uses its existing single-view shell. There are no tabs,
workspace tables, organisational scopes, split editors or AI integrations yet.

| Milestone | Status | Scope |
|---|---|---|
| 0.14 Foundations | Implemented and verified | Required migration backups, staged restore/migration, schema compatibility checks, task-ID navigation, refresh without view destruction |
| 0.15 Shell | Pending | Activity bar, contextual/collapsible sidebar, editor host, one group, default Everything workspace |
| 0.16 Tabs | Pending | Independent instances, tab ordering/close/reopen, editor context serialisation and draft protection |
| 0.17 Named environments | Pending | Workspace CRUD, per-workspace sessions, safe switching and recovery |
| 0.18 Organisational scope | Pending | Overlapping list/project-subtree membership; consistent scoped queries and capture destinations |
| 0.19 Acceptance | Pending | Keyboard, screen reader, narrow/wide layout, localisation, performance and package testing |

### 0.14 completed

- Existing databases cannot migrate if their safety backup fails. Normal
  startups without migrations no longer overwrite the last migration backup.
- Restore uses a SQLite snapshot (including source WAL data), validates and
  migrates a temporary candidate before replacing the live database. Failed
  preparation leaves the live connection/data usable. Restore requires a safety
  backup and attempts recovery if reopening the replacement fails.
- Opening/validating/restoring unsupported future schemas is rejected.
- All task-opening callbacks now use task IDs, including Home, list, Board,
  Calendar, Timeline and Search.
- Data refresh no longer destroys Calendar/Timeline/Board/TaskList components.
  Calendar mode/date, timeline mode/scale/collapse, board column-editing state
  and expanded list children survive refresh. Actual navigation still unmounts
  views; cross-navigation/restart context belongs to the later editor/session work.
- Board/Calendar/Timeline/TaskList discard superseded load results.
- Restore clears old undo actions and cached selections and reloads preferences.
- Added seven backend regression tests and a dependency-free browser integration
  harness using mocked services; it never accesses the user's database.

### Verification and remaining checks

- 0.14 verification: 54 named backend tests pass, race tests and vet pass,
  six browser checks pass, frontend and root Go builds pass, Flatpak builds.
- Backend: `go test ./internal/...`; race/vet: `go test -race ./internal/...`
  and `go vet ./internal/...`.
- Frontend: `cd frontend && npm run build`.
- Browser regressions: `cd frontend && npm run test:ui`, then open the displayed
  local address. Six automatic checks publish `window.foundationResults` and an
  on-page report. These exercise the real Svelte shell/components with test-only
  service aliases. They are not a substitute for native Wails/WebKit acceptance.
- No backend exports changed, so binding regeneration is not required for 0.14.
- No new schema migration or changes to task/completion/dependency semantics.
- Still required: native desktop acceptance of editing/refresh, older backup
  restore through the native dialog, simulated filesystem/reopen recovery failures,
  and Windows/macOS validation. Database swaps are not designed for simultaneous
  independent application processes; close other instances before restoring.
- Existing Node 22.11 compatibility and autofocus/drag-drop accessibility warnings
  remain; no runtime or security policy has been changed to suppress them.

### Approved architectural boundaries

- One shared task database, hierarchy, completion engine and date model.
- Organisational workspaces reference existing lists/task subtrees, may overlap,
  and never own/delete the referenced task records.
- Existing explicitly selected task subtrees represent projects initially.
- Editor definitions are distinct from independent editor-instance IDs.
- Model one editor group first; visible splitting is deferred.
- Home is a closable editor; first-use/fallback opens Home, subsequent starts
  restore the actual session rather than forcibly reopening a closed Home tab.
- Global preferences, capacity, reminders, undo and Focus Mode stay app-level.
- Reserve an optional assistance host separately from the task inspector; no AI
  dependencies or network functionality in this implementation sequence.
- Session snapshots will be versioned, validated SQLite records with ordered,
  atomic writes and recovery. Workspace membership is separate from session state.
- Each verified delivery is committed and installed locally; pushes and public
  releases require separate instruction.

## Historical feature milestones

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
