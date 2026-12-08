# ThoughtCompass

A lightweight, local-first, cross-platform desktop application that helps
people whose cognitive abilities have been affected by neurological conditions
or acquired brain injury manage everyday life with greater independence.

ThoughtCompass provides external support for memory, planning, organisation, task
initiation, attention, continuity and goal management — built on an
**unlimited hierarchical task engine** inspired by Remember The Milk.

Single-user. Fully offline. No accounts, no cloud, no subscriptions. All data
lives in a local SQLite database on your machine.

> **Status:** early development. The core task engine is complete and tested;
> the cognitive-support experience is in active development — see
> [docs/MISSION.md](docs/MISSION.md).

## Why ThoughtCompass exists

For someone living with encephalitis, an acquired or traumatic brain injury,
stroke, or another condition affecting memory, attention, executive function
or processing speed, everyday task management can take real effort — and
difficulty completing tasks is not a failure of motivation or discipline.

ThoughtCompass acts as an external support for the cognitive work of daily life. It
remembers so you don't have to, helps you get started when the backlog is
overwhelming, and adapts to days when your capacity is low rather than
expecting you to adapt to it.

It is an everyday assistive tool — not a medical application and not a
rehabilitation treatment. No diagnosis is needed to use it, and there are no
productivity scores, streaks or guilt mechanics.

## Features

- **Lists** — create, rename, delete and reorder lists; counts of open work.
- **Unlimited nesting** — every task can have subtasks, to any depth.
- **Reliable completion engine** — a parent completes automatically when its
  children are done; reopening a child reopens its ancestors; adding a child
  to a completed parent reopens it. All transactional, all tested.
- **Manual ordering** — drag-and-drop ordering of lists, tasks and subtasks.
- **Natural-language due dates** — type `Pay rent tomorrow` or
  `Call the bank friday at 6pm` and the date is parsed out of the title.
- **Archive** — completed tasks disappear from active views but stay
  restorable, with hierarchy preserved.
- **Search** — across titles, descriptions, all levels, active and completed.
- **Dashboard** — lists with open counts, tasks due today, overdue items.
- **Detail panel** — breadcrumbs, description, due date (accepts plain
  language), priority, subtask progress, completed-subtask section.
- **Light & dark themes** — follows your OS preference until you choose.
- **Local backup & restore** — one consistent SQLite file, validated restore,
  automatic safety copies.
- **Offline-first** — works with no network at all.

### Cognitive support

- **Home** — a calm landing view: what you were last doing, a daily capacity
  selector (*take it slowly / usual day / good day*), your chosen focus tasks,
  what's due, what's waiting, and what's coming up — never the whole backlog.
- **Quick capture** — one field, one Enter. Saved to an Inbox list; organise
  later. Nothing is required but the words.
- **Focus Mode** — one task at a time: context, steps, due date, plus
  previous / next / *not now* navigation. Your place is remembered across
  restarts.
- **Focus picks** — mark any task ☆ to surface it on the Home screen.
- **Guided breakdown** — turn an overwhelming task into ordered steps: one
  line each, editable before saving. No AI, no services.
- **Adjustable text size**, **spacious density mode**, and **gentle, optional
  break reminders** (in-app or as OS notifications — never mandatory).
- **Localisation** — English, Español, Français, Deutsch, Afrikaans
  (community-review quality; contributions welcome). UI font is **Noto
  Sans**, bundled for consistent rendering everywhere including Flatpak.

## Install

Prebuilt packages are produced by the build system (`bin/`):

| Package | Notes |
|---|---|
| `thoughtcompass-<version>-x86_64.flatpak` | Flatpak bundle (GNOME runtime 49); install the downloaded bundle with `flatpak install <bundle-path>` |
| `thoughtcompass.deb` | Debian/Ubuntu package |
| `thoughtcompass-x86_64.AppImage` | Self-contained AppImage |
| `thoughtcompass` | Raw Linux binary |

Windows (`thoughtcompass-windows-amd64.exe`) and macOS (`thoughtcompass-darwin-arm64`) binaries are
cross-compiled with the experimental `purego` backend and are **untested** —
proper installers require building on the target OS (see below).

### Data location

| OS | Path |
|---|---|
| Linux | `~/.local/share/taskmanager/tasks.db` (Flatpak: `~/.var/app/com.guavatree.thoughtcompass/data/taskmanager/`) |
| Windows | `%APPDATA%\TaskManager\tasks.db` |
| macOS | `~/Library/Application Support/TaskManager/tasks.db` |

