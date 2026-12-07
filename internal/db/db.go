// Package db owns the SQLite connection, pragmas, migrations and backups.
package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// migration is a single versioned schema step. Applied in order inside a tx.
type migration struct {
	version int
	name    string
	sql     string
}

var migrations = []migration{
	{1, "initial schema", `
CREATE TABLE lists (
    id          INTEGER PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    sort_order  INTEGER NOT NULL DEFAULT 0,
    created_at  INTEGER NOT NULL,
    updated_at  INTEGER NOT NULL,
    deleted_at  INTEGER
);
CREATE INDEX idx_lists_active ON lists(sort_order) WHERE deleted_at IS NULL;

CREATE TABLE tasks (
    id           INTEGER PRIMARY KEY,
    list_id      INTEGER NOT NULL REFERENCES lists(id),
    parent_id    INTEGER REFERENCES tasks(id),
    title        TEXT NOT NULL,
    description  TEXT NOT NULL DEFAULT '',
    due_date     TEXT,               -- 'YYYY-MM-DD' or NULL; never required
    priority     INTEGER NOT NULL DEFAULT 1,  -- 0=low 1=normal 2=high
    sort_order   INTEGER NOT NULL DEFAULT 0,
    completed_at INTEGER,
    created_at   INTEGER NOT NULL,
    updated_at   INTEGER NOT NULL,
    deleted_at   INTEGER
);
CREATE INDEX idx_tasks_list   ON tasks(list_id, sort_order)  WHERE deleted_at IS NULL;
CREATE INDEX idx_tasks_parent ON tasks(parent_id, sort_order) WHERE deleted_at IS NULL;
CREATE INDEX idx_tasks_due    ON tasks(due_date) WHERE deleted_at IS NULL AND completed_at IS NULL;
`},
	{2, "cognitive support", `
ALTER TABLE tasks ADD COLUMN is_focus INTEGER NOT NULL DEFAULT 0;
ALTER TABLE tasks ADD COLUMN last_opened_at INTEGER;
CREATE INDEX idx_tasks_focus ON tasks(is_focus) WHERE deleted_at IS NULL AND completed_at IS NULL;

CREATE TABLE settings (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at INTEGER NOT NULL
);
`},
	{3, "kanban milestones", `
CREATE TABLE milestones (
    id         INTEGER PRIMARY KEY,
    name       TEXT NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_done    INTEGER NOT NULL DEFAULT 0,
    is_wip     INTEGER NOT NULL DEFAULT 0
);
INSERT INTO milestones(id, name, sort_order, is_done, is_wip) VALUES
    (1, 'To Do',       0, 0, 0),
    (2, 'In Progress', 1, 0, 1),
    (3, 'Done',        2, 1, 0);

ALTER TABLE tasks ADD COLUMN milestone_id INTEGER NOT NULL DEFAULT 1;
UPDATE tasks SET milestone_id=3 WHERE completed_at IS NOT NULL;
`},
	{4, "dates dependencies gantt", `
ALTER TABLE tasks ADD COLUMN start_date TEXT;   -- 'YYYY-MM-DD' or 'YYYY-MM-DD HH:MM', local
ALTER TABLE tasks ADD COLUMN finish_date TEXT;  -- same; user's planned completion
ALTER TABLE tasks ADD COLUMN is_milestone INTEGER NOT NULL DEFAULT 0; -- Gantt milestone marker

CREATE TABLE task_deps (
    task_id    INTEGER NOT NULL REFERENCES tasks(id),
    depends_on INTEGER NOT NULL REFERENCES tasks(id),
    created_at INTEGER NOT NULL,
    PRIMARY KEY (task_id, depends_on)
);
CREATE INDEX idx_deps_on ON task_deps(depends_on);
`},
	{5, "rename gantt milestone", `
ALTER TABLE tasks RENAME COLUMN is_milestone TO is_gantt_milestone;
`},
	{6, "task event log", `
CREATE TABLE task_events (
    id        INTEGER PRIMARY KEY,
    task_id   INTEGER NOT NULL REFERENCES tasks(id),
    kind      TEXT NOT NULL,    -- created | moved | completed | reopened | opened
    detail    TEXT NOT NULL DEFAULT '', -- for 'moved': milestone id as text
    at        INTEGER NOT NULL
);
CREATE INDEX idx_events_task ON task_events(task_id, at);
`},
}

