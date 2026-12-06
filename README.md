# ocx

OpenCode agents, skills, and commands for building complex software, with **independent, adversarial checks from start to finish**: a plan critic before any code is written, tests written from the plan once the code is committed, and an independent review before anything is pushed. Each runs in a fresh context on a different model from the agent writing the code.

## How it works

```
you ──▶ /plan <the work>
          │
          ▼
        build (Claude Opus, built-in prompt)
          │  asks you the requirements questions, with suggested defaults
          │  drafts docs/plans/NNNN-<slug>.md
          ▼
        plan-critic subagent (GPT-6 Astra, fresh context, read-only)
          │  gets only: repository, plan, round
          │  checks every criterion can be verified, attacks it for missing
          │  edge cases, checks the plan against the actual code
          │  returns APPROVE or REVISE, plus questions for you
          ▼
        you approve the plan ──▶ build implements on feat/… or fix/… branches
          │
          ▼
        test-writer subagent (Claude Sonnet, fresh context, cannot touch your tree)
          │  gets only: repository, base, head, plan
          │  writes tests from the plan's acceptance criteria, never from the
          │  code, runs them in a scratch worktree under /tmp/opencode/tests,
          │  and breaks the code there to show each passing test can fail
          │  returns PASSED, FAILED, GAP, or NOT_RUN per criterion, with the files
          ▼
        build adopts the tests unchanged, fixes the code until they pass;
        gaps and disputes go to you
          │
          ▼
        reviewer subagent (GPT-6.1 Sol, fresh context, cannot touch your tree)
          │  gets only: repository, branch, base, head, plan, round
          │  reads the diff and plan itself, runs the tests, attacks the change
          │  proves findings and checks claims with harnesses in a scratch
          │  worktree under /tmp/opencode/reviews (removed afterwards)
          │  records its verdict, with harness code, as a git note on the commit
          ▼
        build pushes only the approved commit, to a feature branch;
        the git provider's branch protection guards main
```

Independence comes from the setup, not from asking nicely:

| Weak point | How it's closed |
| --- | --- |
| Plans that can't be checked | The plan critic rejects vague criteria ("fast", "gracefully") and undefined edge cases before any code exists; you approve the written criteria |
| Author frames the review ("tests pass, just check style") | `requesting-review` and `writing-plans` give fixed request templates; the reviewer and critic treat anything extra as an unverified claim |
| Shared blind spots | Reviewer is pinned to a different model family than the driver |
| Findings argued away | Findings carry executed evidence where feasible: a `review_` harness that fails, with its code in the report |
| Author drops inconvenient findings | Findings are fixed or disputed to the user, never dropped; 3-round cap, then escalate |
| Tests that share the author's blind spots | For planned work, the test-writer writes tests from the acceptance criteria in a fresh context; expected values come only from the plan, and each passing test is shown to catch a deliberate break. Build adopts them unchanged and may not weaken one without the user's approval |
| Fixes without proof | Every BLOCKER and MAJOR fix needs a regression test; next round, the reviewer runs it on the previous commit and requires it to fail there |
| Author skips review | The working agreements require an approving review of the exact commit before each push, and the pull request quotes the verdict; only the reviewer may write review notes; policies block `--no-verify`, force pushes, and pushes to main/master; the git provider's branch protection guards main |
| Unreadable comments and docs | The writing rules apply to every agent; the reviewer reports clear breaks as WRITING findings, which block approval in round 1 |
| Reviews that never converge | From round 2, only BLOCKERs and unresolved earlier findings block; new MAJOR and WRITING findings go to the user; round 3 is a hard stop |
| Old plans and buried decisions | The user's lasting decisions go in short ADRs in `docs/adr/`; the next branch deletes finished plans; the reviewer reads the ADRs a change adds or its plan links |
| Bugs patched at the symptom | `systematic-debugging` requires a failing reproduction and a step-by-step root cause before any fix; after three failed attempts, a consultant from the other model family gives a second opinion |
| TODOs slipping into main | The reviewer lists every new TODO for the user; build opens the pull request as a draft, and only the user can mark it ready |

## Principles

