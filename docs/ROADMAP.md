# Roadmap

Ordered by impact on the founding mission (see `docs/MISSION.md`).
Each milestone is a shippable `0.x.0` version; patches become `0.x.y`.

## Forward plan — evaluation & release programme (agreed 2026-12-11)

Feature expansion is paused. The product moves from building to proving:
live-in evaluation, personalised onboarding, and public-release preparation.
Philosophy: the software adapts to the person; nothing is added because it
is possible. Full brief in the v0.25+ programme documents.

### Milestones

| Version | Milestone | Depends on |
|---|---|---|
| **0.25.0** | Calendar overflow "+N more" — the one identified usability defect (docs/CALENDAR-OVERFLOW.md) | nothing — can start immediately |
| **0.26.0** | Personalised onboarding — 5-question flow, per-experience configuration, upgrade-safe migration (docs/ONBOARDING-SPEC.md) | nothing architecturally, but largest single item |
| **0.27.0** | Release preparation — user documentation, packaging/distribution execution, data-safety docs (docs/RELEASE-READINESS.md) | 0.26.0 (docs must describe the real first-use experience) |
| **1.0.0** | Public release | evaluation concluded + 0.27.0 |

### Parallel tracks (no version of their own)

- **Live-in product evaluation** (docs/PRODUCT-EVALUATION.md + EVALUATION-JOURNAL.md) — starts now, ends when evidence is sufficient. Gates 1.0.0.
- **Focus-experience question** — the original app-shelf Focus concept vs the shipped focus mode: evidence-gathering only. A proposal may be written from journal evidence; nothing is implemented without a demonstrated user need.
- **Defect fixes** found during evaluation land as 0.2x.y patches.

### Independence and ordering

- 0.25.0 is fully independent — small, safe, can ship immediately without waiting for anything
- 0.26.0 is independent of 0.25.0 but is the largest item; both may proceed in either order, though shipping the small one first keeps momentum and isolates regression surface
- 0.27.0 documentation depends on onboarding existing (the docs describe it)
- 1.0.0 depends on everything above plus the evaluation verdict

## Workspace evolution — rolling check (2026-12-09)

Current source milestone: **0.20.0 — experience architecture foundation**.
All six workspace-evolution milestones are delivered, plus the seam-first
experience architecture: a central feature registry, per-experience session
persistence (schema v10) and the existing interface extracted as the Studio
experience with zero visible change. Guided (0.21) and Focus (0.22) are specced
in `docs/EXPERIENCE-IMPLEMENTATION-SPEC.md` and not yet implemented. Split
editors and AI assistance remain intentionally deferred.

| Milestone | Status | Scope |
|---|---|---|
| 0.14 Foundations | Implemented and verified | Required migration backups, staged restore/migration, schema compatibility checks, task-ID navigation, refresh without view destruction |
| 0.15 Shell | Implemented and verified | Activity bar, contextual/collapsible sidebar, editor host, one group, default Everything workspace |
| 0.16 Tabs | Implemented and verified | Independent instances, ordering/close/reopen, per-editor context and draft restoration, active-only mounting, save boundaries |
| 0.17 Named environments | Implemented and verified | Create/rename/delete environments, scoped sessions, safe switching, recovery history and save-as |
| 0.18 Organisational scope | Implemented and verified | Overlapping list/subtree references, consistent scoped queries, safe capture destinations |
| 0.19 Acceptance | Implemented and verified | Zero a11y build warnings, Taskfile repair, keyboard polish; native/cross-platform testing remains |
| 0.20 Experience foundation | Implemented and verified | Feature registry, experience_sessions persistence (v10), Studio shell extraction; no visible change |

### 0.15 completed

- Persistent activity rail for Home, Tasks, Board, Calendar, Timeline, Activity
  and Settings. Existing search, completed tasks, lists, Today and Focus Mode
  remain available through contextual navigation and keyboard shortcuts.
- Collapsible sidebar, Ctrl/Cmd+B, focus recovery on close, pointer resizing,
  keyboard width controls (arrow keys and Home/End) and double-click width reset.
  The sidebar overlays rather than squeezing the editor below 900px.
- A dedicated EditorHost mounts the existing primary views in one group (`main`).
  Inline utility screens are retained through its fallback snippet. Refresh
  continuity from 0.14 is retained. The task inspector sits inside the central
  surface so a separate optional assistance host can be added later.
- Schema v7 adds only `workspaces` and `workspace_sessions`, seeded with Everything.
  Task rows, lists, dependencies, workflow columns and completion rules are not
  rewritten. Existing installations require the successful pre-migration backup
  introduced in 0.14. Restore of older backups runs the new migration safely.
- Session format v1 stores active editor kind, selected list, timeline mode and
  sidebar visibility/width. Save requests are ordered and revision checked.
  Invalid/unreadable sessions do not get silently overwritten; the explicit
  Reset layout action affects only layout, never tasks.