// DB wraps the sql.DB and serialises operations that swap the connection
// (restore). All callers should use the accessor to fetch the live handle.
type DB struct {
	mu   sync.RWMutex
	db   *sql.DB
	path string
}

// Open opens (creating if needed) the database at path, applies pragmas and
// runs pending migrations. A safety backup is made before migrating an
// existing database.
func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	existed := fileExists(path)

	d, err := connect(path)
	if err != nil {
		return nil, err
	}
	w := &DB{db: d, path: path}

	if existed {
		_ = w.backupToLocked(path + ".pre-migration-backup") // best-effort safety copy
	}
	if err := w.migrate(); err != nil {
		d.Close()
		return nil, err
	}
	return w, nil
}

func connect(path string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)", path)
	d, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// SQLite is happiest with a single writer; serialize the pool.
	d.SetMaxOpenConns(1)
	if err := d.Ping(); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

// DB returns the live *sql.DB. Safe for concurrent use.
func (w *DB) DB() *sql.DB {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.db
}

// Tx runs fn inside a transaction on the live handle.
func (w *DB) Tx(ctx context.Context, fn func(*sql.Tx) error) error {
	w.mu.RLock()
	d := w.db
	w.mu.RUnlock()
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (w *DB) migrate() error {
	d := w.db
	if _, err := d.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations(
		version INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		applied_at INTEGER NOT NULL)`); err != nil {
		return err
	}
	var current int
	if err := d.QueryRow(`SELECT COALESCE(MAX(version),0) FROM schema_migrations`).Scan(&current); err != nil {
		return err
	}
	for _, m := range migrations {
		if m.version <= current {
			continue
		}
		tx, err := d.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(m.sql); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d (%s): %w", m.version, m.name, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations(version,name,applied_at) VALUES(?,?,?)`,
			m.version, m.name, time.Now().Unix()); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// BackupTo writes a consistent backup of the live database to dest using
// VACUUM INTO (safe against concurrent reads, produces a portable file).
func (w *DB) BackupTo(dest string) error {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.backupToLocked(dest)
}

func (w *DB) backupToLocked(dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp := dest + ".tmp"
	os.Remove(tmp)
	if _, err := w.db.Exec(`VACUUM INTO ?`, tmp); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}

// Validate checks a database file can be opened and passes integrity_check.
func Validate(path string) error {
	d, err := sql.Open("sqlite", "file:"+path+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	defer d.Close()
	var res string
	if err := d.QueryRow(`PRAGMA integrity_check`).Scan(&res); err != nil {
		return fmt.Errorf("integrity check failed: %w", err)
	}
	if res != "ok" {
		return fmt.Errorf("integrity check failed: %s", res)
	}
	// Must at least contain our tables.
	var n int
	if err := d.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('lists','tasks','schema_migrations')`).Scan(&n); err != nil {
		return err
	}
	if n < 3 {
		return errors.New("not a thoughtcompass database (missing tables)")
	}
	return nil
}

// Restore replaces the live database with the validated file at src.
// A safety backup of the current database is taken first.
func (w *DB) Restore(src string) error {
	if err := Validate(src); err != nil {
		return err
	}
	w.mu.Lock()
	defer w.mu.Unlock()

	safety := w.path + ".pre-restore-backup"
	if err := w.backupToLocked(safety); err != nil {
		return fmt.Errorf("safety backup failed: %w", err)
	}

	w.db.Close()
	if err := copyFile(src, w.path); err != nil {
		return fmt.Errorf("restore failed (safety backup at %s): %w", safety, err)
	}
	// Remove stale WAL/SHM from the replaced file's lineage.
	os.Remove(w.path + "-wal")
	os.Remove(w.path + "-shm")

	d, err := connect(w.path)
	if err != nil {
		return fmt.Errorf("reopen failed (safety backup at %s): %w", safety, err)
	}
	w.db = d
	return nil
}

// Path returns the database file path.
func (w *DB) Path() string { return w.path }

func (w *DB) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.db.Close()
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".restore-tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
