# Onboarding

<!--
  Playbook artifact, installed by /zero on 2026-12-01. Yours to edit; Zero updates never touch it.
-->

How to start working on Runwatch. Written for someone joining a repository that already runs
this way, so it explains the parts that are not obvious from the code.

## 1. Read these three, in this order

1. **[The working agreements](working-agreements.md)**, linked from `CLAUDE.md`. Fifteen minutes,
   and the only document here you are expected to have actually read before your first pull request.
   Then `CLAUDE.md` itself: the hard rules about this product's code and the pitfalls already known.
2. **[OPERATING-MODEL.md](OPERATING-MODEL.md)**, who holds what. Shorter. Explains why some things
   need an explicit yes.
3. **The last week of `docs/work-log/`.** Not for the detail. It shows you what is actually being
   worked on and what has been getting in the way, which no architecture document does.

Then [ARCHITECTURE.md](ARCHITECTURE.md) before changing any code: it says where every fact the app
shows comes from and why.

## 2. Get it running

You need Go 1.26 first on `PATH`, [Task](https://taskfile.dev), golangci-lint v2, and Chrome or Edge
for the browser tests.

```bash
git clone https://github.com/diegofal/runwatch
cd runwatch
task ci
task demo
```

`task ci` passing on a fresh clone is the bar. If it does not pass, that is a bug in the setup and
worth fixing as your first contribution, because you are the only person who can still see it.
`task demo` runs the real app on made-up runners and a pretend GitHub: it needs no token and no
runner, and it is how you look at anything.

Per clone, once, for Zero's push checks and tools (both are local and not committed):

```bash
node -e "require(process.env.CLAUDE_PLUGIN_ROOT+'/scripts/lib/pre-push-shim.cjs').install(process.cwd())"
node "<the procedures package>/install.cjs" --workspace "$PWD" --shims
```

## 3. Understand the loop before your first change

Every change, whoever makes it, runs the same four steps. They are in the working agreements, not in
a set of commands you have to remember.

| Step | What it settles |
| --- | --- |
| Understand | Read it, then say the work back in plain language before touching git |
| Plan | Files that change, the tests that will prove it, scope. Then an explicit go-ahead |
| Build | The failing test written and watched fail, then the implementation |
| Verify, then close | Judged against the plan, recorded, cleaned up |

Plus the local gate between building and opening the pull request: `task ci`, the same checks CI
runs.

Three things surprise people:

- **The failing test comes first**, and you watch it fail before writing the implementation. Not a
  formality: a test that passes before the code exists is testing nothing, and this is how you find
  out.
- **Merging is a separate approval**, every time. Green CI is not consent.
- **A branch is a worktree.** `git worktree add ../_wt/runwatch-<branch> -b <branch> origin/main`,
  never `git checkout -b` or `git switch` in the main checkout: several sessions share it.

## 4. Where the record lives

| File | Holds |
| --- | --- |
| `docs/work-log/<date>.md` | What happened, by day |
| `docs/runbook.md` | Every manual command against GitHub or this PC, and its outcome |
| `CHANGELOG.md` | What changed and why, including decisions review changed |
| `docs/debt-register.md` | What was knowingly deferred, and its trigger |
| `PLAN.md` | The facts the design rests on, the decisions, and what is open (section 7) |

These are not admin overhead, they are how someone resumes your work when you are away. A session
will remind you when an entry is owed.

## 5. The environments

One: the **release** on GitHub, made by pushing a tag `v<X.Y.Z>`, by hand, through the
`deploy-release` skill. There is no staging.

Never point anything at the real runners, real repositories or the real data folder
(`%APPDATA%\Runwatch`). Not to debug, not to check one value. Everything runs on the demo or on
`internal/fakegh`; the `seed-test-data` skill says how. The working agreements explain the boundary;
the short version is that it is about access, not discretion.

## 6. Your first change

Pick something small and real, for example an open item in `PLAN.md` section 7. Then:

- Read the request, and **say it back** in your own words before planning. This catches the case
  where it has been overtaken by a later decision, which is more common than it sounds.
- Branch from `origin/main` as a worktree, never from a local copy that may have drifted.
- Write the failing test first.
- Ask when you are unsure. **A question is not a work order**, and asking one costs nothing; the
  same rule protects you when someone asks you one.

## 7. If something blocks you

A blocked command is the guardrail working, not a bug. Bring it to Diego rather than looking for
the phrasing that gets past it. The deny list in `.claude/settings.json` exists to keep a session
away from the runner services and folders on this PC and from the copy of Runwatch that is running;
`guardrails.notes` in `.claude/zero.config.json` says where each rule came from.
