# ThoughtCompass — Status Report

**Date:** 2026-12-10 · **Current version:** 0.20.0 (installed locally) · **Licence:** Apache-2.0

---

## Executive summary

ThoughtCompass is a local-first, offline desktop application that helps people whose cognitive abilities are affected by neurological conditions or acquired brain injury manage everyday life independently. It supports memory, planning, organisation, task initiation, attention, continuity and goal management — without shame mechanics, gamification, medical claims or cloud services.

The product has completed its **workspace-evolution programme** (0.14–0.19) and begun the **three-experiences programme** (0.20–0.22): Focus, Guided and Studio — three presentation models over one shared application core, per `docs/EXPERIENCE-IMPLEMENTATION-SPEC.md` and the approved product handover.

Status: **on plan.** 0.20 (experience architecture foundation) delivered and verified with zero visible change. 0.21 (Guided) is next; 0.22 (Focus) follows. Nothing pushed or publicly released.

---

## Rolling milestone check

| Milestone | Status | Scope |
|---|---|---|
| 0.14 Foundations | ✅ Implemented and verified | Required migration backups, staged restore/migration, schema compatibility checks, task-ID navigation, refresh without view destruction |
| 0.15 Shell | ✅ Implemented and verified | Activity bar, contextual/collapsible sidebar, editor host, one group, default Everything workspace |
| 0.16 Tabs | ✅ Implemented and verified | Independent instances, ordering/close/reopen, per-editor context and draft restoration, active-only mounting, save boundaries |
| 0.17 Named environments | ✅ Implemented and verified | Create/rename/delete environments, scoped sessions, safe switching, recovery history, save-as |
| 0.18 Organisational scope | ✅ Implemented and verified | Overlapping list/subtree references, consistent scoped queries, safe capture destinations |
| 0.19 Acceptance & polish | ✅ Implemented and verified | Zero a11y build warnings, release Taskfile repair, Escape/focus recovery |
| 0.20 Experience foundation | ✅ Implemented and verified | Central feature registry, `experience_sessions` persistence (schema v10), Studio extracted behind a thin dispatcher — **all 31 browser checks green, no visible change** |
| 0.21 Guided | 🔄 In progress | Guided shell, customisable dashboard components (layout in `guided` experience payload), deterministic assistant card, light single-level nav, experience switcher |
| 0.22 Focus | ⬜ Specced, not started | App shelf + Explore catalogue + permanent assistant, add/remove/reorder shortcuts, onboarding |

---

## What 0.20 delivered (this cycle)

- **Feature registry** (`frontend/src/lib/features.js`): every feature kind maps to exactly one component; shells choose what to surface. No per-experience forks.
- **Experience persistence** (schema v10): `experience_sessions` + bounded `experience_session_history`, mirroring the proven workspace-session machinery — validated payloads, revision-checked writes, atomic pruning. Presentation config only; tabs/editor state remain workspace-session concerns.
- **Studio extraction**: the entire existing shell moved to `shells/Studio.svelte` behind a thin `App.svelte` dispatcher. Behaviour verified identical.
- **Docs**: `EXPERIENCE-ARCHITECTURE.md` and `EXPERIENCE-IMPLEMENTATION-SPEC.md` — full technical plan for the three-experience programme.

## Verification (0.20)

- `go test ./internal/...` — pass · `go test -race` — pass · `go vet` — clean
- Frontend unit tests — 17/17 pass · `npm run build` — clean
- Browser suite — **31/31 checks, zero failures**
- Flatpak built and installed locally — `flatpak info` reports **0.20.0**

## Product decisions confirmed by handover

- Experience names: **Focus / Guided / Studio** (never Simple/Advanced user-facing).
- Experience is a **global preference**, independent of workspace; switching must not touch workspace, task data, tabs or other experiences' state.
- Guided default layout: **Today · Upcoming · Projects · Assistant** — customisable thereafter.
- Studio assistant panel **hidden by default**, toggleable.
- Focus defaults: Tasks, Notes, Calendar, Reminders, Projects, Explore always visible.
- Assistant: deterministic stage-1 (existing app data); AI is a future seam, never a dependency.

## Engineering health

- 9 schema migrations, all additive and versioned; pre-migration safety backups automatic.
- Zero new runtime dependencies; fully offline, no network surface.
- Honest remaining warnings (external only): Node 22.11 vs Vite's declared range (build succeeds), unused `CancellablePromise` imports in generated bindings, Flatpak `debugedit` DWARF messages.

## Risks and notes

- **Native desktop/WebKit acceptance** still outstanding — browser suite is a harness, not a substitute.
- **Localisation debt:** new experience/shell labels fall back to English outside English; translation pass remains acceptance work.
- **Windows/macOS validation** pending; shipping artefacts are Linux Flatpak only.
- **Deliberately deferred:** Focus/Guided shells (in progress), onboarding, visible editor splitting, AI assistance.

## Bottom line

The architecture now expresses the product premise — *adapt to the person, not the reverse* — at the presentation layer: one shared engine, one database, three forthcoming experiences. The riskiest step (extracting Studio without breaking it) is done and proven; remaining work is additive.