- Legacy last-view/list preferences seed the first session, including when there
  are no lists. No named-workspace selector or empty Projects screen is exposed.
- Added backend session persistence/validation/stale-write tests and a v6 upgrade
  test preserving hierarchy, task notes and dependencies; regenerated bindings.

### 0.16 completed

- Independent editor IDs in one group; ordinary navigation reuses matching/recent
  instances. The plus control opens another instance with copied view context but
  without copying pending submissions. Home can be closed like other editors.
- Pointer tab ordering and Alt+Left/Right on a focused tab; arrow/Home/End tab
  navigation, Ctrl/Cmd+PageUp/PageDown switching, Ctrl/Cmd+W closing and
  Ctrl/Cmd+Shift+T reopening. Closing views never deletes referenced tasks.
- Per-instance Calendar mode/date, Timeline mode/scale/collapse, Board scope/drill
  history/edit controls, task hierarchy expansion, search text, main/nested scroll
  positions and unfinished capture/quick-add/inspector input. Workflow columns,
  task records and global preferences remain shared, not duplicated per tab.
- Only the active primary editor and its inspector mount. Navigation waits for
  pending service work, failed inspector saves keep the editor open, and submitted
  capture text is not restored as an unsubmitted draft. Unavailable task drafts
  remain copyable instead of being silently discarded.
- Validated session format v2, migration from v1, revision-checked/coalesced writes,
  layout-save retry, explicit confirmation before dropping retained drafts, and
  empty-session restoration without forcibly reopening Home. Unknown tools and
  unavailable resources retain recoverable descriptors.
- Limits: 64 open views, ten recently closed views, 32 KiB context per editor and
  256 KiB session payload. This is not workspace membership or task ownership.
  No database-schema migration or task-engine changes are introduced in 0.16.
- Session v2 requires this version to restore tabs/drafts; 0.15 cannot read it.
  Prefer forward fixes rather than resetting layouts through an older binary.

### 0.17 completed

- Header selector and management controls create, rename and delete saved working
  environments. Everything cannot be renamed or deleted; switch away from another
  environment before deleting it. Deletion explicitly confirms removal of its tabs,
  unfinished input and layout history, never task/list records.
- Each environment has its own revision-checked session. Switching drains pending
  operations and writes before replacing the active editor. Failed inspector saves,
  failed session persistence, malformed target snapshots and failed activation
  preserve the current usable environment. Failed target loading restores the
  source editor state. The selected environment survives restart.
- Create-and-open starts with Home; Save current layout as new explicitly copies
  tabs and unfinished input into an atomically created session without overwriting
  conflicting source state. It can preserve local work when ordinary saving fails.
- Previous layouts exposes the last five distinct valid snapshots per environment.
  Explicit recovery keeps revision numbers monotonic and changes no task records.
  This bounded recent history is not a substitute for full database backups.
- Schema v8 adds session history and unique environment names. The v7 upgrade
  requires its safety backup and preserves task notes and existing session payloads.
  Existing 0.16 binaries reject schema v8; do not downgrade the binary against this
  database. New and old session formats remain readable by 0.17.
- Limits: 32 environments, 80-character unique names; existing per-session/tab limits
  remain unchanged. Only the active environment/editor mounts. Preferences,
  capacity, reminders, undo and Focus Mode remain global. Bindings regenerated.

### 0.18 completed

- Schema v9 adds `workspace_lists`, `workspace_roots` and per-workspace capture
  destination (`capture_list_id`, `capture_parent_id`) with optimistic
  `scope_revision`. References only — deleting an environment or removing
  membership never touches task rows. Overlapping scopes allowed; 128
  memberships per type per environment.
- Scope is applied via a recursive `environment_task_ids` CTE injected into
  every read path — All/Search/Due/Detail/Gantt/Activity/Board/Calendar/Home/
  Lists — so views agree on visibility. Selected subtrees keep their real
  `parent_id`; an excluded parent promotes the subtree to a display root
  without rewriting data. Everything stays `scope_mode='all'`, immutable.
- Environment ID is passed per request (bound method argument), not from a
  mutable server-side global — late responses and pending writes stay bound
  to the correct environment. The frontend injects it once in `api.js`.
- Capture safety: `CreateTask`/`QuickCapture` validate the destination inside
  the transaction — out-of-scope list/parent is refused, never silently
  rerouted. Scoped environments without a destination get a clear "choose a
  destination" error instead of an invisible Inbox. `InEnvironmentRevision`
  rejects stale-scope creates. New lists created inside a scoped environment
  auto-join its membership.
- Scope editor in the environment manager: all/selected mode, list checkboxes,
  project roots by task ID (title resolved, invalid IDs rejected), capture
  destination pickers, stale-revision protection. Everything shows as read-only.
- Mutations by task ID (complete/reopen/move/delete/dates/milestone) stay
  shared-engine operations — scope is an organisational view boundary, not a
  permission model. This matches the shared-database design.

### 0.19 completed