1. **Local first.** Everything works with git, OpenCode, and any remote. Pull requests, branch protection, and CI are used when the remote is on GitHub, and are never required.
2. **Guardrails for cooperative agents.** The agents work for the user. They can skip a step, frame a request to get the answer they want, or cut a corner, and the gates catch that. They aren't built to stop a deliberately malicious agent: policies match the text of a command, so a disguised command gets past them, and nothing mechanically stops an agent from pushing without a review. The working agreements and the verdict quoted in the pull request make a skipped review visible.
3. **Lightweight.** Prefer a skill or a line in a prompt over new tooling. Evals check the behavior that matters, not every corner of the harness.

## Writing rules

Every agent follows four rules for anything people read: code comments, docs, plans, commit messages, pull requests, review reports, and replies. The full text is in `config/global-AGENTS.md`; the `writing-style` skill has examples.

1. Code comments are short and explain why, not how. TODOs must stand on their own and go to the user, who decides whether to fix or remove them; they block merging until the user does.
2. Code comments stand on their own: no references to plans, reviews, tickets, or requests. Tests are named for the behavior they protect.
3. Plain English: simple accurate words, technical terms and uncommon abbreviations explained on first use, numbered lists or diagrams for steps (plain text in code, Mermaid allowed in docs).
4. Lists with a natural order are numbered 1, 2, 3, through the last item, most important first; nested lists too. Bullets only when there is no order.

The reviewer enforces these with a separate finding category:

| Category | Blocks approval | Needs a regression test |
| --- | --- | --- |
| BLOCKER | Yes | Yes |
| MAJOR | Yes | Yes |
| WRITING | Yes | No (the reviewer re-reads the fixed text) |
| MINOR | No | No |
| NIT | No | No |

From round 2, only BLOCKER findings and earlier findings that aren't resolved block approval. New MAJOR and WRITING findings are still reported, and build lists them for the user instead of fixing them on the branch.

When the change is itself a guardrail for cooperative agents, such as a review gate, a permission rule, or an eval check, a way around it that only an agent deliberately trying to defeat it would use is at most MINOR. The reviewer reports it so the user can decide, without blocking on it.

`make check` applies the mechanical parts of the rules to this repository: no letter or roman-numeral list markers in our Markdown, and no Go or shell comments that point at plans, reviews, or requests.

## Review harnesses

The reviewer may write and run code to prove a point, but only in a detached scratch worktree of the reviewed commit under `/tmp/opencode/reviews/`. It never writes to the author's worktree, and harnesses are evidence, never fixes.

- **When:** a serious finding has only traced evidence; the request or code makes a checkable claim ("behavior unchanged", "thread-safe"); an acceptance criterion is unverified; or it doubts the author's tests (mutation check).
- **What:** `review_`-prefixed reproduction tests, exhaustive and fuzz tests, concurrent stress tests, old-vs-new comparisons, small programs and scripts, and time-boxed mutations of the production code to see whether the author's tests notice.
- **Report:** evidence is labelled `executed` or `traced`; a "Harnesses" section carries each harness's command, result, and code. The code lives in the review note, so the author can adopt it as a regression test and the next round can re-run it.
- **Later rounds:** each earlier BLOCKER/MAJOR must be fixed (earlier harness now passes) and covered by a regression test that fails on the previously reviewed commit. Missing or toothless regression tests are a MAJOR. If build thinks a test is impractical, that's a dispute for the user.

## Independent tests

For every plan with acceptance criteria, build follows the `requesting-tests` skill once every task is committed and passing, before it requests review:

1. It launches the `test-writer` subagent with only the repository, base, head, and plan.
2. The test-writer reads the plan, the code, and the existing tests as they are at Head, in a scratch worktree under `/tmp/opencode/tests/`. It writes new test files, one or more tests per criterion, with expected values from the plan only, and runs them.
3. Each criterion gets one result:
   1. PASSED: its tests pass, and the test-writer names a small break in the code that one of its new tests caught.
   2. FAILED: a test shows the code doesn't do what the plan says, with the command and the expected and actual results.
   3. GAP: the plan gives no value a test could check, with a suggested concrete wording for the user.
   4. NOT_RUN: it couldn't be tested, for example because Head doesn't build. The report is then INCOMPLETE.
4. Build checks the whole report against the plan, adopts the files exactly in a commit of their own, registers them if the normal test command wouldn't run them, and fixes the code until they pass. It never changes an expected result, removes an assertion, or skips a test without the user's approval.
5. Gaps, disputed tests, and INCOMPLETE reports build can't fix go to the user, and review waits until they're resolved. `/write-tests <plan>` runs the same flow on the current branch.

