# Experience Architecture Assessment

**Status:** Investigation only — no implementation authorised
**Date:** 2026-12-09 · **Baseline:** v0.19.0 (`6a55064`)
**Scope:** Feasibility of Simple / Guided / Advanced experience modes over the existing application.

---

## 1. Existing architecture assessment

### 1.1 What exists today

**Backend (`internal/tasks`, `internal/db`, `app.go`)**

- One `tasks.Service` — the single task/completion/hierarchy engine.
- One SQLite database (schema v9): `tasks`, `lists`, `milestones`,
  `task_deps`, `task_events`, `settings`, `workspaces`,
  `workspace_sessions`, `workspace_session_history`, `workspace_lists`,
  `workspace_roots`.
- `workspaces` = **organisational environments** (Everything + named).
  They own *session and scope*, never task ownership. Scope mode +
  `workspace_lists`/`workspace_roots` + capture destination live here.
- `workspace_sessions` = revision-checked, versioned JSON payload per
  environment. `workspace_session_history` = last-5 recovery snapshots.
- `settings` = free-form key/value store already used for preferences
  (`capacity`, `focus_task_id`, `dashboard_layout`, `prompts_enabled`,
  `active_workspace`, theme, etc.).
- Environment identity is passed **per request** (bound-method `envID`
  argument) — no mutable server-side global state.

**Frontend (`frontend/src`)**

- `App.svelte` — the current shell: activity bar, contextual sidebar,
  `TabStrip`, `EditorHost`, environment manager, inspector.
- `editor-state.js` — editor descriptors `{id, kind, listID, mode,
  context}`, session v2 serialization, close/reopen/order.
- `service-lifecycle.js` — pending-operation tracking (`trackService`,
  `awaitServiceIdle`) that gates navigation and environment switching.
- `EditorHost.svelte` — mounts the *active* editor only, keyed by id;
  inactive editors persist in session descriptors.
- View dispatch lives in `App.svelte` (`{:else if view === 'board'}` …)
  mapping `editor.kind` → component.
- `api.js` — wraps generated bindings, injects `envID` into every
  scoped call from `globalThis.__tcEnv`.
- `Home.svelte` — **already a configurable dashboard**: `dashboard_layout`
  setting, cid-keyed sections (continue, capacity, focus, due, overdue,
  upcoming, inProgress, recent, boardStrip, weekStrip, capture), plus
  `prompts_enabled` gentle prompts.
- Full component library: `TaskList`, `Board`, `Calendar`, `Gantt`,
  `DetailPanel`, `FocusMode`, `EnvironmentControls`, `Sidebar`,
  `ActivityBar`, `TabStrip`.

### 1.2 The key observation

The application already separates three concerns:

| Concern | Where it lives |
|---|---|
| Task data & rules | `tasks.Service` + SQLite — backend |
| What work is visible | `workspaces` + scope — organisational |
| How the user interacts | `App.svelte` + editor-state — presentation |

The proposed **Experience Mode** is a *fourth axis at the presentation
layer*. It is orthogonal to workspace/scope in exactly the way the spec
requires ("Experience: Simple / Workspace: Personal").

**Nothing in the current architecture requires experiences to touch task
data, completion rules, or business logic.**

---

## 2. Feasibility assessment

**Verdict: highly feasible.** The existing architecture is unusually well
positioned for this, because it already demonstrates the *same pattern*
the request needs:

- A **workspace** is "same data, different organisational scope."
- An **experience** is "same data, different presentation shell."

The codebase just shipped a working precedent for "multiple independent,
persisted, restorable configurations on top of a shared core" — the
environment/session system (schema v7–v9). Experience persistence can
reuse the same proven machinery (validated JSON payload, revision-checked
ordered writes, bounded history).

**Confidence by area:**

| Area | Confidence | Reason |
|---|---|---|
| Advanced as selectable experience | High | Current shell; needs only a selector + state slot |
| Guided shell | High | `Home.svelte` is already a configurable dashboard; Guided = wrap it + assistant |
| Simple shell | Medium-high | New shell UI needed, but reuses *all* existing components via the same view-dispatch |
| Independent state per experience | High | Same persistence pattern as workspace sessions |
| Feature accessibility | High | Need a feature registry — currently implicit in App's `view ===` dispatch |
| Assistant area | High (stage 1) | `Home()` data already supplies every stage-1 guidance input |
| Future AI compatibility | High | Assistant as a reserved host slot; no coupling to task engine |

