# Runwatch

## What this is

Windows tray app + local dashboard (Go 1.26, Wails v3.0.0, pure Go, no cgo on Windows) that watches the
GitHub Actions self-hosted runners installed on the PC. Read [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
before changing anything: it says where every fact comes from and why. [PLAN.md](PLAN.md) has the facts the
design rests on, the decisions, and what is still open.

People install it from the zip on the GitHub release (or build it), and it then runs on their PC with their
own `gh` login. If it stopped working they would be back to opening GitHub tabs per repo; nothing else
depends on it.

## Working agreements

**Canonical: [docs/working-agreements.md](docs/working-agreements.md). Read it before starting work.**

The loop (understand, plan, build, verify), branching, worktrees and pull requests, the local gate, verify
before you assert, what needs explicit approval, the records that must stay current, and the data
boundaries all live there and apply here.

**Do not add a rule back into this file, and do not summarize one: link.** What stays below is what
is true of this repository and nowhere else: the rules about this product's code.

## Commands

### Dev setup

Go 1.26 must be first on PATH before any `go` or `task` command. `task ci` = format check, vet,
golangci-lint, tests with coverage gates (domain ≥ 90 %, the rest ≥ 85 %), the end-to-end tests (they need
Chrome or Edge) and the build. Run it before every commit.

All from the repository root ([Task](https://taskfile.dev) and golangci-lint v2 on PATH):

| What | Command |
| --- | --- |
| Everything CI runs | `task ci` |
| Unit and scenario tests | `task test` |
| The same, then the coverage gates | `task cover` |
| End-to-end tests (build, run, drive over HTTP and Chrome) | `task e2e` |
| Build `bin/runwatch.exe` | `task build` |
| The tray app on made-up data | `task demo`, or `bin\runwatch.exe --demo --headless` for the dashboard only |
| Format (rewrites files; the gate uses `task fmt-check`) | `task fmt` |

## Layout

The code layout, package by package, is in
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md#code-layout). What it does not say: `prototype/` holds the
HTML prototypes the design was chosen from, kept as specification and not built; `scripts/` holds the two
Go programs `task ci` runs (`fmtcheck.go`, `covergate.go`); `docs/img/` holds the screenshots, all taken
from `--demo`.

## Conventions

Go 1.26, gofmt, golangci-lint with `.golangci.yml`. CI (`.github/workflows/ci.yml`, `windows-latest`)
runs `task ci` on every pull request and every push to `main`. Tests and docs land in the same commit as
the code they cover. Commit subjects are one plain sentence saying what changed.

### Hard rules

1. **Tests never touch anything real.** No real repository, runner, token or data folder. Everything runs
   on `internal/fakegh`. A program started by a test gets `RUNWATCH_DATA_DIR`, `RUNWATCH_ROOTS`,
   `RUNWATCH_GITHUB_API`, `RUNWATCH_GITHUB_TOKEN` and `RUNWATCH_SERVICES=off` (without the last one it finds
   the real runner services of the machine running the tests).
2. **Tokens never reach disk or a log.** They come from `gh` or the environment and stay in memory. Never
   print one, never put a real one in a fixture.
3. **A failed read is shown, never hidden.** It becomes a `domain.Problem` in the Snapshot; the data it
   could not refresh stays, beside the problem. No stale number shown as current, no empty catch, no
   log-and-continue.
4. **Facts, not estimates.** Show step k of n, time so far, and "usual" (a median of past runs). Never an
   invented percentage or a guessed finish time.
5. **Runner folders are read-only.** The only change Runwatch makes on the PC is starting or stopping a
   runner service when the user asks, through the Windows admin prompt.
6. **The core only acts on what is in the Snapshot** (a run with unfinished jobs here, a finished job it has
   seen, a runner on this PC). Do not add an API that passes ids straight through to GitHub.
7. **The server stays on loopback** with the rules in `internal/server` (Host check, no CORS, `X-Runwatch`
   header, Origin check, CSP). The pages make no external request and have no inline script.
8. **No real information in the repo.** No real name, email, company, repo or machine name in code, tests,
   docs, commit messages or screenshots. Use the demo's names (`example/app`, `acme/billing`, `app-1`).
   Screenshots come from `--demo`.
9. Front ends (tray, pages) hold no rules: they draw the Snapshot and call the API.
10. Never use a browser dialog (`alert`, `confirm`): confirmations are inline, and they say what will happen
    (stopping a run says how many jobs).

### Code rules

- Reuse before writing; standard library first; a new module needs a reason in the commit message.
- No comments that restate the code; comment only the *why*. No placeholders, no TODO without an issue.
- Errors propagate with context (`fmt.Errorf("…: %w", err)`).
- Interfaces live where they are used (`core.GitHub`, `core.Machine`) and exist because the tests need the
  fake side.
- Delete dead code in the same change. Kebab-case files, Go names in code, user-facing text in English.
- Child processes go through `internal/adapters/execx` (hidden console window: the tray has no console).
- `internal/arch_test.go` enforces the import rules; a new package must be added there.
- Stop a test copy by its exact PID (`powershell -NoProfile -Command "Stop-Process -Id <pid> -Force"`),
  never by name or path: a real copy may be running.

## Deployment

One thing ships: a GitHub release. Pushing a tag `v<X.Y.Z>` runs `.github/workflows/release.yml`, which
runs the whole CI on the tag and then attaches `runwatch-v<X.Y.Z>-windows.zip` (the program, `README.md`
and the pages and pictures under `docs/` that `README.md` links to; `internal/release_test.go` holds the
workflow's list to those links) to the release, with notes GitHub generates. It is fired by hand, and only
through the **deploy-release** skill (`.claude/skills/deploy-release/`); **verify-release** says what a release
holds without releasing anything. Test data comes through **seed-test-data**.

A release is proven two ways, and both were checked against v0.1.1 on 2026-12-01: the tag peels to the
intended commit (`git ls-remote origin 'refs/tags/v<X.Y.Z>^{}'`), and `runwatch.exe --version` from the zip
prints `runwatch v<X.Y.Z>`. The release run being green is not that proof.

Nothing installs or updates the copy on anyone's PC, and the program has no update check: each person
quits it, replaces `runwatch.exe` and starts it again ([README.md](README.md#updating)). So a release
changes no running copy, this PC's included: after one, say which version is still running.

## The runbook, for this repository

The runbook is [docs/runbook.md](docs/runbook.md). What reaches it here: pushing or deleting a release tag,
any `gh release` command that changes a release, any change to the GitHub repository's settings, and any
start, stop or reconfiguration of a runner service done by hand outside the app. `task` commands, the demo
and the test suites are not runbook-worthy.

## Gotchas and known rough edges

### Pitfalls already known

- A run is `queued` while any of its jobs waits, even with others running. Read both lists.
- A waiting job has `started_at` = `created_at`; a job cancelled in the queue has a `started_at` and no
  runner. Use `Job.Started()`, never the timestamp alone.
- A waiting job's labels are its `runs-on`, which may be a custom label alone (`runs-on: my-ci`): never
  test for "self-hosted" to decide whether a job is ours. `domain.Ours` matches against the runners' labels.
- `.runner` starts with a byte order mark, and so does each `_diag\pages` file.
- Page files live for seconds: the runner deletes them after upload. The tail must keep what it has read.
- Rebuilding the tray menu while it is open closes it. The shell rebuilds only when the rows change and
  never within 20 s of a right click.
- A new tray icon starts in Windows' hidden-icons overflow.
- Writing Go source through a shell heredoc mangles backslash escapes (`"\xef"`, `"\n"`). Write files with
  an editor tool, and let a test catch the rest.
- Defender sometimes quarantines tiny stripped Go test binaries: build test helpers unstripped.
- A test that reads the real machine covers whatever branches that machine happens to take. From
  2026-11-12 CI (`windows-latest`) measured `internal/adapters/sysusage` at 80 % against its 85 % gate
  while the PC it was written on measured 87.5 %: there the process list does not fit the first buffer, so
  the three statements that ask again ran (35 of 40; without them, 32 of 40 is CI's 80 %). `main` was red
  until the listing was tested on made-up answers. Put the system call behind a parameter and test each
  answer.
- A tag pushed on a red commit makes no release: `release.yml` runs the whole CI first.
- The browser end-to-end tests skip when the machine has no Chrome or Edge, unless
  `RUNWATCH_E2E_BROWSER=required` is set (CI sets it). A local `task ci` where they skipped has not run them.
- This machine's `gh` holds more than one account. A `gh` or `git push` command that writes names its
  account on the command (the agreements, section 4).
