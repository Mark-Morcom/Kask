# Kask

A lightweight, local-first, cross-platform desktop task manager — inspired by
Remember The Milk — built around **unlimited hierarchical task nesting** and a
calm, cognitively-accessible interface.

Single-user. Fully offline. No accounts, no cloud, no subscriptions. All data
lives in a local SQLite database on your machine.

> **Status:** early development. The core task engine is complete and tested;
> a cognitive-accessibility layer is in active development.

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

## Install

Prebuilt packages are produced by the build system (`bin/`):

| Package | Notes |
|---|---|
| `kask-0.1.0-x86_64.flatpak` | Flatpak bundle (GNOME runtime 49) — install with `flatpak install kask-0.1.0-x86_64.flatpak` |
| `kask.deb` | Debian/Ubuntu package |
| `kask-x86_64.AppImage` | Self-contained AppImage |
| `kask` | Raw Linux binary |

Windows (`kask-windows-amd64.exe`) and macOS (`kask-darwin-arm64`) binaries are
cross-compiled with the experimental `purego` backend and are **untested** —
proper installers require building on the target OS (see below).

### Data location

| OS | Path |
|---|---|
| Linux | `~/.local/share/taskmanager/tasks.db` (Flatpak: `~/.var/app/com.guavatree.kask/data/taskmanager/`) |
| Windows | `%APPDATA%\TaskManager\tasks.db` |
| macOS | `~/Library/Application Support/TaskManager/tasks.db` |

Your data survives app upgrades and reinstalls; uninstalling never deletes it.
A safety copy is written next to the database before every migration and
restore.

## Build from source

Requirements: Go ≥ 1.24, Node ≥ 20, pnpm, `wails3` CLI.
Linux GUI build deps: `libgtk-4-dev libwebkitgtk-6.0-dev`.

```sh
cd frontend && pnpm install && pnpm build
wails3 build                    # → bin/kask
wails3 task linux:package       # → AppImage + .deb
wails3 task package:flatpak     # → .flatpak bundle (needs flatpak-builder
                                #   + org.gnome.Platform/Sdk 49)
```

Cross-compiled binaries (experimental, untested):

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags purego -o bin/kask-windows-amd64.exe .
GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build -tags purego -o bin/kask-darwin-arm64 .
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
natural-language parsing, backup/restore and cross-restart persistence.

## Architecture

```
main.go               Wails v3 entrypoint, per-OS data dir, asset embed
app.go                Go→JS bridge services (TaskService, BackupService)
internal/db/          SQLite: pragmas, migrations, VACUUM INTO backups, restore
internal/tasks/       hierarchy + completion engine + queries + NL date parsing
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

A cognitive-support layer is in development (see the v1 accessibility brief):
optional simplified mode, daily capacity selection, focus mode, guided task
breakdown, gentle prompts and break reminders — all optional, all offline.

## License

Apache-2.0 — see [LICENSE](LICENSE).
