# Calendar Month-Cell Overflow — Specification

**Target:** v0.25.0 · **Size:** small and contained — explicitly not a calendar redesign

## Problem

Month cells show at most 2 items per day. A day with 5 commitments is
indistinguishable from a day with 2. For an application whose users may not
hold unshown information in mind, invisible items are effectively lost items.
This is the one already-identified usability defect in the calendar.

## Design

### The indicator

When a day has more items than the cell displays, a final line reads:

**+3 more**

- Styled as quiet muted text, same size as event chips, not a button-styled element — it should read as information first, affordance second
- Correct pluralisation per locale (`+1 more` / `+3 more` — plural-category-aware, using the established singular/plural key pattern)
- The displayed count adapts to density: `ui_density=low` shows 1 item + overflow; normal shows 2; high shows 3. The overflow math adapts accordingly

### The interaction

Clicking the indicator opens a **small popover anchored to the cell**, listing
*all* items for that day — tasks, timed events (with times), all-day events —
in the same visual language as the cells.

- Items in the popover are clickable and open the item's detail/editor exactly as clicking the chip in the cell does
- A calm footer link, **"View this day"**, navigates to the day view for that date — for users who want the full context
- The popover dismisses on click-outside or Escape — standard, no modal behaviour, no focus trap
- Keyboard accessible: the indicator is focusable, opens with Enter/Space

**Rejected alternative:** directly navigating to day view. Cheaper, but it
moves the user away from the month context they were oriented in — exactly
the kind of context loss the application exists to prevent. The popover
answers "what else is today?" without going anywhere; "View this day" remains
for those who want to go somewhere.

### Non-goals

- No redesign of the month grid
- No drag-and-drop, no resizing, no new creation paths in the popover
- No changes to week/day/agenda modes — they already show everything

## Implementation shape

- The cap moves from hardcoded `slice(0, 2)` to a density-derived constant
- Popover is a small component local to the calendar month mode; no new global UI infrastructure
- ~4 new i18n keys × 26 locales (overflow plural pair, view-day, close)
- Browser checks: overflow appears at 3+ items with correct count, popover lists all items, item click opens detail, view-day navigates, Escape dismisses
