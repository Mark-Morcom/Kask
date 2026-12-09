# Experience Implementation Specification

**Status:** Specification only — no implementation authorised
**Date:** 2026-12-09 · **Baseline:** v0.19.0 (`6a55064`)
**Companion doc:** `docs/EXPERIENCE-ARCHITECTURE.md` (Stage 1 assessment)
**Target milestones:** 0.20 (shell separation), 0.21 (Guided), 0.22 (Focus)

---

## 1. Executive summary

Introduce three user-facing experiences — **Focus**, **Guided** and
**Studio** — as distinct presentation shells over the single existing
`tasks.Service` engine. Experience is a fourth, independent axis
alongside Data / Workspace / Editor-session; switching experience
touches only presentation state.

- **Studio** = today's shell, extracted behind a feature registry —
  zero visible change.
- **Guided** = a working dashboard built from existing components and
  `Home.svelte`'s proven configurable-section mechanism — not a rename.
- **Focus** = the only net-new UI: a calm app shelf + permanent
  Explore catalogue + permanent assistant area.
- Persistence reuses the proven workspace-session machinery via a new
  additive schema v10 table (`experience_sessions`).
- A reserved `AssistantHost` carries deterministic (stage-1) assistance
  today and is the future AI seam — no AI dependencies.

**Three experiences. One ThoughtCompass. One shared application core.**

---

## 2. Confirmed product requirements

| # | Requirement (binding) |
|---|---|
| 2.1 | `active_experience` is a **global** user preference, independent of the active workspace. Workspace ≠ experience, either direction. |
| 2.2 | Each experience persists **independent** config + session state; switching never disturbs workspace, task data, visibility, membership, other experiences' configs or session recovery. |
| 2.3 | Focus = app shelf; add/remove/reorder shortcuts; **no folders**; permanent **Explore** catalogue of all features; permanent assistant area. Hidden ≠ disabled. |
| 2.4 | Guided = a *working* environment with configurable dashboard components; independent of Focus/Studio config; coherent interaction model (not a renamed Home). |
| 2.5 | Studio = existing shell preserved; assistant panel **optional** (show/hide). |
| 2.6 | UI names are exactly **Focus / Guided / Studio**. Never "Simple"/"Advanced" user-facing. |
| 2.7 | No AI services, deps, external APIs or functionality. Stage-1 assistant is deterministic over existing service data. |
| 3.x | Four axes stay independent. No duplicated business logic. Hide ≠ disable. |

---

## 3. Proposed architecture

```
┌──────────────────────────────────────────────────────────────────┐
│ EXPERIENCE SHELLS (frontend presentation only)                    │
│                                                                  │
│ ┌───────────────┐ ┌───────────────┐ ┌──────────────────────────┐  │
│ │    Focus      │ │    Guided     │ │          Studio          │  │
│ │  shelf grid   │ │  dashboard    │ │ activitybar+sidebar+tabs │  │
│ │  + Explore    │ │  + components │ │ + optional assistant col │  │
│ │  + assistant  │ │  + assistance │ │                          │  │
│ └───────┬───────┘ └───────┬───────┘ └───────────┬──────────────┘  │
│         └────────────┬────┴─────────────────────┘                 │
│              FEATURE REGISTRY  →  ASSISTANT HOST                  │
└──────────────────────────────┬────────────────────────────────────┘
                               │
┌──────────────────────────────▼────────────────────────────────────┐
│ EXPERIENCE MANAGER (frontend module + thin service layer)          │
│  active_experience │ shell dispatch │ per-experience state         │
│  switch (drain→save→activate→restore) │ selector │ onboarding      │
└──────────────────────────────┬─────────────────────────────────────┘
                               │
┌──────────────────────────────▼─────────────────────────────────────┐
│ APPLICATION CORE — unchanged                                        │
│ tasks.Service │ workspaces+scope │ workspace_sessions │ settings    │
└─────────────────────────────────────────────────────────────────────┘
```

Two new primitives only: the **feature registry** (the missing
declaration all three shells render) and the **Experience Manager**
(active id + per-experience persisted state + switching).

---

## 4. Component responsibilities

