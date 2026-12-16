package core

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"runwatch/internal/domain"
)

var repository = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9-]{0,38}/[a-zA-Z0-9_.-]{1,100}$")
var boxLabel = regexp.MustCompile("^timon-([a-z0-9-]+)-linux$")
var boxName = regexp.MustCompile("^timon-([a-z0-9-]+)-linux-[0-9a-f]{10}$")

func validRepo(repo string) bool {
	return repository.MatchString(repo) && !strings.HasSuffix(repo, "/.") && !strings.HasSuffix(repo, "/..")
}
func (w *Watcher) watching(repo string) bool {
	return slices.ContainsFunc(w.o.Watched, func(x string) bool { return strings.EqualFold(x, repo) })
}

// WatchRepo changes monitoring only. Serialize persistence with publication so a
// failed write never leaves the UI claiming a setting will survive a restart.
func (w *Watcher) WatchRepo(repo string, on bool) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	repo = strings.TrimSpace(repo)
	if !validRepo(repo) {
		return fmt.Errorf("%w: expected owner/repository", ErrNotAllowed)
	}
	if w.watching(repo) == on {
		return nil
	}
	next := slices.DeleteFunc(slices.Clone(w.o.Watched), func(x string) bool { return strings.EqualFold(x, repo) })
	if on {
		if len(next) >= 32 {
			return fmt.Errorf("%w: at most 32 watched repositories", ErrNotAllowed)
		}
		next = append(next, repo)
	}
	if w.o.SaveWatch != nil {
		if err := w.o.SaveWatch(next); err != nil {
			return err
		}
	}
	w.o.Watched = next
	for name, rs := range w.repos {
		if strings.EqualFold(name, repo) {
			rs.labelsNext = time.Time{}
			rs.backfilled = false
			rs.completed = nil
		}
	}
	w.rebuildLocked()
	select {
	case w.kick <- struct{}{}:
	default:
	}
	return nil
}

func placement(name string, labels []string) string {
	if m := boxName.FindStringSubmatch(name); m != nil {
		return m[1]
	}
	for _, label := range labels {
		if m := boxLabel.FindStringSubmatch(label); m != nil {
			return m[1]
		}
	}
	return ""
}
func remoteJob(j domain.Job, inventory map[string]domain.Runner) bool {
	if placement(j.Runner, j.Labels) != "" {
		return true
	}
	for _, label := range j.Labels {
		if strings.EqualFold(label, "self-hosted") {
			return true
		}
	}
	for _, r := range inventory {
		if domain.Ours(j, []domain.Runner{r}) {
			return true
		}
	}
	return false
}

func (w *Watcher) remoteLocked(active []domain.Job) []domain.Runner {
	var out []domain.Runner
	for repo, rs := range w.repos {
		if !w.watching(repo) {
			continue
		}
		rows := map[string]domain.Runner{}
		for name, r := range rs.inventory {
			if domain.Ours(domain.Job{Repo: repo, Runner: name, RunnerID: r.ID}, w.runners) {
				continue
			}
			r.Stale = rs.labelsProblem != nil
			r.Box = placement(name, r.Labels)
			rows[name] = r
		}
		// A JIT registration may already have vanished. Keep the assignment
		// until GitHub reports completion, including with jobs-only access.
		for _, j := range active {
			if !j.Remote || j.Repo != repo || !j.Started() {
				continue
			}
			r := rows[j.Runner]
			if r.ID != 0 && j.RunnerID != 0 && r.ID != j.RunnerID {
				continue
			}
			if r.Name == "" {
				r = domain.Runner{Remote: true, Name: j.Runner, Repo: repo, ID: j.RunnerID, Box: placement(j.Runner, j.Labels)}
			}
			r.JobID, r.JobName, r.JobStarted = j.ID, j.Name, j.StartedAt
			r.Busy, r.State, r.Stale = true, domain.ServiceRunning, rs.problem != nil
			rows[j.Runner] = r
		}
		for _, r := range rows {
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b domain.Runner) int { return strings.Compare(a.Repo+"/"+a.Name, b.Repo+"/"+b.Name) })
	return out
}