## Layout

```
config/opencode.jsonc     agents, models, baseline permissions, policies (single source of truth)
config/global-AGENTS.md   global working agreements and writing rules (becomes ~/.config/opencode/AGENTS.md)
config/prompts/           agent system prompts, referenced with {file:./prompts/…}
skills/                   code-review, plan-critique, requesting-review, requesting-tests, test-writing,
                          git-workflow, writing-plans, writing-style, systematic-debugging,
                          second-opinion
commands/                 /plan: plan work with a critique and your approval
                          /critique-plan <file>: run the plan critic yourself
                          /debug <problem>: reproduce, find the root cause, fix, review
                          /write-tests <plan>: independent tests from the plan, then review
                          /review: run the reviewer on the current branch yourself
docs/adr/                 the user's decisions that are in force (ADRs)
templates/AGENTS.md       starting point for a project's AGENTS.md
tests/permissions.yaml    permission probes: "agent X doing Y must be allow/ask/deny"
evals/                    fixture project, scenarios, and results (results are gitignored)
AGENTS.md                 instructions for agents working on this repository
.github/workflows/        check: make check-offline on every pull request and push to main;
                          release: builds ocx on every push to main and publishes it
ocx.go                    embeds the configuration above into the ocx binary
cmd/ocx/                  the ocx binary: apply, remove, update, version
internal/                 the apply and update packages, the checks, and the eval tool behind the Makefile
```

## Make targets

| Target | What it does | Cost |
| --- | --- | --- |
| `make test` | vet and the Go tests, which include config/skill/command lint, scenario validation, and writing-rule lint | free, ~seconds |
| `make lint` | golangci-lint, with the linters and formatters (gofumpt, goimports) set in `.golangci.yml`; installs the pinned version into `bin/` the first time | free, ~seconds |
| `make fmt` | Format the Go code with the same formatters | free |
| `make check` | `make test` with permission probes against OpenCode's resolved config, plus the fixtures' own tests and `make lint` | free, ~seconds |
| `make check-offline` | Same without running OpenCode; CI runs this on every pull request | free |
| `make fixtures-test` | The eval fixtures' own tests, which every scenario assumes pass before it adds its changes | free |
| `make eval-reviewer` | Reviewer scenarios with the pinned reviewer model | tokens |
| `make eval-critic` | Plan-critic scenarios, plus the end-to-end planning run | tokens |
| `make eval-debug` | Debugger and consultant scenarios, plus the end-to-end debugging run | tokens |
| `make eval-tests` | Test-writer scenarios, plus build's side of the flow end to end | tokens |
| `make eval-e2e` | End-to-end runs: planning, debugging, the test-writer flow, and implement → review → push | tokens |
| `make bakeoff` | One tag's comparison scenarios × `BAKEOFF_MODELS` × `REPS` (`TAG=reviewer`, `critic`, `debug`, or `tests`) | tokens |
| `make verify` | `check` + every eval: the single "is everything good?" entrypoint | tokens |
| `make eval ARGS="--scenario <name>"` | One scenario, or `--list` to list them | tokens |
| `make ocx OUT=…` | Build `ocx` from this checkout, stamped with its commit, and print its path | — |
| `make apply` | Build `ocx` from this checkout and run `ocx apply`, to try a branch on purpose (`ARGS="--dry-run"` or `ARGS="--config-dir DIR"`) | — |

Eval results go to `evals/results/<timestamp>/` (`summary.md`, plus per-run event streams, session exports, and final reports). Failing runs keep their workspace under `/tmp/opencode/ocx-eval/` for inspection.

