package core

import (
	"context"
	"errors"
	"testing"
	"time"

	"runwatch/internal/domain"
)

func TestDiscovery(t *testing.T) {
	r := newRig(t, nil)
	repo := "example/box"
	name := "timon-app-linux-123456789a"
	_, err := r.world.AddRunner(repo, name)
	r.must(err)
	r.world.SetRunnerLabels(name, "self-hosted", "linux", "timon-app-linux")
	r.w.ScanLocal(t.Context())
	// This repo has no local folder.
	r.w.runners = r.w.runners[:0]
	if err := r.w.WatchRepo(repo, true); err != nil {
		t.Fatal(err)
	}
	poll := func() domain.Snapshot { r.w.PollGitHub(context.Background()); return r.w.Snapshot() }
	s := poll()
	if len(s.Runners) != 1 || !s.Runners[0].Remote || s.Runners[0].Box != "app" || s.Summary.Online != 1 {
		t.Fatal(s)
	}
	run := r.world.Push(repo, "main", "tests")
	j := run.Jobs[0].ID
	r.must(r.world.Start(j, name))
	s = poll()
	if len(s.Active) != 1 || !s.Active[0].Remote || s.Summary.Busy != 1 {
		t.Fatal(s)
	}
	if _, err := r.w.CancelRun(t.Context(), repo, run.ID); !errors.Is(err, ErrNotAllowed) {
		t.Fatal(err)
	}
	r.advance(time.Minute)
	r.world.FailNext("/actions/runners", 403)
	s = poll()
	if len(s.Problems) == 0 || s.Summary.Busy != 1 {
		t.Fatal(s)
	}
	r.must(r.world.Finish(j, "success"))
	s = poll()
	if len(s.Recent) != 1 || s.Summary.Online != 0 || !s.Runners[0].Stale {
		t.Fatal(s)
	}
	if err := r.w.RerunJob(t.Context(), repo, j); !errors.Is(err, ErrNotAllowed) {
		t.Fatal(err)
	}
	r.must(r.w.WatchRepo(repo, false))
	if s = poll(); len(s.Runners) != 0 || len(s.Recent) != 1 {
		t.Fatal(s)
	}
}

func TestDiscoveryBoundaries(t *testing.T) {
	r := newRig(t, nil)
	r.must(r.w.WatchRepo("Example/app", true))
	r.must(r.w.WatchRepo("example/app", true))
	if s := r.refresh(); len(s.Runners) != 3 || len(s.Watched) != 1 {
		t.Fatal(s)
	}
	for _, bad := range []string{"x/..", "no", "x/y?foo", "../a"} {
		if r.w.WatchRepo(bad, true) == nil {
			t.Fatal(bad)
		}
	}
	r.w.o.SaveWatch = func([]string) error { return errors.New("read only") }
	if r.w.WatchRepo("example/app", false) == nil || len(r.w.Snapshot().Watched) != 1 {
		t.Fatal("unsaved setting applied")
	}
}

func TestBetweenPolls(t *testing.T) {
	r := newRig(t, nil)
	const repo = "example/quick"
	const name = "timon-app-linux-aabbccddee"
	_, err := r.world.AddRunner(repo, name)
	r.must(err)
	r.must(r.w.WatchRepo(repo, true))
	r.w.PollGitHub(t.Context())
	j := r.world.Push(repo, "main", "tests").Jobs[0].ID
	r.must(r.world.Start(j, name))
	r.must(r.world.Finish(j, "success"))
	for range 2 {
		r.w.PollGitHub(t.Context())
	}
	if recent := r.w.Snapshot().Recent; len(recent) != 1 || !recent[0].Remote {
		t.Fatal(recent)
	}
}

