# Kanban & milestone architecture

## Design decisions

**Milestone ≠ completion.** `tasks.milestone_id` points at a `milestones`
row (name, order, `is_done`, `is_wip` flags). Completion remains owned by
the existing engine: dragging a card into a Done column calls
`completeTx` (open children still block the move), and reopening a task —
whether from the board, the list, or the archive — moves it back to the
first column. Custom columns never bypass or corrupt parent-child
completion.

**Boards are scopes, not data.** One endpoint, `Board(listID, parentID)`:
- combined board: root tasks across all lists
- list board: root tasks of one list
- parent board: direct children of one task

Cards include completed tasks so the Done column shows real state; the
archive view is unchanged.

**WIP limits are suggestions.** `is_wip` marks the column the limit
applies to (default: In Progress; flag migrates to the merge target when
that column is deleted). Limits live in settings per capacity level
(`wip_low` / `wip_normal` / `wip_high`); exceeding one shows a dismissible
"move anyway" confirmation — never a block.

**Milestones are user data.** Default columns (To Do / In Progress /
Done, fixed IDs 1–3) are seeded by migration v3 and backfilled from
`completed_at`. Renaming is expected; deleting a column merges its tasks
into the first remaining column and the last column cannot be deleted.

## Deferred from the spec

- Next-task suggestion engine (capacity + WIP + due dates) — Phase 5/6,
  Home already surfaces focus picks and gentle prompts.
- Stopping notes — the description field already serves this.
