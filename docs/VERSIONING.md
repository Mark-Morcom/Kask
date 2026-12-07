# Versioning

ThoughtCompass uses milestone versioning while in `0.x` development toward `1.0`.

## Scheme

`MAJOR.MINOR.PATCH` — semver-compatible, with meaning during the v0 phase:

- **0.x.0** — a shipped milestone toward v1 (feature-complete chunk).
- **0.x.y** — fixes and polish within a milestone.
- **1.0.0** — reserved: the mission MVP is complete and usable daily
  (see `docs/MISSION.md` / `docs/AUDIT.md` for what that means).

During `0.x` there are no backwards-compatibility guarantees for internal
APIs, but **user data is always migratable** — database migrations must
upgrade any shipped schema forward, and restores keep working.

## Milestones

| Version | Milestone |
|---|---|
| 0.1.0 | Task manager foundation: hierarchy, completion engine, NL dates, themes, packaging |
| 0.2.0 | Cognitive-support foundation: home view, capacity, Focus Mode, breakdown, quick capture, continuity |
| 0.3.0 (planned) | Gentle prompts/notifications, further personalisation, settings polish |
| 1.0.0 (planned) | Mission MVP — dependable daily driver for the people ThoughtCompass is designed for |

## How to release

1. Bump `./VERSION` (single source of truth — embedded into the binary via
   `//go:embed`, shown in Settings).
2. Add a `<release>` entry in `build/flatpak/com.guavatree.thoughtcompass.metainfo.xml`.
3. Keep `build/config.yml` `info.version` in sync.
4. Rebuild and publish artifacts named `thoughtcompass-<version>-<arch>.<ext>`;
   the Flatpak task reads `VERSION` automatically.
5. Tag `v<version>` and attach binaries to a GitHub Release.
