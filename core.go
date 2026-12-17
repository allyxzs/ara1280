package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// AgendaItem is one timed topic inside a meeting.
type AgendaItem struct {
	Topic   string `json:"topic"`
	Minutes int    `json:"minutes"`
}

// Action is a follow-up task born in a meeting.
type Action struct {
	Task  string `json:"task"`
	Owner string `json:"owner"`
	Due   string `json:"due"` // YYYY-MM-DD
	Done  bool   `json:"done"`
}

// Meeting is one scheduled meeting with its process artefacts.
type Meeting struct {
	Title        string       `json:"title"`
	Start        string       `json:"start"` // YYYY-MM-DDTHH:MM
	DurationMin  int          `json:"duration_min"`
	Participants []string     `json:"participants"`
	HourlyCost   float64      `json:"hourly_cost"` // average cost per participant-hour
	Agenda       []AgendaItem `json:"agenda"`
	Decisions    []string     `json:"decisions"`
	Actions      []Action     `json:"actions"`
}

// Input is the request payload: a reference date plus the week's meetings.
type Input struct {
	ReferenceDate string    `json:"reference_date"` // YYYY-MM-DD
	Meetings      []Meeting `json:"meetings"`
}

// MeetingReport holds the per-meeting indicators.
type MeetingReport struct {
	Title        string       `json:"title"`
	Start        string       `json:"start"`
	Day          string       `json:"day"`
	Time         string       `json:"time"`
	DurationMin  int          `json:"duration_min"`
	Participants []string     `json:"participants"`
	Agenda       []AgendaItem `json:"agenda"`
	AgendaMin    int          `json:"agenda_min"`
	CoveragePct  float64      `json:"coverage_pct"`
	Cost         float64      `json:"cost"`
	Decisions    int          `json:"decisions"`
	HasAgenda    bool         `json:"has_agenda"`
	HasDecision  bool         `json:"has_decision"`
	OverlapsWith []string     `json:"overlaps_with"`
}

// ActionReport is an action flattened with its source meeting.
type ActionReport struct {
	Task    string `json:"task"`
	Owner   string `json:"owner"`
	Due     string `json:"due"`
	Done    bool   `json:"done"`
	Meeting string `json:"meeting"`
	Overdue bool   `json:"overdue"`
}

// Conflict is a pair of meetings overlapping in time.
type Conflict struct {
	A string `json:"a"`
	B string `json:"b"`
}

