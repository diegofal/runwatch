# Working agreements

<!--
  The canonical rules for Runwatch. Installed by /zero into the home of record (this repository);
  CLAUDE.md links here rather than restating any of it.

  This file is YOURS from the moment it lands. Edit it, argue with it, add to it. Zero
  updates never touch it.

  One home. Do not copy a rule into a repo, and do not summarize one: link. Copies drift, and a
  team running three versions of the same rule has no rule.

  Keep the zero:rule markers around each rule. They are invisible when rendered, and they are how a
  later /zero tells which rules this document already carries, so a rule the plugin adds afterwards
  can be proposed without rewriting a word of what is here. Edit the text between them freely.

  Rules declined at install, with the reason, are in .claude/zero.config.json under
  install.declinedRules: the four that need a tracker, because this repository has none.
-->

How work happens on Runwatch. These apply to everyone, and they apply identically whether a
person or an agent is doing the work. That symmetry matters: a rule that only binds the agent is a
rule the team does not actually believe.

`CLAUDE.md` links here and adds only what is true of this repository's code. If it disagrees with
this file, this file wins and the other one is the bug.

There is no tracker. A **change** below is one piece of work: what was asked for in the
conversation, an open item in [PLAN.md](../PLAN.md) section 7, or a GitHub issue if one exists.

---

## 1. The loop: understand, plan, build, verify

Every change runs these four steps, in this order. They get more expensive as you go, so the cheap
ones at the front are the ones worth doing properly: **an hour of the wrong understanding is a day
of the wrong code.**

<!-- zero:rule loop.understand since=0.1.0 section=1 -->
### Understand it before you touch git

Read the request *and* whatever it builds on: [docs/ARCHITECTURE.md](ARCHITECTURE.md) (where every
fact comes from and why), [PLAN.md](../PLAN.md) (the facts the design rests on, the decisions, what
is open) and the prototype in `prototype/` it came from. A plan's text is often older than the
conversation around it, so when they disagree the newer one usually wins.

Then **say the work back in plain language** before starting it: what actually gets built, what
belongs to someone else, what is still undecided. It costs two minutes against a day of building the
wrong thing.

Two answers end the loop here rather than continuing it, and both are cheap to miss:

- **The request is a question, not a work order.** Answer it and stop.
- **It has been overtaken.** A later commit resolved it differently, or the scope moved. Say so
  plainly and work from what is current rather than building the stale half.
<!-- /zero:rule -->

<!-- zero:rule loop.plan since=0.1.0 section=1 -->
### Plan before the first edit, and get an explicit go-ahead

A plan names:

- **The files that change, and the ones that do not.** Name the code you actually read to know that.
  "The watcher already keeps the last snapshot, `internal/core/watcher.go`" is a plan; "extend the
  watcher" is a guess.
- **The tests that will prove it**, and at which layer ([docs/TESTING.md](TESTING.md) lists the
  layers: domain, adapters, core scenarios, server, tray, end to end).
- **What is deliberately out of scope**, and what owns it instead.
- **Every open decision, with a recommendation.** Split them: ask about the ones that change what
  gets built; decide the rest yourself and say what you decided, rather than making someone
  adjudicate a naming choice.

Reading code and writing the plan need no approval. **Writing code does**, and "start this" is not
that approval.
<!-- /zero:rule -->

<!-- zero:rule loop.build since=0.1.0 section=1 -->
### Build it, with the failing test first

The test is written and watched fail **before the implementation exists**, and you check it failed
for the reason you expected. A test that passes before the code exists is testing nothing, and you
will not find that out later. A test written afterwards proves the code does what it does, which is
a statement about nothing.

Then the smallest thing that passes, then clean up while it is green, which is the only moment
cleanup is cheap and safe.

**Never weaken a test to make it pass.** Loosening an assertion, adding a skip, widening a
tolerance, lowering a coverage gate in `scripts/covergate.go`: each converts a real failure into a
silent one. If a test is genuinely wrong, fix it as its own deliberate change and say what you
changed and why.
<!-- /zero:rule -->

<!-- zero:rule loop.verify since=0.1.0 section=1 -->
### Verify, then close

A merge is not verification. Neither is a green pipeline, which ran against a different tree than
the merge produced.

