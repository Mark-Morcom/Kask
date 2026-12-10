package tasks

import "testing"

func TestAssistantDeterministicGuidance(t *testing.T) {
	s, done := svc(t)
	defer done()

	// Empty workspace → the calm item, never an error.
	a, err := s.Assistant()
	if err != nil {
		t.Fatal(err)
	}
	if a.Greeting == "" || len(a.Items) != 1 || a.Items[0].Kind != "calm" {
		t.Fatalf("empty assistant: %+v", a)
	}

	l := mustList(t, s, "L")
	tk := mustTask(t, s, l.ID, nil, "today's thing")
	if err := s.UpdateTask(tk.ID, "today's thing", "", strPtr(s.Today()), 1); err != nil {
		t.Fatal(err)
	}
	a, err = s.Assistant()
	if err != nil {
		t.Fatal(err)
	}
	var today *AssistantItem
	for i := range a.Items {
		if a.Items[i].Kind == "today" {
			today = &a.Items[i]
		}
	}
	if today == nil || today.Count != 1 || today.TaskID != tk.ID {
		t.Fatalf("today item: %+v", a.Items)
	}
	if a.Greeting != "morning" && a.Greeting != "afternoon" && a.Greeting != "evening" {
		t.Fatalf("greeting: %q", a.Greeting)
	}
}

func TestAssistantRespectsScope(t *testing.T) {
	s, done := svc(t)
	defer done()
	l := mustList(t, s, "L")
	tk := mustTask(t, s, l.ID, nil, "scoped out")
	if err := s.UpdateTask(tk.ID, "scoped out", "", strPtr(s.Today()), 1); err != nil {
		t.Fatal(err)
	}
	env, err := s.CreateEnvironment("Work")
	if err != nil {
		t.Fatal(err)
	}
	// Empty scope → nothing visible → calm, not today's task.
	if _, err := s.SaveEnvironmentScope(env.ID, EnvironmentScope{Mode: "selected"}); err != nil {
		t.Fatal(err)
	}
	a, err := s.InEnvironment(env.ID).Assistant()
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Items) != 1 || a.Items[0].Kind != "calm" {
		t.Fatalf("scoped assistant leaked tasks: %+v", a.Items)
	}
}