| Component | Path | Responsibility | Reuse / new |
|---|---|---|---|
| Feature registry | `frontend/src/lib/features.js` | Declared table: kind → metadata + component + capabilities | **New** (extracts implicit dispatch) |
| Experience manager (state) | `frontend/src/lib/experience-state.js` | active id, load/save/serialize payload, switch flow, defaults | New (mirrors `editor-state.js`) |
| Experience manager (service) | `internal/tasks/experience.go` | `Experience()`, `ExperienceState(id)`, `SaveExperienceState(...)`, `SetActiveExperience(id)`, recovery | New (mirrors `workspace.go`/`environment.go`) |
| Shell dispatcher | `App.svelte` → thin | mounts Focus/Guided/Studio by active experience | Modify (small) |
| Studio shell | `frontend/src/shells/Studio.svelte` | everything the current App does minus the top-level shell switch | Move of existing code |
| Guided shell | `frontend/src/shells/Guided.svelte` | dashboard + components + assistance + light nav | New (composition) |
| Focus shell | `frontend/src/shells/Focus.svelte` | shelf, Explore, assistant area, feature open/return | New |
| AssistantHost | `frontend/src/lib/AssistantHost.svelte` | reserved slot per shell; renders assistant or hidden | New |
| Assistant (stage 1) | `frontend/src/lib/Assistant.svelte` | deterministic guidance from `Home()` data | New |
| Assistant service | `internal/tasks/assist.go` | `Assistant()` returns deterministic guidance payload | New (thin, local-only) |
| Workspace/session | existing | unchanged | — |
| Task engine | `internal/tasks/*` | unchanged | — |

**Naming note:** internal code uses `experience` + ids `focus`/`guided`/
`studio`; the UI labels come from i18n (`experience.focus` etc.).

---

## 5. Feature registry design

`frontend/src/lib/features.js` — single source of truth, replacing the
implicit `view ===` dispatch and scattered `newEditor('kind')` calls.

```ts
Feature {
  kind:        string        // 'home'|'tasks'|'board'|'calendar'|… (existing editor kinds)
  title:       i18nKey
  description: i18nKey       // one-line, for Explore + onboarding
  icon:        string        // emoji/svg ref (consistent with current glyphs)
  component:   SvelteComponent
  needsListID: boolean       // 'list' kind only
  // capability matrix (data-driven, not per-shell code):
  shelfable:   boolean       // can appear on Focus shelf
  explorable:  boolean       // appears in Explore catalogue
  dashboardable: boolean     // can be a Guided dashboard component
}
```

Registered entries (from existing kinds in `editor-state.js` /
`App.svelte`): home, lists, tasks/all, today, completed, search, board,
calendar, gantt, settings, focus — plus dashboard *component* entries
(cid keys already used by `Home.svelte`: continue, capacity, focus, due,
overdue, upcoming, inProgress, recent, boardStrip, weekStrip, capture).

**Critical rule:** the registry maps one kind → one component. Shells
choose *which* registered features to surface; no per-experience
component forks. Validation enforces `shelfable/explorable/dashboardable`
metadata, never reimplementation.

---

## 6. Experience Manager design

### 6.1 Frontend (`experience-state.js` + a small reactive store)

```ts
type ExperienceId = 'focus' | 'guided' | 'studio'
state = {
  activeId: ExperienceId,            // 'studio' default
  sessions: Record<ExperienceId, {payload, revision}>,
  switching: boolean,
}
api = {
  init(),                            // read active + cached sessions
  switchTo(id),                      // drain → save → activate → restore
  saveCurrent(),                     // serialize shell → revision-checked save
  restore(id),                       // deserialize → hand payload to shell
  onFirstRun(),                      // onboarding when no active_experience
}
```

Mirrors `editor-state.js` + the `activeEnvironment`/`environmentId`
pattern already in `App.svelte`.

### 6.2 Backend (`internal/tasks/experience.go`)

```go
Experience()                                   // → {id, displayName}
SetActiveExperience(id)                        // settings['active_experience']
ExperienceState(id)        → {payload, revision}
SaveExperienceState(id, payload, revision) → newRevision  // validated + revision-checked + history
ExperienceHistory(id)      → [latest 5 snapshots]
RestoreExperienceState(id, historyRevision, revision)
```

