package main

import (
	"os"
	"strings"
	"testing"
)

func TestRecommend(t *testing.T) {
	if Recommend(200, 1) != "automate_now" || Recommend(40, 15) != "pilot" || Recommend(5, 100) != "keep_manual" {
		t.Fatal("recommendation bands")
	}
	if Recommend(100, -1) != "keep_manual" {
		t.Fatal("never pays back should stay manual")
	}
}

func TestSimulateDemo(t *testing.T) {
	s, err := Simulate(DemoTasks(), DemoShiftMinutes)
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 6 || s.SavedMinutes != 730 || s.SavedHours != 12.17 || s.AutomateNow != 5 {
		t.Fatalf("%+v", s)
	}
	if s.BestTask != "Torque log transcription" || s.Queue[0].SavedMinutes != 210 {
		t.Fatalf("queue head: %+v", s.Queue[0])
	}
	if s.Queue[5].CumulativeSaved != 730 || s.TotalRuns != 210 {
		t.Fatalf("cumulative/runs: %+v %d", s.Queue[5], s.TotalRuns)
	}
	if s.Conflicts != 0 || len(s.Events) != 210 {
		t.Fatalf("demo simulation conflicts=%d events=%d", s.Conflicts, len(s.Events))
	}
}

func TestSimulateConflictDetection(t *testing.T) {
	tasks := []Task{
		{Name: "A", Station: "Packing", Trigger: "batch", ManualMinutes: 10, AutomatedMinutes: 30, RunsPerShift: 16, SetupMinutes: 60},
		{Name: "B", Station: "Packing", Trigger: "sensor", ManualMinutes: 10, AutomatedMinutes: 30, RunsPerShift: 16, SetupMinutes: 60},
	}
	s, err := Simulate(tasks, 480)
	if err != nil {
		t.Fatal(err)
	}
	if s.Conflicts == 0 {
		t.Fatal("overlapping same-station runs must conflict")
	}
	// offsetting B by half the spacing removes the overlap
	tasks[1].OffsetMinutes = 30
	// spacing is 30 and duration 30, so B at 30..60 vs A 30..60 still overlaps;
	// shorten automated time instead to prove the offset path is honoured
	tasks[0].AutomatedMinutes = 10
	tasks[1].AutomatedMinutes = 10
	tasks[1].OffsetMinutes = 15
	s, err = Simulate(tasks, 480)
	if err != nil || s.Conflicts != 0 {
		t.Fatalf("offset schedule should be conflict-free: %+v %v", s.Conflicts, err)
	}
}

func TestSimulateErrors(t *testing.T) {
	if _, err := Simulate(nil, 480); err == nil {
		t.Fatal("empty should fail")
	}
	bad := []Task{{Name: "X", Station: "S", Trigger: "telepathy", ManualMinutes: 1, RunsPerShift: 1}}
	if _, err := Simulate(bad, 480); err == nil {
		t.Fatal("invalid trigger should fail")
	}
	bad[0].Trigger = "manual"
	bad[0].ManualMinutes = -1
	if _, err := Simulate(bad, 480); err == nil {
		t.Fatal("negative minutes should fail")
	}
	bad[0].ManualMinutes = 1
	bad[0].RunsPerShift = 0
	if _, err := Simulate(bad, 480); err == nil {
		t.Fatal("zero runs should fail")
	}
	dup := []Task{
		{Name: "X", Station: "S", Trigger: "manual", ManualMinutes: 1, RunsPerShift: 1},
		{Name: "X", Station: "S", Trigger: "manual", ManualMinutes: 1, RunsPerShift: 1},
	}
	if _, err := Simulate(dup, 480); err == nil {
		t.Fatal("duplicate task should fail")
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoTasks(), DemoShiftMinutes), ChartSVG(DemoTasks(), DemoShiftMinutes)
	if a != b || !strings.Contains(a, "Torque log transcription") || !strings.Contains(a, "730 min") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1228-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "belt", "queue", "indicators", "simulate", "limits", "automate_now", "conflicts"} {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
