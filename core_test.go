package main

import (
	"strings"
	"testing"
)

func TestDemoTotals(t *testing.T) {
	s, err := Plan(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 6 || s.TotalMin != 345 || s.WeeklyHours != 5.75 {
		t.Fatalf("count/total/weekly: %d %d %.2f", s.Count, s.TotalMin, s.WeeklyHours)
	}
	if s.PersonHours != 28.75 {
		t.Fatalf("person-hours %.2f", s.PersonHours)
	}
	// 320 + 202.5 + 225 + 360 + 945 + 330
	if s.EstimatedCost != 2382.50 {
		t.Fatalf("cost %.2f", s.EstimatedCost)
	}
}

func TestCoverageAndGaps(t *testing.T) {
	s, _ := Plan(DemoInput())
	if s.AgendaMin != 295 || s.CoveragePct != 85.51 {
		t.Fatalf("agenda %d coverage %.2f", s.AgendaMin, s.CoveragePct)
	}
	if s.NoAgenda != 1 || s.NoDecision != 2 {
		t.Fatalf("no agenda/decision %d/%d", s.NoAgenda, s.NoDecision)
	}
	for _, m := range s.Meetings {
		if m.Title == "Budget committee" && m.CoveragePct != 108.33 {
			t.Fatalf("budget coverage %.2f", m.CoveragePct)
		}
	}
}

func TestConflicts(t *testing.T) {
	s, _ := Plan(DemoInput())
	if len(s.Conflicts) != 1 || s.Conflicts[0].A != "Status sync" || s.Conflicts[0].B != "Budget committee" {
		t.Fatalf("conflicts %+v", s.Conflicts)
	}
	// Back-to-back meetings do not conflict.
	in := Input{ReferenceDate: "2026-12-17", Meetings: []Meeting{
		{Title: "A", Start: "2026-12-14T09:00", DurationMin: 60, Participants: []string{"Ana"}},
		{Title: "B", Start: "2026-12-14T10:00", DurationMin: 60, Participants: []string{"Ana"}},
	}}
	s2, err := Plan(in)
	if err != nil || len(s2.Conflicts) != 0 {
		t.Fatalf("back-to-back: %v %+v", err, s2.Conflicts)
	}
}

func TestActionsOverduePendingDone(t *testing.T) {
	s, _ := Plan(DemoInput())
	if s.ActionsTotal != 6 || s.ActionsDone != 1 || s.ActionsPending != 5 || s.ActionsOverdue != 2 {
		t.Fatalf("actions %d/%d/%d/%d", s.ActionsTotal, s.ActionsDone, s.ActionsPending, s.ActionsOverdue)
	}
	if s.OverdueActions[0].Task != "Publish roadmap draft" {
		t.Fatalf("first overdue %+v", s.OverdueActions[0])
	}
	// Due exactly on the reference date is pending, not overdue.
	for _, a := range s.PendingActions {
		if a.Due == "2026-12-17" && a.Overdue {
			t.Fatal("due on reference date marked overdue")
		}
	}
}

func TestSuggestions(t *testing.T) {
	s, _ := Plan(DemoInput())
	joined := strings.Join(s.Suggestions, "|")
	for _, want := range []string{"add_agenda:Status sync", "trim_agenda:Budget committee",
		"record_decision:Retrospective", "shorten:Retrospective", "shrink_invite:Retrospective",
		"resolve_conflict:Status sync × Budget committee", "chase_overdue:2"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing suggestion %q in %s", want, joined)
		}
	}
}

func TestValidation(t *testing.T) {
	cases := []Input{
		{ReferenceDate: "2026-12-17"},
		{ReferenceDate: "17/12/2026", Meetings: DemoInput().Meetings},
		{ReferenceDate: "2026-12-17", Meetings: []Meeting{{Title: "", Start: "2026-12-14T09:00", DurationMin: 30, Participants: []string{"Ana"}}}},
		{ReferenceDate: "2026-12-17", Meetings: []Meeting{{Title: "X", Start: "2026-12-14 09:00", DurationMin: 30, Participants: []string{"Ana"}}}},
		{ReferenceDate: "2026-12-17", Meetings: []Meeting{{Title: "X", Start: "2026-12-14T09:00", DurationMin: 0, Participants: []string{"Ana"}}}},
		{ReferenceDate: "2026-12-17", Meetings: []Meeting{{Title: "X", Start: "2026-12-14T09:00", DurationMin: 30}}},
		{ReferenceDate: "2026-12-17", Meetings: []Meeting{{Title: "X", Start: "2026-12-14T09:00", DurationMin: 30, Participants: []string{"Ana"}, HourlyCost: -1}}},
		{ReferenceDate: "2026-12-17", Meetings: []Meeting{{Title: "X", Start: "2026-12-14T09:00", DurationMin: 30, Participants: []string{"Ana"}, Actions: []Action{{Task: "t", Due: "tomorrow"}}}}},
	}
	for i, c := range cases {
		if _, err := Plan(c); err == nil {
			t.Fatalf("case %d should fail", i)
		}
	}
}

func TestMeetingsSortedByStart(t *testing.T) {
	in := DemoInput()
	in.Meetings[0], in.Meetings[5] = in.Meetings[5], in.Meetings[0]
	s, err := Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	if s.Meetings[0].Title != "Weekly planning" || s.Meetings[5].Title != "Client kickoff" {
		t.Fatalf("order %s ... %s", s.Meetings[0].Title, s.Meetings[5].Title)
	}
}

func TestChartDeterministic(t *testing.T) {
	s, _ := Plan(DemoInput())
	a, b := ChartSVG(s), ChartSVG(s)
	if a != b || !strings.Contains(a, "Weekly planning") || !strings.Contains(a, "#071a33") {
		t.Fatal("chart not deterministic or missing content")
	}
}
