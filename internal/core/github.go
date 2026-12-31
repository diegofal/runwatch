package core

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"runwatch/internal/domain"
)

// jobFetchers is how many runs' jobs are fetched at once.
const jobFetchers = 6

// PollGitHub asks GitHub for the runs and jobs of every repo this machine
// has a runner for, stores the jobs that finished, and rebuilds the Snapshot.
func (w *Watcher) PollGitHub(ctx context.Context) {
	w.mu.Lock()
	seen := map[string]bool{}
	var repos []string
	for _, r := range w.runners {
		if r.Repo != "" && !seen[r.Repo] {
			seen[r.Repo] = true
			repos = append(repos, r.Repo)
		}
	}
	for _, repo := range w.o.Watched {
		if validRepo(repo) && !slices.ContainsFunc(repos, func(name string) bool { return strings.EqualFold(repo, name) }) {
			seen[repo] = true
			repos = append(repos, repo)
		}
	}
	for repo := range w.repos {
		if !seen[repo] {
			delete(w.repos, repo)
		}
	}
	w.mu.Unlock()
	sort.Strings(repos)

	var wg sync.WaitGroup
	for _, repo := range repos {
		wg.Go(func() { w.pollRepo(ctx, repo) })
	}
	wg.Wait()

	w.mu.Lock()
	w.rebuildLocked()
	w.mu.Unlock()
}

// runLists is what one poll asks GitHub to list for a repo.
type runLists struct {
	live []domain.Run // queued or in progress, each once
	past []domain.Run // finished runs, read once at start for history
}

// listRuns lists a repo's unfinished runs and, until the first poll has
// succeeded, its latest finished ones.
func (w *Watcher) listRuns(ctx context.Context, repo string, backfilled bool) (runLists, error) {
	var out runLists
	seen := map[int64]bool{}
	// A run stays "queued" while any of its jobs waits, even with others running.
	for _, status := range []string{domain.StatusQueued, domain.StatusInProgress} {
		runs, err := w.o.GitHub.Runs(ctx, repo, status, 200)
		if err != nil {
			return out, fmt.Errorf("list %s runs: %w", status, err)
		}
		for _, run := range runs {
			if !seen[run.ID] {
				seen[run.ID] = true
				out.live = append(out.live, run)
			}
		}
	}
	if !backfilled {
		runs, err := w.o.GitHub.Runs(ctx, repo, domain.StatusCompleted, backfill)
		if err != nil {
			return out, fmt.Errorf("list finished runs: %w", err)
		}
		out.past = runs
	}
	return out, nil
}

// refreshLabels reads the labels of a repo's runners when they have never
// been read or the last read is an hour old (ten minutes when it failed, or
// when it did not cover a runner found on this PC, such as one registered
// since). A refused read means the account does not administer the repo;
// until a read succeeds the runners have no labels and Ours falls back.
func (w *Watcher) refreshLabels(ctx context.Context, repo string, rs *repoState) {
	w.mu.Lock()
	now := w.o.Now()
	due := !now.Before(rs.labelsNext)
	w.mu.Unlock()
	if !due {
		return
	}
	inventory, err := w.o.GitHub.Registrations(ctx, repo)
	w.mu.Lock()
	defer w.mu.Unlock()
	if err != nil {
		w.o.Logf("github %s: runner labels: %v", repo, err)
		rs.labelsNext = now.Add(labelsRetry)
		if w.watching(repo) {
			rs.labelsNext = now.Add(time.Minute)
			rs.labelsProblem = &domain.Problem{Source: "github " + repo, Repo: repo, Inventory: true, Since: now, Text: "Runner inventory unavailable. Idle runners unknown. Showing assignments from jobs. " + err.Error()}
			return
		}
		rs.labelsProblem = &domain.Problem{Source: "github " + repo + " runner labels", Repo: repo, Inventory: true, Since: now,
			Text: "Could not read the runners' labels (it needs an account that administers the repo): " + err.Error() +
				". Until it can, a waiting job is counted only if it asks for the self-hosted label; jobs asking only for a custom label are not shown."}
		return
	}
	labels := map[string][]string{}
	for name, r := range inventory {
		labels[name] = r.Labels
	}
	if w.watching(repo) && (rs.inventory == nil || rs.labelsProblem != nil) {
		// Runs reconciled without the inventory may hold jobs it could not place: read them again.
		rs.completed = nil
	}
	rs.inventory = inventory
	rs.labels, rs.labelsNext, rs.labelsProblem = labels, now.Add(labelsEvery), nil
	if w.watching(repo) {
		rs.labelsNext = now.Add(10 * time.Second)
	}
	for i := range w.runners {
		if w.runners[i].Repo != repo {
			continue
		}
		w.runners[i].Labels = labels[w.runners[i].Name]
		if w.runners[i].Labels == nil && !w.watching(repo) {
			rs.labelsNext = now.Add(labelsRetry) // GitHub does not list this runner (yet): look again sooner
		}
	}
}

