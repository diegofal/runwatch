package domain

import (
	"strings"
	"testing"
	"time"
)

func TestFleetSignals(t *testing.T) {
	now := time.Now()
	j := Job{Repo: "example/app", Name: "test", Runner: "a", Status: StatusInProgress, StartedAt: now.Add(-21 * time.Minute), UsualSec: 400, Steps: []Step{{Name: "browser", Status: StatusInProgress, StartedAt: now.Add(-20 * time.Minute)}}}
	r := Runner{Name: "a", Repo: j.Repo, State: ServiceRunning, Busy: true, Usage: &RunnerUsage{CPU: 0.001}, LastActivity: now.Add(-12 * time.Minute)}
	s := Snapshot{At: now, Runners: []Runner{r}, Active: []Job{j}, Usage: &Usage{At: now}}
	check := func(want string) {
		t.Helper()
		v := s
		v.Runners = append([]Runner{}, s.Runners...)
		Diagnose(&v)
		if len(v.Runners) != 1 || v.Runners[0].Signal != want {
			t.Fatalf("want %s: %+v", want, v)
		}
	}
	check("Check progress")
	// Trouble in another repository, or an unreadable runner list, hides nothing this signal reads.
	s.Problems = []Problem{{Source: "github example/other", Repo: "example/other"}, {Source: "github example/app", Repo: "example/app", Inventory: true}}
	check("Check progress")
	s.Problems = []Problem{{Source: "github example/app", Repo: "example/app"}}
	check("")
	s.Problems = []Problem{{Source: "this PC"}}
	check("")
	s.Problems = nil
	s.Runners[0].LastActivity = now
	check("")
	s.Runners[0].LastActivity = r.LastActivity
	s.Runners[0].Usage = &RunnerUsage{CPU: 1}
	check("")
	s.Runners[0].Usage = nil
	check("Quiet job")
	s.Active[0].Steps[0].StartedAt = now.Add(-time.Minute)
	check("")
	s.Active = nil
	s.Runners[0].Busy = false
	j.Status = StatusCompleted
	j.Conclusion = ConclusionCancelled
	j.FinishedAt = now
	s.Recent = []Job{j, j}
	check("Repeated cancellations")
	s.Recent[0].Repo = "example/other"
	check("")
	s.Problems = []Problem{{Text: "sensitive error"}}
	Diagnose(&s)
	if strings.Contains(s.Runners[0].Signal, "sensitive") {
		t.Fatal(s)
	}
}
