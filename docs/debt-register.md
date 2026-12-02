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

**The trigger.** Not named, and by this file's own rule the entry is a wish until it is. Diego's
decision, one of two. Either name the trigger; the one the code supports is: a problem line holding
`rate limit` (the text GitHub sends with its 403 or 429, shown as it comes) appears on the dashboard
or in `runwatch.log` on a day when Runwatch was the only tool using the token. Or decide it will
not be paid, and delete this entry and PLAN.md O4.

**Estimated cost to pay.** Not estimated. Half of it exists: the client keeps the remaining count
and the reset time from every answer (`Client.Rate` in `internal/adapters/github/github.go`), and
only its own test reads them. What is missing is the watcher slowing down on them.

---

## Paid

<!--
  Kept rather than deleted. A record of debt actually being paid is the thing that makes the team
  believe entries here are real and not a graveyard.
-->

### The release zip carried the whole `docs/` folder, the working records included

| | |
| --- | --- |
| **Added** | 2026-12-02, in the pull request that adopted Zero |
| **Paid** | 2026-12-02, branch `debt-cleanup`, before any release after `v0.1.1` |

The `zip` step of `.github/workflows/release.yml` copies a list: the four pages and the pictures
`README.md` links to. `internal/release_test.go` fails when the list and those links differ, so a
working record cannot get back in unnoticed. Still proven only by the next release: no test builds
the zip itself.
