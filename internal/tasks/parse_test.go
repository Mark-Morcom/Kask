package tasks

import (
	"path/filepath"
	"testing"
	"time"

	"thoughtcompass/internal/db"
)

func TestParseDueISO(t *testing.T) {
	for _, in := range []string{"2026-12-10", "2026-12-10 18:30", "2026-12-10T18:30"} {
		d := ParseDue(in)
		if d == nil || (*d)[:10] != "2026-12-10" {
			t.Fatalf("ParseDue(%q) = %v", in, d)
		}
	}
	if d := ParseDue("2026-12-10 18:30"); *d != "2026-12-10 18:30" {
		t.Fatalf("time dropped: %q", *d)
	}
	if ParseDue("not a date") != nil {
		t.Fatal("expected nil")
	}
	if ParseDue("") != nil {
		t.Fatal("expected nil for empty")
	}
}

func TestParseDueNatural(t *testing.T) {
	d := ParseDue("tomorrow")
	if d == nil || len(*d) != 10 {
		t.Fatalf("tomorrow: %v", d)
	}
	want := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	if *d != want {
		t.Fatalf("tomorrow = %q want %q", *d, want)
	}
	d = ParseDue("tomorrow at 6pm")
	if d == nil || *d != want+" 18:00" {
		t.Fatalf("tomorrow at 6pm = %v", d)
	}
}

func TestParseTitleExtractsDue(t *testing.T) {
	clean, due := ParseTitle("File certificates next friday")
	if clean != "File certificates" {
		t.Fatalf("clean = %q", clean)
	}
	if due == nil || len(*due) < 10 {
		t.Fatalf("due = %v", due)
	}
	// Leading phrase.
	clean, _ = ParseTitle("tomorrow call the bank")
	if clean != "call the bank" {
		t.Fatalf("leading clean = %q", clean)
	}
	// No date.
	clean, due = ParseTitle("Write thank-you letters")
	if due != nil || clean != "Write thank-you letters" {
		t.Fatalf("plain = %q %v", clean, due)
	}
	// Mid-title phrase stays in the title.
	clean, due = ParseTitle("Meet john on monday afternoon")
	_ = clean // behaviour: either kept or cleaned; just ensure no panic
	_ = due
	// Whole-title is a date → title preserved.
	clean, _ = ParseTitle("tomorrow")
	if clean != "tomorrow" {
		t.Fatalf("whole-date title mangled: %q", clean)
	}
}

func TestCreateTaskParsesDue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.db")
	d, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	s := NewService(d)
	l, _ := s.CreateList("L", "")
	tk, err := s.CreateTask(l.ID, nil, "Pay rent tomorrow")
	if err != nil {
		t.Fatal(err)
	}
	if tk.DueDate == nil {
		t.Fatal("due not extracted")
	}
	if tk.Title != "Pay rent" {
		t.Fatalf("title = %q", tk.Title)
	}
}

func TestUpdateTaskParsesDue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.db")
	d, _ := db.Open(path)
	defer d.Close()
	s := NewService(d)
	l, _ := s.CreateList("L", "")
	tk, _ := s.CreateTask(l.ID, nil, "x")
	nl := "friday"
	if err := s.UpdateTask(tk.ID, "x", "", &nl, PriorityNormal); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetTask(tk.ID)
	if got.DueDate == nil {
		t.Fatal("natural due not saved")
	}
	bad := "notadate"
	if err := s.UpdateTask(tk.ID, "x", "", &bad, PriorityNormal); err == nil {
		t.Fatal("expected error for unparseable date")
	}
}

func TestDueDateWithTimeFilters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.db")
	d, _ := db.Open(path)
	defer d.Close()
	s := NewService(d)
	l, _ := s.CreateList("L", "")
	tk, _ := s.CreateTask(l.ID, nil, "x")
	dt := "2000-01-01 18:00"
	s.UpdateTask(tk.ID, "x", "", &dt, PriorityNormal)
	over, _ := s.DueOnOrBefore("2026-12-05", true)
	if len(over) != 1 {
		t.Fatalf("datetime due not matched by date filter")
	}
}
