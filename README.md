# runwatch

See why a GitHub Actions build is waiting on your Windows PC. One local dashboard shows the queue, the busy self-hosted runners of this PC and of the repositories you watch, and live job logs.

**Go · Windows tray and local web dashboard**

[Download](https://github.com/diegofal/runwatch/releases/latest) · [Install](#install) · [First run](#try-it-in-one-minute-no-runners-needed) · [Your data](#security-and-privacy) · [Known limits](#limits) · [How it works](docs/ARCHITECTURE.md)

## In practice

A pull request is waiting for a check. Open **Overview** to see which jobs have the runners, then open a job to read its current step and output. If a job has failed, you can inspect it and rerun it from the same dashboard.

![Overview with local listeners and an in-box runner on test data](docs/img/dashboard-now.png)

## Start here

[Download the Windows zip](https://github.com/diegofal/runwatch/releases/latest), extract it and run `runwatch.exe --demo` from that folder. The [demo](#try-it-in-one-minute-no-runners-needed) uses simulated jobs and needs no GitHub login. For your own runners, check the [requirements](#requirements) first.

### What the tray tells you

- **Tray icon**: blue while jobs run, amber once something has waited more than 15 minutes, a red dot when a
  job failed in the last hour.
- **Flyout** (left click): the three numbers that matter, one row per repo, and every running job with its
  step, time so far and usual time. Click a job to see its output. Stop asks for confirmation in place.
- **Dashboard** (in your browser, served on `127.0.0.1`): a timeline with location, time and repository filters, the queue, the
  history, the runners, and a full terminal per job. The top bar shows how busy the PC is (CPU and memory),
  and each local runner shows what its own processes use.
- **Notifications**: only when a job fails or a run has waited more than 45 minutes.

Everything shown is a fact read from GitHub or from the runner's own files. There are no estimates: progress
is "step 3 of 6, 4m 10s so far, usually 6m" (the median of the last 20 successful runs of that job).

<img src="docs/img/flyout.png" width="300" alt="The tray flyout on the demo data">

## Try it in one minute (no runners needed)

The demo runs the real app on made-up runners and a pretend GitHub that keeps moving. It touches nothing
real: no token, no network, no runner.

```
runwatch.exe --demo
```

Then look for the three-bar icon in the tray. Windows puts new icons in the hidden-icons overflow (the `^`
arrow); drag it onto the taskbar to keep it visible. The dashboard is at <http://127.0.0.1:7878>.

## Requirements

- Windows 10 or 11 with the WebView2 runtime (part of Windows 11; on Windows 10 it comes with Edge).
- Local GitHub Actions runners, a repository to watch through GitHub discovery, or the demo above.
  See [limits](#limits) for supported runners.
- The [GitHub CLI](https://cli.github.com) logged in (`gh auth login`) with an account that can see each
  repo's Actions. An account that administers the repo is best: only then can Runwatch read the runners'
  labels, which it needs to recognise waiting jobs of workflows that use a custom `runs-on` label. Without
  it Runwatch says so and counts only waiting jobs that ask for `self-hosted`. Runwatch asks `gh` for the token; it never stores one. If you use several accounts
  (`gh auth login` more than once), Runwatch picks, per repo, the first account that can read it.

## Install

**Download** `runwatch-<version>-windows.zip` from the
[latest release](https://github.com/diegofal/runwatch/releases/latest), unzip it anywhere, and run
`runwatch.exe`. Windows may warn that the program is not signed: choose **More info**, then **Run anyway**.

Or **build it** (Go 1.26 and [Task](https://taskfile.dev)):

```
git clone https://github.com/diegofal/runwatch
cd runwatch
task build          # bin\runwatch.exe
bin\runwatch.exe
```

First start, step by step:

1. Make sure `gh auth status` shows an account that can see your repos' Actions.
2. Run `runwatch.exe`. Find the three-bar icon under the tray's `^` arrow and drag it onto the taskbar.
3. Left-click it. Your runners should be listed. If a red bar appears instead, it says what could not be
   read; [Troubleshooting](docs/TROUBLESHOOTING.md) has each message.
4. Right-click the icon and tick **Start at login** to keep it running.

Runwatch finds Windows runner services, running listeners and scheduled tasks whose working
folders contain a runner. For other folders, set `roots` in the [configuration](docs/CONFIGURATION.md).
List services controlled by another tool under `managed` to hide the start and stop buttons.

Open **Overview** for one timeline across this PC, in-box runners and other self-hosted runners.
Use **Runners → GitHub discovery** to [watch a repository](docs/CONFIGURATION.md#github-discovery).
Select a runner to inspect its source or a bar to open the job. Remote assignments are read-only.

## Updating

Runwatch does not update itself and does not look for new releases: the copy on a PC stays the version it
is until its `runwatch.exe` is replaced. The dashboard shows the running version beside the name, and
`runwatch.exe --version` prints it.

1. Right-click the tray icon and choose **Quit Runwatch**. Windows does not let the file of a running
   program be replaced, and a second copy cannot start while the first holds the dashboard's address.
2. Put the new `runwatch.exe` where the old one was: unzip the new release's zip over the same folder, or,
   for a copy built from a clone, bring the clone to the version you want and run `task build` there.
3. Run `runwatch.exe`.

Settings and history are in the [data folder](docs/CONFIGURATION.md), not beside the program, so they are
kept. **Start at login** remembers the full path of the `runwatch.exe` that was running when it was ticked:
replacing the file in place keeps it working. If the new copy goes to another folder, untick it in the old
copy before quitting and tick it again in the new one.

## Using it

| You want to | Do this |
|---|---|
| See what is running | Left-click the tray icon, or open the dashboard's **Overview** tab |
| Watch a job's output | Click the job (flyout: last lines; dashboard: full terminal with find and follow) |
| See why things are slow | Dashboard, **Queue**: runs with jobs that have not started, oldest first |
| Stop a run | **stop** on the job or the queue row, then confirm. See the note below. |
| Re-run a failed job | **re-run** on the failed row (flyout, History) or in the job's panel |
| Re-run everything that failed in a run | Open one of its jobs, **re-run failed jobs** |
| Start or stop a runner | Dashboard, **Runners**. Windows asks for admin. |
| See where the disk went | Dashboard, **Runners**: size of each runner's logs and checkouts |

**Stopping cancels the whole run.** GitHub has no way to cancel one job, so "stop" cancels every unfinished
job of that run, including jobs on GitHub's own machines. The confirmation says how many.

More screenshots: [queue](docs/img/dashboard-queue.png), [history](docs/img/dashboard-history.png),
[runners](docs/img/dashboard-runners.png), [a job's terminal](docs/img/dashboard-job.png).

## Limits

These are facts about GitHub and the runner, not things left undone:

- **Stop is per run**, as above.
- **A runner's CPU is what its processes were seen to use.** Windows forgets a process's processor time when
  the process ends, so a process that lives less than half a second between two readings is missed. That
  time is shown on its own as "short-lived" instead of being guessed onto a runner.
- **Live output is best effort.** While a job runs, its output is read from the runner's own files. The
  runner writes them a few KB at a time and deletes each block once uploaded, so a quiet step shows nothing
  for a while, and output printed before Runwatch started is not available until the job ends. Once a job
  ends, the terminal shows the whole log from GitHub.
- **Repository runners only.** A runner registered to an organization serves many repos; Runwatch lists it
  with a problem message instead of guessing which repos to ask about.
- **Re-run needs the run to be finished.** GitHub refuses to re-run a job while its run still has jobs
  going; Runwatch shows GitHub's message.
- **Remote monitoring is read-only.** GitHub supplies assignments and registrations for watched repositories.
  Box names come from runner names or labels. Only this PC provides process data and live log files.
- **Windows.** The core is portable Go, but service discovery, notifications and the tray are only built
  and tested on Windows.

## When a number cannot be refreshed

Runwatch never shows a stale number as if it were current. If GitHub cannot be reached, a token stops
working, or a runner's files cannot be read, a red bar says which read is failing and since when, the tray
icon gets a red underline, and the last known numbers stay on screen next to that warning.
[Troubleshooting](docs/TROUBLESHOOTING.md) lists each message and what to do.

## Security and privacy

- The dashboard listens on `127.0.0.1` only. Requests must name a loopback host, other sites cannot read the
  API, and actions need a header a cross-site page cannot send. Details in
  [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md#the-local-server).
- Tokens come from `gh` (or `RUNWATCH_GITHUB_TOKEN`), stay in memory, and are never written to disk or to
  the log. An end-to-end test checks the log for the token.
- Runwatch talks to the GitHub API and to nothing else. No telemetry.
- Runner folders are read-only. Runwatch saves your repository selections in its settings and asks for
  Windows admin approval when you start or stop a local service.
- Any user on the PC can open the dashboard while Runwatch runs. Do not run it on a shared machine where
  that matters.

## Documentation

| | |
|---|---|
| [docs/CONFIGURATION.md](docs/CONFIGURATION.md) | `config.json`, environment variables, where the data lives |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | How it works: where each fact comes from, the code layout, the API |
| [docs/TESTING.md](docs/TESTING.md) | What is tested and how, including the end-to-end tests |
| [docs/TROUBLESHOOTING.md](docs/TROUBLESHOOTING.md) | Messages you may see and what to do |
| [CLAUDE.md](CLAUDE.md) | Rules for changing the code (people and coding agents) |

## Development

```
task ci      # format check, vet, lint, tests with coverage gates, end-to-end tests, build
task test    # unit and scenario tests only
task e2e     # end-to-end: builds the program, runs it, drives it over HTTP and with Chrome
task demo    # the tray app on the demo data
```

All tests run against a pretend GitHub and pretend runner folders (`internal/fakegh`); none of them touches
a real repository, runner or token. See [docs/TESTING.md](docs/TESTING.md).

---

Built by [Diego Falciola](https://diegofalciola.com/) · [More projects](https://diegofalciola.com/#tools) · [Release notes](CHANGELOG.md)
