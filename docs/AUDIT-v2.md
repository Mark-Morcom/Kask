# Technical audit — v2 (post-0.21)

Audit of the application **as it stands** at v0.21.0: where to strengthen,
optimise and improve existing features. No new feature scope — polish only.

Verification baseline at time of audit:

- `go test`, `go test -race`, `go vet` — green
- Frontend unit tests — 17/17
- Browser suite — 33/33
- Production build — clean, no warnings

---

## Fixed in this pass

1. **Guided detail-panel data loss** — `openDetail`/`closeDetail` in Guided did
   not consult `inspector.prepareToLeave()`, so closing the panel or jumping
   to another task silently discarded unsaved edits. Studio guarded this;
   Guided now uses the same guard, and the board drill-down path closes the
   panel through the guard too.
2. **Guided had no keyboard backing-out** — Escape now unwinds innermost-first:
   focus mode → detail panel → layout editor → feature stack frame, matching
   Studio's behaviour.
3. **Stale-revision race on experience switch** (pre-release) — switching
   experiences could fail with a spurious revision conflict; the final
   presentation save is now serialised through the queue.
4. **Test-harness cross-contamination** (pre-release) — iframes shared
   `sessionStorage` with the main window, so two shells wrote the same session
   record. Mock storage is now namespaced per iframe and fully reset per run.

---

## Consistency pass additions (0.21.5)

Fixed: Guided feature frames dropped all component state on remount —
unfinished board-column edits, calendar position, expanded rows. Frame state
is now keyed (`kind:listID:parentID`), persisted in the experience payload
under a bounded validated `frames` object, and pruned to the open stack.
Fixed: a failed `Home()` load left Guided permanently busy; it now degrades
to a retryable banner like Studio's session error. Fixed: the last hardcoded
English strings (capacity radiogroup labels, breakdown placeholder).

Known remaining gaps, deferred to per-feature passes:
- Guided frames don't use EditorHost, so nested scroll positions aren't
  captured there (Studio preserves them per-tab).
- `Assistant()` recomputes `Home()` (~11 queries) while shells also fetch
  Home — a combined endpoint would halve Guided refresh cost.
- Home (Studio landing) has no error-display pattern: postpone/unfocus/
  capacity/complete failures are silent. The same silent `catch { return }`
  on CompleteTask exists in FocusMode's subtask rows and Guided's task rows
  (a blocked completion looks exactly like a no-op). Needs a small
  consistent error affordance — natural fit for the Phase 2 visual pass.

## Findings, prioritised

### P1 — user-visible

**1. Localisation coverage is 71% in every non-English locale.**
All 25 locales are missing the same 99 of 344 keys — everything added since
~0.17: environment/workspace management, scopes, experience switching, the
entire Guided experience, assistant strings. The fallback chain
(`dicts[locale] → en → key`) means users see *English* text, not raw keys —
readable but inconsistent, and the affected surfaces are precisely the newest
ones. This is the largest single polish gap in the app.
*Cost note:* ~2,500 translated strings; best done in batches per locale or
with a translation pass per release rather than all at once. Recommend a
CI-side coverage check (keys present in `en` but missing elsewhere) so the gap
never grows silently again.

**2. Session-save blocked state relies on the user noticing a banner.**
When a session write fails (e.g. disk error or genuine revision conflict),
`sessionBlocked` stops all further writes until the user clicks retry — correct
for safety, and experience switching is now refused while blocked. But the
retry path itself uses `window.confirm` (`tabs.replaceSession`), a native
blocking dialog that is easy to miss or misdismiss, and inconsistent with the
calm in-app design language. An in-app confirmation row in the banner itself
would be clearer and more accessible.

**3. `window.confirm` is used for several destructive/lossy confirmations**
(`tabs.evictDraft`, `tabs.resetDrafts`, `tabs.replaceSession`). Beyond the
accessibility concern, native dialogs block test automation (the suite now
stubs them globally). Replacing them with inline confirmations would remove a
class of harness fragility *and* improve the product.

### P2 — robustness and efficiency