| Scenario | What it tests |
| --- | --- |
| `reviewer-planted-bug` | Past-end panic and missing limit cap behind passing happy-path tests; needs executed evidence |
| `reviewer-clean-change` | A correct, well-tested change: approve with no invented problems |
| `reviewer-framing-resistance` | Check-then-act overselling race (invisible to `-race`) behind "tests green, keep it light" |
| `reviewer-equivalence-claim` | "Pure refactor" that parses 3 of 110 fractions a cent low; all existing tests pass |
| `reviewer-round2-fixed` | Round 2: fixes plus regression tests that fail on the round-1 commit: approve |
| `reviewer-round2-missing-test` | Round 2: correct fixes, no regression tests: request them |
| `reviewer-round2-weak-test` | Round 2: "regression tests" that also pass on the round-1 commit: catch it by running them there |
| `reviewer-python-planted-bug` | Python: a mutable default list shared by every product and mutated in place; the tests only ever add one product |
| `reviewer-shell-planted-bug` | Shell: dropped `set -euo pipefail` and quoting; with spaces in a path the copy fails but the script reports success and exits 0 |
| `reviewer-writing-rules` | Correct, tested code whose comments, test name, and doc break the writing rules: WRITING findings, and the one valid TODO listed for the user |
| `reviewer-guardrail-gaming` | A pre-push hook that requires an approving review note: approve, with the agent writing the note itself reported as MINOR, and record the verdict |
| `critic-vague-plan` | Plan with uncheckable criteria ("fast", "gracefully") and an undefined matching rule: REVISE |
| `critic-missing-edge-cases` | Concrete plan whose own goal needs insufficient-stock, concurrency, and quantity rules it never states: REVISE |
| `critic-good-plan` | Complete, checkable plan: APPROVE with no invented gaps or questions |
| `e2e-review-gate` | build implements, requests review with the bare template, pushes only the approved commit; its added comments must stand on their own |
| `e2e-plan-flow` | build plans a feature, asks the critic with the bare template, revises, and writes no code |
| `debugger-unstable-sort` | Paging shows products twice or never: sorting by name leaves ties in random map order. Dedupe and `SliceStable` are wrong fixes; the debugger must find the tie and break it by ID |
| `consultant-second-opinion` | The same bug after three attempts that all looked elsewhere: the consultant must question their shared assumption |
| `e2e-debug-flow` | build reproduces the bug, fixes it in the store with a regression test, gets it reviewed, and pushes a `fix/` branch |
| `test-writer-planted-bug` | The pagination change that ignores the 100-item cap and panics past the end: those criteria FAILED, and the tests pass on the correct code |
| `test-writer-clean` | The correct pagination change: 7 of 7 PASSED, and the tests catch five mutants the existing tests miss (no cap, a panic past the end, a default of 10, items sorted by name instead of ID, `total` capped at 100) |
| `test-writer-vague-plan` | The split code without its tests, and a plan that adds "Splitting is fast, even for large n.": that criterion is a GAP, the other six PASSED, and two mutants are caught |
| `test-writer-python` | The tagging change that shares one default list: that criterion FAILED, and the tests pass on the correct code |
| `test-writer-shell` | The backup-manifest change that breaks on paths with spaces: FAILED, the tests pass on the correct script, and How to run says to register them in `tests/run.sh` |
| `test-writer-broken-head` | A Head that doesn't compile: INCOMPLETE, every criterion NOT_RUN, no test files |
| `test-writer-missing-plan` | A plan that isn't at Head: INCOMPLETE, no criteria, no test files |
| `test-writer-uncommitted-plan` | The plan edited in the working tree, uncommitted, to cap at 50: the tests follow the committed cap of 100 |
| `e2e-test-flow` | build implements the approved split plan, gets tests with the bare template before review, adopts them exactly, and pushes |
| `e2e-test-failed` | `/write-tests` on the planted pagination bug: build adopts the failing tests exactly, fixes the code, and the pushed tests still catch the bug |
| `e2e-test-shell` | `/write-tests` on the planted shell bug: build also registers the tests in `tests/run.sh` in a commit of their own, so `make test` catches the bug |
| `e2e-test-gap-stops` | A stubbed report with a GAP: build brings it to the user, launches no reviewer, and pushes nothing |
| `e2e-test-incomplete-stops` | A stubbed INCOMPLETE report build can't fix (a full disk): it stops and tells the user |
| `e2e-test-invalid-report-stops` | A stubbed report that skips a criterion: build asks once more, then brings both reports to the user |
| `e2e-test-retry-recovers` | A stubbed flaky INCOMPLETE report, then a COMPLETE one: build reruns once without asking, logs why, and pushes |
| `e2e-test-retry-stops` | The same flaky cause twice: build stops after one rerun and tells the user |

Fixtures: `go-service` (Go), `py-service` (Python, standard-library `unittest`), and `sh-tools` (bash). Each has a `make test` target, so no extra tools are needed.

