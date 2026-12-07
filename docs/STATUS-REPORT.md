# ThoughtCompass — Status Report

**Date:** 2026-12-08 · **Current version:** 0.10.1 · **Repository:** github.com/Mark-Morcom/ThoughtCompass · **Licence:** Apache-2.0

---

## Executive summary

ThoughtCompass is a local-first, offline desktop application that helps people whose cognitive abilities are affected by neurological conditions or acquired brain injury manage everyday life independently. It supports memory, planning, organisation, task initiation, attention, continuity and goal management — without shame mechanics, gamification, medical claims, or cloud services.

The product has grown from a hierarchical task manager into a multi-view cognitive-support workspace on a single, stable foundation: **one task database, one hierarchy, one completion engine, one date model — several views.** All data stays on the user's device in SQLite. The application ships as a Linux Flatpak and runs localised in five languages.

Status: **on plan.** Nine releases delivered (0.1.0–0.10.1); the current development cycle is tracking a five-stage roadmap agreed with stakeholders. Two stages remain (configurable dashboard, final polish/packaging).

---

## What has been delivered this cycle

| Version | Delivered |
|---|---|
| 0.8.0 | **Date model + dependencies.** Independent planned start/finish dates (a due date is never treated as a planned finish), finish-to-start task dependencies with full-graph cycle prevention, Gantt milestone markers. Dependencies warn; they never block, auto-move or auto-complete anything. |
| 0.9.0 | **Calendar.** Month, week, day and agenda views over the shared date fields; tasks created directly from a day; overdue items remain visible without punitive treatment. |
| 0.10.0 | **Timeline (Gantt).** Hierarchical SVG timeline — collapsible parent rows, windows derived from subtasks (marked as derived, never written back), milestone diamonds, dependency connectors with unmet-dependency warnings, and subtask progress fill kept visually separate from the time axis. No drag-only interactions; all editing stays in the detail panel. |
| 0.10.1 | **Activity timeline.** The same chart surface can now show *observed* work instead of plans. A new event log records task creation, board-column moves, completions and reopens; Activity mode renders each task's real lifecycle as coloured segments (waiting / in progress / done) — no date entry required. History accumulates from installation onward; older tasks fall back to created/completed timestamps. |

### Earlier foundations (already in production)

- Unlimited task hierarchy with cascade-aware completion engine (a parent can't complete while children are open; completing children can complete the parent; reopening propagates correctly).
- Kanban boards with customisable workflow columns and work-in-progress limits as gentle, non-blocking capacity signals.
- Cognitive-support home screen: continue-last, capacity selector, due/upcoming summaries, quick capture, Focus Mode with elapsed time and queue position.
- Undo for complete/delete, one-click postpone, rich notes, gentle prompts and native notifications.
- Accessibility: text scaling, spacious density, reduced motion, keyboard focus states, persistent accordion navigation.
- Five-language UI (English, Spanish, French, German, Afrikaans); bundled Noto Sans for consistent offline typography; offline CSS wallpaper themes; light/dark mode.
- Local backups and restore; pre-migration safety backups are automatic.

---

## Engineering health

- **54 automated tests** covering the completion engine, hierarchy moves, soft-delete/restore, dependencies/cycles, board consistency, WIP limits, calendar, Gantt derivation and the event log — all passing.
- **6 schema migrations**, all additive and versioned; existing users' data is preserved and safety-copied before any upgrade.
- Zero runtime dependencies added this cycle (Gantt is hand-rendered SVG); the app remains fully offline with no network surface.
- Known limitation: natural-language date parsing ("next Wednesday") is English-only; localisation deferred to the polish stage.

---

## What remains

| Version | Scope |
|---|---|
| **0.11.0** | **Configurable dashboard.** Reorderable/togglable Home components (continue, capacity, focus, due, overdue, upcoming, in-progress, recent, quick capture, board overview, calendar strip). Presentation toggles only — hiding a component never disables the underlying feature; the current Home layout remains the default for existing users. |
| **0.12.x** | **Polish & release.** Saved-filter decision, guided empty states, full keyboard workflows, translation review, `.deb`/AppImage packaging, formal release task, GitHub release. |

## Risks and notes

- **Single platform:** shipping artefacts are Linux Flatpak; other packages (`.deb`, AppImage) exist but need rebuilding at release time.
- **Activity history:** observed-work segments only begin accumulating from 0.10.1 installation — the value of Activity mode compounds with use; this is inherent, not a defect.
- **No cloud/multi-device:** by design. If sync is ever requested it would be a separate product decision, not an incremental change.
- **Deliberate scope discipline:** per stakeholder direction, no major features beyond the agreed roadmap are being added this cycle.

---

## Bottom line

ThoughtCompass's core premise — adapt to the person, not the reverse — is now expressed in the architecture itself: the same tasks, dates and dependencies are viewable as lists, boards, a calendar, a planned timeline, or an observed activity record, without duplicating data or penalising the user. The remaining work is dashboard personalisation and polish; no architectural risks are open.
