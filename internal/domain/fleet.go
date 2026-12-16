package domain

import "time"

// FleetHost carries display data only. No service paths, commands, raw errors,
// authentication material or job logs cross the machine boundary.
type FleetHost struct {
	Name     string        `json:"name,omitempty"`
	At       time.Time     `json:"at"`
	Runners  []FleetRunner `json:"runners"`
	Degraded bool          `json:"degraded,omitempty"`
	Stale    bool          `json:"stale,omitempty"`
	Local    bool          `json:"local,omitempty"`
}
type FleetRunner struct {
	Name   string     `json:"name"`
	Repo   string     `json:"repo"`
	Kind   string     `json:"kind"`
	State  string     `json:"state"`
	Signal string     `json:"signal,omitempty"`
	Advice string     `json:"advice,omitempty"`
	Jobs   []FleetJob `json:"jobs"`
}
type FleetJob struct {
	ID      int64     `json:"id"`
	Name    string    `json:"name"`
	Result  string    `json:"result"`
	Started time.Time `json:"started"`
	End     time.Time `json:"end,omitzero"`
	Usual   int       `json:"usual,omitempty"`
	Step    string    `json:"step,omitempty"`
}

func fleetRow(r Runner) FleetRunner {
	row := FleetRunner{Name: r.Name, Repo: r.Repo, Kind: "Folder", State: "Unknown", Jobs: []FleetJob{}}
	if r.Service != "" {
		row.Kind = "Service"
	} else if r.PID > 0 {
		row.Kind = "Listener"
	}
	switch {
	case r.Problem != "":
		row.Signal = "Read failed"
	case r.State == ServiceStopped:
		row.State = "Stopped"
	case r.Busy:
		row.State = "Running"
	case r.State == ServiceRunning:
		row.State = "Idle"
	}

	return row
}

func (row *FleetRunner) add(s Snapshot, r Runner, j Job) {

	if j.Runner != r.Name || j.Repo != r.Repo || !j.Started() {
		return
	}
	job := FleetJob{ID: j.ID, Name: j.Name, Started: j.StartedAt, End: j.FinishedAt, Result: j.Conclusion, Usual: j.UsualSec}
	if j.Status == StatusInProgress {
		job.Result = "running"
		last := maxTime(j.StartedAt, r.LastActivity)
		for _, step := range j.Steps {
			if step.Status == StatusInProgress {
				job.Step = step.Name
				last = maxTime(last, step.StartedAt)
			}
		}

		row.diagnose(s, r, j, last)
	}
	row.Jobs = append(row.Jobs, job)
}

func (row *FleetRunner) diagnose(s Snapshot, r Runner, j Job, last time.Time) {
	if row.State == "Running" && len(s.Problems) == 0 && !r.LastActivity.IsZero() && s.At.Sub(last) >= 5*time.Minute && j.Ran(s.At) >= max(10*time.Minute, 2*time.Duration(j.UsualSec)*time.Second) {
		switch {
		case r.Usage == nil || s.Usage == nil || s.At.Sub(s.Usage.At) > 15*time.Second:
			row.Signal = "Quiet job"
			row.Advice = "No recent log or step change. CPU unavailable. Inspect the active step before retrying."
		case r.Usage.CPU < 0.02:
			row.Signal = "Check progress"
			row.Advice = "Low CPU and no log or step change for five minutes. Check the test process and cleanup before retrying."
		}
	}
}

func ProjectFleet(s Snapshot) FleetHost {
	host := FleetHost{At: s.At, Degraded: len(s.Problems) > 0, Runners: []FleetRunner{}}
	for _, r := range s.Runners {
		row := fleetRow(r)
		for _, j := range s.Active {
			row.add(s, r, j)
		}
		canceled := 0
		for _, j := range s.Recent {
			if j.FinishedAt.Before(s.At.Add(-90 * time.Minute)) {
				continue
			}
			row.add(s, r, j)
			if j.Runner == r.Name && j.Repo == r.Repo && j.Conclusion == ConclusionCancelled && j.Started() {
				canceled++
			}
		}
		if canceled >= 2 && row.Signal == "" {
			row.Signal = "Repeated cancellations"
			row.Advice = "Compare durations with the workflow timeout. Check for superseded runs and cleanup failures."
		}
		host.Runners = append(host.Runners, row)
	}
	return host
}
func maxTime(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
