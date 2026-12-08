# ThoughtCompass evolution plan — v0.8.x series

Status of the spec's recommended phases against the shipped app:

| Spec phase | State |
|---|---|
| 1 – Milestone architecture | **Done (v0.7.0)**: `milestones` table, `tasks.milestone_id`, merge/delete safety, completion-engine separation |
| 1 – Dependency model | Implemented (v0.8.0): multiple prerequisites, full-graph cycle prevention, advisory indicators |
| 1 – Task date model | Implemented (v0.8.0): independent due/start/finish dates and optional times |
| 2 – Kanban | **Done (v0.7.0)**: combined/list/parent boards, custom columns, WIP, capacity limits, derived parent milestones |
| 3 – Calendar | Implemented (v0.9.0): month/week/day/agenda; hierarchy presentation still needs acceptance testing |
| 4 – Gantt | Implemented (v0.10.x): Planned and observed Activity modes; date fallbacks still need acceptance review |
| 5 – Dashboard | Implemented (v0.11.0): independent components with persistent visibility and ordering |
| 6 – Personal workspace | Implemented: text size, density, wallpaper, language and dashboard layout persist |

## Release-hardening backlog (2026-12-08)

The feature sequence through v0.12 is implemented; v0.13 added 20 locales.
Version 0.13.1 is being prepared for the ThoughtCompass identity, not yet published.
The design sections below preserve the original plan and amendments, not proof of acceptance testing.

- Validate the renamed Flatpak visually and confirm existing data in the UI.
- Test the documented backup/restore upgrade from the legacy Flatpak identity.
- Rebuild and verify Flatpak, Debian and AppImage artifacts before publication.
- Validate Windows/macOS packaging on their target platforms.
- Review all translations with native speakers and implement Arabic RTL layout.
- Perform keyboard/accessibility, hierarchy and large-dataset acceptance testing.
  Search results now use native buttons; timeline shapes support Enter/Space,
  focus indicators and accessible names. Timeline selectors expose their selected
  state and hierarchy toggles expose expanded state. Native UI acceptance is pending.
  Remaining compiler warnings include detail breadcrumbs, drag/drop semantics and
  autofocus; the installed Node 22.11 is below Vite's supported 22.12+.
- Review Planned timeline deadline fallbacks; keep planned dates distinct from actual activity.
- Activity records lifecycle/board events; measured focus-session duration is not established.
- Natural-language date parsing remains English-only; ISO dates work in all locales.

## Architecture decisions

### Date model (schema v4)

```
ALTER TABLE tasks ADD COLUMN start_date  TEXT;   -- 'YYYY-MM-DD' or 'YYYY-MM-DD HH:MM'
ALTER TABLE tasks ADD COLUMN finish_date TEXT;   -- same format
```

- `due_date` stays as-is (date or date+time). Planned start/finish are
  *separate columns* — never conflated with due date in storage or UI.
- Times stay embedded in the same string (`'YYYY-MM-DD HH:MM'`), matching
  existing `due_date` — no timezone conversions anywhere (everything is
  naive local). Date-only values never get shifted.
- These fields are optional; a due-date-only task remains first-class.

### Dependencies (schema v4)

```
CREATE TABLE task_deps (
    task_id      INTEGER NOT NULL REFERENCES tasks(id),
    depends_on   INTEGER NOT NULL REFERENCES tasks(id),
    created_at   INTEGER NOT NULL,
    PRIMARY KEY (task_id, depends_on)
);
```

- Finish-to-start only. Multiple prerequisites supported naturally.
- Cycle prevention: insert rejected when `depends_on` is a descendant of
  `task_id` *in the dependency graph* (not the task tree — a separate
  reachability check over task_deps).
- Soft-delete aware: edges ignored when either side is deleted; kept
  rows so restore works.
- Warnings only — a "blocked" indicator in UI, never a hard block.

### Gantt project milestones vs Kanban milestones

Different concepts, different storage: reuse `tasks` — a task flagged
`is_gantt_milestone`? No — simplest honest model: a Gantt milestone is
just a task with a marker. Schema v4:

```
ALTER TABLE tasks ADD COLUMN is_milestone INTEGER NOT NULL DEFAULT 0;
```

Zero extra tables, orthogonal to `milestones` (Kanban workflow columns).

### Calendar / Gantt data

