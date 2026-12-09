package tasks

import "testing"

func TestExperienceStatePersistenceAndRevision(t *testing.T) {
	s, done := svc(t)
	defer done()
	active, err := s.ActiveExperience()
	if err != nil || active != "studio" {
		t.Fatalf("default experience: %q %v", active, err)
	}
	payload := `{"version":1,"experience":"focus","shelf":["tasks","calendar"]}`
	rev, err := s.SaveExperienceState("focus", payload, 0)
	if err != nil || rev != 1 {
		t.Fatalf("save: %d %v", rev, err)
	}
	got, err := s.ExperienceState("focus")
	if err != nil || got.Payload != payload || got.Revision != 1 {
		t.Fatalf("read: %+v %v", got, err)
	}
	// stale revision rejected
	if _, err := s.SaveExperienceState("focus", payload, 0); err == nil {
		t.Fatal("stale revision accepted")
	}
	// other experiences untouched
	studio, _ := s.ExperienceState("studio")
	if studio.Revision != 0 || studio.Payload != "" {
		t.Fatalf("focus write touched studio: %+v", studio)
	}
	// history snapshot kept
	next := `{"version":1,"experience":"focus","shelf":["tasks"]}`
	if _, err := s.SaveExperienceState("focus", next, 1); err != nil {
		t.Fatal(err)
	}
	hist, _ := s.ExperienceHistory("focus")
	if len(hist) != 1 || hist[0].Payload != payload {
		t.Fatalf("history: %+v", hist)
	}
}

func TestExperienceValidationAndSwitching(t *testing.T) {
	s, done := svc(t)
	defer done()
	bad := []string{
		`{"version":1,"experience":"guided","shelf":[]}`, // wrong experience id
		`{"version":2,"experience":"focus","shelf":[]}`,  // bad version
		`{"experience":"focus"}`,                         // no version
		`not json`,
	}
	for _, p := range bad {
		if _, err := s.SaveExperienceState("focus", p, 0); err == nil {
			t.Fatalf("invalid payload accepted: %s", p)
		}
	}
	if err := s.SetActiveExperience("simple"); err == nil {
		t.Fatal("unknown experience activated")
	}
	if err := s.SetActiveExperience("focus"); err != nil {
		t.Fatal(err)
	}
	if active, _ := s.ActiveExperience(); active != "focus" {
		t.Fatalf("active: %q", active)
	}
	// Workspace untouched by experience switching
	if ws, _ := s.ActiveEnvironment(); ws != "everything" {
		t.Fatalf("experience switch changed workspace: %q", ws)
	}
	if _, err := s.ExperienceState("bogus"); err == nil {
		t.Fatal("unknown experience state read")
	}
}

func TestExperienceRestore(t *testing.T) {
	s, done := svc(t)
	defer done()
	v1 := `{"version":1,"experience":"guided","layout":["due"]}`
	v2 := `{"version":1,"experience":"guided","layout":["due","focus"]}`
	s.SaveExperienceState("guided", v1, 0)
	s.SaveExperienceState("guided", v2, 1)
	hist, _ := s.ExperienceHistory("guided")
	if _, err := s.RestoreExperienceState("guided", hist[0].Revision, 2); err != nil {
		t.Fatal(err)
	}
	got, _ := s.ExperienceState("guided")
	if got.Payload != v1 || got.Revision != 3 {
		t.Fatalf("restore: %+v", got)
	}
}