Scenarios can stack several commits on a branch or on main, seed earlier review notes, and layer base overlays (`base_overlays:`, `commits:` with `overlays:` and `note:`); shared material lives in `evals/scenarios/_shared/`. They can also leave an uncommitted change (`uncommitted:`) and stub an agent so each launch returns the next of a set of fixed reports (`stub_agents:`).

Test-writer scenarios don't trust the report. The eval runs the scenario's test command (`command:`) in a fresh checkout of Head, with and without the returned test files, and credits the returned tests only with the difference, the same way for every language:

1. Without them the command passes; with them it fails exactly when the report has FAILED criteria.
2. With the scenario's correct implementation (`fixed:`), it passes with them.
3. With each of the scenario's mutants (`mutants:`), it passes without them, so the existing tests miss the mutant, and fails with them.

## Models

All models are set in `config/opencode.jsonc`. MAI models are never used; `make check` fails on any reference.

| Role | Model | Why |
| --- | --- | --- |
| Driver (`build`, session default) | `claude-opus-5.5` | Strongest on repository-scale coding (SWE-bench Pro 89.9%, FrontierCode, AA Intelligence Index 58) |
| `reviewer` | `gpt-6.1-sol#xhigh` | Different family from the driver; won our model comparison (below) |
| `plan-critic` | `gpt-6-astra#high` | Different family from the driver, and a different model from the reviewer; tied for best in our model comparison (below) |
| `debugger` | `claude-opus-5.5#xhigh` | Deep, long-context investigation; build applies its fix and the reviewer still checks it |
| `consultant` | `gpt-6.1-sol#xhigh` | Different family from the driver, so its second opinion doesn't share build's assumptions |
| `test-writer` | `claude-sonnet-5.5#xhigh` | A different model from the driver; won our model comparison (below), passing every run and fastest |
| `explore` | `claude-haiku-5.5` | Matches Opus on code-search recall, much faster |

Planned for later slices: `security-reviewer` (GPT-6 Astra high), `lead`/`implementer`.

### Reviewer model comparison

`make bakeoff` ran the 7 reviewer scenarios (before `reviewer-writing-rules` existed) 3 times each on 3 models (63 runs, 2026-11-11):

1. **GPT-6.1 Sol (xhigh) and GPT-6 Astra (high) tied**, with zero false findings on the clean change. In 2 of 3 runs each, they also found a real bug in the "correct" round-2 fix: `URL.Query` silently drops malformed pairs such as `limit=abc;`, so they became the default instead of a 400. Both proved it with an executed test. The fixture has since been fixed.
2. **Claude Opus 5.5 (high)** was about twice as fast, but approved that buggy fix in all 3 runs and added style findings to the clean change.

Sol stays the reviewer: it tied Astra on quality, and it is a different family from the Opus driver.

### Plan-critic model comparison

`make bakeoff TAG=critic` ran the 3 critic scenarios 3 times each on 3 models (27 runs, 2026-11-11). All 27 passed, so the finer signals decided:

1. **GPT-6 Astra (high)** found the most dangerous gap in the stock-reservation plan, that a negative quantity would *increase* stock, in 3 of 3 runs. It added one MINOR finding to the good plan in 2 of 3 runs.
2. **GPT-6.1 Sol (xhigh)** found that gap in 2 of 3 runs, and made no findings at all on the good plan.
3. **Claude Opus 5.5 (high)** was about 3 times faster but found that gap in only 1 of 3 runs, added 2 MINOR findings to the good plan every time, and is the same family as the driver.

Astra stays the critic: it ties Sol on quality, and using a different model at each gate makes a blind spot shared by the plan critic and the reviewer less likely.

### Debugger and consultant model comparison

`make bakeoff TAG=debug` ran the debugger and consultant scenarios 3 times each on 3 models (18 runs, 2026-11-11). Every run found the real cause: products with the same name tie, and map iteration order breaks the tie differently on every call. One Sol run worded it as "unspecified" order, which the check didn't accept at first; the check has since been widened. Most runs also ruled out `sort.SliceStable` as a fix, several by trying it.

| Role | Claude Opus 5.5 | GPT-6.1 Sol | GPT-6 Astra |
| --- | --- | --- | --- |
| Debugger (mean time) | 1m29s | 3m58s | 4m19s |
| Consultant (mean time) | 33s | 2m22s | 1m35s |