- All Svelte accessibility build warnings eliminated: `autofocus` attributes
  replaced by a `use:focus` action (same UX, no anti-pattern), task rows carry
  proper `list`/`listitem` roles for drag-and-drop, scope editor labels
  associated with controls, environment manager Escape closes and returns
  focus to the trigger.
- Release Taskfile repaired: the unquoted `Tagged:` echo that broke YAML
  parsing is now a proper `cmd:` entry — `task release` parses again.
- Known remaining warnings are external-only: Node 22.11 vs Vite's declared
  range (build succeeds), unused `CancellablePromise` imports in generated
  Wails bindings, the dynamic/static chunk notice, and Flatpak debugedit
  DWARF messages.

### 0.20 completed

- Central feature registry (`frontend/src/lib/features.js`): each registered
  feature maps a stable kind to metadata and exactly one component; experience
  shells choose which registered features to surface.
- `experience_sessions` + bounded `experience_session_history` (schema v10),
  mirroring the proven workspace-session machinery: validated payloads,
  revision-checked writes, atomic history pruning, migration backups.
- Backend `Experience`/`SaveExperience` bound methods with revision conflict
  detection; experience payloads carry presentation configuration only — tabs
  and editor state remain workspace-session concerns.
- Existing shell extracted to `frontend/src/shells/Studio.svelte` behind a thin
  `App.svelte` dispatcher; all 31 browser checks pass unchanged, confirming
  zero behavioural difference.
- Test-harness fix: the Vite alias now covers both `./lib/api.js` and
  `../lib/api.js` so generated Wails bindings (external `/wails/runtime.js`
  import) cannot leak into the mock; the board scroll check dispatches a real
  scroll event rather than relying on programmatic `scrollLeft` side effects.

### Still to do after 0.20
- Guided (0.21) and Focus (0.22) shells, the Focus shelf/Explore, onboarding,
  the experience selector and the AssistantHost are specced but not built.
- Experience switching UX is intentionally absent until shells exist; the
  persistence and registry seam is in place and tested.
- New shell-specific messages currently fall back to English outside English;
  translating those labels and an optional labelled activity-rail presentation
  remain accessibility/localisation acceptance work. Existing translated feature
  labels and preferences are retained.
- There is no classic-shell toggle. Schema v7 is intentionally rejected by 0.14;
  prefer forward fixes rather than a binary downgrade. Restoring an older database
  backup would discard later edits and must be a separately confirmed recovery.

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
- 0.15 verification: 58 named backend tests, race tests/vet, four frontend
  state tests and twelve browser checks pass. Frontend/Go builds and Flatpak
  packaging pass. Browser layout checks cover 640/1280/1920px.
- 0.16 verification: 61 top-level backend tests and eleven validation subtests,
  race tests/vet, fourteen frontend tests and twenty-one browser checks pass.
  Browser checks include independent Calendar/Board instances, nested scrolling,
  drafts, close/reopen, pending submissions, failed saves, layout retry, active-only
  restoration, empty-session restart and 640/1280/1920px layouts. Frontend, root
  Go and Flatpak builds pass. Service signatures are unchanged; no new bindings
  are required for 0.16.
- The existing release Taskfile has an unquoted colon in its final echo command,
  which prevents task-runner parsing. This delivery uses the equivalent manual
  Go build and Flatpak builder/bundle commands; repairing the task configuration
  remains outstanding. Flatpak debugedit also warns about Go DWARF line metadata;
  packaging succeeds, but debug-symbol tooling remains a follow-up.
- 0.17 verification: 68 top-level backend tests and eleven validation subtests,
  race checks/vet, fourteen frontend tests and twenty-nine browser checks pass.
  New checks cover environment isolation, scoped pending writes, failed inspector
  saves/persistence/activation, save-as conflicts, rename/delete, previous-layout
  recovery, selected-environment restart, bounded history and the v7 upgrade.
  Frontend, Go and Flatpak builds pass; installed Flatpak metadata confirms 0.17.0.
  Packaging retains the existing debugedit warnings; the release Taskfile issue
  still requires equivalent direct build/package commands.
- 0.18 verification: scope regressions added to the backend suite (consistent
  filtering across all views, subtree promotion, overlap, optimistic scope
  writes, destination enforcement); race checks/vet; fourteen frontend tests;
  thirty-one browser checks including scoped views, scoped capture routing,
  out-of-scope detail rejection and the scope panel. Bindings regenerated.
- 0.19 verification: full suite re-run (backend tests, race, vet, fourteen
  frontend tests, thirty-one browser checks) and a frontend build producing
  zero accessibility warnings. The release Taskfile parses again.
- Backend: `go test ./internal/...`; race/vet: `go test -race ./internal/...`
  and `go vet ./internal/...`.
- Frontend: `cd frontend && npm test && npm run build`.
- Browser regressions: `cd frontend && npm run test:ui`, then open the displayed
  local address. Thirty-one automatic checks publish `window.foundationResults` and an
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