func (w *Watcher) pollRepo(ctx context.Context, repo string) {
	w.mu.Lock()
	rs := w.repos[repo]
	if rs == nil {
		rs = &repoState{runs: map[int64]*runState{}}
		w.repos[repo] = rs
	}
	w.mu.Unlock()
	w.refreshLabels(ctx, repo, rs)
	w.mu.Lock()
	runners := append([]domain.Runner(nil), w.runners...)
	prev := make(map[int64]*runState, len(rs.runs))
	for id, r := range rs.runs {
		prev[id] = r
	}
	watched := w.watching(repo)
	seen := rs.completed
	backfilled := rs.backfilled
	w.mu.Unlock()

	lists, err := w.listRuns(ctx, repo, backfilled && !watched)
	if err != nil {
		// Nothing could be listed: keep everything as it was, beside the problem.
		w.o.Logf("github %s: %v", repo, err)
		w.mu.Lock()
		rs.problem = &domain.Problem{Source: "github " + repo, Repo: repo, Text: err.Error(), Since: w.o.Now()}
		w.mu.Unlock()
		return
	}
	next, ended := split(lists.live, prev)
	all, completed := changedRuns(lists, ended, seen)
	jobs, jobsErr := w.fetchJobs(ctx, repo, all)
	if watched {
		markRemote(jobs, runners, rs.inventory)
	}
	keepUnread(next, prev, lists.live, ended, jobs)

	finished := finishedJobs(jobs, runners)
	added, addErr := w.o.History.Add(finished)

	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.o.Now()
	if backfilled {
		w.newRunEvents(repo, next, prev, now)
	}
	for _, j := range added {
		if j.FinishedAt.After(w.started) { // history from before this start is not news
			w.event(finishedEvent(j, now))
		}
	}
	rs.runs = next
	rs.problem = nil
	switch {
	case jobsErr != nil:
		w.o.Logf("github %s: %v", repo, jobsErr)
		rs.problem = &domain.Problem{Source: "github " + repo, Repo: repo, Text: jobsErr.Error(), Since: now}
	case addErr != nil:
		w.o.Logf("history: %v", addErr)
		rs.problem = &domain.Problem{Source: "history", Text: addErr.Error(), Since: now}
	default:
		rs.backfilled = true
		if watched {
			rs.completed = completed
		}
	}
}

// split starts the next state from the runs GitHub lists as unfinished,
// and returns the runs that left that list: they have ended, and their
// jobs are read one last time.
func split(live []domain.Run, prev map[int64]*runState) (next map[int64]*runState, ended []domain.Run) {
	next = map[int64]*runState{}
	for _, run := range live {
		next[run.ID] = &runState{run: run}
	}
	for id, old := range prev {
		if next[id] == nil {
			ended = append(ended, old.run)
		}
	}
	return next, ended
}