**No rewrites needed.** The only genuinely new UI surface is the Simple
shelf itself; Guided is a configuration of an existing component.

---

## 3. Recommended architecture

### 3.1 Layered view

```
┌─────────────────────────────────────────────────────────────┐
│ EXPERIENCE SHELLS (presentation only)                        │
│                                                             │
│  ┌──────────┐   ┌──────────┐   ┌──────────────────────────┐ │
│  │  Simple  │   │  Guided  │   │        Advanced          │ │
│  │  shelf   │   │ dashboard│   │  activity bar + sidebar  │ │
│  │  +asst.  │   │ +asst.   │   │  + tabs + editor host    │ │
│  └────┬─────┘   └────┬─────┘   └──────────┬───────────────┘ │
└───────┼──────────────┼────────────────────┼─────────────────┘
        │              │                    │
┌───────▼──────────────▼────────────────────▼─────────────────┐
│ EXPERIENCE MANAGER  (frontend state module + thin backend)   │
│  - active experience      - per-experience persisted state   │
│  - switching & restore    - shelf/dashboard config           │
│  - onboarding & selector  - feature registry                 │
│  - assistant surface host (stage 1 local; stage 2 AI-ready)  │
└───────────────────────────────┬─────────────────────────────┘
                                │
┌───────────────────────────────▼─────────────────────────────┐
│ APPLICATION CORE (unchanged)                                 │
│  tasks.Service │ workspaces + scope │ sessions │ settings    │
│  one shared SQLite database │ one completion engine          │
└─────────────────────────────────────────────────────────────┘
```

### 3.2 The critical distinction — four independent axes

```
Data       ─► tasks, lists, milestones, deps     (shared, single engine)
Workspace  ─► what is VISIBLE                    (per environment, scoped)
Experience ─► HOW the user interacts             (per experience, persisted)
Editor     ─► WHERE in the current shell         (per tab/instance)
```

Experience switching mutates **only the third axis**. Active workspace,
tabs belonging to that workspace's session, scope and all task data are
untouched — the spec's requirement falls out naturally.

### 3.3 Feature registry — the missing primitive