Judge the result against **the plan that was agreed**, not against the diff. Recover the plan first:
read the diff first and you end up judging whether the code is good, which is a different and much
easier question than whether it is what was asked for.

Each acceptance criterion gets one of three verdicts, and the third is the one people collapse into
the first:

- **Proven.** You can name what proves it: a test you ran, output you observed, a row you checked.
- **Not delivered.**
- **Unproven.** Built, plausibly right, nothing demonstrates it. The parts no automated test reaches
  (the tray icon, the flyout window, notifications, a real service start or stop) stay unproven
  until someone does the hand check in [docs/TESTING.md](TESTING.md), and are reported that way.

Check scope in both directions. Less than agreed is a dropped criterion. **More than agreed** is an
unrequested refactor or a "while I was in here" fix, which was never reviewed against a plan and
widens the blast radius of a change somebody sized as small.
<!-- /zero:rule -->

---

## 2. The local gate: run what CI runs, before the pull request exists

<!-- zero:rule gate.local since=0.1.0 section=2 -->
The same checks CI requires, run here first. Not a lighter version of them.

The point is not saving CI minutes. A red run on an open pull request has already cost someone
else's attention. Catching it locally costs nobody anything.

```bash
task ci
```

Go 1.26 first on `PATH`. It is exactly what `.github/workflows/ci.yml` runs: format check, vet,
golangci-lint, the tests with the coverage gates, the end-to-end tests and the build.

Three things worth knowing:

- **Read the workflow files rather than assuming.** One workflow, `ci.yml`, one job, no path
  filter: it runs on every pull request and on every push to `main`. No branch protection makes it
  required on GitHub (read on 2026-12-01), so nothing but this rule stops a merge on red.
- **Read-only checks only.** `task ci` uses `fmt-check`, never `task fmt`, which rewrites files: a
  gate that edits means the thing you tested is not the thing you have.
- **Match CI's environment where it matters.** CI is `windows-latest` with Chrome and sets
  `RUNWATCH_E2E_BROWSER=required`, so a missing browser fails instead of skipping. Locally the
  browser tests skip without Chrome or Edge: a run where they skipped has not passed them. The
  coverage gates are measured on the machine that runs them: on 2026-11-12 CI measured
  `internal/adapters/sysusage` at 80 % against its 85 % gate while the same commit passed locally,
  because its only test read the real process list. A green local gate is not CI's result: read the
  `ci` run of the pull request before merging.

If something genuinely cannot run locally, say which check that is and that it remains unproven. Do
not report the gate as passed.
<!-- /zero:rule -->

---

## 3. Branch, change, PR: one of each

<!-- zero:rule branch.one-each since=0.1.0 section=3 -->
One change, one branch, one pull request, cut from an up-to-date `origin/main`.
Naming: a short kebab-case slug of the change, like `cpu-per-runner` or `tray-menu-order`.

`origin/main`, never a local copy. A local branch drifts behind, and branching off a stale one
produces missing files and conflicts that look like real problems and waste an afternoon.

History on `main` is linear: a pull request is merged with **rebase** (`gh pr merge --rebase`), never
a merge commit. GitHub does not delete the merged branch by itself here, so the branch is deleted
and its worktree removed in the same session the pull request merges. Before removing anything,
confirm nothing is lost: no uncommitted changes, no unpushed commits (`git log @{u}..`), no stash you
care about.
<!-- /zero:rule -->

<!-- zero:rule pr.review-before-merge since=0.94.184 section=3 -->
**Review before merge.** Nothing merges to `main` until its pull request's head commit
carries a recorded code review, or a skip with its reason. No sign-off is asked for and the merge
needs no separate yes: Diego decided on 2026-12-02 that a green review is what a merge waits for,
and autopilot takes it from there (`.claude/rules/approvers.json`, `required` and `protected` both
false). A merge is not a release: a tag push keeps its own explicit yes.
<!-- /zero:rule -->

<!-- zero:rule review.rounds-are-a-persons since=0.94.200 section=3 -->
**A review round past the budget is a person's to buy.** The review stops at its round budget and
names two ways on: one more round, or a recorded skip. An assistant never passes `--another-round` or
`--skip` itself, on the code review's rounds, the plan review's or a hand-run pass's: past the budget
it reports the series (the rounds, the findings, what each fix changed) and asks the person, in one
message, which of the two they want. Splitting the change is the third answer, and often the better
one.
<!-- /zero:rule -->