// keepUnread fills next with the jobs just read. A run whose jobs could
// not be read keeps the ones from the last poll (the repo's problem says
// they are not fresh), and an ended run stays until its end has been read.
func keepUnread(next, prev map[int64]*runState, live, ended []domain.Run, jobs map[int64][]domain.Job) {
	for _, run := range live {
		if got, ok := jobs[run.ID]; ok {
			next[run.ID].jobs = got
		} else if old := prev[run.ID]; old != nil {
			next[run.ID].jobs = old.jobs
		}
	}
	for _, run := range ended {
		if _, ok := jobs[run.ID]; !ok {
			next[run.ID] = prev[run.ID]
		}
	}
}

// newRunEvents records the runs seen for the first time. Call with w.mu held.
func (w *Watcher) newRunEvents(repo string, next, prev map[int64]*runState, now time.Time) {
	for id, r := range next {
		if prev[id] == nil && len(r.jobs) > 0 {
			w.event(domain.Event{At: now, Kind: "queued", Repo: repo, RunID: id,
				Text: fmt.Sprintf("%s · %s: new run (%d jobs)", domain.ShortRepo(repo), r.run.Branch, len(r.jobs))})
		}
	}
}

// finishedEvent is the "what happened" line for a job that just ended.
func finishedEvent(j domain.Job, now time.Time) domain.Event {
	kind, text := "finished", "passed"
	switch j.Conclusion {
	case domain.ConclusionFailure:
		kind, text = "failed", "failed"
	case domain.ConclusionCancelled:
		kind, text = "cancelled", "was cancelled"
	}
	where := ""
	if j.Started() {
		where = fmt.Sprintf(" on %s after %s", j.Runner, domain.Dur(j.Ran(now)))
	}
	return domain.Event{At: j.FinishedAt, Kind: kind, Repo: j.Repo, JobID: j.ID, RunID: j.RunID,
		Text: fmt.Sprintf("%s · %s %s%s", domain.ShortRepo(j.Repo), j.Name, text, where)}
}

// fetchJobs reads the jobs of each run, a few runs at a time. It returns
// what it could read and the first error.
func (w *Watcher) fetchJobs(ctx context.Context, repo string, runs []domain.Run) (map[int64][]domain.Job, error) {
	var (
		mu    sync.Mutex
		out   = map[int64][]domain.Job{}
		first error
		wg    sync.WaitGroup
		slots = make(chan struct{}, jobFetchers)
	)
	for _, run := range runs {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			jobs, err := w.o.GitHub.Jobs(ctx, repo, run)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if first == nil {
					first = fmt.Errorf("list jobs of run %d: %w", run.ID, err)
				}
				return
			}
			out[run.ID] = jobs
		})
	}
	wg.Wait()
	return out, first
}

func markRemote(jobs map[int64][]domain.Job, runners []domain.Runner, inventory map[string]domain.Runner) {
	for _, group := range jobs {
		for i, j := range group {
			group[i].Remote = !domain.Ours(j, runners) && remoteJob(j, inventory)
		}
	}
}

// A one-job runner can register, run and exit between two polls. Reconcile
// the latest completed runs, fetching jobs only for new or changed runs.
func changedRuns(lists runLists, ended []domain.Run, seen map[int64]time.Time) ([]domain.Run, map[int64]time.Time) {
	all := append(append([]domain.Run{}, lists.live...), ended...)
	completed := map[int64]time.Time{}
	for _, r := range lists.past {
		completed[r.ID] = r.UpdatedAt
		if stamp, ok := seen[r.ID]; ok && stamp.Equal(r.UpdatedAt) {
			continue
		}
		if !slices.ContainsFunc(all, func(x domain.Run) bool { return x.ID == r.ID }) {
			all = append(all, r)
		}
	}
	return all, completed
}

func finishedJobs(jobs map[int64][]domain.Job, runners []domain.Runner) []domain.Job {
	var finished []domain.Job
	for _, js := range jobs {
		for _, j := range js {
			if j.Status == domain.StatusCompleted && (j.Remote || domain.Ours(j, runners)) {
				finished = append(finished, j)
			}
		}
	}
	return finished
}
