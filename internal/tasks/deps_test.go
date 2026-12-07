package tasks

import (
	"errors"
	"testing"
)

func TestDependenciesAndCycles(t *testing.T) {
	s, done := newSvc(t)
	defer done()

	l := mustList(t, s, "L")
	a := mustTask(t, s, l.ID, nil, "first")
	b := mustTask(t, s, l.ID, nil, "then")
	c := mustTask(t, s, l.ID, nil, "later")

	if err := s.AddDependency(b.ID, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.AddDependency(c.ID, b.ID); err != nil {
		t.Fatal(err)
	}
	// Multiple prerequisites.
	if err := s.AddDependency(c.ID, a.ID); err != nil {
		t.Fatal(err)
	}

	deps, err := s.Dependencies(c.ID)
	if err != nil || len(deps) != 2 {
		t.Fatalf("expected 2 deps, got %v %v", len(deps), err)
	}
	if err := s.AddDependency(a.ID, c.ID); !errors.Is(err, ErrDependencyCycle) {
		t.Fatalf("expected cycle error, got %v", err)
	}
	if err := s.AddDependency(a.ID, a.ID); !errors.Is(err, ErrDependencyCycle) {
		t.Fatalf("expected self-cycle error, got %v", err)
	}
}

func TestBlockedAndDetail(t *testing.T) {
	s, done := newSvc(t)
	defer done()

	l := mustList(t, s, "L")
	a := mustTask(t, s, l.ID, nil, "blocker")
	b := mustTask(t, s, l.ID, nil, "blocked")
	if err := s.AddDependency(b.ID, a.ID); err != nil {
		t.Fatal(err)
	}

	d, err := s.Detail(b.ID)
	if err != nil || !d.Blocked || len(d.DependsOn) != 1 {
		t.Fatalf("expected blocked detail, got %+v %v", d, err)
	}
	if err := s.CompleteTask(a.ID); err != nil {
		t.Fatal(err)
	}
	d, _ = s.Detail(b.ID)
	if d.Blocked {
		t.Fatal("task should be unblocked after prerequisite completes")
	}
}

func TestSetDatesAndMilestone(t *testing.T) {
	s, done := newSvc(t)
	defer done()

	l := mustList(t, s, "L")
	tk := mustTask(t, s, l.ID, nil, "dated")

	sd, fd := "2026-03-01", "2026-03-14 17:00"
	if err := s.SetDates(tk.ID, &sd, &fd); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetTask(tk.ID)
	if *got.StartDate != sd || *got.FinishDate != fd {
		t.Fatalf("dates wrong: %+v", got)
	}
	// Clearing works.
	empty := ""
	if err := s.SetDates(tk.ID, &empty, nil); err != nil {
		t.Fatal(err)
	}
	got, _ = s.GetTask(tk.ID)
	if got.StartDate != nil || got.FinishDate != nil {
		t.Fatalf("clear failed: %+v", got)
	}
	if err := s.SetGanttMilestone(tk.ID, true); err != nil {
		t.Fatal(err)
	}
	got, _ = s.GetTask(tk.ID)
	if !got.IsGanttMilestone {
		t.Fatal("milestone flag not set")
	}
}

func TestDependencySurvivesSoftDelete(t *testing.T) {
	s, done := newSvc(t)
	defer done()

	l := mustList(t, s, "L")
	a := mustTask(t, s, l.ID, nil, "prereq")
	b := mustTask(t, s, l.ID, nil, "task")
	if err := s.AddDependency(b.ID, a.ID); err != nil {
		t.Fatal(err)
	}
	// Deleting the prerequisite removes it from the visible list but
	// keeps the edge, so restoring preserves the relationship.
	if err := s.DeleteTask(a.ID); err != nil {
		t.Fatal(err)
	}
	deps, _ := s.Dependencies(b.ID)
	if len(deps) != 0 {
		t.Fatalf("deleted dep should be hidden, got %v", deps)
	}
	if err := s.RestoreDeleted(a.ID); err != nil {
		t.Fatal(err)
	}
	deps, _ = s.Dependencies(b.ID)
	if len(deps) != 1 {
		t.Fatalf("restored dep missing: %v", deps)
	}
}