<!-- zero:rule branch.one-worktree since=0.4.0 section=3 -->
**One change, one worktree, never a `git checkout -b` or `git switch` in a shared checkout.** A
change is whatever you are about to commit.

A branch is cut with `git worktree add`, in its own directory, under `vcs.worktrees.root` in
`.claude/zero.config.json` (relative to the repository: `../_wt`, the folder beside the clones
where this machine keeps every worktree), in a folder named `runwatch-<branch>`. Type the path
itself:

```bash
git worktree add ../_wt/runwatch-<branch> -b <branch> origin/main
```

Never inside the repository, `.claude/worktrees` included: the unattended policy refuses that
target, and a nested worktree is what `/zero check` reports as broken.

A second session sharing that `HEAD` loses its working tree the moment the first one switches
branches, and it loses it silently: the files simply become another change's, and its next commit
lands on a branch it never chose. This is about how many sessions share a working tree, not how big
the team is: one person running several agents in one clone is several sessions. The worktree is
what makes that safe, so it is the rule rather than a convenience.

A finished branch reaches `main` through its pull request. Where a change is fast-forwarded in
locally instead, it is never merged by switching a checkout to `main`. Where `main` is checked out
(the main clone, usually), fast-forward it there: `git -C <that checkout> merge --ff-only <branch>`.
Only a fast-forward, so that checkout's branch does not change under anyone. Where it is checked out
nowhere, `git fetch . <branch>:main` does the same without a checkout; git refuses that form on a
branch that is checked out, which is the ordinary case, so it is the second form and not the first.
If `main` moved meanwhile, rebase the branch in its worktree and fast-forward again.

Cleanup is per change, in the session it merges, not the one that notices later. Confirm the branch
is in `main` first, then delete it with `-D`: `git branch -d` measures against whatever the current
checkout is on, which in a shared clone is someone else's branch, and refuses a branch that is
merged.

How to confirm depends on how it got there. A pull request merged with rebase is the ordinary case,
and GitHub writes its commits again with new ids, so the branch's tip is not an ancestor of `main`
and an ancestry check would refuse a branch that is merged. Ask GitHub instead, and compare with
the local tip:

```bash
GH_TOKEN=$(gh auth token --user diegofal) gh pr view <number> --repo diegofal/runwatch --json state,headRefOid
git rev-parse <branch>
```

`state` must be `MERGED` and `headRefOid` must be the commit `git rev-parse` prints: what was merged
is what the branch holds, with no local commit left behind. If they differ, stop and look at the
extra commits. Then:

```bash
git worktree remove <the path> && git branch -D <branch>
GH_TOKEN=$(gh auth token --user diegofal) git push origin --delete <branch>
```

Only where the change was fast-forwarded in locally (above) are the ids the same, and there the
ancestry check is the right one:

```bash
git merge-base --is-ancestor <branch> main && git worktree remove <the path> && git branch -D <branch>
```
<!-- /zero:rule -->

---

## 4. Verify before you assert, and ask before you act

<!-- zero:rule assert.verified since=0.1.0 section=4 -->
**Report only what you have checked.** Not what should work, not what the code appears to do.

- "The tests pass" means you ran them and watched them pass, in this working tree, now.
- "It is released" means you asserted the release is the intended commit: the tag peels to it and
  the program in the zip prints that tag (`environments[0].versionAssertion` in the config). A green
  workflow run and a release page that opens both survive a release built from the wrong commit.
- **A failed test is reported as a failure.** Never as "should work once X".

When you cannot verify something, say so explicitly and say what would be needed. An honest "I could
not check this" is worth more than a confident guess, because the guess is indistinguishable from
knowledge until it is expensive.
<!-- /zero:rule -->

<!-- zero:rule ask.reversibility since=0.1.0 section=4 -->
The line for asking is not difficulty, it is **reversibility and reach**:

- **A question is not a work order.** "Could we...?" gets an answer, not an unrequested change.
- **A merge waits for a green code review, and for nothing else.** Since 2026-12-02 it needs no
  sign-off and no separate yes (section 3). Green CI alone is still not enough: the recorded review
  is what counts.