Validation: JSON header `{version, format:'focus'|'guided'|'studio'}` +
per-format structural checks + 256 KiB cap — reusing the *exact*
`validateWorkspaceSession`/`validateEditorSession` style.

**Explicitly NOT owned here:** tasks, workspaces, scope, completion
logic — untouched.

### 6.3 Shell dispatch

`App.svelte` shrinks to: restore active experience → mount
`<svelte:component this={SHELLS[activeId]}>`. Each shell receives
`features` registry + `assistantHost` slot + its persisted payload.

---

## 7. Persistence and database design

### Alternatives considered (per spec §G)

| Option | Revision check | History | Validation | Verdict |
|---|---|---|---|---|
| `settings` key/value | No | No | Manual | Rejected — free-form, unversioned, conflicts with spec's "no free-form, unvalidated storage" |
| `workspace_sessions` sentinel rows | Hacky FK semantics | Misuses table | Awkward | Rejected |
| **New `experience_sessions` table** | Yes (proven) | Yes (proven) | Reuse helpers | **Recommended** |

A new table is justified **because the proven machinery is already
written** — `workspace_sessions`/`_history` show the exact validated,
revision-checked, bounded-history behaviour required. Reuse via a new
additive table is *lower risk and cheaper* than bolting versioning onto
`settings`.

### Schema v10 (additive, safety-backup-gated like v7–v9)

```sql
CREATE TABLE experience_sessions (
    experience TEXT PRIMARY KEY,          -- 'focus' | 'guided' | 'studio'
    payload TEXT NOT NULL DEFAULT '',
    revision INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE experience_session_history (
    experience TEXT NOT NULL,
    revision INTEGER NOT NULL,
    payload TEXT NOT NULL,
    updated_at INTEGER NOT NULL,
    PRIMARY KEY(experience,revision)
);
INSERT INTO experience_sessions(experience) VALUES('focus'),('guided'),('studio');
```

`active_experience` → `settings` (parallel to `active_workspace`).

No foreign keys to task data — experience state is intentionally
independent of workspaces/tasks. History rows pruned to latest 5 per
experience, same as `workspace_session_history`.

### Payload shapes (validated)

| Experience | Payload contents |
|---|---|
| `focus` | `{shelf:[featureIds], openFeature?, assistant:{dismissed}, lastOpened}` |
| `guided` | `{layout:[{component,visible,order}], assistant:{dismissed}, lastView}` |
| `studio` | shell-level extras only — tabs/editors already live in the *workspace* session (orthogonal axis) |

### Restore semantics

Each experience's session restores independently. Studio's *tabs*
restore from the active workspace's session (existing mechanism),
because tabs belong to workspace+experience jointly in Studio's model —
documented axis separation. Focus/Guided keep their own payloads.

---

## 8. Focus implementation specification

### 8.1 Shelf
- Grid of large icon tiles (≈96–120px, generous hit area, ~32px gaps),
  centred, calm backdrop. Ordered shelf from payload `shelf` feature ids.
- Default shelf (first run): Tasks, Calendar, Board(Kanban), Home,
  Focus, Search — **defaults only**, user-editable.
- Tile = icon + `title` + click → open feature.
- **Add**: "+" tile opens Explore in "add to shelf" mode; **Remove**:
  long-press/context menu or edit-mode ✕; **Reorder**: edit-mode
  drag (mouse + keyboard move — Svelte-accessible).
- **No folders, no categories, no nesting.**

### 8.2 Explore (permanent, always visible)
- A fixed "Explore" tile at a predictable position (e.g. last, visually
  distinct) opens a flat, searchable catalogue of **all** `explorable`
  features — one line each: icon, name, description.
- A feature removed from the shelf still appears in Explore → **hidden ≠
  disabled** guaranteed by construction.

### 8.3 Assistant area (permanent, predictable)
- A dedicated, always-present card (top of shelf, or fixed bottom strip)
  rendered by `AssistantHost`. Non-modal, non-interrupting; a dismissible
  line, not a notification. e.g. *"Good morning. You have two things
  planned for today — start with the first?"*