func TestFinishedRunnerKeepsItsLane(t *testing.T) {
	r := newRig(t, nil)
	const repo, name = "example/quick", "timon-app-linux-aabbccddee"
	_, err := r.world.AddRunner(repo, name)
	r.must(err)
	r.must(r.w.WatchRepo(repo, true))
	r.w.PollGitHub(t.Context())
	j := r.world.Push(repo, "main", "tests").Jobs[0].ID
	r.must(r.world.Start(j, name))
	r.must(r.world.Finish(j, "success"))
	r.world.Unregister(name)
	r.advance(time.Minute)
	for range 2 {
		r.w.PollGitHub(t.Context())
	}
	s := r.w.Snapshot()
	if len(s.Recent) != 1 || len(s.Runners) != 1 || s.Runners[0].Name != name || !s.Runners[0].Stale || s.Runners[0].Box != "app" || s.Summary.Online != 0 {
		t.Fatalf("the finished job has no lane, or counts as capacity: %+v", s.Runners)
	}
	r.advance(laneWindow + time.Minute)
	r.w.PollGitHub(t.Context())
	if s = r.w.Snapshot(); len(s.Runners) != 0 {
		t.Fatalf("a lane outlived the timeline: %+v", s.Runners)
	}
}

func TestReplacementKeepsTheRunningJob(t *testing.T) {
	r := newRig(t, nil)
	const repo, name = "example/box", "timon-app-linux-123456789a"
	_, err := r.world.AddRunner(repo, name)
	r.must(err)
	r.must(r.w.WatchRepo(repo, true))
	r.w.PollGitHub(t.Context())
	r.w.mu.Lock()
	defer r.w.mu.Unlock()
	next := r.w.repos[repo].inventory[name]
	next.ID = 2
	r.w.repos[repo].inventory[name] = next
	old := domain.Job{Remote: true, Repo: repo, Runner: name, RunnerID: 1, ID: 7, Name: "tests", Status: domain.StatusInProgress, StartedAt: r.clock()}
	rows := r.w.remoteLocked([]domain.Job{old}, nil, r.clock())
	if len(rows) != 2 || rows[0].ID != 1 || !rows[0].Busy || rows[0].JobID != 7 || rows[1].ID != 2 || rows[1].Busy {
		t.Fatalf("the old registration's job lost its row: %+v", rows)
	}
}

func TestInventoryRecoveryRereadsFinishedRuns(t *testing.T) {
	r := newRig(t, nil)
	const repo, name = "example/custom", "plain-1"
	_, err := r.world.AddRunner(repo, name)
	r.must(err)
	r.world.SetRunnerLabels(name, "custom")
	j := r.world.Push(repo, "main", "tests").Jobs[0].ID
	r.world.SetLabels(j, "custom")
	r.must(r.world.Start(j, name))
	r.must(r.world.Finish(j, "success"))
	r.w.ScanLocal(t.Context())
	r.w.runners = r.w.runners[:0] // this repo has no local folder
	r.world.FailNext("/actions/runners", 403)
	r.must(r.w.WatchRepo(repo, true))
	r.w.PollGitHub(t.Context())
	if s := r.w.Snapshot(); len(s.Recent) != 0 || len(s.Problems) == 0 {
		t.Fatalf("without the inventory the job cannot be placed yet: %+v", s)
	}
	r.world.Heal()
	r.advance(2 * time.Minute)
	for range 2 {
		r.w.PollGitHub(t.Context())
	}
	if s := r.w.Snapshot(); len(s.Recent) != 1 || !s.Recent[0].Remote {
		t.Fatalf("the finished run was never read again: %+v", s.Recent)
	}
}

func TestFollowingALogIsNoObservation(t *testing.T) {
	r := newRig(t, nil)
	j := r.world.Push("example/app", "main", "unit").Jobs[0].ID
	r.must(r.world.Start(j, "app-1"))
	row := func() domain.Runner {
		for _, x := range r.refresh().Runners {
			if x.Name == "app-1" {
				return x
			}
		}
		t.Fatal("no app-1")
		return domain.Runner{}
	}
	if x := row(); !x.Busy || !x.LastActivity.IsZero() {
		t.Fatalf("nothing was read yet, so there is no activity to date: %+v", x)
	}
	r.must(r.world.Output(j, "  ok one"))
	if x := row(); x.LastActivity.IsZero() {
		t.Fatalf("output was read: %+v", x)
	}
}