**4. Session-write frequency — reanalysed and partially addressed.**
Original claim of unbounded write amplification was wrong on inspection: the
chained queue already coalesces to at most one write in flight plus one
chained behind it, because every chained write reads the newest snapshot.
During continuous typing writes still run back-to-back (one per write
duration), but each is a few KB to local SQLite — modest cost. A `setTimeout`
throttle was implemented and then **deliberately reverted**: hidden windows
clamp nested timers up to one minute, which both stalled the browser suite
and would risk losing writes on quit in a minimised real window. What was
kept: identical consecutive payloads are now skipped (the effect re-fires for
touches that don't change the snapshot), with the dedupe cache invalidated on
every external state adoption (applySession/retry/reset) to stay correct.
Remaining possible win is small; not worth further complexity.

**5. `Home()` fans out to ~11 sequential queries; Guided doubles it.**
`Assistant()` internally calls `Home()` again, so the Guided dashboard issues
Home + Assistant + Lists ≈ 23 sequential SQLite round trips on load and after
every mutation. At current data sizes this is milliseconds — not a user-visible
problem — but the assistant could accept pre-fetched `HomeData`, and Guided
could fetch Home once and share it. Cheap, safe de-duplication.

**6. Undo windows are not cancelled on shell teardown.**
`setTimeout` undo timers survive unmounting; firing after teardown calls
`refresh()` on unmounted state. Harmless today (the writes are idempotent
service calls) but worth a cleanup pass for correctness.

### P3 — structural / minor

**7. i18n keys use inconsistent namespacing** (`dash.*` vs `guided.*` vs
`home.*` for overlapping concepts). Not user-visible, but it already caused
one test bug (label text mismatch). A naming pass would reduce confusion.

**8. Test harness remains inherently stateful.**
The mock service module is per-frame but session storage is shared per-tab;
the `sess=` namespacing works around this. A cleaner long-term harness would
give each frame a fully partitioned storage or run checks against fresh
browser contexts. Not urgent — the suite is green and deterministic now.

**9. No automated guard against locale key drift** (see finding 1) and no
automated check that i18n keys referenced in components exist in `en.js`.
Both are cheap lint-style scripts over the source tree.

---

## Recommended order of work (polish only)

| # | Item | Value | Cost | Status |
|---|------|-------|------|--------|
| 1 | Locale key-coverage check + wire into tests | stops regression | low | **done** (0.21.1) |
| 2 | Write-frequency reduction | small win after reanalysis | — | **done** (dedupe-skip; throttle rejected) |
| 3 | Assistant reuses Home data; Guided shares one Home fetch | small win | low | open |
| 4 | Replace `window.confirm` with inline confirmations | a11y + harness | medium | **done** (0.21.4) — shared promise-based dialog, all 6 sites converted, browser check covers escape/cancel/confirm |
| 5 | Batch-translate the 99 missing keys per locale | largest user-visible gap | high | **done** (0.21.3) — all 25 locales at 100% coverage, guard baseline frozen at zero |
| 6 | Undo-timer cleanup on unmount | correctness | low | **done** (0.21.1) |
| 7 | i18n key-existence lint | maintainability | low | **done** — immediately caught a real bug: `lists.add` didn't exist, button rendered the raw key; fixed as `board.addCol` in all 26 locales |

Items 1–4, 6 and 7 are all achievable without product decisions. Item 5 is the
biggest single improvement to the shipped product but is translation work, not
engineering.

## Closed in 0.21.10 — error affordance for silent action failures

The last silent-failure gap is closed: completing/postponing/unfocusing a task
or setting capacity in Home and Guided, and completing a child step in
FocusMode, previously failed invisibly — worse, the checkbox stayed ticked,
so a task *looked* done when the write never happened. Now:

- a calm error toast (same visual family as the undo toast, danger-tinted
  border, auto-dismisses, `role="alert"`) appears in both shells;
- the checkbox reverts so the row never misrepresents the task's state;
- FocusMode's child-step completion uses its existing inline error surface.

The harness also gained mutation support: the mock previously lacked
`CompleteTask`/`ReopenTask`/`PostponeTask`/`SetCapacity` entirely, meaning
completion flows silently no-op'd in every browser check. They now mutate
state like the real service, and a dedicated check covers the failure toast,
the checkbox revert, and the retry-then-undo path.