### 8.4 Navigation & return
- Opening a feature replaces the shelf with that feature's view +
  a persistent, prominent **← Shelf** back control. No tabs, no
  breadcrumbs, no multi-level nav.
- Feature views are the *same* components (`TaskList`, `Calendar`,
  `Board`…), rendered full-bleed without Studio's chrome.

### 8.5 States
- **First use**: friendly empty shelf → default set + a one-line
  "Tap + to add apps"; assistant greets.
- **Empty shelf allowed** — Explore always remains.
- **Responsive**: column count from width; tiles never shrink below
  usable hit area; single column on narrow.

### 8.6 Persistence
Shelf order + open feature + assistant state → `focus` payload.
Shell serializes on switch/unmount, restores on activate.

---

## 9. Guided implementation specification

### 9.1 Nature — a working environment, not a read-only dashboard
Guided = configurable component grid **with interaction**: each component
is a live working area (complete a task, open detail, add a task,
navigate), not a summary card.

### 9.2 Component registry
Reuses the existing `Home.svelte` `cid` component set as *dashboard
components* (continue, capacity, focus, due, overdue, upcoming,
inProgress, recent, boardStrip, weekStrip, capture) + opens into the
full feature via the registry (e.g. "due" row → open task detail,
"boardStrip" → Board).

`componentEntry = { cid, title, icon, component, dashboardable:true }`

### 9.3 Customisation
- Layout persisted in `guided` payload `{layout:[{cid,visible,order}]}`.
- Edit mode: show/hide checkboxes + reorder — same pattern as Home's
  `dashboard_layout` (already persisted via settings; Guided moves it to
  the experience payload so it's independent of Studio/Focus).
- Independent of Focus shelf and Studio layout — different payload.

### 9.4 Interaction model
- Distinct from Studio: no tabs; components sit on one scrolled
  dashboard; opening a task shows `DetailPanel` inline; opening a
  feature navigates a light single-level stack with a back affordance.
- From `Home.svelte`: reuse section renderers + `dashboard_layout`
  plumbing, but inside a Guided shell with its own nav model —
  **not a rename**: different chrome, single-level nav, assistant
  integrated, Studio's activity bar absent.

### 9.5 Contextual assistance
Assistant card embedded in the dashboard grid (visible by default,
collapsible but present) — deterministic stage-1 content + contextual
hints tied to the visible components (e.g. a stale WIP column →
"some things have been waiting in In Progress").

---

## 10. Studio implementation specification

### 10.1 Minimal-change extraction
`App.svelte`'s current body (activity bar, sidebar, TabStrip,
EditorHost, environment manager, inspector) moves to
`frontend/src/shells/Studio.svelte` **unchanged**; `App.svelte` becomes
the experience dispatcher. Studio keeps all existing behaviour:
tabs, editors, environments, recovery, Ctrl/Cmd+B, tab shortcuts.

### 10.2 Independent selectability
`experience='studio'` → mount `Studio.svelte` exactly as today.
`active_experience` default = `studio`, so existing users see **zero**
change after the v10 migration.

### 10.3 Optional assistant panel
- A right-side collapsible column inside Studio's editor host area
  (the slot already reserved in 0.15), rendered by `AssistantHost`.
- `visible` toggled via a toolbar button + persisted in Studio's
  experience payload (`{assistant:{visible}}`). Hidden = zero
  space cost; shown = fixed-width panel (~260–320px), never squeezes
  below the existing 900px sidebar-overlay rule.

**Nothing else in Studio changes.**

---

## 11. Assistant architecture

### 11.1 Boundary
```
task engine ──► AssistantService.Assistant(envID) ──► AssistantHost ──► shell
              (deterministic, local, read-only)      (slot per shell)
```
Assistant is a **consumer** of `Home()`-derived data — never writes, never
couples into the engine, never blocks app operation on failure.

### 11.2 Stage-1 deterministic guidance (`internal/tasks/assist.go`)
`Assistant(envID)` returns `{greeting, items:[{kind,text,actionRef}]}`:
- greeting from time-of-day
- "N things planned for today" → from `DueToday`/`Upcoming`
- "Last opened" → continuity nudge
- "WIP waiting" → board strip
- "Overdue, want to reschedule?" → Postpone affordance
- feature hints tied to the shell