Ordinary upgrades retain your data. Uninstall options that delete application
data can remove it; keep an independent backup. A safety copy is written next
to the database before every migration and restore.

### Upgrading from the Kask Flatpak

ThoughtCompass uses `com.guavatree.thoughtcompass`; the legacy Kask Flatpak used
`com.guavatree.kask`. These are separate Flatpak applications, not an automatic
in-place upgrade. ThoughtCompass does not automatically move the old sandbox.

1. In Kask, use the backup/export control to save a database backup to a folder
   you control outside the application sandbox. Keep the original installation.
2. Close Kask, install ThoughtCompass, and launch it.
3. If ThoughtCompass already contains work, export a separate backup first.
   Restore replaces the current database; it does not merge two databases.
4. Use ThoughtCompass's restore control to select the Kask backup.
5. Confirm your lists, tasks, settings and activity history before retiring Kask.
   Keep the exported backup even after successful verification.

If you have already moved the legacy data directory, check your existing data
in ThoughtCompass before restoring anything. Do not copy a live `tasks.db`
alone: SQLite may have pending changes in its WAL file. If Kask cannot launch,
retain its entire data directory and seek recovery help rather than deleting it.

Native Linux, Windows and macOS data locations are unchanged by the rename.

## Build from source

Requirements: Go ≥ 1.24, Node ≥ 20, pnpm, `wails3` CLI.
Linux GUI build deps: `libgtk-4-dev libwebkitgtk-6.0-dev`.

```sh
cd frontend && pnpm install && pnpm build
wails3 build                    # → bin/thoughtcompass
wails3 task linux:package       # → AppImage + .deb
wails3 task package:flatpak     # → .flatpak bundle (needs flatpak-builder
                                #   + org.gnome.Platform/Sdk 49)
```

Cross-compiled binaries (experimental, untested):

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags purego -o bin/thoughtcompass-windows-amd64.exe .
GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build -tags purego -o bin/thoughtcompass-darwin-arm64 .
```

Windows installers (NSIS/MSIX) and signed macOS `.app`/`.dmg` must be produced
on those OSes via `wails3 task windows:package` / `darwin:package`.

## Test

```sh
go test ./internal/...
```

Covers the completion engine at arbitrary depth, reopen cascades,
reopen-on-new-child, cycle prevention, subtree-preserving moves, ordering,
archive/restore, search, due-date filters (including datetimes),
natural-language parsing, settings/focus/continuity/breakdown/capture,
backup/restore and cross-restart persistence.

## Architecture

```
main.go               Wails v3 entrypoint, per-OS data dir, asset embed
app.go                Go→JS bridge services (TaskService, BackupService)
internal/db/          SQLite: pragmas, migrations, VACUUM INTO backups, restore
internal/tasks/       hierarchy + completion engine + queries + NL date parsing
                      + cognitive-support service (settings, focus, continuity,
                      capacity, home data, quick capture, breakdown)
frontend/             Svelte 5 + Vite + Tailwind 4; generated Wails bindings
build/                icons + packaging assets (AppImage, deb, Flatpak, NSIS…)
```

- Database: SQLite via `modernc.org/sqlite` (pure Go) — WAL mode, foreign
  keys, versioned migrations, adjacency-list hierarchy + recursive CTEs.
- All hierarchy mutations are transactional in Go; the frontend can never set
  parent completion directly.
- Flatpak note: `Linux.ApplicationID` in `main.go` must match the flatpak
  `app-id` or WebKit's sandboxed web process is refused its bus name.

## Roadmap

Versioned milestones toward v1.0 — see
[docs/ROADMAP.md](docs/ROADMAP.md) and
[docs/VERSIONING.md](docs/VERSIONING.md).

Cognitive support is the foundation of ThoughtCompass (see
[docs/MISSION.md](docs/MISSION.md) and [docs/AUDIT.md](docs/AUDIT.md)).
Implemented so far: cognitive home, capacity selector, focus picks, Focus
Mode with persisted position, guided breakdown, quick capture, last-opened
continuity, adjustable text size, in-app break reminders.

Still to come: native OS notifications (investigating Wails v3 support —
platform limitations will be documented rather than claimed), further
personalisation, and usability testing with the people ThoughtCompass is designed for.

## License

Apache-2.0 — see [LICENSE](LICENSE).
