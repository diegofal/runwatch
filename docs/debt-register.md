# Technical debt register

<!--
  Installed by /zero (stage 2: memory). Yours to edit; Zero updates never touch it.
-->

What was knowingly deferred on Runwatch, why, and what would make it urgent.

This is not a list of everything imperfect. It is a list of **decisions to defer**, made
deliberately, by someone, at a known time. If nobody decided it, it is not debt, it is just code
that could be better.

It is also not the list of what is not built or not yet checked: that is
[PLAN.md](../PLAN.md) section 7 ("Open"), which stays where it is. An item moves from there to here
only when someone decides to leave it and can name what would change that.

## Why this file exists

Debt that lives in people's heads is indistinguishable from debt nobody knows about. Written down,
it can be traded against new work honestly.

The field that does the real work is **the trigger**. Debt without a trigger accumulates forever,
because there is never a day when paying it is obviously more important than shipping. A trigger
turns it into a decision with a date attached.

## How entries move

Added when the decision to defer is made, in the same pull request as the shortcut. Moved to Paid
when paid, with the change that paid it. Reviewed when its trigger fires, which is the only
scheduled event this file has.

Each entry holds: a table with **Added**, **Where** and **Decided by**; **What was deferred** (the
shortcut, specifically enough to find it in the code); **Why it was the right call then**; **What it
costs while it stands**; **The trigger** (specific enough that a person can tell whether it has
fired); **Estimated cost to pay**.

---

## Open

### The release zip carries the whole `docs/` folder, the working records included

| | |
| --- | --- |
| **Added** | 2026-12-02, in the pull request that adopted Zero |
| **Where** | `.github/workflows/release.yml`, the `zip` step (`cp -r docs dist/docs`) |
| **Decided by** | Diego, in the review of that pull request: record it, leave the workflow as it is |

**What was deferred.** The release workflow copies all of `docs/` into
`runwatch-v<X.Y.Z>-windows.zip`. That was written when `docs/` held only what a person running
Runwatch reads (architecture, configuration, testing, troubleshooting, the screenshots). The folder
now also holds the working agreements, the onboarding, the operating model, the runbook, this
register and the work log, and the workflow was not narrowed to leave them out.

**Why it was the right call then.** The pull request that added those files changes no workflow and
no code, and the repository is public, so the zip carries nothing that is not already readable on
GitHub.

**What it costs while it stands.** Every release ships the working records to whoever downloads the
zip: files that are of no use to them, that grow with each work-log day, and that stay in the zip as
they were at the tag. Whatever is written into the runbook or the work log is published a second
time, in a file that cannot be recalled.

**The trigger.** The next release: before a tag after `v0.1.1` is pushed, decide whether the zip
keeps only the user documents, and either change the `zip` step or move this entry to Paid with the
decision to keep it as it is.

**Estimated cost to pay.** Not estimated. The change is in one step of one workflow, and it is
proven only by a release, since no test builds the zip.

### No backoff when the GitHub rate limit runs low

| | |
| --- | --- |
| **Added** | 2026-12-01, carried from PLAN.md O4 (written 2026-11-10) |
| **Where** | `internal/core/watcher.go` (the polling pace), `internal/adapters/github` |
| **Decided by** | Recorded in PLAN.md section 7; who decided is not recorded |

**What was deferred.** Polling keeps its pace (10 s busy, 60 s idle) whatever the account's remaining
rate limit is.

**Why it was the right call then.** Every request is conditional (ETag), and an unchanged answer
does not count against the limit, so the steady cost is close to nothing (PLAN.md section 7, O4).

**What it costs while it stands.** When another tool sharing the token uses the limit up, Runwatch
shows the 403 or 429 as a problem and keeps asking at the same pace until the limit resets
(`docs/TROUBLESHOOTING.md`).

**The trigger.** Not recorded. Until one is named this entry is a wish by this file's own rule; it
is here so the decision in PLAN.md has a place to get one.

**Estimated cost to pay.** Not estimated.

---

## Paid

<!--
  Kept rather than deleted. A record of debt actually being paid is the thing that makes the team
  believe entries here are real and not a graveyard.
-->

_Nothing paid yet._
