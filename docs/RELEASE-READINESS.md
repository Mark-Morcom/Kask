# Public Release Readiness Assessment

**As of:** v0.24.1 · **Verdict:** not ready — no blockers are structural; all are finishable work. Realistic path: **two releases of work plus the live-in period**.

## What "ready" means for this product

ThoughtCompass is aimed at people for whom software friction is expensive.
The release bar is therefore higher than "installs and runs": a first-use
experience that doesn't overwhelm, documentation that assumes no prior
knowledge, and honest data-safety communication. Technical completeness is
already nearly there — release readiness is mostly about everything *around*
the binary.

## Area-by-area assessment

### 1. Documentation — largest gap

| Document | Status |
|---|---|
| Product description (what it is, who it's for) | Partial — exists in mission/architecture docs written for developers, not users |
| Installation instructions | Missing for end users |
| First-launch / getting-started guide | Missing — blocked on onboarding, which *is* the getting-started experience |
| Feature explanations | Missing — needs calm plain-language documentation, not marketing copy |
| Backup & restore instructions | Missing — critical for a local-first app |
| Troubleshooting | Missing |
| Accessibility information | Missing — and genuinely important for this product's audience; the accessibility work done is a real feature and should be documented as such |

### 2. Packaging & distribution — mostly sound, needs publication work

**Sound already:** Flatpak build pipeline, AppStream metainfo current through every release, desktop entry, icon, version embedding.

**Needs work:**
- **Flathub submission** — the credible channel for Linux desktop apps: requires a public source repo, reproducible-build manifest adjustments (networkless build), screenshot assets, and review time. Alternative: self-hosted flatpakrepo — faster but far less discoverable
- **Update story** — Flathub gives updates automatically; a self-hosted repo requires users to add the repo. Either way it must be documented
- **Release notes** — metainfo entries exist; a human-readable changelog for users does not
- **Source publication** — the repository is currently local-only. Public release implies a public repo (GitHub or similar); the git history is clean enough for this
- **No other platforms** — Linux-only is an acceptable scope for 1.0; the Wails architecture keeps doors open. Do not expand platform scope before release

### 3. First-use experience — blocked on onboarding

This is the decisive gap and the reason onboarding is Priority Two of the
programme. Without it, a new user's first launch drops them into Studio with
empty everything — the exact opposite of the product's founding principle.
Onboarding (v0.26.0) resolves it; the release cannot precede it.

### 4. Data safety communication — needs honest documentation

Must be written plainly:
- Data lives in a local SQLite file in the user's home directory (exact path documented)
- Backups are user-initiated file copies — **nothing is automatic, nothing is synchronised, nothing leaves the machine**
- Uninstalling via Flatpak may or may not remove data depending on how removal is done — document precisely
- What to do before moving computers: backup file copy, restore on the new machine
- Restore mechanics are already robust (staged, validated, atomic swap, safety backup) — the gap is purely that users don't know any of this exists

### 5. Quality — strong, with named residuals

**Strong:** 39 browser checks, 40 unit tests, Go tests, all green; the logic audit (0.24.1) closed every known dead-end; backup/restore is defensive; no silent failure paths remain that we know of.

**Residual risks before release:**
- The single-tool model is unvalidated by real use — this is what the live-in evaluation is for; releasing before it concludes means external users become the evaluation subjects, which violates the philosophy
- Screen-reader behaviour is untested beyond semantic HTML — at minimum a manual pass with Orca before claiming accessibility
- No crash-reporting or feedback channel — by design (no telemetry); the cost is blindness post-release. Accept it consciously, and provide a simple manual path (a documented support email / issue tracker)

## Release blockers — the explicit list

1. **Onboarding shipped** (v0.26.0) — without it the first-use experience contradicts the mission
2. **Live-in evaluation concluded** — single-tool model confirmed or adjusted
3. **User documentation written** — installation, first use, backup/restore, troubleshooting
4. **Public source repository** with clean licensing posture (Apache-2.0 present)
5. **Distribution channel decided and executed** (Flathub recommended)
6. **Data-safety documentation** — the honest-local-first statement
7. **Manual accessibility pass** (Orca) — even if limited in scope, documented honestly

Non-blockers (can follow 1.0): Flathub-verified status, additional platforms, the "+N more" calendar item is a usability win but small — it ships in 0.25 regardless.

## Recommended sequence

v0.25.0 (calendar overflow) → v0.26.0 (onboarding) → live-in evaluation runs in parallel with v0.27.x documentation/packaging work → evaluation concludes → 1.0.0 public release.
