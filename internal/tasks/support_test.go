package tasks

import (
	"path/filepath"
	"testing"

	"kask/internal/db"
)

func svc(t *testing.T) (*Service, func()) {
	d, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	return NewService(d), func() { d.Close() }
}

func TestSettings(t *testing.T) {
	s, done := svc(t)
	defer done()
	if v, _ := s.Setting("capacity"); v != "" {
		t.Fatalf("default = %q", v)
	}
	if err := s.SetCapacity("low"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCapacity("bogus"); err == nil {
		t.Fatal("expected invalid capacity error")
	}
	m, _ := s.AllSettings()
	if m["capacity"] != "low" {
		t.Fatalf("settings = %v", m)
	}
}

func TestFocusAndLastOpened(t *testing.T) {
	s, done := svc(t)
	defer done()
	l := mustList(t, s, "L")
	a := mustTask(t, s, l.ID, nil, "a")
	b := mustTask(t, s, l.ID, nil, "b")

	if err := s.SetFocus(a.ID, true); err != nil {
		t.Fatal(err)
	}
	f, _ := s.FocusTasks()
	if len(f) != 1 || f[0].ID != a.ID || !f[0].IsFocus {
		t.Fatalf("focus = %+v", f)
	}
	s.SetFocus(a.ID, false)
	if f, _ = s.FocusTasks(); len(f) != 0 {
		t.Fatal("unfocus failed")
	}

	// Continuity: b opened most recently wins.
	s.Detail(a.ID)
	s.Detail(b.ID)
	last, err := s.LastOpened()
	if err != nil || last == nil || last.ID != b.ID {
		t.Fatalf("last = %v %v", last, err)
	}
	// Completed task drops out.
	s.CompleteTask(b.ID)
	last, _ = s.LastOpened()
	if last == nil || last.ID != a.ID {
		t.Fatalf("last after complete = %v", last)
	}
}

func TestQuickCaptureCreatesInbox(t *testing.T) {
	s, done := svc(t)
	defer done()
	tk, err := s.QuickCapture("remember the milk")
	if err != nil {
		t.Fatal(err)
	}
	lists, _ := s.Lists()
	found := false
	for _, l := range lists {
		if l.Name == "Inbox" && l.ID == tk.ListID {
			found = true
		}
	}
	if !found {
		t.Fatalf("inbox/list: %+v %+v", lists, tk)
	}
	// Second capture reuses the same inbox.
	tk2, _ := s.QuickCapture("another")
	if tk2.ListID != tk.ListID {
		t.Fatal("multiple inboxes created")
	}
}

func TestBreakdown(t *testing.T) {
	s, done := svc(t)
	defer done()
	l := mustList(t, s, "L")
	p := mustTask(t, s, l.ID, nil, "Prepare the spare bedroom")
	kids, err := s.Breakdown(p.ID, []string{"Remove rubbish", "  ", "Collect dirty laundry", "Vacuum floor"})
	if err != nil {
		t.Fatal(err)
	}
	if len(kids) != 3 {
		t.Fatalf("kids = %d", len(kids))
	}
	got, _ := s.TasksIn(l.ID, &p.ID)
	if len(got) != 3 || got[0].Title != "Remove rubbish" || got[2].Title != "Vacuum floor" {
		t.Fatalf("subtasks = %+v", got)
	}
}

func TestHome(t *testing.T) {
	s, done := svc(t)
	defer done()
	l := mustList(t, s, "L")
	tk := mustTask(t, s, l.ID, nil, "due thing")
	today := s.Today()
	s.UpdateTask(tk.ID, "due thing", "", &today, PriorityNormal)
	s.SetFocus(tk.ID, true)
	s.Detail(tk.ID)

	h, err := s.Home()
	if err != nil {
		t.Fatal(err)
	}
	if h.InboxID == 0 || len(h.DueToday) != 1 || len(h.FocusTasks) != 1 ||
		h.LastOpened == nil || h.LastOpened.ID != tk.ID {
		t.Fatalf("home = %+v", h)
	}
}

func TestFocusTaskPersistence(t *testing.T) {
	s, done := svc(t)
	defer done()
	l := mustList(t, s, "L")
	tk := mustTask(t, s, l.ID, nil, "x")
	if err := s.SetFocusTaskID(tk.ID); err != nil {
		t.Fatal(err)
	}
	id, _ := s.FocusTaskID()
	if id != tk.ID {
		t.Fatalf("focus id = %d", id)
	}
	s.SetFocusTaskID(0)
	id, _ = s.FocusTaskID()
	if id != 0 {
		t.Fatalf("cleared focus id = %d", id)
	}
}