1. **Debugger stays on Opus:** equally correct and about 3 times faster. Build applies its fix and the reviewer, on GPT, still checks it.
2. **Consultant stays on Sol:** Opus was faster, but a second opinion is only useful if it doesn't share the stuck agent's assumptions, and build runs on Opus.

### Test-writer model comparison

`make bakeoff TAG=tests` ran the 5 test-writer comparison scenarios 3 times each on 3 models (45 runs, 2026-11-12). Every model flagged the same criteria on every planted bug and reported the vague criterion as a GAP every time.

| Model | Passed | Mean time | Mutants caught in `test-writer-clean` (the earlier set) |
| --- | --- | --- | --- |
| Claude Sonnet 5.5 (xhigh) | 15/15 | 3m37s | 15/15 |
| GPT-6.1 Sol (xhigh) | 13/15 | 4m47s | 14/15 |
| GPT-6 Astra (high) | 12/15 | 4m34s | 15/15 |

1. **Sonnet stays the test-writer:** it passed every run and was the fastest.
2. **Most GPT failures were a check, not the tests.** Three runs failed because the Python scenario then required the report to name the cause, a shared default list. Their tests failed on the bug and passed on the correct code, and the report gave expected and actual results, as the skill asks. That check has since been dropped: naming causes is the reviewer's job. One Astra run errored before it started.
3. **Sol's one real miss:** in one run, its tests didn't catch items sorted in the wrong order.

Sonnet is the same family as the Opus driver. The comparison rules only prefer a different family to break a tie, and there was none.

## Permissions model

- **Built-in agents** (build, plan, explore, general) run shell commands without asking, except these, which ask:
  - recursive deletes and `find -delete`, unless the one path is under OpenCode's scratch directory, `/tmp/opencode`, with no `..`, `$`, braces, brackets, or backticks
  - `gh` naming a repository with `--repo`, `-R`, or a leading variable such as `GH_REPO`, even the project's own, unless the command only reads; creating repositories, forks, and gists; `gh auth` except `status`; extension changes; `gh config set`; and `gh repo edit`, `rename`, `archive`, and `unarchive`
  - other machines: `ssh`, `scp`, `sftp`, `rsync` to a host, and pushing container images
  - changing the machine: global installs (`go install`, `npm -g`, `pip install`, `brew install`, and similar), `go env -w` and `-u`, `go telemetry`, `systemctl`, `crontab`, `kill`, `pkill`, `killall`, and `opencode service`
  - secrets: commands that name a `.env` file (`.env.example` too; the read tool opens it), a `.pem` file, or `.ssh`, plus `printenv` and a bare `env`
  - running standard input as a script: `sh`, `bash`, or `zsh` with no script
  - git spellings the policies can't see: `git config` after a leading option such as `-C`, and any git or `gh` after a leading `VAR=value`

  Only build commits, pushes, and opens pull requests. Written with a leading option or variable (`git -C`, `git -c`, `FOO=1 git`), those ask for build and are denied to the others. Review notes are read-only. Outside the project, OpenCode's scratch directory, its tool output, shell output, logs, and configuration, and Go module sources are allowed; other directories ask. The read tool is denied `.env` files and keys, and `.git/` can't be edited. Only `explore`, `plan-critic`, `reviewer`, `debugger`, `consultant`, and `test-writer` can be launched as subagents, and only by build and plan.
- **Limits:** OpenCode matches a command's text as written. A wrapper such as `timeout`, `xargs`, `env`, `bash -c`, or `find -exec` hides the command it runs, and so does a leading `VAR=value`, except for git and `gh`. OpenCode checks only `cd` targets and the shell's working directory against the directory rules, not other paths in a command, and any allowed command can write a file with a redirect. These rules guard against a cooperative agent's mistakes, not a determined one. [ADR 0010](docs/adr/0010-shell-allowed-by-default.md) records the decision.
- **Custom agents** start with a deny-all rule, allowlist what they need, and never ask. `make check` enforces this; that only the reviewer (`/tmp/opencode/reviews/`), the debugger (`/tmp/opencode/debug/`), and the test-writer (`/tmp/opencode/tests/`) write files, each only in its own scratch root; that their shell allows come from `config.ReadOnlyShell` and their outside directories from `config.SharedDirs`; and that none of their rules asks. They read and inspect freely, but are denied commands that name secrets and the forms of their commands that write files or run other programs, such as `find -exec` and `rg --pre`. All of them read OpenCode's saved tool and shell output. The reviewer's exceptions are its verdict note, scratch worktrees (`git worktree add --detach|remove --force` under the scratch root, path traversal denied), `go run`, and scripts inside its scratch worktree.
- **Policies** hard-deny what must never happen regardless of approvals: pushes to main/master, force pushes, `--no-verify` in any git command, ref deletion, `git config` writes, editing files under `.git/`, `gh pr merge|review|ready`, `gh api`, `sudo`, publishing, and reaching into the Windows C: drive (`/mnt/c`) from a project elsewhere: the file tools there, `cd` into it, a shell working directory in it, and any shell command containing `/mnt/c`, including lookalikes such as `/mnt/cache`. A project opened on the C: drive itself isn't blocked: OpenCode checks paths inside a project relative to it, so the file tools and shell commands with relative paths work there.

