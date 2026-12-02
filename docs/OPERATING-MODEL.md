# Operating model

<!--
  Installed by /zero (stage 5: autonomy) on 2026-12-01. Yours to edit; Zero updates never touch it.
-->

Who does what on Runwatch, written down rather than assumed. One person, Diego, works here, usually
through several Claude sessions at once. The division below is the whole basis on which that is safe
to accept: not because a session is trusted to be right, but because everything irreversible passes
through Diego first.

It was written without an interview, from the repository and from Diego's standing instruction to
take the recommended option. He reads it at the merge; until he changes it, this is the recommended
division.

---

## The AI carries the work

**Build.** Implements and tests the change, red to green, in its own worktree. Writes the failing
test first and watches it fail for the reason it expected.

**Verify.** Runs the local gate (`task ci`) and judges the result against the agreed plan. Reports
failures as failures, and reports what only a desktop shows (tray, flyout, notifications, a real
service) as unproven.

**Remember.** Keeps `CHANGELOG.md`, `README.md`, `docs/`, `PLAN.md`, the debt register and the work
log current, in the same pull request rather than as a follow-up.

**Operate.** Drives recurring operations through the skills in `.claude/skills/` (`deploy-release`,
`verify-release`, `seed-test-data`), stopping at every confirm point rather than through it.

**Open the pull request.** Pushes its branch and opens the pull request, and gets it reviewed.

## Diego holds the gates

**Direction.** What gets built, and in what order. A session proposing work is a proposal.

**Merges.** Each one an explicit, per-pull-request approval: his sign-off on the head commit
(`.claude/rules/approvers.json` names `diegofal` and nobody else), then the merge. Green CI is never
consent. Autopilot (`autopilot.enabled` in `.claude/zero.config.json`) takes the recommended answer
to a procedure's questions; it does not sign off and it does not merge.

**Releases.** Every tag push is its own explicit yes, given immediately before the command. A
release is public and cannot be recalled from whoever downloads it.

**The real things on this PC.** The runner services and folders, the real runs on GitHub, the copy
of Runwatch that is running. A session never starts, stops, restarts or reconfigures a runner, never
cancels or re-runs a real run, and never stops the running copy. The hand checks before a release
(`docs/TESTING.md`) are Diego's.

**Shared surfaces.** Nothing is posted to the GitHub repository beyond the session's own branch and
pull request on momentum: a comment, a release, a setting each gate separately.

**Judgment calls the rules do not cover.** When something falls outside what is written down, the
answer is to ask, and then to write down what was decided.

---

## What this means in practice

| Moment | Who decides | What the other party does |
| --- | --- | --- |
| A request's scope is ambiguous | Diego | The session says it back and names the ambiguity |
| A test fails | The session | Fixes it, or reports it unfixed; never reports around it |
| A design changes during review | Diego | The session updates the changelog entry in the same PR |
| A PR is ready | Diego signs off and says merge | The session reports what verified it |
| A release is due | Diego confirms | The session runs `deploy-release` and asserts the version |
| A hand check is owed | Diego does it | The session lists which ones stay unproven |
| Another session moved the shared checkout | The session | Works in its own worktree; never switches the branch back |
| A guardrail blocks something | Diego | The session hands it over, does not route around it |

## What an unattended worker may do

`.claude/rules/worker-ceiling.json` is the list. Opened: the bookkeeping after a merge (`handover`,
`log-pr`, `ledger-push`). Closed: the sign-off, the merge, decisions, any deploy, skipping a review
pass, buying another review round, capturing a sign-in, and operations on an environment. With no
tracker, `handover` has no ticket to move and is inert until there is one.

## Shared resources

None. One person works here and nothing is queued for: the release is not an environment anybody
holds. The one thing sessions do share is the main checkout's `HEAD`, which is why every change gets
its own worktree.

## The environment ladder

One rung, **release**: a tag `v<X.Y.Z>` pushed by hand runs `release.yml`, which runs the whole CI
and publishes `runwatch-v<X.Y.Z>-windows.zip` on GitHub. There is no staging and no preview. The
copy installed on a PC is not an environment of this repository: each person downloads the zip.

## Why this is written down at all

An operating model that lives in habit works until the week somebody is busy, and then it silently
stops working with no signal that it has. Written down, it can be pointed at, argued with, and
handed to a new person on their first day. It is also the artifact to read when someone wants to
know what the agent was actually allowed to do.
