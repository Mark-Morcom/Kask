# Personalised Onboarding — Implementation Specification

**Status:** approved design, ready to implement (target v0.26.0)
**Principle:** the software adapts to the person, not the reverse. Onboarding is the first act of that relationship — not a tutorial, not an assessment.

---

## 1. What onboarding is and is not

Onboarding is a short, calm, one-question-at-a-time flow that configures the
application around the individual. It is **not**:

- a tutorial (nothing is taught; the interface should not need teaching)
- a clinical assessment (no diagnoses, no medical information, nothing that
  feels like an examination)
- a feature tour (no "did you know" panels)

Every question exists because its answer changes real application behaviour.
If a question has no configuration consequence, it does not exist.

## 2. Flow mechanics

- One question per screen, centred, large readable type
- Progress shown as calm dots — no percentages, no pressure ("question 3 of 5" is fine; a filling bar implying completion obligation is not)
- **Back** always available; answers can be changed before finishing
- **Skip** on every question — skipping means "use the recommended default", and the default is stated on the skip affordance ("Skip — I'll use the recommended settings")
- **"Finish later"** always available — exits the flow, resumes where it left off on next launch
- Every answer is applied **immediately** when the flow finishes — the user sees the application rearranged around their answers the moment they confirm
- Total questions: **5** (4 unconditional, 1 conditional). A user who answers everything sees 5 screens; skipping everything is a legitimate path and produces sensible defaults
- The tone is welcoming and adult: plain sentences, no jargon ("Guided", "Studio", "experience" are internal names — the questionnaire never uses them)

## 3. The questionnaire — questions, branching, consequences

### Q1 — Where should you start each day?

> **"When you open ThoughtCompass, what would you like to see?"**
>
> - **A — "Just today. What needs my attention right now."**
> - **B — "Today, plus a gentle overview of what's coming."**
> - **C — "My whole workspace. I'll decide where to go."**

**Why it exists:** the single most consequential personalisation — it chooses
the initial interface.

| Answer | Configuration |
|---|---|
| A | `active_experience=guided`, `guided_verbosity=minimal` |
| B | `active_experience=guided`, `guided_verbosity=full` |
| C | `active_experience=studio` |

Skip default: **B** — the middle path; the least extreme option is the safest default.

### Q2 — How much on screen at once?

> **"How much information feels comfortable on screen at one time?"**
>
> - **A — "As little as possible. One thing at a time."**
> - **B — "A comfortable amount."**
> - **C — "As much as fits. I like a dense workspace."**

**Why it exists:** information density is the core cognitive-load dial.

| Answer | Configuration |
|---|---|
| A | `ui_density=low` — generous spacing, detail panel hidden until asked for, calendar defaults to agenda or week (fewer simultaneous days), month cells show 1 item + overflow |
| B | `ui_density=normal` — current defaults (no behaviour change) |
| C | `ui_density=high` — compact spacing scale, detail panel open by default when a task is selected |

Skip default: **B** (normal = current behaviour).

Branching note: if Q1=A (minimal Guided), Q2 is **skipped entirely** — answer A is implied. One question fewer for the people who most need fewer questions. If they later change their mind, density is adjustable in Settings.

### Q3 — What do you expect to use?

> **"Which of these do you see yourself using? Choose any."**
>
> - ☑ **Task lists**
> - ☑ **Boards** *(cards you move along)*
> - ☑ **Calendar**
> - ☐ **Events** *(appointments and commitments)*
> - ☐ **Focus mode** *(one task, everything else quiet)*
> - ☐ **Timeline** *(where your time actually went)*
>
> Multi-select, all pre-checked except Timeline.

**Why it exists:** orders and surfaces the tools the person expects — the
interface should meet their mental model first.

**Configuration:** `tool_order` — selected tools appear first in the activity
bar, in the order listed; unselected tools remain fully available below,
visually separated. **Nothing is hidden, nothing is disabled** — this is
ordering, not gating. In Guided, the selection influences which sections the
dashboard emphasises.

Skip default: all selected (current behaviour — everything visible).

### Q4 — How do you like to organise?

> **"When you think about what you have to do, what feels most natural?"**
>
> - **A — "Lists I can work down."**
> - **B — "Cards on a board, moving along."**
> - **C — "Dates on a calendar."**
> - **D — "Honestly — a bit of everything."**

**Why it exists:** determines where work starts — the default landing tool in
Studio and the primary working surface emphasised in Guided.

| Answer | Configuration |
|---|---|
| A | `default_tool=tasks` |
| B | `default_tool=board` |
| C | `default_tool=calendar` |
| D | `default_tool=home` |

Skip default: **D**.

### Q5 — Gentle guidance?

> **"Would you like ThoughtCompass to gently suggest where to start — for example: *'Good morning. You have two things planned for today. Would you like to start with the first one?'*"**
>
> - **A — "Yes, that would help."**
> - **B — "Only when I ask."**
> - **C — "No thanks."**

**Why it exists:** the assistant's presence is the most personal preference in
the application. The example is shown verbatim so the choice is informed.

