package main

import (
	"fmt"
	"math"
	"sort"
)

// Task is one repetitive production task that could be automated.
// Minutes are per run; the agent only plans/simulates — it never runs
// external commands and never controls machines or PLCs.
type Task struct {
	Name             string  `json:"name"`
	Station          string  `json:"station"`
	Trigger          string  `json:"trigger"` // schedule|sensor|batch|manual
	ManualMinutes    float64 `json:"manual_minutes"`
	AutomatedMinutes float64 `json:"automated_minutes"`
	RunsPerShift     int     `json:"runs_per_shift"`
	SetupMinutes     float64 `json:"setup_minutes"`  // one-time automation setup effort
	OffsetMinutes    float64 `json:"offset_minutes"` // first run offset inside the shift
}

type TaskReport struct {
	Name            string  `json:"name"`
	Station         string  `json:"station"`
	Trigger         string  `json:"trigger"`
	RunsPerShift    int     `json:"runs_per_shift"`
	ManualTotal     float64 `json:"manual_total_minutes"`
	AutomatedTotal  float64 `json:"automated_total_minutes"`
	SavedMinutes    float64 `json:"saved_minutes"`
	SavingsPct      float64 `json:"savings_pct"`
	PaybackShifts   float64 `json:"payback_shifts"` // -1 when it never pays back
	Recommendation  string  `json:"recommendation"` // automate_now|pilot|keep_manual
	QueuePosition   int     `json:"queue_position"`
	CumulativeSaved float64 `json:"cumulative_saved_minutes"`
}

type Event struct {
	Task     string  `json:"task"`
	Station  string  `json:"station"`
	Trigger  string  `json:"trigger"`
	StartMin float64 `json:"start_min"`
	EndMin   float64 `json:"end_min"`
	Conflict bool    `json:"conflict"`
}

type Summary struct {
	Agent          string       `json:"agent"`
	Date           string       `json:"date"`
	ShiftMinutes   float64      `json:"shift_minutes"`
	Count          int          `json:"count"`
	TotalManual    float64      `json:"total_manual_minutes"`
	TotalAutomated float64      `json:"total_automated_minutes"`
	SavedMinutes   float64      `json:"saved_minutes"`
	SavedHours     float64      `json:"saved_hours"`
	SavingsPct     float64      `json:"savings_pct"`
	AutomateNow    int          `json:"automate_now"`
	TotalRuns      int          `json:"total_runs_per_shift"`
	Conflicts      int          `json:"station_conflicts"`
	BestTask       string       `json:"best_task"`
	Queue          []TaskReport `json:"queue"`
	Events         []Event      `json:"events"`
}

var validTriggers = map[string]bool{"schedule": true, "sensor": true, "batch": true, "manual": true}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// Recommend classifies a task by per-shift saving and setup payback.
func Recommend(savedPerShift, paybackShifts float64) string {
	switch {
	case savedPerShift >= 60 && paybackShifts >= 0 && paybackShifts <= 5:
		return "automate_now"
	case savedPerShift >= 20 && paybackShifts >= 0 && paybackShifts <= 20:
		return "pilot"
	default:
		return "keep_manual"
	}
}