// Summary aggregates the whole set (treated as one working week).
type Summary struct {
	ReferenceDate  string          `json:"reference_date"`
	Count          int             `json:"count"`
	TotalMin       int             `json:"total_min"`
	WeeklyHours    float64         `json:"weekly_hours"`
	PersonHours    float64         `json:"person_hours"`
	EstimatedCost  float64         `json:"estimated_cost"`
	AgendaMin      int             `json:"agenda_min"`
	CoveragePct    float64         `json:"coverage_pct"`
	NoAgenda       int             `json:"no_agenda"`
	NoDecision     int             `json:"no_decision"`
	ActionsTotal   int             `json:"actions_total"`
	ActionsDone    int             `json:"actions_done"`
	ActionsPending int             `json:"actions_pending"`
	ActionsOverdue int             `json:"actions_overdue"`
	Conflicts      []Conflict      `json:"conflicts"`
	Meetings       []MeetingReport `json:"meetings"`
	OverdueActions []ActionReport  `json:"overdue_actions"`
	PendingActions []ActionReport  `json:"pending_actions"`
	Suggestions    []string        `json:"suggestions"` // stable codes, e.g. "add_agenda:Sync"
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// Plan validates the input and computes meeting-process indicators.
func Plan(in Input) (Summary, error) {
	if len(in.Meetings) == 0 {
		return Summary{}, fmt.Errorf("no meetings provided")
	}
	ref, err := time.Parse("2006-01-02", in.ReferenceDate)
	if err != nil {
		return Summary{}, fmt.Errorf("reference_date must be YYYY-MM-DD")
	}
	type span struct {
		title      string
		start, end time.Time
	}
	spans := make([]span, 0, len(in.Meetings))
	s := Summary{ReferenceDate: in.ReferenceDate, Count: len(in.Meetings),
		Conflicts: []Conflict{}, Meetings: []MeetingReport{},
		OverdueActions: []ActionReport{}, PendingActions: []ActionReport{}, Suggestions: []string{}}
	var personMin float64
	for _, m := range in.Meetings {
		if strings.TrimSpace(m.Title) == "" {
			return Summary{}, fmt.Errorf("meeting title is required")
		}
		if m.DurationMin <= 0 {
			return Summary{}, fmt.Errorf("meeting %q: duration_min must be positive", m.Title)
		}
		if len(m.Participants) == 0 {
			return Summary{}, fmt.Errorf("meeting %q: at least one participant", m.Title)
		}
		if m.HourlyCost < 0 {
			return Summary{}, fmt.Errorf("meeting %q: hourly_cost cannot be negative", m.Title)
		}
		start, err := time.Parse("2006-01-02T15:04", m.Start)
		if err != nil {
			return Summary{}, fmt.Errorf("meeting %q: start must be YYYY-MM-DDTHH:MM", m.Title)
		}
		agendaMin := 0
		for _, a := range m.Agenda {
			if a.Minutes < 0 {
				return Summary{}, fmt.Errorf("meeting %q: agenda minutes cannot be negative", m.Title)
			}
			agendaMin += a.Minutes
		}
		cost := float64(m.DurationMin) / 60 * float64(len(m.Participants)) * m.HourlyCost
		coverage := float64(agendaMin) / float64(m.DurationMin) * 100
		rep := MeetingReport{
			Title: m.Title, Start: m.Start, Day: start.Format("2006-01-02"),
			Time: start.Format("15:04"), DurationMin: m.DurationMin,
			Participants: m.Participants, Agenda: m.Agenda, AgendaMin: agendaMin,
			CoveragePct: round2(coverage), Cost: round2(cost),
			Decisions: len(m.Decisions), HasAgenda: len(m.Agenda) > 0,
			HasDecision: len(m.Decisions) > 0, OverlapsWith: []string{},
		}
		if rep.Agenda == nil {
			rep.Agenda = []AgendaItem{}
		}
		s.Meetings = append(s.Meetings, rep)
		spans = append(spans, span{m.Title, start, start.Add(time.Duration(m.DurationMin) * time.Minute)})
		s.TotalMin += m.DurationMin
		s.AgendaMin += agendaMin
		s.EstimatedCost += cost
		personMin += float64(m.DurationMin * len(m.Participants))
		if !rep.HasAgenda {
			s.NoAgenda++
		}
		if !rep.HasDecision {
			s.NoDecision++
		}
		for _, a := range m.Actions {
			due, err := time.Parse("2006-01-02", a.Due)
			if err != nil {
				return Summary{}, fmt.Errorf("action %q: due must be YYYY-MM-DD", a.Task)
			}
			s.ActionsTotal++
			ar := ActionReport{Task: a.Task, Owner: a.Owner, Due: a.Due, Done: a.Done,
				Meeting: m.Title, Overdue: !a.Done && due.Before(ref)}
			if a.Done {
				s.ActionsDone++
			} else {
				s.ActionsPending++
				s.PendingActions = append(s.PendingActions, ar)
				if ar.Overdue {
					s.ActionsOverdue++
					s.OverdueActions = append(s.OverdueActions, ar)
				}
			}
		}
	}
	// Conflicts: any overlapping pair (touching endpoints do not conflict).
	for i := 0; i < len(spans); i++ {
		for j := i + 1; j < len(spans); j++ {
			if spans[i].start.Before(spans[j].end) && spans[j].start.Before(spans[i].end) {
				s.Conflicts = append(s.Conflicts, Conflict{A: spans[i].title, B: spans[j].title})
				s.Meetings[i].OverlapsWith = append(s.Meetings[i].OverlapsWith, spans[j].title)
				s.Meetings[j].OverlapsWith = append(s.Meetings[j].OverlapsWith, spans[i].title)
			}
		}
	}
	sort.SliceStable(s.Meetings, func(i, j int) bool { return s.Meetings[i].Start < s.Meetings[j].Start })
	sort.SliceStable(s.OverdueActions, func(i, j int) bool { return s.OverdueActions[i].Due < s.OverdueActions[j].Due })
	sort.SliceStable(s.PendingActions, func(i, j int) bool { return s.PendingActions[i].Due < s.PendingActions[j].Due })
	s.WeeklyHours = round2(float64(s.TotalMin) / 60)
	s.PersonHours = round2(personMin / 60)
	s.EstimatedCost = round2(s.EstimatedCost)
	if s.TotalMin > 0 {
		s.CoveragePct = round2(float64(s.AgendaMin) / float64(s.TotalMin) * 100)
	}
	// Deterministic organization suggestions (codes; UI/CLI translate).
	for _, r := range s.Meetings {
		if !r.HasAgenda {
			s.Suggestions = append(s.Suggestions, "add_agenda:"+r.Title)
		} else if r.CoveragePct < 70 {
			s.Suggestions = append(s.Suggestions, "fill_agenda:"+r.Title)
		} else if r.CoveragePct > 100 {
			s.Suggestions = append(s.Suggestions, "trim_agenda:"+r.Title)
		}
		if !r.HasDecision {
			s.Suggestions = append(s.Suggestions, "record_decision:"+r.Title)
		}
		if r.DurationMin >= 90 {
			s.Suggestions = append(s.Suggestions, "shorten:"+r.Title)
		}
		if len(r.Participants) >= 9 {
			s.Suggestions = append(s.Suggestions, "shrink_invite:"+r.Title)
		}
	}
	for _, c := range s.Conflicts {
		s.Suggestions = append(s.Suggestions, "resolve_conflict:"+c.A+" × "+c.B)
	}
	if s.ActionsOverdue > 0 {
		s.Suggestions = append(s.Suggestions, fmt.Sprintf("chase_overdue:%d", s.ActionsOverdue))
	}
	if s.WeeklyHours > 12 {
		s.Suggestions = append(s.Suggestions, "protect_focus_time")
	}
	return s, nil
}

// DemoInput is fictional, fixed data for the week of 2026-12-14,
// with 2026-12-17 as the reference date.
func DemoInput() Input {
	return Input{
		ReferenceDate: "2026-12-17",
		Meetings: []Meeting{
			{Title: "Weekly planning", Start: "2026-12-14T09:00", DurationMin: 60,
				Participants: []string{"Ana", "Bruno", "Carla", "Diego"}, HourlyCost: 80,
				Agenda:    []AgendaItem{{"Goals", 15}, {"Priorities", 30}, {"Risks", 10}},
				Decisions: []string{"Freeze scope on Friday"},
				Actions: []Action{
					{Task: "Publish roadmap draft", Owner: "Ana", Due: "2026-12-16", Done: false},
					{Task: "Book user interviews", Owner: "Bruno", Due: "2026-12-18", Done: false},
				}},
			{Title: "Design review", Start: "2026-12-15T10:00", DurationMin: 45,
				Participants: []string{"Carla", "Elisa", "Fabio"}, HourlyCost: 90,
				Agenda:    []AgendaItem{{"Prototype walkthrough", 25}, {"Feedback", 15}},
				Decisions: []string{"Adopt variant B"},
				Actions:   []Action{{Task: "Export final screens", Owner: "Elisa", Due: "2026-12-15", Done: true}}},
			{Title: "Status sync", Start: "2026-12-16T11:00", DurationMin: 30,
				Participants: []string{"Ana", "Bruno", "Carla", "Diego", "Elisa", "Fabio"}, HourlyCost: 75,
				Agenda: []AgendaItem{}, Decisions: []string{},
				Actions: []Action{{Task: "Update status board", Owner: "Diego", Due: "2026-12-16", Done: false}}},
			{Title: "Budget committee", Start: "2026-12-16T11:15", DurationMin: 60,
				Participants: []string{"Ana", "Gabi", "Heitor"}, HourlyCost: 120,
				Agenda:    []AgendaItem{{"Q1 budget", 40}, {"Hiring plan", 25}},
				Decisions: []string{"Approve Q1 budget"},
				Actions:   []Action{{Task: "Send approved budget", Owner: "Gabi", Due: "2026-12-19", Done: false}}},
			{Title: "Retrospective", Start: "2026-12-17T14:00", DurationMin: 90,
				Participants: []string{"Ana", "Bruno", "Carla", "Diego", "Elisa", "Fabio", "Gabi", "Heitor", "Igor"}, HourlyCost: 70,
				Agenda:    []AgendaItem{{"What worked", 30}, {"What hurt", 30}, {"Experiments", 20}},
				Decisions: []string{},
				Actions:   []Action{{Task: "Write retro notes", Owner: "Igor", Due: "2026-12-18", Done: false}}},
			{Title: "Client kickoff", Start: "2026-12-18T09:30", DurationMin: 60,
				Participants: []string{"Ana", "Carla", "Heitor"}, HourlyCost: 110,
				Agenda:    []AgendaItem{{"Introductions", 10}, {"Scope", 35}, {"Next steps", 10}},
				Decisions: []string{"Weekly demo on Fridays"},
				Actions:   []Action{}},
		},
	}
}
