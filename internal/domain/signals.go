package domain

import "time"

// Diagnose adds only actionable local signals. Remote runners have no local telemetry.
func Diagnose(s *Snapshot) {
	for i := range s.Runners {
		row := &s.Runners[i]
		if row.Remote {
			continue
		}
		for _, j := range s.Active {
			if !Matches(*row, j) || j.Status != StatusInProgress {
				continue
			}
			last := maxTime(j.StartedAt, row.LastActivity)
			for _, step := range j.Steps {
				if step.Status == StatusInProgress {
					last = maxTime(last, step.StartedAt)
				}
			}
			row.diagnose(*s, j, last)
		}
		canceled := 0
		for _, j := range s.Recent {
			if Matches(*row, j) && j.Conclusion == ConclusionCancelled && j.Started() && s.At.Sub(j.FinishedAt) <= 90*time.Minute {
				canceled++
			}
		}
		if canceled >= 2 && row.Signal == "" {
			row.Signal = "Repeated cancellations"
			row.Advice = "Compare durations with the workflow timeout. Check for superseded runs and cleanup failures."
		}
	}
}
func (row *Runner) diagnose(s Snapshot, j Job, last time.Time) {
	if row.Busy && len(s.Problems) == 0 && !row.LastActivity.IsZero() && s.At.Sub(last) >= 5*time.Minute && j.Ran(s.At) >= max(10*time.Minute, 2*time.Duration(j.UsualSec)*time.Second) {
		switch {
		case row.Usage == nil || s.Usage == nil || s.At.Sub(s.Usage.At) > 15*time.Second:
			row.Signal = "Quiet job"
			row.Advice = "No recent log or step change. CPU unavailable. Inspect the active step before retrying."
		case row.Usage.CPU < 0.02:
			row.Signal = "Check progress"
			row.Advice = "Low CPU and no log or step change for five minutes. Check the test process and cleanup before retrying."
		}
	}
}

func maxTime(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
