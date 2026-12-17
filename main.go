package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var suggestionText = map[string]map[string]string{
	"en": {"add_agenda": "Add an agenda to", "fill_agenda": "Agenda covers little of", "trim_agenda": "Agenda overflows", "record_decision": "Record a decision (or cancel) for", "shorten": "Consider shortening", "shrink_invite": "Trim the invite list of", "resolve_conflict": "Resolve the overlap", "chase_overdue": "Chase overdue actions:", "protect_focus_time": "Weekly meeting load is high — protect focus time."},
	"pt": {"add_agenda": "Adicione uma pauta a", "fill_agenda": "A pauta cobre pouco de", "trim_agenda": "A pauta estoura", "record_decision": "Registre uma decisão (ou cancele)", "shorten": "Considere encurtar", "shrink_invite": "Reduza os convidados de", "resolve_conflict": "Resolva a sobreposição", "chase_overdue": "Cobre ações vencidas:", "protect_focus_time": "Carga semanal alta — proteja tempo de foco."},
	"es": {"add_agenda": "Añade una agenda a", "fill_agenda": "La agenda cubre poco de", "trim_agenda": "La agenda desborda", "record_decision": "Registra una decisión (o cancela)", "shorten": "Considera acortar", "shrink_invite": "Reduce los invitados de", "resolve_conflict": "Resuelve el solape", "chase_overdue": "Reclama acciones vencidas:", "protect_focus_time": "Carga semanal alta: protege tiempo de foco."},
}

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1280 — Meeting Manager (demo week, reference 2026-12-17)",
		"pt": "ARA 1280 — Gestor de Reuniões (semana demo, referência 2026-12-17)",
		"es": "ARA 1280 — Gestor de Reuniones (semana demo, referencia 2026-12-17)"}
	fmt.Println(titles[lang])
	for _, m := range s.Meetings {
		fmt.Printf("- %s %s  %-18s %3d min  %d people  agenda %3d min (%5.1f%%)  cost %7.2f  decisions %d\n",
			m.Day, m.Time, m.Title, m.DurationMin, len(m.Participants), m.AgendaMin, m.CoveragePct, m.Cost, m.Decisions)
	}
	fmt.Printf("meetings %d · weekly %.2f h · person-hours %.2f · estimated cost %.2f · agenda coverage %.1f%%\n",
		s.Count, s.WeeklyHours, s.PersonHours, s.EstimatedCost, s.CoveragePct)
	fmt.Printf("no agenda %d · no decision %d · conflicts %d · actions %d done / %d pending / %d overdue\n",
		s.NoAgenda, s.NoDecision, len(s.Conflicts), s.ActionsDone, s.ActionsPending, s.ActionsOverdue)
	for _, a := range s.OverdueActions {
		fmt.Printf("  overdue: %s (%s, due %s, from %s)\n", a.Task, a.Owner, a.Due, a.Meeting)
	}
	for _, sug := range s.Suggestions {
		code, rest, _ := strings.Cut(sug, ":")
		fmt.Printf("  suggestion: %s %s\n", suggestionText[lang][code], rest)
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func run(cmd string, args []string, lang string) error {
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1280 1.0.0")
	case "demo":
		s, err := Plan(DemoInput())
		if err != nil {
			return err
		}
		printSummary(s, lang)
	case "plan", "planejar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1280 plan exemplo/reunioes.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var in Input
		if err := json.Unmarshal(raw, &in); err != nil {
			return err
		}
		s, err := Plan(in)
		if err != nil {
			return err
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		s, err := Plan(DemoInput())
		if err != nil {
			return err
		}
		if err := os.WriteFile(out, []byte(ChartSVG(s)), 0o644); err != nil {
			return err
		}
		fmt.Println("wrote", out)
	case "serve":
		return serve()
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | plan <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
	return nil
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	if err := run(cmd, args, langArg(args)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