All local, offline, DB-derived. Failures degrade to an empty card.

### 11.3 Per-shell presentation
- **Focus**: permanent area (always rendered).
- **Guided**: embedded dashboard component (collapsible, present).
- **Studio**: optional right column, toggleable.

### 11.4 Future AI seam
Stage 2 swaps the *implementation* of `Assistant()` behind the same
`{greeting,items}` contract — shells/AssistantHost unchanged. The
reserved host is the architectural seam; **no engine or shell redesign
needed.** AI deps/services are out of scope now.

---

## 12. Onboarding & switching

### 12.1 Onboarding
- `active_experience` absent → first-run selector shows **Focus / Guided /
  Studio** as equal cards (icon + 2-line description, no "easier/harder"
  framing). Selection sets `active_experience` + seeds the default
  payload for that shell.
- Returning users: `active_experience` present → direct restore, **never**
  re-asked.
- Selector reachable later via Settings + an in-shell experience switcher.

### 12.2 Switching — reuse the proven environment-switch flow
```
switchTo(id):
  1. awaitServiceIdle()                     // drain pending ops
  2. serialize + SaveExperienceState(cur)   // revision-checked
       fail → abort; current shell stays open, error shown
  3. SetActiveExperience(id)                // settings write
  4. load target payload → mount shell → restore state
       malformed/failed → restore source shell state
```
Workspace (`active_workspace`), tabs (workspace session), scope, task
data — all untouched. No silent loss; failed save = stay put.

---

## 13. Milestone breakdown

### 0.20 — Experience architecture & shell separation
**Scope:** feature registry; `experience-state.js`; schema v10
(`experience_sessions` + history); `experience.go`; `active_experience`
setting; App→dispatcher + Studio.svelte extraction; selector
(shell + Settings); stage-1 `Assistant()` + `AssistantHost` skeleton.
**Deps:** none. **DB:** v10 additive. **Acceptance:** zero visible change
for existing users; all 31 browser checks pass; experience persists +
switches; assistant slot renders hidden-able Studio panel.

### 0.21 — Guided
**Scope:** `Guided.svelte`; component registry entries; customisable
layout in `guided` payload; assistant card; light nav; reuse of Home
section renderers. **Deps:** 0.20. **Acceptance:** working dashboard;
config independent of other experiences; restore on switch; tests pass.

### 0.22 — Focus
**Scope:** `Focus.svelte`; shelf + Explore + add/remove/reorder;
permanent assistant; light nav; onboarding polish. **Deps:** 0.20,
0.21. **Acceptance:** shelf + Explore + assistant functional; state
persists; first-use/empty states correct.

**Milestone boundaries validated** — seam-first keeps risk isolated;
do not merge milestones.

---

## 14. Acceptance criteria (per milestone)

**0.20**
- [ ] `features.js` registry is the single source; Studio mounts via it.
- [ ] `experience_sessions` + history + `active_experience` in place.
- [ ] `switchTo` drains pending ops, saves with revision check, restores.
- [ ] Existing 31 browser checks unchanged & green.
- [ ] Studio assistant column hides/shows + persists.

**0.21**
- [ ] Guided dashboard renders configurable components; edits persist.
- [ ] Guided config independent of Focus/Studio.
- [ ] Components are interactive (complete/open/detail), not read-only.
- [ ] Switching to/from Guided restores its state.

**0.22**
- [ ] Shelf add/remove/reorder works; Explore lists all explorable
  features; removed icons remain discoverable.
- [ ] Assistant area always visible in Focus; deterministic content.
- [ ] Onboarding presents three equal choices; returning users not
  re-prompted.

**Cross-cutting**
- [ ] Workspace/scope/task data untouched by any experience switch.
- [ ] No duplicated task logic; same `tasks.Service` for all shells.
- [ ] Failed saves abort switching safely.

---

## 15. Testing strategy

