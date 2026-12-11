# Product Evaluation Plan — the live-in programme

**Status:** active from v0.24.1 · **Owner of observations:** the user; the agent maintains the journal structure

## Purpose

The single-tool workspace (v0.24) is the largest interaction change the
product has undergone. Technical correctness is verified — 39/39 checks —
but correctness is not usability. This programme evaluates whether the model
works in ordinary use before any further structural decisions are taken.

**No evaluation infrastructure is built into the application.** The journal
is a document, not a feature. Building software to evaluate software would
violate the very cognitive-load principles being evaluated.

## Method

1. **Use the application for real work.** Not test sessions — actual responsibilities.
2. **Record observations in the journal** (`docs/EVALUATION-JOURNAL.md`) whenever something feels wrong, surprising, effortful or unusually right. One or two sentences per entry, dated. Negative observations are more valuable than positive ones, but both count.
3. **No observation is too small.** "I couldn't remember where I was" is a complete entry. "Something felt off here" is a complete entry — refinement can come later.
4. **Weekly review** — observations are read together, clustered, and either become fixes, become design questions, or are explicitly dismissed. The journal itself records the disposition.

## What we're watching for (lenses, not quotas)

### Navigation
- Is it always obvious where you are?
- Is moving between tools effortful or automatic?
- Do you ever end up somewhere you didn't intend?

### Context preservation
- Does a tool faithfully hold your place when you return?
- Has data refreshing ever made your context confusing — something moved or changed while you were away in a way that felt wrong?
- Has anything ever *appeared* lost, even if it technically wasn't?

### The eviction behaviour
- If you ever notice a tool forgot its place (LRU eviction), did it matter? Was recovery easy or irritating?
- This is deliberately untestable in the small — it only shows up in real use over weeks

### Cognitive effort
- Count decisions: does using the app ever feel like a task of its own?
- Are there moments where the application demands attention it shouldn't?

### Calm
- Does opening it feel like relief or obligation?
- Does anything ever feel like pressure, guilt, or urgency?

## Discretion rules

- **Do not redesign during the evaluation.** Observations accumulate; small defects may be fixed, but structural conclusions wait for evidence. One bad Tuesday is not a design flaw.
- **Corrections are allowed, reverts are allowed.** If something is genuinely broken in use, fix it — the evaluation adapts to reality.
- **The evaluation ends when the evidence is sufficient**, not on a fixed date. Sufficiency means: the recurring observations have been addressed and new sessions produce no new structural concerns.

## Outputs

When the evaluation concludes, it produces:
1. A fix-list of usability defects (mostly small)
2. A verdict on the single-tool model: confirmed, adjusted, or revisited
3. Evidence (or its absence) for the Focus-experience question — see Priority Four in the programme. The decision to build a first-class Focus experience must cite journal evidence, not architectural nostalgia