Both views are pure queries over existing task rows:
- Calendar: tasks where due/start/finish overlap the visible period.
- Gantt: one endpoint `Gantt(listID?)` returning tasks with dates +
  dependency edges + derived parent ranges (computed in SQL from
  children's earliest start / latest finish).

### Refinements (approved amendments)

- **Due date never auto-becomes finish date** — the columns stay
  independent; nothing derives `finish_date` from `due_date`. Display
  rule for Calendar/Gantt: a task with only `start_date` is a point on
  its start day; only `finish_date` a point on its finish day; both
  gives a bar; neither shows nothing (task stays list-only).
- **Dependencies never mutate other tasks** — completing a prerequisite
  only clears the blocked indicator; nothing auto-moves, auto-completes
  or reschedules the dependent task. Cycle checks traverse the whole
  dependency graph (DFS reachability), not just direct edges.
- **Naming**: Gantt milestone flag is `tasks.is_gantt_milestone` /
  `IsGanttMilestone` — kept visibly distinct from the Kanban `milestones`
  table. Renamed via migration v5.
- **Dashboard components are presentation-only** — toggling a component
  never enables/disables the feature itself; layout is independent of
  functionality, and the current Home arrangement stays the default for
  existing users.
- **Gantt progress** uses subtask completion % (childCount aggregates)
  as a completeness indicator, not elapsed time — kept visually separate
  from the time axis.
- **Hierarchy respected in Calendar/Gantt** — parents show progress and
  expand/collapse their subtasks; collapsing simplifies the view without
  touching the data.

### External calendar boundary

No sync implemented. Future-proofing = the date columns are ISO-local
text (iCalendar-compatible shape) and nothing in the schema assumes a
provider. An `external_id`/`external_source` column can be added later
without disturbing internals.

### Frontend

- New views: `Calendar` (day/week/month/agenda toggle), `Gantt`
  (day/week/month/quarter scale). Both render the same Task records,
  both open the existing DetailPanel on click.
- Dashboard evolves toward configurable components: a `dashboard_layout`
  setting (JSON array of component ids in order + visibility flags).
  Components: continue-last, capacity, focus, due-today, overdue,
  upcoming, in-progress (new: tasks on is_wip milestone), recent (new),
  quick capture, board overview (new), calendar strip (new).
- Edit mode on Home toggles visibility + up/down ordering; persisted in
  settings. Defaults for new users: current Home layout.

## Migration strategy

- Single migration v4 adds `start_date`, `finish_date`, `is_milestone`,
  `task_deps`. No data rewrite needed (all new optional columns).
- Backups/restores unaffected — `VACUUM INTO` copies everything.

## Development sequence (suggested versions)

- **v0.8.0** — schema v4: date model + deps + is_milestone, backend CRUD
  (`SetStart/SetFinish`, `AddDependency`/`RemoveDependency`,
  `Dependencies(id)`, `BlockedTasks`), DetailPanel date fields +
  dependency editor, tests.
- **v0.9.0** — Calendar view (month + agenda first, day/week next).
- **v0.10.0** — Gantt view.
- **v0.11.0** — Dashboard components + layout configuration (personal
  workspace), in-progress/recent/board/calendar components.
- v0.12.x — polish, translation review, release packaging.

## Risks / open questions

1. **Gantt rendering**: pure DOM/SVG — no dependency needed; bars per
   row. Risk: large hierarchies → cap visible rows, lazy-expand parents.
2. **Dependency UX**: editing needs a picker — propose reusing search
   results as the picker inside DetailPanel.
3. **Parent date derivation**: show "calculated" badge when range comes
   from children; never overwrite user-entered dates silently.
4. **Performance**: all views read-only aggregation queries; indexes on
   due/start/finish dates if needed — defer until measured.
5. **Existing `last_view` restore** already preserves navigation context
   — new views hook into the same mechanism.

## v0.12.x decisions (recorded during polish)

- **Saved filters: cut.** Free-text Search already covers the need and
  saved queries would add UI state without clear cognitive-support
  benefit. Revisit only if users ask.
- **Keyboard workflows**: single-key navigation shipped — h/t/b/c/g/l
  switch views, f focus, / search, Esc backs out; inert while typing.
- **Localised date parsing**: documented limitation — the parser stays
  English-only in v0.12.x (the manual date fields accept ISO dates in
  every language).
- **Translation review**: machine translations kept intentionally
  simple; a native-speaker pass is recommended before a 1.0 label.
