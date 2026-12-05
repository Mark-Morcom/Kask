package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackupRestoreValidate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tasks.db")
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.DB().Exec(`INSERT INTO lists(name,sort_order,created_at,updated_at) VALUES('x',0,1,1)`); err != nil {
		t.Fatal(err)
	}

	bak := filepath.Join(dir, "backup.db")
	if err := d.BackupTo(bak); err != nil {
		t.Fatalf("backup: %v", err)
	}
	if err := Validate(bak); err != nil {
		t.Fatalf("validate backup: %v", err)
	}

	// Corrupt the live DB file, restore should still work? Instead, delete a row then restore.
	if _, err := d.DB().Exec(`DELETE FROM lists`); err != nil {
		t.Fatal(err)
	}
	if err := d.Restore(bak); err != nil {
		t.Fatalf("restore: %v", err)
	}
	var n int
	if err := d.DB().QueryRow(`SELECT COUNT(*) FROM lists`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("after restore: n=%d err=%v", n, err)
	}
	// Safety backup must exist.
	if !fileExists(path + ".pre-restore-backup") {
		t.Fatal("no safety backup created")
	}
	d.Close()

	// Validate rejects a non-database file.
	bad := filepath.Join(dir, "bad.db")
	os.WriteFile(bad, []byte("not sqlite"), 0o644)
	if err := Validate(bad); err == nil {
		t.Fatal("expected validation failure for garbage file")
	}
}

func TestMigrationIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.db")
	d1, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	d1.Close()
	d2, err := Open(path) // migrations must not re-run
	if err != nil {
		t.Fatal(err)
	}
	defer d2.Close()
	if !fileExists(path + ".pre-migration-backup") {
		t.Fatal("expected pre-migration safety backup on reopen")
	}
}
