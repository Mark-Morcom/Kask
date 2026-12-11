# ThoughtCompass — Status Report

**Date:** 2026-12-11 · **Current version:** 0.24.1 (installed locally) · **Licence:** Apache-2.0

---

## Executive summary

ThoughtCompass is a local-first, offline desktop application that helps people whose cognitive abilities are affected by neurological conditions or acquired brain injury manage everyday life independently. It supports memory, planning, organisation, task initiation, attention, continuity and goal management — without shame mechanics, gamification, medical claims or cloud services.

Since the last report (0.20.0), the product has shipped **five major releases**: the Guided experience (0.21), a sustained accessibility/consistency hardening programme (0.21.1–0.21.12), active-work tracking (0.22), events alongside tasks (0.23), a cognitive-load-driven removal of the entire tab system (0.24), and a full logic-audit hardening pass (0.24.1).

Status: **ahead of plan.** The three-experiences programme is complete in substance; the product has additionally absorbed two user-driven feature programmes (active-work tracking, events) and a structural simplification (single-tool workspace) that materially improves its fit for the target audience. Nothing pushed or publicly released.

---

## Rolling milestone check

| Milestone | Version | Status |
|---|---|---|
| Experience architecture foundation | 0.20.0 | Shipped |
| Guided experience — interactive dashboard + deterministic assistant | 0.21.0 | Shipped |
| Consistency, accessibility & i18n hardening (12 patch releases) | 0.21.1–0.21.12 | Shipped |
| Active-work tracking — focus sessions + recording columns | 0.22.0 | Shipped |
| Events — time-bound commitments, recurrence, all surfaces | 0.23.0 | Shipped |
| Single-tool workspace — tab system removed | 0.24.0 | Shipped |
| Logic-audit hardening — all findings closed | 0.24.1 | Shipped |

---

## Complete feature inventory

### 1. Task management (the core)
- Hierarchical tasks — tasks can contain subtasks to any depth; hierarchy cycles are impossible (backend-enforced)
- Task properties: title, notes, priority, start/finish dates, planned windows
- Completion with reopen support; completion cascades and lifecycle events are recorded
- Dependencies between tasks with cycle rejection (including transitive cycles)
- Postpone — move a task's dates forward without guilt mechanics

### 2. Kanban boards
- Multiple boards, including sub-boards drilled into in place (navigable with back path)
- Configurable columns; the last column cannot be deleted; deleting a column reassigns its tasks atomically
- **Recording columns** (0.22): a per-column flag "count time in this column as active work" — set at creation or toggled in edit mode; independent of wip semantics; the Done column is excluded by design
- Column movement is recorded as `moved` events, feeding the activity timeline

### 3. Calendar
- Month, week, day and agenda modes
- Tasks rendered by their dates; events mixed in (accent-coloured chips/rows)
- Month cells cap at 2 visible items per day to stay calm
- The calendar remembers mode and cursor position while visiting other tools

### 4. Events (0.23)
- Both kinds: **timed commitments** ("Dentist 14:00–15:00") and **all-day/multi-day events** ("Conference")
- **Basic recurrence**: daily, weekdays, weekly, with optional end date; occurrences expanded read-only per query — no materialised copies
- Events belong to environments, not lists
- Surfaced everywhere: calendar, Home/Guided "Today's events", Focus mode upcoming-commitment chip, activity-timeline day markers
- **Events block time**: the assistant computes committed minutes (all-day events count as fully committed days) and factors them into capacity reasoning
- Backend validation rejects inverted times/spans and impossible recurrence cutoffs (0.24.1)

### 5. Focus mode
- An **app-level mode** (0.21.12), not an overlay or tab: fills everything except the navigation sidebar — being in the mode *is* being in the mode
- Entering any navigation surface releases the mode; Escape and "back to everything" also exit
- Shows the task, its child steps with inline completion, a gentle elapsed-time chip ("since you picked this up"), and upcoming-event awareness
- **Real focus sessions** (0.22): database-backed with 30-second heartbeats; sessions close on exit/switch/completion; abandoned sessions (crash, power loss) clamp at the last heartbeat — no inflated time
- Deleting a task closes its sessions atomically, including descendants (0.24.1)

### 6. Activity timeline (Gantt)
- Three content kinds per task row: lifecycle phases, **active-work envelopes** (time in recording columns), and **focus overlays** (deeper work, de-duplicated against envelopes — overlapping time counts once, attributed as focus)
- Compact effort labels per row: `1h 20m · 44m focused`
- Event day markers on the axis for context
- Planned view renders scheduled windows; inverted dates are now impossible to create (0.24.1)