Today, view dispatch is implicit in `App.svelte`'s `{:else if view ===
'board'}` chain plus scattered `newEditor('home'|'board'|...)` calls.

**Introduce `frontend/src/lib/features.js`** — a single registry:

```js
export const FEATURES = {
  home:      { title:'nav.home',      icon:'🏠', component: Home },
  tasks:     { title:'nav.lists',     icon:'☑', component: TaskList },
  board:     { title:'nav.board',     icon:'▦', component: Board },
  calendar:  { title:'nav.calendar',  icon:'📅', component: Calendar },
  timeline:  { title:'nav.timeline',  icon:'↔', component: Gantt },
  search:    { title:'nav.search',    icon:'🔎', component: Search },
  focus:     { title:'nav.focus',     icon:'◉', component: FocusMode },
  settings:  { title:'nav.settings',  icon:'⚙', component: Settings },
  // … every existing kind
}
```

All three shells render **the same registry**, filtered differently:

- **Simple** — shelf shows a configurable *subset* (shortcuts). "All
  features" remains reachable via a predictable "See everything" entry.
- **Guided** — features surface as dashboard components + nav.
- **Advanced** — registry feeds the existing activity bar.

This is exactly how the existing `activityFor()` / editor-kind mapping
works, lifted to a declared table — **reuse, not reinvention.**

### 3.4 Experience Manager

A frontend state module (`experience-state.js`) + thin backend
persistence — directly parallel to `editor-state.js` / `workspace.go`:

| Responsibility | Mechanism |
|---|---|
| Active experience | `settings` key `active_experience` (`simple`/`guided`/`advanced`) |
| Per-experience state | `experience_sessions` table (see §6) — same shape as `workspace_sessions` |
| Shelf config (Simple) | inside the simple-experience session payload — ordered `feature` ids |
| Dashboard config (Guided) | inside the guided-experience session payload — component layout |
| Switching | same drain-pending → save → activate → restore flow as environments |
| Onboarding | first-run selector when no `active_experience` set |
| Selector UI | in-shell control + Settings section |

The Experience Manager **owns zero task data and zero business logic** —
it serialises presentation state and hands it back on restore.

### 3.5 Assistant area — architectural slot, not a feature

Introduce a **reserved `AssistantHost`** in each shell (like the
already-reserved right-panel slot noted in 0.15):

- **Stage 1 (now):** a `Assistant.svelte` component driven purely by
  existing `tasks.Home()` data (dueToday, upcoming, lastOpened, focus) —
  deterministic, local, offline. "You have two things planned…"
- **Stage 2 (future):** the host renders whatever an `AssistantService`
  interface returns; swapping in an AI backend changes only the service
  impl — *no coupling into task engine or shells.*

---

## 4. Existing components to preserve

Preserve **unchanged** (reuse as-is or via the registry):

- `tasks.Service` + entire backend engine
- Schema v7–v9 tables (workspaces, sessions, scope)
- `TaskList`, `Board`, `Calendar`, `Gantt`, `DetailPanel`, `FocusMode`,
  `Sidebar`, `ActivityBar`, `TabStrip`, `EditorHost`
- `editor-state.js` session v2 serialization
- `service-lifecycle.js` pending-operation gating
- `api.js` envID injection pattern
- `Home.svelte` configurable dashboard (Guided foundation)
- Environment system (organisational workspaces — orthogonal axis)
- Restore/migration safety machinery from 0.14

Minimal-change components: `App.svelte` becomes the **Advanced shell**
component (rename mentally, not structurally); `Home.svelte` gains a
Guided wrapper but its core is already correct.

---

## 5. Required architectural changes

| # | Change | Why | Size |
|---|---|---|---|
| 1 | **Feature registry** (`features.js`) | One declared table all shells render — replaces implicit dispatch | S |
| 2 | **Extract Advanced shell** from `App.svelte` into `shells/Advanced.svelte`; `App.svelte` becomes a thin `experience` switch | Each experience owns its chrome | M |
| 3 | **`experience_sessions` persistence** (see §6) | Per-experience state, restore, history | S |
| 4 | **`active_experience` setting + selector** (shell control + Settings) | Two access points required | S |
| 5 | **Simple shell** — shelf grid + reduced nav + assistant area | New UI surface, reuses all components | M |
| 6 | **Guided shell** — wraps `Home` dashboard + assistant area + light nav | Mostly composition | M |
| 7 | **`AssistantHost` slot + stage-1 `Assistant.svelte`** | Reserved surface now, AI-ready later | S |
| 8 | **Onboarding first-run selector** | Equal, non-patronising choice | S |
| 9 | `sessionRevision`/`payload` validation reuse | Extract shared validate/write helpers in `workspace.go` for the new table | S |

**Explicitly not changed:** task engine, scope, workspaces, migrations
v7–v9, any existing component internals, any data model beyond §6.

---

## 6. Data & persistence implications

### Option A (recommended) — one new table, mirroring workspace sessions

```sql
CREATE TABLE experience_sessions (
    experience TEXT PRIMARY KEY,         -- 'simple' | 'guided' | 'advanced'
    payload TEXT NOT NULL,
    revision INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE experience_session_history (
    experience TEXT, revision INTEGER, payload TEXT, updated_at INTEGER,
    PRIMARY KEY(experience,revision)
);
```

- Reuses the *exact* proven pattern of `workspace_sessions` (validated
  payload, revision-checked ordered writes, bounded history).
- `active_experience` lives in `settings` — parallel to `active_workspace`.
- **Why a table and not `settings` keys:** settings values are
  revision-free singletons; experience state needs optimistic writes +
  history like sessions already have. The marginal schema cost is tiny
  (v10), and the code path is already written and tested.

### What each payload holds

| Experience | Serialized state |
|---|---|
| Simple | shelf item order (feature ids), last-opened feature, assistant dismissed state |
| Guided | dashboard component layout, last view, assistant state |
| Advanced | already covered — workspace session v2 handles tabs/editors; experience slot holds shell-level prefs only |

**Orthogonality preserved:** workspace session (`workspace_sessions`)
keeps tabs/layout *within* Advanced. Experience session holds *which
shell + that shell's presentation config*. A user can switch
Simple→Advanced→Simple and get their Advanced tabs back from the
workspace session while their Simple shelf is intact in the experience
slot.

### Migration cost

Schema v10: additive, two tables, seeded three rows. Same safety-backup
requirement. No data moved, no task tables touched.

---

## 7. Risks and potential conflicts

| Risk | Level | Mitigation |
|---|---|---|
| `App.svelte` is large; extracting the Advanced shell could regress navigation/switching | Medium | Do it as a pure move behind one registry + a `ExperienceSwitch` boundary; 31 existing browser checks catch regressions |
| Implicit view-kind list diverges across shells | Low | Single `features.js` registry — one source of truth |
| Switch UX confusion (experience vs workspace conflated in UI) | Medium | They are *visually distinct axes*: workspace = header selector (existing), experience = a separate, labelled selector + Settings entry |
| Session payload format fragmentation (three shells, three shapes) | Low | Same versioned-payload wrapper; `format` field per payload like session v2 |
| Assistant becomes pressure/notification spam | Medium (product) | Stage-1 deterministic rules, user-controlled (`prompts_enabled` precedent), never interrupts — spec constraint honoured by design |
| Scope-x-experience edge cases (Simple shelf pointing at scoped feature) | Low | Features ≠ data; scoped visibility is enforced at the service boundary already — a Simple shortcut to 'board' just shows the scoped board |
| Over-eager "adaptation" (auto-switching) | Low (product) | Spec forbids silent switching; recommendation engine is a *suggestion only*, explicit consent required |
| Upgrade path for existing users | Low | Default `active_experience='advanced'` → existing behaviour unchanged on v10 upgrade |

**Migration conflict:** none — v10 is additive; v7–v9 semantics untouched.

---

## 8. Recommended implementation sequence

Following the same shippable-milestone pattern as 0.14–0.19:

| Milestone | Deliverable | Why this order |
|---|---|---|
| **0.20 — Feature registry + Advanced extraction** | `features.js`, `App.svelte` → thin switch + `Advanced.svelte`, `active_experience` setting default `advanced`, experience selector (shell + Settings) | Zero visible change for users; proves the seam; all 31 browser checks still pass. **The riskiest refactor lands alone.** |
| **0.21 — Experience persistence + Guided** | schema v10 `experience_sessions`, save/restore per experience; Guided shell = `Home` dashboard + assistant area + light nav | Guided is 80% composition of existing pieces — cheapest real win; exercises the new persistence for real |
| **0.22 — Simple + assistant** | Simple shelf (add/remove/reorder, no folders), reduced nav, stage-1 `Assistant.svelte` over `Home()` data, onboarding selector | Simple needs the most new UI — last, once the seam and assistant slot are proven |

Each milestone: tests first, full suite, Flatpak, commit, install.
Split editors and AI stay out.

---

## 9. Outstanding decisions for the product owner

1. **Should experience be per-workspace or global?** — Recommendation: *global*
   (one experience at a time app-wide, matching "Experience: Simple /
   Workspace: Personal"). Per-workspace adds a 3rd axis users must track.
2. **Does the assistant live in Advanced too?** — Spec shows it for
   Simple/Guided. Recommend an *optional* assistant panel in Advanced
   (off by default), not a separate control philosophy.
3. **Simple shelf — is 'See everything' allowed, and what does it open?**
   Recommend: one predictable entry opening a simple list of all
   features — honouring "a hidden feature stays accessible" without
   folders.
4. **Recommendations engine (stage 2)** — should the app *notice*
   underused features and suggest an experience? Future; suggestion-only.
5. **Naming in UI** — "Simple/Guided/Advanced" are internal names;
   consider warmer labels ("Focus / Flow / Power") for the actual
   onboarding so Advanced doesn't read as "the hard one."
6. **Guided dashboard component set** — the spec's list vs. existing
   Home components; likely superset — owner to confirm defaults.

---

## 10. Recommendation

**Proceed — this is feasible and low-risk, and the architecture is
already most of the way there.**

The single most important finding: **ThoughtCompass already runs the
pattern this feature needs.** Organisational environments are "same
data, different scope" with persisted, restorable, revision-checked
state — experience modes are the same idea one layer up, at presentation.

Three pragmatic conclusions:

1. **Build the seam first (0.20).** Extract the feature registry and the
   Advanced shell *with zero behaviour change*. If the existing 31
   browser checks still pass, the architecture is proven; if not, the
   refactor is caught cheaply.

2. **Guided is nearly free (0.21).** `Home.svelte` is already a
   configurable dashboard with gentle prompts. Ship it + the
   persistence table before building the most novel UI.

3. **Simple is genuinely new UI, not new logic (0.22).** Its shelf is
   the only net-new component surface; every shortcut reuses an existing
   view through the registry.

**Do not build:** AI (stage 2), split editors, separate databases,
per-workspace experiences, folders in Simple, auto-switching. All are
either explicitly deferred by spec or violate the shared-core constraint.

The assessment's core claim stands: *three experiences over one engine —
achieved by presentation-layer variation only, not by three applications.*
