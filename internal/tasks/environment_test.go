package tasks

import (
	"path/filepath"
	"testing"
	"thoughtcompass/internal/db"
)

func TestEnvironmentLifecycleAndIsolation(t *testing.T) {
	s, done := svc(t)
	defer done()
	sharedTask, err := s.QuickCapture("Shared environment task")
	if err != nil {
		t.Fatal(err)
	}
	created, err := s.CreateEnvironment("  Personal  ")
	if err != nil || created.Name != "Personal" {
		t.Fatalf("create: %+v %v", created, err)
	}
	payload := editorPayload(t, nil)
	if _, err := s.SaveEnvironmentSession(created.ID, payload, 0); err != nil {
		t.Fatal(err)
	}
	base, err := s.WorkspaceSession()
	if err != nil || base.Payload != "" || base.Revision != 0 {
		t.Fatalf("default changed: %+v %v", base, err)
	}
	if err := s.ActivateEnvironment(created.ID, 0); err == nil {
		t.Fatal("stale activation accepted")
	}
	if err := s.ActivateEnvironment(created.ID, 1); err != nil {
		t.Fatal(err)
	}
	if active, err := s.ActiveEnvironment(); err != nil || active != created.ID {
		t.Fatalf("active: %s %v", active, err)
	}
	if err := s.RenameEnvironment(created.ID, "Personal", "Home"); err != nil {
		t.Fatal(err)
	}
	if err := s.RenameEnvironment(created.ID, "Personal", "Stale"); err == nil {
		t.Fatal("stale rename accepted")
	}
	if err := s.DeleteEnvironment(created.ID, 1); err == nil {
		t.Fatal("active environment deleted")
	}
	if err := s.ActivateEnvironment("everything", 0); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteEnvironment(created.ID, 0); err == nil {
		t.Fatal("stale deletion accepted")
	}
	before, _ := s.Lists()
	if err := s.DeleteEnvironment(created.ID, 1); err != nil {
		t.Fatal(err)
	}
	after, _ := s.Lists()
	if len(before) != len(after) {
		t.Fatal("environment deletion changed lists")
	}
	if detail, err := s.Detail(sharedTask.ID); err != nil || detail.Task.Title != sharedTask.Title {
		t.Fatalf("shared task changed: %+v %v", detail, err)
	}
	if _, err := s.EnvironmentSession(created.ID); err == nil {
		t.Fatal("deleted session accessible")
	}
}

func TestEnvironmentProtectionAndValidation(t *testing.T) {
	s, done := svc(t)
	defer done()
	for _, name := range []string{"", "  ", "bad\nname", "Everything"} {
		if _, err := s.CreateEnvironment(name); err == nil {
			t.Fatalf("invalid name accepted: %q", name)
		}
	}
	if _, err := s.CreateEnvironment("Personal"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateEnvironment("personal"); err == nil {
		t.Fatal("duplicate name accepted")
	}
	if err := s.RenameEnvironment("everything", "Everything", "Other"); err == nil {
		t.Fatal("default renamed")
	}
	if err := s.DeleteEnvironment("everything", 0); err == nil {
		t.Fatal("default deleted")
	}
	if _, err := s.SaveEnvironmentSession("missing", editorPayload(t, nil), 0); err == nil {
		t.Fatal("unknown environment saved")
	}
}

func TestEnvironmentSaveAsIsAtomic(t *testing.T) {
	s, done := svc(t)
	defer done()
	if _, err := s.CreateEnvironmentFromSession("Invalid copy", "{bad"); err == nil {
		t.Fatal("invalid copied session accepted")
	}
	environments, _ := s.Environments()
	if len(environments) != 1 {
		t.Fatal("failed save-as left an empty environment")
	}
	payload := editorPayload(t, nil)
	copied, err := s.CreateEnvironmentFromSession("Recovered work", payload)
	if err != nil || copied.Revision != 1 {
		t.Fatalf("copy: %+v %v", copied, err)
	}
	stored, err := s.EnvironmentSession(copied.ID)
	if err != nil || stored.Payload != payload || stored.Revision != 1 {
		t.Fatalf("stored copy: %+v %v", stored, err)
	}
	original, _ := s.WorkspaceSession()
	if original.Revision != 0 || original.Payload != "" {
		t.Fatal("save-as overwrote its source")
	}
}

func TestEnvironmentRestartAndBoundedHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "environments.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	s := NewService(database)
	env, err := s.CreateEnvironment("Persistent")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 9; i++ {
		payload := editorPayload(t, func(state map[string]any) { state["sidebar"].(map[string]any)["width"] = 200 + i })
		if _, err := s.SaveEnvironmentSession(env.ID, payload, int64(i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.ActivateEnvironment(env.ID, 9); err != nil {
		t.Fatal(err)
	}
	database.Close()
	database, err = db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	s = NewService(database)
	if active, err := s.ActiveEnvironment(); err != nil || active != env.ID {
		t.Fatalf("active restart: %s %v", active, err)
	}
	if restored, err := s.EnvironmentSession(env.ID); err != nil || restored.Revision != 9 {
		t.Fatalf("session restart: %+v %v", restored, err)
	}
	if history, err := s.EnvironmentHistory(env.ID); err != nil || len(history) != 5 || history[0].Revision != 8 {
		t.Fatalf("bounded history: %+v %v", history, err)
	}
}

func TestEnvironmentConcurrentWritesAreScoped(t *testing.T) {
	s, done := svc(t)
	defer done()
	first, _ := s.CreateEnvironment("First")
	second, _ := s.CreateEnvironment("Second")
	payload := editorPayload(t, nil)
	results := make(chan error, 2)
	for _, id := range []string{first.ID, second.ID} {
		go func(id string) { _, err := s.SaveEnvironmentSession(id, payload, 0); results <- err }(id)
	}
	for i := 0; i < 2; i++ {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		go func() { _, err := s.SaveEnvironmentSession(first.ID, payload, 1); results <- err }()
	}
	failures := 0
	for i := 0; i < 2; i++ {
		if <-results != nil {
			failures++
		}
	}
	if failures != 1 {
		t.Fatalf("expected one stale writer, got %d", failures)
	}
	if record, err := s.EnvironmentSession(second.ID); err != nil || record.Revision != 1 {
		t.Fatalf("unrelated session changed: %+v %v", record, err)
	}
}

func TestEnvironmentRecoveryPreservesRevisionAndTaskData(t *testing.T) {
	s, done := svc(t)
	defer done()
	env, err := s.CreateEnvironment("Recovery")
	if err != nil {
		t.Fatal(err)
	}
	first := editorPayload(t, nil)
	second := editorPayload(t, func(state map[string]any) { state["activeId"] = "one" })
	if _, err := s.SaveEnvironmentSession(env.ID, first, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveEnvironmentSession(env.ID, second, 1); err != nil {
		t.Fatal(err)
	}
	history, err := s.EnvironmentHistory(env.ID)
	if err != nil || len(history) != 1 || history[0].Payload != first {
		t.Fatalf("history: %+v %v", history, err)
	}
	if _, err := s.RestoreEnvironmentSession(env.ID, history[0].Revision, 1); err == nil {
		t.Fatal("stale recovery accepted")
	}
	if _, err := s.RestoreEnvironmentSession(env.ID, history[0].Revision, 2); err != nil {
		t.Fatal(err)
	}
	restored, err := s.EnvironmentSession(env.ID)
	if err != nil || restored.Payload != first || restored.Revision != 3 {
		t.Fatalf("recovery: %+v %v", restored, err)
	}
}
