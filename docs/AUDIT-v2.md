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

**4. Session-write amplification.**
Every keystroke in any draft field (capture boxes, rename inputs, inspector
fields) invalidates the session snapshot and chains a full-payload write. The
queue coalesces *most* writes, but rapid typing can still chain many
back-to-back writes of the entire session JSON. A short debounce (300–500 ms,
reset on change, flushed immediately on tab switch/close/experience switch)
would cut disk IO by an order of magnitude with zero behavioural change,
because restoration never needs sub-second granularity.
*Risk:* the flush path (`__tcFlushSession`, environment transitions) must
drain the debounce too — moderate care needed, but the flush hook already
exists.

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

| # | Item | Value | Cost |
|---|------|-------|------|
| 1 | Locale key-coverage check script + wire into tests | stops regression | low |
| 2 | Debounced session writes (flush-aware) | large IO win | medium |
| 3 | Assistant reuses Home data; Guided shares one Home fetch | small win | low |
| 4 | Replace `window.confirm` with inline confirmations | a11y + harness | medium |
| 5 | Batch-translate the 99 missing keys per locale, a few locales at a time | largest user-visible gap | high (per locale) |
| 6 | Undo-timer cleanup on unmount | correctness | low |
| 7 | i18n namespace tidy + key-existence lint | maintainability | low |

Items 1–4, 6 and 7 are all achievable without product decisions. Item 5 is the
biggest single improvement to the shipped product but is translation work, not
engineering.
