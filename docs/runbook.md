# Runbook

<!--
  Installed by /zero (stage 2: memory). Yours to edit; Zero updates never touch it.
-->

The log of record for every **manual** command run against what Runwatch has outside this
repository: the GitHub repository (tags, releases, settings) and, on this PC, the runner services
and the copy of Runwatch that is running.

A release's own run is not in here beyond the tag push that fired it: the workflow run on GitHub is
its record. This file exists for the commands a person or a session ran by hand, which are exactly
the ones with no other trace.

## How to use it

Append at the moment the command runs, while the outcome is still in front of you, not at the end of
the session. Zero's log reminder will prompt you when it notices one.

New entries go at the top, so the most recent state is the first thing a person reads when something
is wrong.

## What counts

- Pushing a release tag (`git push origin v<X.Y.Z>`), deleting or moving one.
- Any `gh release` command that changes a release: create, edit, upload, delete.
- Any change to the GitHub repository's settings: branch protection, a ruleset, visibility, a secret
  or variable, Actions permissions.
- Starting, stopping or reconfiguring a runner service by hand, outside the app's own buttons.
- Anything the deny list stopped that a person then did deliberately.

`task` commands, the demo, the test suites and anything on the pretend GitHub are not runbook-worthy.
If you are unsure, log it: an unnecessary entry costs a line, a missing one costs an afternoon.

No real repository, account or machine name goes in an entry (hard rule 8 in `CLAUDE.md`): name a
runner service as `actions.runner.<owner>-<repo>.<name>`.

---

## Pending

<!--
  Commands that are planned but not yet run, so the next person does not run them twice or assume
  they already happened. Move an item to Executed the moment it runs, with its outcome.
-->

_Nothing pending._

---

## Executed

<!--
  Newest first. Every field earns its place: without the target you cannot tell which release or
  service a year later, and without the verbatim command you cannot tell what actually ran from what
  somebody meant to run.

  Each entry is a heading "### <date> — <title>", a table with Target, Who and Why, the verbatim
  command in a code block, then:

  **Outcome.** What actually happened, including anything unexpected. If it failed, say so and say
  what was done next.

  **Reversible?** How to undo it, or a plain statement that it cannot be undone.
-->

### 2026-12-31 — Publish the runner overview branch and delete three merged branches

| | |
| --- | --- |
| **Target** | GitHub branches of this repository, and the watched list of the copy running on the operator's PC |
| **Who** | The operator's assistant session, asked by the operator |
| **Why** | Three commits from 2026-12-16 existed only in a local worktree while the build made from them was in daily use; three merged branches were left on GitHub |

```bash
git rebase origin/main                      # in the runner-fleet worktree; one conflict, in README.md
git push -u origin runner-fleet
gh pr create --base main --head runner-fleet
git branch -D diegofal/ledger-rows-20261202-140519-edef8b
git push origin --delete diegofal/ledger-rows-20261202-140519-edef8b zero-accept-0.95.48 tray-menu-order
curl -X POST http://127.0.0.1:7878/api/watch -H "X-Runwatch: 1" -d '{"action":"add","repo":"<owner>/<repository>"}'
```

**Outcome.** The branch is on GitHub as pull request 7. The first review round found seven bugs, fixed
in the same pull request. The three deleted branches were pull request 6 (merged, same head), pull
request 5 (merged, same head) and pull request 1 (closed; its one commit reached main through pull
request 4). The running copy then listed a second repository's box runner on its job.

**Reversible?** The deleted branches can be recreated from `f00e22a`, `916218d` and `37d88e9`, which
GitHub keeps under each pull request. The watched repository is removed with the same request and
`"action":"remove"`. The pushed branch can be deleted until it merges.

### 2026-11-11 — Release v0.1.1 (written afterwards, from GitHub)

| | |
| --- | --- |
| **Target** | GitHub release `v0.1.1` |
| **Who** | Not recorded |
| **Why** | Ship the label matching for waiting jobs (`c63d6f4`) |

```bash
# not recorded at the time: an annotated tag v0.1.1 on c63d6f4 was pushed to origin
```

**Outcome.** The `release` run on the tag succeeded and the release was published on 2026-11-11
with `runwatch-v0.1.1-windows.zip`. Read back on 2026-12-01: the tag peels to `c63d6f4`, and the
zip's program prints `runwatch v0.1.1`.

**Reversible?** The release and the tag can be deleted on GitHub; copies already downloaded cannot
be recalled.

### 2026-11-10 — Release v0.1.0 (written afterwards, from GitHub)

| | |
| --- | --- |
| **Target** | GitHub release `v0.1.0` |
| **Who** | Not recorded |
| **Why** | First release, with the release workflow (`8161783`) |

```bash
# not recorded at the time: an annotated tag v0.1.0 on 8161783 was pushed to origin
```

**Outcome.** The `release` run on the tag succeeded and the release was published on 2026-11-10.
The zip was not read back.

**Reversible?** As above.