// Simulate builds the automation queue (biggest saving first) and a
// deterministic shift simulation: each task's runs are spread evenly
// across the shift starting at minute 0, and overlapping automated runs
// on the same station are flagged as conflicts to reschedule.
func Simulate(tasks []Task, shiftMinutes float64) (Summary, error) {
	if len(tasks) == 0 {
		return Summary{}, fmt.Errorf("no tasks")
	}
	if shiftMinutes <= 0 {
		shiftMinutes = 480
	}
	s := Summary{Agent: "ara1228", Date: "2026-12-17", ShiftMinutes: shiftMinutes, Count: len(tasks)}
	seen := map[string]bool{}
	for _, t := range tasks {
		if t.Name == "" || t.Station == "" {
			return Summary{}, fmt.Errorf("task without name or station")
		}
		if seen[t.Name] {
			return Summary{}, fmt.Errorf("duplicate task %s", t.Name)
		}
		seen[t.Name] = true
		if !validTriggers[t.Trigger] {
			return Summary{}, fmt.Errorf("invalid trigger %q in %s (schedule|sensor|batch|manual)", t.Trigger, t.Name)
		}
		if t.ManualMinutes < 0 || t.AutomatedMinutes < 0 || t.SetupMinutes < 0 || t.OffsetMinutes < 0 {
			return Summary{}, fmt.Errorf("negative minutes in %s", t.Name)
		}
		if t.RunsPerShift <= 0 {
			return Summary{}, fmt.Errorf("runs_per_shift must be > 0 in %s", t.Name)
		}
		manual := t.ManualMinutes * float64(t.RunsPerShift)
		auto := t.AutomatedMinutes * float64(t.RunsPerShift)
		saved := manual - auto
		payback := -1.0
		if saved > 0 {
			payback = round2(t.SetupMinutes / saved)
		}
		pct := 0.0
		if manual > 0 {
			pct = round2(saved / manual * 100)
		}
		rep := TaskReport{
			Name: t.Name, Station: t.Station, Trigger: t.Trigger, RunsPerShift: t.RunsPerShift,
			ManualTotal: round2(manual), AutomatedTotal: round2(auto), SavedMinutes: round2(saved),
			SavingsPct: pct, PaybackShifts: payback, Recommendation: Recommend(saved, payback),
		}
		if rep.Recommendation == "automate_now" {
			s.AutomateNow++
		}
		s.Queue = append(s.Queue, rep)
		s.TotalManual += manual
		s.TotalAutomated += auto
		s.TotalRuns += t.RunsPerShift
	}
	sort.SliceStable(s.Queue, func(i, j int) bool {
		if s.Queue[i].SavedMinutes != s.Queue[j].SavedMinutes {
			return s.Queue[i].SavedMinutes > s.Queue[j].SavedMinutes
		}
		return s.Queue[i].Name < s.Queue[j].Name
	})
	cum := 0.0
	for i := range s.Queue {
		cum += s.Queue[i].SavedMinutes
		s.Queue[i].QueuePosition = i + 1
		s.Queue[i].CumulativeSaved = round2(cum)
	}
	s.BestTask = s.Queue[0].Name
	s.TotalManual = round2(s.TotalManual)
	s.TotalAutomated = round2(s.TotalAutomated)
	s.SavedMinutes = round2(s.TotalManual - s.TotalAutomated)
	s.SavedHours = round2(s.SavedMinutes / 60)
	if s.TotalManual > 0 {
		s.SavingsPct = round2(s.SavedMinutes / s.TotalManual * 100)
	}
	// Deterministic event simulation over the shift.
	byName := map[string]Task{}
	for _, t := range tasks {
		byName[t.Name] = t
	}
	for _, rep := range s.Queue {
		t := byName[rep.Name]
		spacing := shiftMinutes / float64(t.RunsPerShift)
		for run := 0; run < t.RunsPerShift; run++ {
			start := t.OffsetMinutes + float64(run)*spacing
			if start >= shiftMinutes {
				continue
			}
			s.Events = append(s.Events, Event{
				Task: t.Name, Station: t.Station, Trigger: t.Trigger,
				StartMin: round2(start), EndMin: round2(start + t.AutomatedMinutes),
			})
		}
	}
	sort.SliceStable(s.Events, func(i, j int) bool {
		if s.Events[i].StartMin != s.Events[j].StartMin {
			return s.Events[i].StartMin < s.Events[j].StartMin
		}
		if s.Events[i].Station != s.Events[j].Station {
			return s.Events[i].Station < s.Events[j].Station
		}
		return s.Events[i].Task < s.Events[j].Task
	})
	busyUntil := map[string]float64{}
	for i := range s.Events {
		ev := &s.Events[i]
		if until, ok := busyUntil[ev.Station]; ok && ev.StartMin < until {
			ev.Conflict = true
			s.Conflicts++
		}
		if ev.EndMin > busyUntil[ev.Station] {
			busyUntil[ev.Station] = ev.EndMin
		}
	}
	return s, nil
}

func DemoTasks() []Task {
	return []Task{
		{"Label printing & check", "Packing", "batch", 6, 1, 40, 180, 4},
		{"Torque log transcription", "Assembly", "sensor", 4, 0.5, 60, 240, 0},
		{"Pallet counting", "Warehouse", "sensor", 9, 2, 16, 300, 0},
		{"Quality photo sorting", "Inspection", "batch", 12, 3, 12, 420, 0},
		{"Shift report spreadsheet", "Office", "schedule", 35, 5, 2, 120, 0},
		{"Box seal inspection", "Packing", "sensor", 3, 2.5, 80, 600, 0},
	}
}

const DemoShiftMinutes = 480.0