### 7. Guided experience (0.21)
- A calm, spacious dashboard alternative to the Studio shell — same data, simpler presentation
- **Deterministic assistant**: offline, no AI service — computes today's tasks, events and committed time; capacity-aware; pluralisation-correct across all locales
- Quick capture input; draft persistence across navigation
- Experience switching (Guided ↔ Studio) from the top bar, including out of focus mode

### 8. Studio workspace (0.24 architecture)
- **Single-tool workspace**: one tool visible at a time — no tabs, no tab strip, no close/reopen/reorder machinery
- **Every tool remembers where you were**: calendar cursor/mode, board editing state, scroll positions, unfinished inputs survive visiting other tools
- Reactivating a tool refreshes *data* while preserving *your context* — memory for state, freshness for data
- Restart restores the open tool; drafts are protected by navigation guards
- Editor memory is LRU-evicted rather than capped — the dead-end class of failure is eliminated (0.24.1)

### 9. Organisation
- **Environments** (0.17): named working contexts preserving full state — open tool, selections, scroll — across switches and restarts
- **Organisational scopes** (0.18): shared task database across scopes
- Lists within environments; events scoped to environments

### 10. Data integrity and safety
- Local SQLite, WAL mode; atomic multi-step writes throughout
- Backup and restore: restore stages the candidate, validates and migrates it, takes a safety backup of the live database, swaps atomically, and rolls back on any failure; open focus sessions in restored data are closed cleanly (0.24.1)
- Session payloads are schema-validated, bounded and degraded rather than crashing on corruption
- Unsaved-draft guards on navigation, environment switching and exit
- All confirmations are calm in-app dialogs — no native system popups (0.21.4)

### 11. Error resilience (0.21.6–0.21.10 programme)
- No silent failures: every user action surfaces errors — calm error toasts (danger-tinted sibling of the undo toast), checkboxes revert when writes fail, inline errors in focus-mode child steps
- Board, TaskList, FocusMode, backup and settings error paths all hardened individually

### 12. Internationalisation
- **26 locales, 100% key coverage** — enforced by a regression test that fails the build if any locale drifts
- Pluralisation is grammatically correct, not "(s)" shortcuts — singular/plural variants throughout

### 13. Accessibility and visual quality
- WCAG AA contrast verified numerically for every text/background pair in both themes
- Light and dark themes; shared card language; consistent density system
- Keyboard shortcuts for navigation and primary actions
- Reduced cognitive load as a first-class design constraint — culminating in the 0.24 tab removal

---

## Verification posture

| Layer | Coverage |
|---|---|
| Browser integration suite | 39 end-to-end checks driving a real served frontend — every major flow: capture, completion, failure paths, memory, focus sessions, events, columns |
| Frontend unit tests | 40/40 green — assistant logic, i18n coverage, state stores |
| Go backend tests | green — session lifecycle, event expansion, recurrence edge cases, busy-minute math, interval computation |
| Release verification | every version installed locally and smoke-tested before shipping |

The mock service layer genuinely mutates state (no no-op traps), and failure injection lets the suite prove error surfaces render.

## Engineering statistics

- ~22,200 lines of application code (Go backend + Svelte frontend, excluding dependencies)
- 78 commits on main; 12 database migrations; 26 locale files
- Build: Linux Flatpak, installed locally; AppStream metainfo current through 0.24.1

## Known simplifications (deliberate, documented)

1. Recurring events render per start-day only — multi-day spans don't repeat per occurrence
2. Month cells show at most 2 items/day with no "+N more" counter yet
3. Active-work history begins at 0.22.0 — no retroactive recording-column data
4. Recurrence edits apply to all occurrences — no "this one only" exception editing
5. The focus-mode elapsed chip is wall-clock since pickup (deliberately gentle); the *timeline* is the honest measure

## Risk register

| Risk | Assessment |
|---|---|
| Pre-1.0 data-format evolution | Migrations tested at every release; restore path is defensive |
| Single-platform (Linux/Flatpak) | Acceptable for the current phase; architecture is portable Wails |
| Solo-maintainer velocity | Mitigated by the heavy automated-verification investment — the suite catches regressions reliably (it caught three real bugs during 0.24 development alone) |

## Recommended next steps

1. **Live-in evaluation** — 0.24's single-tool model is the kind of change whose rightness is felt, not verified; gather real-use impressions before further structural work
2. Focus experience as a first-class *experience* (the architecture already declares it) if focus-mode usage proves central
3. "+N more" affordance for dense calendar days
4. Public release preparation when the live-in period concludes — the app is structurally sound, fully translated, and hard to break