- **Every write to a shared surface gates separately.** The GitHub repository (a pull request, a
  comment, a release, a setting), a chat, and anything real on this PC: a runner service, a runner
  folder, a real run on GitHub, the copy of Runwatch that is running. Approval for one write is not
  approval for the next, and a broad "close this out" authorizes the work and the draft, not the
  posting. Nothing here is pre-approved: the config declares no standing operation on any
  environment.
- **A denial is the guard working.** When something is blocked, hand it to a person. Never retry it,
  never route around it, never look for the variant the pattern misses. A blocked command reworded
  until it runs has turned every guardrail here into decoration.
<!-- /zero:rule -->

<!-- zero:rule ask.credentials-per-command since=0.94.117 section=4 -->
**Name the account on the command, not on the machine.** This machine holds more than one GitHub
account in `gh` (PLAN.md section 1), and the active one is a single machine-wide setting that every
session shares: another session can switch it between your dry run and your write. Then a sign-off,
a push or a merge runs as whichever account was active last, or fails as the one that cannot see the
repository. So a command that writes to GitHub carries its account itself,
`GH_TOKEN=$(gh auth token --user diegofal) gh ...` or the same prefix on `git push`, rather than
relying on `gh auth switch`. Switching is for a person at a terminal, not for a session that shares
the machine.

`gh` reads `GH_TOKEN` itself; git does not. The prefix reaches `git push` only because of two things
that are true of this repository on this machine and are not set by anything in the repository: the
remote is HTTPS (`git remote get-url --push origin` starts with `https://github.com/`), and git's
credential helper for `github.com` is `gh auth git-credential`
(`git config --get-all credential.https://github.com.helper`; `gh auth setup-git` sets it), which
hands git the token in `GH_TOKEN` when one is set (checked on 2026-12-02 with a placeholder token).
With an SSH remote, or another helper, the prefix does not choose the account for `git push`: check
both before relying on it, and where either is different, say that the push account is not pinned
rather than assuming it is.
<!-- /zero:rule -->

---

## 5. Keep the record current, in the same change

<!-- zero:rule records.same-change since=0.1.0 section=5 -->
Documentation is part of the work. **A stale doc is a bug**, filed against whoever made it stale.

If a change makes any of these untrue, update it in the same pull request: a new or renamed
environment variable or `config.json` key (`docs/CONFIGURATION.md`), a message the app shows
(`docs/TROUBLESHOOTING.md`), a changed route, package or source of a fact (`docs/ARCHITECTURE.md`),
what is tested and how (`docs/TESTING.md`), the CI or release flow, a setup step (`README.md`,
`CLAUDE.md`), a decision or an open item (`PLAN.md`). The release zip ships `README.md` and the
pages under `docs/` it links to, so a stale page there is a stale page on someone's disk. A new
user page ships only once `README.md` links to it and the `zip` step of `release.yml` copies it;
`internal/release_test.go` fails when the two differ.

| Record | Holds | When |
| --- | --- | --- |
| `docs/work-log/<date>.md` | What happened, by day | A meaningful piece of work finishes |
| `docs/runbook.md` | Every manual command against GitHub or this PC, and its outcome | The moment it runs |
| `CHANGELOG.md` | What changed and **why** | In the same PR as the change |
| `docs/debt-register.md` | What was knowingly deferred, and its trigger | When you decide to defer it |
<!-- /zero:rule -->

<!-- zero:rule records.changelog-is-record since=0.1.0 section=5 -->
**The changelog is the record; a PR body is not.** A PR body is written before review and nothing
requires it to still be true at merge. Review changes designs, and the fix lands in the same PR with
the body untouched. So when you write history from a merged change, read the changelog entry and the
merged code, and use the body for narrative only. The same goes for a release's notes on GitHub,
which `release.yml` generates from pull request titles. The corollary for authors: when review
changes your design, update the changelog entry in the same PR.
<!-- /zero:rule -->

<!-- zero:rule records.debt-trigger since=0.1.0 section=5 -->
Debt without a **trigger** is not tracked debt, it is a wish. Name the condition that makes it
urgent.
<!-- /zero:rule -->

---

## 6. Data boundaries and secrets

<!-- zero:rule data.production since=0.1.0 section=6 -->
**Development never touches anything real.** Runwatch has no production database, and no
environment here holds customer data. What is real is what the installed program watches: the
runners on a PC (their folders and services), the Actions data of the repositories they serve, some
of which are other people's work, and the data folder `%APPDATA%\Runwatch` of a copy that is
running.