| Answer | Configuration |
|---|---|
| A | `assistant_level=proactive` — greeting + suggestion on launch and day-start in Guided; available-but-quiet in Studio |
| B | `assistant_level=passive` — present, never initiates |
| C | `assistant_level=off` — assistant not shown; remains re-enableable in Settings |

Skip default: **B** — the assistant never pressures; absence of a decision must never produce intrusion.

The assistant is deterministic and offline regardless of this answer. No answer ever creates guilt mechanics: suggestions are offers, never obligations, and incomplete tasks are never framed as failure.

## 4. What onboarding deliberately does not ask

- **Nothing medical.** No diagnoses, symptoms, or conditions. The design principle is that cognitive-accessibility preferences are expressed directly as interface preferences — the person is the expert on what works for them, no credentials required.
- **No demographics.** Name, age, timezone are either irrelevant or derivable.
- **No feature-education questions.** "Do you know what a kanban board is?" teaches nothing and configures nothing.
- **No question whose answer we cannot honour.** If a preference cannot change real behaviour on day one, it is not asked.

## 5. After onboarding — the preferences live on

Onboarding answers are **starting points, not a locked contract**:

- Every answer is stored as an individual settings key and each appears as an ordinary control in **Settings → Personalise** — changing one preference never requires repeating the flow
- Settings additionally offers **"Redo the setup questions"** for people whose needs have genuinely changed
- The application **never** silently changes the selected experience. Suggestions are permitted ("You seem to use mostly boards — want them first?") but are rare, dismissible, and never auto-apply

## 6. Technical design

### Persistence

Answers and flow state live in the existing `settings` key-value table — no new table class needed:

| Key | Values |
|---|---|
| `onboarding_status` | `in_progress` \| `completed` \| `dismissed` (absent = never started) |
| `onboarding_step` | integer — resume position for interrupted flows |
| `onboarding_answers` | JSON payload of raw answers (kept for re-review) |
| `guided_verbosity`, `ui_density`, `tool_order`, `default_tool`, `assistant_level` | the live configuration keys — these are what the application reads; onboarding writes them, Settings edits them |

Separation of concerns: the *answers* are history; the *configuration keys*
are live state. Settings edits the keys directly and never rewrites the
answers — they no longer need to agree, and that is correct.

### First-launch detection and upgrades

Migration 13 handles the upgrade path through a property of the migration
system itself: the migrator knows the schema version it started from.

- **Existing installations** (any database migrating *up* to v13, `user_version ≥ 1` before the migration runs): migration 13 writes `onboarding_status=completed` and leaves all configuration keys absent (absent = current defaults = exactly what the user already experiences). **Upgrading users never see onboarding.** They can run it voluntarily from Settings.
- **New installations** (fresh database, `user_version = 0` at migration start): no status written → absent status = onboarding offered on first launch.

### Interruption and resume

- The flow writes `onboarding_step` and `onboarding_answers` after **every** answer — an app kill mid-flow loses nothing
- Relaunch with `in_progress` status resumes at the saved step with prior answers intact
- "Finish later" sets nothing — the status is already `in_progress`, so the flow simply reappears next launch. A user can also dismiss permanently from within the flow ("Don't ask me again" → `dismissed`), which leaves all configuration at defaults

### Frontend structure

- `Onboarding.svelte` — a full-application calm surface mounted *instead of* any shell when status indicates the flow should run. Not an overlay on a workspace the user hasn't configured yet
- Question screens are data-driven from a single ordered definition array — conditional-skip logic (Q2) lives in one pure function, unit-testable
- On completion: write configuration keys → apply `active_experience` → the correct shell mounts already personalised. No restart, no reload

### i18n

Approximately 45 new keys (5 questions, ~20 answer options, flow chrome, settings labels) across all 26 locales, machine-translated in batches with the established pipeline. The coverage regression test enforces completeness. Question wording in translation must privilege plainness over literal fidelity — reviewer note in the translation batch instructions.

## 7. What implementation includes

1. Migration 13 (upgrade detection + status seeding) — with Go tests covering the three database lineages: fresh, upgraded-with-data, upgraded-empty
2. Backend: configuration key accessors (thin — the settings table is generic)
3. `Onboarding.svelte` flow + question-definition module
4. Applying `ui_density`, `tool_order`, `default_tool`, `assistant_level` in the shells — each is small because the mechanisms already exist (density tokens, activity-bar ordering, startup-tool logic, assistant host)
5. Settings → Personalise section with per-preference controls + redo option
6. i18n batches × 26 locales
7. Browser checks: fresh-install flow completes and configures; skip-everything yields defaults; interrupt-and-resume; upgrade path never shows the flow; settings edits apply without the flow
8. Unit tests for branching logic and configuration mapping

## 8. Explicitly out of scope

- No AI involvement in onboarding or the assistant
- No accounts, no cloud, no telemetry — we learn nothing about users; the application learns about its one user, locally
- No feature flags that disable functionality — ordering and emphasis only
- No re-asking. The application never nags to complete a dismissed flow
