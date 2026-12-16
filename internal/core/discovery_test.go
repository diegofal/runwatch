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
