# Kask

A lightweight, local-first desktop task manager with unlimited hierarchical
task nesting. Single-user, fully offline, SQLite-backed.

Stack: Wails v3 (Go) · Svelte 5 + Vite + Tailwind CSS 4 · SQLite via
`modernc.org/sqlite` (pure Go, no CGO dependency for the database).

## Layout

```
main.go                 desktop entrypoint, per-OS data dir resolution, embed
app.go                  Go→JS bridge services (TaskService, BackupService)
internal/db/            SQLite open/pragmas/migrations/backup/restore
internal/tasks/         hierarchy + completion engine + all queries (tested)
frontend/               Svelte app (src/), generated bindings (bindings/)
build/                  icons, packaging assets, per-OS Taskfiles
Taskfile.yml            build orchestration (wails3 task ...)
```

## Requirements

- Go ≥ 1.24, Node ≥ 20, pnpm, `wails3` CLI (`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`)
- Linux build deps: `libgtk-4-dev libwebkitgtk-6.0-dev`
- Windows/macOS need no system deps to *cross-compile* (`-tags purego`), but
  producing installers requires the native toolchains (see Packaging).

## Develop

```sh
export PATH=$PATH:~/go/bin
cd frontend && pnpm install && pnpm build   # first time / after UI changes
wails3 dev                                  # live-reload dev mode
# or plain:
go run .                                    # after pnpm build
```

## Test

```sh
go test ./internal/...
```

Covers: completion cascade at depth, reopen cascades, rule 6 (adding a child
reopens a completed parent), cycle prevention, descendant-preserving moves,
reorder persistence, archive roots/restoration, search, due-date filters,
backup/restore/validate, persistence across restarts, migration idempotency.

## Build & package

```sh
wails3 build                    # → bin/kask (native, embedded frontend)
wails3 task linux:package       # → bin/kask-x86_64.AppImage, bin/kask.deb
wails3 task package:flatpak     # → bin/kask-0.1.0-x86_64.flatpak
```

Flatpak notes (`build/flatpak/com.guavatree.kask.yml`):
- Requires `flatpak-builder` and `org.gnome.Platform`/`Sdk` 49 from flathub.
- `Linux.ApplicationID` in `main.go` (`com.guavatree.kask`) **must** match the
  flatpak `app-id` — otherwise WebKit's sandboxed web process is refused its
  a11y bus name and the app aborts on startup.
- Install: `flatpak install bin/kask-0.1.0-x86_64.flatpak` · run: `flatpak run com.guavatree.kask`
- Sandboxed app data lives under `~/.var/app/com.guavatree.kask/data/taskmanager/`.
  `--filesystem=home` is granted for backup/restore file dialogs.

Cross-compile binaries (experimental `-tags purego` backend):

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags purego -o bin/kask-windows-amd64.exe .
GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build -tags purego -o bin/kask-darwin-arm64 .
```

Proper installers (`.msi`/NSIS, signed `.dmg`) must be produced on the target
OS: `wails3 task windows:package` / `darwin:package` (or Docker cross images for
Linux). Signing/notarisation requires your own certificates; see
`wails3 signing --help`.

## Data location

| OS      | Path                                        |
|---------|---------------------------------------------|
| Linux   | `~/.local/share/taskmanager/tasks.db`       |
| Windows | `%APPDATA%\TaskManager\tasks.db`            |
| macOS   | `~/Library/Application Support/TaskManager/tasks.db` |

Data survives app restarts, upgrades and reinstalls (the data dir is never
deleted by uninstall). Before every migration and every restore a `*.backup`
safety copy is written next to the database.

## Backup & restore

Settings → *Create backup…* / *Restore from backup…*.

- Backups use SQLite `VACUUM INTO` — a consistent, portable single file.
- Restore validates the file (`PRAGMA integrity_check` + schema check),
  writes a `tasks.db.pre-restore-backup` safety copy, then swaps the file.
- A backup file can be copied between Linux/Windows/macOS.

## Bridge API (Go → JS)

Bindings are generated into `frontend/bindings/` (`wails3 generate bindings -b`).

`TaskService`: `Lists, CreateList, RenameList, DeleteList, ReorderLists,
UpdateListDescription, GetTask, TasksIn, AllTasks, Completed,
CompletedChildren, Detail, Search, TodayTasks, OverdueTasks, Today,
CreateTask, UpdateTask, CompleteTask, ReopenTask, DeleteTask, MoveTask,
ReorderTasks`.

`BackupService`: `DatabasePath, CreateBackup, RestoreBackup`.

All hierarchy mutations (complete/reopen/move/reorder) are transactional in
Go. Parent completion is derived — the UI cannot set it directly.

## Completion rules (spec §9)

1. Leaf tasks complete freely. 2. A task with open children can't be
completed. 3–4. Completing the last open child cascades completion up
through eligible ancestors. 5. Reopening a child reopens affected
ancestors. 6. Adding/moving an active child under a completed parent
reopens it. 7. All verified at arbitrary depth by tests.

## Known limitations

- Windows `.exe` and macOS binaries are cross-compiled with the experimental
  `purego` backend and are **untested** on those platforms; real installers
  require building on the target OS.
- The `.deb`/`AppImage` were built and the app was smoke-tested on Linux only.
- App icon is the generated placeholder (`build/appicon.png`).
- No keyboard navigation beyond Enter/Escape in inputs; drag-and-drop is
  mouse-driven.
- Completed archive shows subtree roots; descendants are inspected via the
  detail panel.