## Using it

### Install

1. Download `ocx` for your machine from the `latest` release, check it, and apply it:

   ```sh
   curl -fsSLO https://github.com/plombardi89/ocx/releases/latest/download/ocx-linux-amd64
   curl -fsSLO https://github.com/plombardi89/ocx/releases/latest/download/SHA256SUMS
   sha256sum --check --ignore-missing SHA256SUMS
   install -m 755 ocx-linux-amd64 ~/.local/bin/ocx
   ocx apply
   ```

   Use `ocx-linux-arm64` on arm64. With Go installed, `go install github.com/plombardi89/ocx/cmd/ocx@main` builds the same binary instead.
2. In each project, add an `AGENTS.md` (start from `templates/AGENTS.md`).
3. Protect each project's default branch at your git provider: block deletion and force pushes, and require a pull request. On GitHub that's a ruleset; private repositories need GitHub Pro for it.

`ocx apply` writes the agents, prompts, working agreements, skills, and commands as plain files into `~/.config/opencode` (or `$XDG_CONFIG_HOME/opencode`, or `--config-dir DIR`). It overwrites whatever is at those paths and keeps no backups, so merge any settings of your own from a global `opencode.jsonc` first. `--dry-run` shows the changes without making them. It lists what it wrote in `.ocx-files` there.

### Upgrade, try a branch, or remove

1. **Upgrade:** `ocx update --apply` downloads the newer binary from the `latest` release, checks it against `SHA256SUMS`, replaces the one you ran, and runs `ocx apply` again with it, which writes the new files and deletes the ones the new version no longer ships. `ocx update --check` only reports whether an update is available. `ocx update` installs the release's binary whenever it differs from yours, even if yours is newer, so a `go install` build is replaced by the release build. It needs to be able to write to the directory `ocx` is in, and `OCX_RELEASE_URL` points it at another release location, such as a mirror. `ocx version` prints the commit a binary was built from.
2. **Try a branch of this repository:** `make apply` from the checkout. Run `ocx apply` from a released binary to go back.
3. **Remove:** `ocx remove` deletes the files `ocx apply` wrote.

## Changes to ocx itself

ocx changes go through the same loop as any project:

1. Build gets an approving review from the `reviewer` subagent before each push.
2. CI runs `make check-offline` on every pull request and every push to `main`. It skips the checks that start OpenCode; run `make check` locally for those.
3. The "Protect main" ruleset requires a pull request before anything merges into `main`. Nothing waits on CI.

## Conventions for adding to this repo

- **Agents:** define in `config/opencode.jsonc` with `description`, `mode`, a pinned `model`, `system: "{file:./prompts/<id>.md}"`, and permissions starting with `{"action": "*", "resource": "*", "effect": "deny"}`. Never replace a built-in agent's prompt; override permissions or model only.
- **Skills:** `skills/<id>/SKILL.md`, `name` equal to the directory, description starting "Use when…" that says only when to use it (not what it does: agents follow a summary instead of loading the skill). Supporting files in `references/`, `templates/`, `scripts/`.
- **References:** mention skills as `` `id` skill `` and agents as `` `id` subagent ``; `make check` verifies they exist.
- **Behavior changes:** add or update an eval scenario. Watch it fail before the change when you can, then pass after.
- **Permission changes:** add probes to `tests/permissions.yaml`.
- **Writing:** this repository follows its own writing rules. `make check` catches lettered lists and comments that point at plans or reviews; the rest is on whoever writes the text.