- **Backend:** v10 migration test (from v9, preserving data);
  `experience_sessions` CRUD, revision-check, history, validation,
  missing/invalid experience id; `Assistant()` deterministic outputs.
- **Frontend unit:** `experience-state` serialize/validate/migrate;
  `features` registry integrity (each kind maps to a component).
- **Browser checks (extend existing 29→31→ ~37):**
  - switch Studio→Guided→Focus→Studio restores each state's last shell
  - Focus shelf remove→Explore still exposes feature
  - Focus capture/assistant renders; reorder persists
  - Guided layout edit persists across switch
  - failed `SaveExperienceState` keeps source shell open
  - onboarding shows once, then never again
- **No regression gates:** the existing 31 checks must remain green
  untouched — this is the primary proof Studio extraction preserved
  behaviour.

---

## 16. Migration & rollback

- v10 additive (2 tables + 3 seed rows + settings key). Pre-migration
  safety backup required — same as v7/v8/v9.
- Upgrade default `active_experience='studio'` → existing users see no
  change; onboarding shown only when key absent (fresh installs).
- Rollback: older binaries reject v10 schema (same as before — do not
  downgrade). No task tables touched; no data moved.
- Recovery: `RestoreExperienceState` + latest-5 history for a corrupted
  experience payload; does not touch workspace sessions.

---

## 17. Performance considerations

- Only the **active shell** mounts (like active-only editor mounting) —
  no three-shell tax. Feature views are lazy via the registry.
- `Assistant()` is one DB-light read, cached per shell refresh.
- Experience state payloads are small (<256 KiB cap); writes coalesced
  like sessions — switching is cheap.
- No new dependencies, no framework, no background work.

---

## 18. Risks & mitigations

| Risk | Mitigation |
|---|---|
| `App.svelte` extraction regresses Studio | Biggest risk — land in 0.20 alone; 31 checks as the guardrail; pure move, no logic edits |
| Experience/workspace confusion in UI | Visually distinct controls; workspace selector stays put; experience switcher clearly labelled |
| Guided becomes "just Home" | Enforce a *different nav model + chrome* — spec forbids a rename; spec'd component registry + light nav prevent it |
| Assistant becomes noise/pressure | Deterministic, dismissible, user-controlled (precedent: `prompts_enabled`); never a notification |
| Payload format drift across shells | Shared versioned payload wrapper + per-format validation |
| Session-x-experience semantics confusion | Doc + tests: tabs live in workspace session; experience state is presentation config only |
| Auto-switching creep | Spec forbids; only explicit user action / onboarding |

---

## 19. Outstanding decisions for the product owner

1. **Default Focus shelf contents** — propose {Tasks, Calendar, Board,
   Home, Focus, Search} — confirm the default set.
2. **Studio assistant default** — hidden by default, or visible until
   user hides? Recommend *hidden by default* (least surprise).
3. **Guided default layout** — confirm the default component set/order.
4. **i18n labels** — confirm copy for Focus/Guided/Studio onboarding
   descriptions (25 locales; English fallback for new keys initially).
5. **Experience switcher placement** — in-shell (header) + Settings; is a
   global header control acceptable alongside the environment selector,
   or should it live only in Settings + a shell menu?
6. **Focus tile style** — emoji/icons consistent with current UI or a
   custom icon set (new asset work)?

---

## 20. Final implementation recommendation

**Proceed with 0.20 → 0.21 → 0.22 as specified.** The seam-first
approach (0.20) is the correct risk posture: it proves the feature
registry + shell extraction + persistence with **zero visible change**,
guarded by the existing test suite — before the two new shells land.

The design is deliberately conservative:

- Reuse the workspace-session pattern for experience state (proven,
  tested) instead of inventing a new store.
- Reuse `Home.svelte`'s component mechanism for Guided instead of a new
  dashboard framework.
- Reuse all existing view components via one registry instead of
  per-experience forks.
- One reserved `AssistantHost` for deterministic help now and AI later —
  one seam, not a parallel system.

**Deliberately excluded:** AI (stage 2), folders in Focus, per-workspace
experiences, split editors, separate databases, auto-switching, any task-
data model change.

Three experiences. One ThoughtCompass. One shared application core.
