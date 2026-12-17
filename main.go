package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1228 — Industrial Production Assistant (demo, 2026-12-17)",
		"pt": "ARA 1228 — Assistente de Produção Industrial (demo, 2026-12-17)",
		"es": "ARA 1228 — Asistente de Producción Industrial (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	for _, r := range s.Queue {
		fmt.Printf("#%d %-28s %-11s %-8s %3d runs  manual %6.1f -> auto %6.1f min  saved %6.1f min (%5.1f%%)  payback %.2f shifts  %s\n",
			r.QueuePosition, r.Name, r.Station, r.Trigger, r.RunsPerShift,
			r.ManualTotal, r.AutomatedTotal, r.SavedMinutes, r.SavingsPct, r.PaybackShifts, r.Recommendation)
	}
	fmt.Printf("saved %.1f min (%.2f h) per %.0f-min shift · %.1f%% of manual time · %d automate-now · %d runs · %d station conflicts\n",
		s.SavedMinutes, s.SavedHours, s.ShiftMinutes, s.SavingsPct, s.AutomateNow, s.TotalRuns, s.Conflicts)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1228 1.0.0")
	case "demo":
		s, err := Simulate(DemoTasks(), DemoShiftMinutes)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "simulate", "simular":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1228 simulate exemplo/tarefas.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req simulateRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Simulate(req.Tasks, req.ShiftMinutes)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoTasks(), DemoShiftMinutes)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | simulate <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
