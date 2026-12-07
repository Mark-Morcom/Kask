# Product & usability audit — v1 (2026-12-05)

Audit of the current implementation against docs/MISSION.md.

## What already works

- **Reliable hierarchy** — unlimited nesting with derived completion; tasks
  keep descriptions, dates, hierarchy (memory support, executive function).
- **Inline capture** — Enter/Escape quick-add inside any context; NL dates
  reduce capture friction.
- **Archive & restore** — completed work never disappears permanently
  (forgiving, memory support).
- **Breadcrumb detail panel** — decent continuity within a session.
- **Calm theming** — restrained palette, dark/light, no gamification.
- **Local backups** — data safety without user effort.

## Gaps against the mission (by audit question)

1. *Executive function* — Dashboard shows lists + due/overdue but offers no
   "what now" guidance. It enumerates; it doesn't help start.
2. *Forgotten context* — Nothing remembers the last task being worked on.
   Reopening ThoughtCompass drops the user on a generic dashboard.
3. *Quick capture* — Capture exists but requires first choosing a list
   (decision before capture). No zero-decision inbox.
4. *Next action* — No concept of "continue", "one next step", or chosen
   focus tasks.
5. *Task breakdown* — Subtasks exist but adding them is one-at-a-time inline;
   no guided, multi-step breakdown flow.
6. *Return to interrupted work* — No persistence of focus/navigation state
   across restarts.
7. *Capacity* — No way to say "today is a slow day". One density fits all.
8. *Information density* — Dashboard/All Tasks can show everything at once;
   no simplified first view.
9. *Unnecessary decisions* — List selection at capture, empty-state choices,
   settings scattered.
10. *Pressure/guilt* — Mostly clean (muted reds, no streaks). Overdue badges
    are the only mild pressure cue; presentation is acceptable.

## Prioritised plan

### Phase 1 — Core support (this iteration)

- **Home screen** replacing Dashboard: "continue where you left off" card
  (last opened task), today's chosen focus tasks, due today, overdue
  (calmly), upcoming (next 7 days), quick-capture box (no list choice →
  Inbox).
- **Focus mode** — single-task view: context, description, steps, complete /
  next / not now / exit. Persists across restarts (`last_focus_task`).
- **Capacity selector** on home — low/normal/high, persisted; low trims
  visible work and pushes focus mode forward; high exposes full dashboard.
- **Inbox list** — auto-created; quick capture lands there, organise later.
- **Continuity tracking** — `last_opened_at` on tasks + `last_view` state.
- **Guided breakdown** — detail-panel "break into steps" multi-line entry →
  ordered subtasks.
- **Settings additions** — text-size scale, optional gentle break reminder
  (in-app only; native notifications documented as platform-limited).

### Phase 2 — Polish

- Adjustable text size applied app-wide; larger hit targets at low density.
- "Focus today" marking from any task (star/flag) feeding the home list.
- Break-reminder cadence options + dismiss/postpone.

### Out of scope / deferred

- Native OS notifications — inconsistent across platforms; in-app gentle
  prompts used instead (documented limitation).
- Any productivity metrics — deliberately excluded.

## Architecture changes required

- `settings` key-value table (migration v2) for capacity, focus-task id,
  view state, text size, reminder prefs.
- `tasks.is_focus` flag + `tasks.last_opened_at` column (migration v2).
- Frontend: new `Home` view (default), `FocusMode` component, breakdown UI;
  backend `SupportService` methods.