The boundary is access, not discretion, because a rule that depends on remembering to be careful
fails on the day somebody is busy. Tests, demos, screenshots and debugging get everything from the
pretend GitHub and the pretend runner folders (`internal/fakegh`, `runwatch --demo`); the
`seed-test-data` skill says how. The rules themselves are written once, as hard rules 1, 5 and 8 in
`CLAUDE.md`, because they are rules about this product's code.

A read of the real runners or of real GitHub happens only in the hand check before a release
([docs/TESTING.md](TESTING.md), "What is checked by hand"), by a person or on their explicit request,
read-only. What it showed is never copied into the repository: no real repository, run, account or
machine name.
<!-- /zero:rule -->

<!-- zero:rule data.secrets since=0.1.0 section=6 -->
**A token never reaches the repository, a file or a log.** CI holds one secret, the workflow's own
`github.token`, and `release.yml` is the only place that writes with it. On a developer machine the
GitHub token is the one `gh` keeps in the operating system's keyring: a command asks `gh` for it
when it runs (`gh auth token --user <account>`), and it is never echoed, saved to a file, pasted
into a document or put in a fixture. Tests use a made-up token against the pretend GitHub. The
program's own handling of tokens is hard rule 2 in `CLAUDE.md`. If you find yourself wanting a token
written down somewhere to make something work, the integration is missing and the answer is to
build it.
<!-- /zero:rule -->

---

## 7. Deploying and promoting

<!-- zero:rule deploy.sequence since=0.1.0 section=7 -->
One rung: **release**. Nothing else ships from this repository. A tag `v<X.Y.Z>` pushed to GitHub
runs `.github/workflows/release.yml`: the whole CI on that tag, then a GitHub release carrying
`runwatch-v<X.Y.Z>-windows.zip` (the program, `README.md` and the pages and pictures under `docs/`
that `README.md` links to). A person downloads the zip and runs it. A copy already installed is
updated by hand: quit it, replace `runwatch.exe`, start it again (`README.md`, "Updating"). There
is no update from the tray and no update check (PLAN.md O6), so a release changes no running copy.

The sequence, which the `deploy-release` skill carries out:

1. **Preflight.** Fetch `origin/main`, run `task ci` on the commit to be released, and read the
   last `ci` run on `main`: stop if anything fails. Then the hand checks in
   [docs/TESTING.md](TESTING.md), which no automated test reaches.
2. **Parity with the rung below.** There is none: the release is the first place this code runs for
   other people, which is why the hand checks are part of the preflight.
3. **One explicit confirm, immediately before the irreversible step.** One, and adjacent to it: a
   confirm given before a long preflight was given about a different state of the world. A pushed
   tag is public and people download what it produces.
4. **Fire, then assert the version**, not the badge: the tag peels to the intended commit, and the
   program in the zip prints the tag.
5. **Record it in the runbook.** Part of the release, not a follow-up.
<!-- /zero:rule -->

<!-- zero:rule deploy.red-default-branch since=0.3.0 section=7 -->
**A red default branch is not a failed release.** When CI fails on `main`, nothing was released and
the latest release is still the previous tag. `release.yml` runs the same CI before it creates
anything, so a tag pushed on a red commit produces a failed run and no release. Rerunning it is not
the fix: `main` gets fixed or reverted first, and the tag goes on a green commit.
<!-- /zero:rule -->

---

## 8. Every process claim traces to something committed here

<!-- zero:rule provenance since=0.1.0 section=8 -->
A rule, a workflow step or a named practice belongs in these documents **only if this team actually
does it**. If you cannot point at the commit, the doc or the practice it came from, it does not
ship, however good it sounds.

Borrowed process is the easiest thing in the world to absorb by accident: a methodology someone
read about, a vocabulary from another team's tooling, a step suggested because it appears in a
model's training data. It arrives sounding authoritative, gets written down, and from then on is
indistinguishable from something you decided.

The cost lands twice. A loop with a step nobody performs trains people to skip steps, and once
skipping is normal they skip the ones that mattered. And a process described to someone else that
the team does not follow is the most expensive kind of thing to be caught not doing.

The same test applies to anything extracted **out** of here into a framework, a deck or a template:
if a slide says you do it, a committed file here has to show it.
<!-- /zero:rule -->
