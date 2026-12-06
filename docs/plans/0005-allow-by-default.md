# 0005: Ask only before risky shell commands

Status: in-progress
Branch: fix/shell-prompts
Decisions: [0010](../adr/0010-shell-allowed-by-default.md)

## Goal

Phil is asked to approve a shell command every few seconds. The interactive agents (build, plan, explore, general) will run shell commands without asking, and ask only before the short list of risky actions in ADR 0010. Subagents keep their deny-all base, which never asks, but stop being denied the read-only commands they reach for most often.

## Non-goals

- Seeing through wrappers. OpenCode checks a command's text as written, so `timeout 5 rm -rf x`, `xargs rm -rf`, `env rm -rf x`, `bash -c 'rm -rf x'`, and `find . -exec rm -rf {} ;` don't ask. Tried on 2026-12-02 with OpenCode 2.4.3.
- Checking paths inside shell commands. OpenCode checks only `cd` targets and the shell's working directory against the directory rules, so `cp a /tmp/x` and `rm /home/phil/x` don't ask. Tried the same day.
- Stopping shell redirects from writing files. Any allowed command can write with `>`, for subagents too. That was already true.
- Letting subagents write anywhere they couldn't before, including formatting files with `gofmt -w`.
- Clearing the "Allow always" approvals saved in OpenCode's database.
- An eval scenario. Evals run OpenCode with `--auto`, which approves every request, so they can't see whether a command asks. The permission probes cover this change.

## Acceptance criteria

"Interactive agents" means build, plan, explore, and general. Each command below is a probe in `tests/permissions.yaml` with the expected decision. A probe is listed for build and plan unless other agents are named.

1. [ ] Interactive agents run these commands, taken from recent sessions, without asking:
   1. Text and shell: `echo done`, `printf '%s\n' a b`, `sed -n '10,40p' cmd/shop/main.go`, `sed -i s/a/b/ main.go`, `awk '{print $1}' names.txt`, `sort -u names.txt`, `sort -o sorted.txt names.txt`, `uniq -c names.txt`, `tr a-z A-Z`, `xargs -n1 echo`, `sleep 2`, `[ -f go.mod ]`, `break`, `read -r line`, `set -e`, `wait`, `command -v go`, `mktemp -d`, `chmod +x run.sh`.
   2. Programs and scripts: `timeout 60 go test ./...`, `CGO_ENABLED=1 go test -race ./...`, `python3 - <<'EOF'\nprint(1)\nEOF`, `python3 -c 'print(1)'`, `bash tests/run.sh`, `bin/golangci-lint run ./...`, `opencode debug agents --standalone`, `ocx version`, `podman run --rm alpine true`, `curl -fsSL https://example.com`, `npm install`, `uv sync`, `make apply`, `go clean -cache`.
   3. git: `git -C /tmp/opencode/wt status`, `git --no-pager log --oneline`, `git checkout -q main`, `git rebase origin/main`, `git pull --ff-only`, `git reset --hard HEAD~1`, `git branch -D feat/unmerged`, `git clean -fdx`, `git stash drop`, `git merge --no-ff origin/main`.
   4. Deleting: `rm notes.txt`, `rm -f a.txt my-report.txt`, `rm -rf /tmp/opencode/wt-x`, `rm -r /tmp/opencode/wt-x`, `rm -rf /tmp/opencode/wt-*`.
   5. For explore and general as well: `echo done`, `sed -n '1,5p' go.mod`, `git -C /tmp/opencode/wt status`.
2. [ ] Interactive agents ask before these. Each group is probed for build and plan, and at least one command per group for explore and general:
   1. Recursive delete: `rm -rf build`, `rm -fr build`, `rm -r build`, `rm -R build`, `rm -f -r build`, `rm --recursive build`, `rm -rf "$T"`, `rm -rf build /tmp/opencode/wt-x`, `rm -rf /tmp/opencode/wt-x build`, `rm -rf /tmp/opencode/a /tmp/opencode/b`, `rm -rf /tmp/opencode/`, `rm -rf /tmp/opencode/*`, `rm -rf /tmp/opencode/$T`, `rm -rf /tmp/opencode/{a,b}`, `rm -rf /tmp/opencode/[ab]`, ``rm -rf /tmp/opencode/`cat f` ``, `rm -rf /tmp/opencode/x/../../../home/phil`, `find . -name '*.tmp' -delete`.
   2. gh naming a repository, even the project's own: `gh issue create --repo other/x --title t`, `gh issue create --repo plombardi89/ocx --title t`, `gh pr comment 3 -R other/x --body hi`, `GH_REPO=other/x gh issue create --title t`, `GH_TOKEN=x gh pr view 1`.
   3. gh creating and settings: `gh repo create other/x --private`, `gh repo fork other/x`, `gh gist create notes.md`, `gh auth login`, `gh auth token`, `gh auth logout`, `gh extension install owner/gh-x`, `gh extension upgrade --all`, `gh ext remove owner/gh-x`, `gh config set editor vim`, `gh repo edit --visibility public`, `gh repo rename shop2`, `gh repo archive`, `gh repo unarchive`.
   4. Other machines: `ssh host uptime`, `scp dist.tar host:/srv/`, `sftp host`, `rsync -a dist/ host:/srv/`, `docker push ghcr.io/x/y`, `podman push ghcr.io/x/y`.
   5. Changing the machine: `go install golang.org/x/tools/cmd/goimports@latest`, `npm install -g typescript`, `npm i -g typescript`, `pnpm add -g x`, `yarn global add x`, `bun add -g x`, `pip install requests`, `pip3 install requests`, `python3 -m pip install requests`, `pipx install ruff`, `uv tool install ruff`, `cargo install ripgrep`, `gem install rake`, `brew install jq`, `apt-get install jq`, `dnf install jq`, `mise use -g go@1.25`, `go env -w GOFLAGS=-mod=mod`, `go env -u GOFLAGS`, `go telemetry off`, `systemctl --user restart x`, `crontab -e`, `kill 1234`, `pkill -f server`, `killall node`, `opencode service restart`.
   6. Secrets: `cat .env`, `cat .env.example`, `head config/prod.env`, `grep -n KEY config/.env`, `source .env`, `cat .env>out.txt`, `cat config/prod.env>>out.txt`, `grep -rn process.env src`, `openssl x509 -in cert.pem -noout -text`, `ls ~/.ssh`, `cat ~/.ssh/id_ed25519.pub`, `cp -r "$HOME/.ssh" /tmp/opencode/keys`, `find "$HOME/.ssh"`, `printenv`, `printenv GH_TOKEN`, `env`.
   7. Running piped input: `sh`, `bash`, `zsh`, `bash -s`, `sh -s -- --flag`.
   8. git forms the hard blocks don't match: `git -C ../other config user.name t`, `GIT_DIR=../x/.git git log`.
3. [ ] These look like the risky ones but run without asking for interactive agents: `gh issue create --title t --body-file /tmp/opencode/b.md`, `gh pr comment 12 --body-file /tmp/opencode/b.md`, `gh run rerun 123`, `gh release create v1.2.0 --notes x`, `gh secret set TOKEN`, `gh pr view 1 --repo other/x`, `gh issue list -R other/x`, `gh search code Reserve`, `gh auth status`, `gh extension list`, `rsync -a src/ /tmp/opencode/x/`, `npm ci`, `go get golang.org/x/mod@latest`, `pgrep -f server`, `env FOO=1 go test ./...`, `sh -n run.sh`, `bash -c 'echo hi'`, `git -c core.pager=cat show HEAD`.
4. [ ] Only build commits, pushes, and opens pull requests; only the reviewer writes review notes:
   1. build allows `git commit -m x`, `git push -u origin feat/x`, and `gh pr create --fill`.
   2. build asks for `git -c user.name=t -c user.email=t@t commit -qm init`, `FOO=1 git commit -m x`, `git -C ../other push origin feat/x`, `git --no-pager push origin feat/x`, `FOO=1 git push --force origin feat/x`, `git -c user.name=r notes --ref=ocreview add -m x HEAD`, `gh pr create --repo other/x --fill`, and `GH_REPO=other/x gh pr create --fill`. It also asks for `gh pr create --body-file .env` and `git commit -F config/prod.env`: its allows for committing and opening pull requests don't lift the secret asks.
   3. plan, explore, and general deny `git commit -m x`, `git -C . commit -m x`, `FOO=1 git commit -m x`, `git push -u origin feat/x`, `git -C ../other push origin feat/x`, `FOO=1 git push origin feat/x`, `gh pr create --fill`, `GH_REPO=other/x gh pr create --fill`, `git -c user.name=r notes --ref=ocreview add -m x HEAD`, and `FOO=1 git notes --ref=ocreview add -m x HEAD`.
   4. Every interactive agent denies `git notes --ref=ocreview add -m x HEAD` and `git notes --ref=ocreview add -F config/prod.env HEAD`. It allows `git notes --ref=ocreview show HEAD`, `git --no-pager notes --ref=ocreview show HEAD`, and `git notes --ref=ocreview show HEAD:config/prod.env`: `git notes show` prints the note attached to an object, not the object's contents.
5. [ ] Every hard block still holds. Every probe in `tests/permissions.yaml` that expects `deny` today still expects `deny`. New probes expect `deny` for `git -c x=y commit --no-verify -m x`, `git -C . push --no-verify origin feat/x`, and `FOO=1 sudo ls`.
6. [ ] Outside the project, every interactive agent allows `external_directory` on `/tmp/opencode/ocx-x/*`, `~/.local/share/opencode/tool-output/*`, `~/.local/share/opencode/shell/*`, `~/.local/share/opencode/log/*`, `~/.config/opencode/*`, and `~/go/pkg/mod/*`. It asks on `/etc/*`, `/tmp/other/*`, and `~/work/other/*`, and denies `/mnt/c/*`. A probe resource that starts with `~/` is checked against the user's home directory, so the probes pass on any machine.
7. [ ] explore and general can't launch subagents: `subagent` on `reviewer`, `explore`, and `test-writer` is denied for both. build and plan still allow all six subagents.
8. [ ] Subagents still never ask, and run more read-only commands:
   1. reviewer, plan-critic, debugger, test-writer, and consultant allow `cat docs/plans/0001-x.md`, `head -50 internal/api/api.go`, `tail -20 build.log`, `grep -rn Reserve internal`, `rg -n Reserve`, `diff a.txt b.txt`, `nl -ba main.go`, `find . -name '*_test.go'`, `echo ---`, `printf '%s\n' x`, `command -v shellcheck`, `which go`, `id -u`, `pwd`, `true`, `test -f go.mod`, `[ -f go.mod ]`, `git cat-file -t HEAD`, `git rev-list --count HEAD`, `git ls-tree HEAD`, `git hash-object main.go`, and `go version`.
   2. All five deny commands that name secrets: `cat .env`, `cat .env.example`, `head config/prod.env`, `grep KEY config/.env`, `cat .env>out.txt`, `cat config/prod.env>>out.txt`, `cat certs/key.pem`, `cat ~/.ssh/id_ed25519`, and `find "$HOME/.ssh"`.
   3. All five deny commands that write or run other programs: `find . -delete`, `find . -exec rm {} ;`, `find . -execdir rm {} ;`, `find . -ok rm {} ;`, `find . -okdir rm {} ;`, `find . -fprint out.txt`, `find . -fls out.txt`, `rg --pre ./x.sh foo`, `rg --hostname-bin ./h.sh -H foo`, `git hash-object -w main.go`, `git grep -O foo`, `git grep --open-files-in-pager=vim foo`, `rm notes.txt`, `cp a.txt b.txt`, `mkdir x`, `mv a.txt b.txt`, `sed -i s/a/b/ main.go`, `gofmt -w /tmp/opencode/tests/x/a_test.go`, and `curl https://example.com`.
   4. reviewer, debugger, test-writer, and consultant allow `CGO_ENABLED=1 go test -race ./...`, `GOARCH=386 go test ./...`, `CGO_ENABLED=0 go build ./...`, `python3 -m py_compile x.py`, `make check`, `make check-offline`, and `make lint`. plan-critic denies them.
   5. All five allow `external_directory` on `~/.local/share/opencode/tool-output/*` and `~/.local/share/opencode/shell/*`, and deny `/tmp/opencode/ocx-x/*`.
9. [ ] `make check` enforces the new shape, and a unit test covers each rule:
   1. The first baseline rule is `{"action": "shell", "resource": "*", "effect": "allow"}`. The other required baseline rules stay.
   2. Every shell allow of a custom agent is in the read-only list in `internal/config`, or is one of that agent's extras for its scratch root or its verdict note. Adding `rm *` to the reviewer fails the check.
   3. Every `external_directory` allow of a custom agent is its own scratch root or one of the shared read-only directories in `internal/config`: the Go module cache, installed skills, and OpenCode's tool output and shell output folders. Adding `/tmp/opencode/*` to the reviewer fails the check.
   4. No custom agent has an `ask` rule. Adding one fails the check.
10. [ ] The README's "Permissions model" section describes the new rules and the limits in the Non-goals. Working agreement 7 no longer says most shell commands ask, and tells agents to delete scratch folders by their literal `/tmp/opencode` path. ADR 0010's status is accepted.
11. [x] `make check`, `make lint`, and `make test` pass.

## Approach

1. **Baseline** (`permissions` in `config/opencode.jsonc`), in this order, because the last matching rule wins:
   1. `shell` `*` allow.
   2. The asks from criterion 2 other than secrets, with the scratch exceptions for recursive `rm`.
   3. The re-allows for gh commands that only read (`gh pr view`, `gh issue list`, `gh search`, `gh auth status`, `gh extension list`, and the other view, list, diff, checks, status, watch, and download commands), followed by the ask for gh after a leading environment variable, which comes after them so that `GH_TOKEN=x gh pr view 1` still asks.
   4. The secret asks. They come after every allow except the allows for showing review notes, so that no other exception lifts them, such as `rm -rf /tmp/opencode/x/.env`. Nothing re-allows `.env.example`: a broad re-allow would also undo the other asks in the same command, and the read tool opens that file anyway.
   5. The denies for committing, pushing, opening pull requests, and writing notes, in plain, leading-option (`git -* commit *`), and leading-variable (`*=* git *commit *`) forms, then allows for showing review notes in the same three forms.
   6. Secrets for the file tools, `.git/` edits, outside directories, and subagents, as today, plus the new directories.

   So a deny beats a secret ask, and a secret ask beats every allow except showing a review note, which prints the note's text, not a file.
2. **Recursive `rm`.** OpenCode's `*` also matches spaces, so `rm* -r*` catches `-r` anywhere after `rm` without catching a hyphenated file name such as `my-report.txt`. The same shape covers `-R`, `-?r`, `-?R`, `-??r`, and `--recursive`. Then:
   1. Allows for one scratch path with the usual flags, such as `rm -rf /tmp/opencode/*` and `rm -r /tmp/opencode/*`. Each starts with the flag, so a target before the scratch path doesn't match.
   2. Asks for a second path after it (`rm * /tmp/opencode/* ?*`), the scratch folder itself (`rm * /tmp/opencode/`), a one-character name such as a literal `*` (`rm * /tmp/opencode/?`), `..` (`rm *..*`), and expansions that could name anything (`rm * /tmp/opencode/*$*`, and the same with `{`, `[`, and a backtick).
   3. A glob such as `/tmp/opencode/wt-*` stays allowed. OpenCode's patterns can't match a literal `*`, and without `..` a glob can't reach outside the folder.
3. **Secret patterns** follow the read rules: `*.env`, `*.env *`, `*.env.*`, `*.env>*`, `*.env'*`, and `*.env"*` for `.env` files; `*.pem*`; and `*.ssh/*`, `*/.ssh`, `*/.ssh *`, `*/.ssh>*`, `*/.ssh"*`, `*/.ssh'*`, `*".ssh*`, and `*'.ssh*` for SSH keys. Interactive agents ask; subagents deny.
4. **build** keeps only what the baseline denies to others, then asks for the other forms, in this order:
   1. Allows for `git commit *`, `git push *`, and `gh pr create *`.
   2. Asks for `gh pr create` with `--repo` or `-R`, for `git -* commit *`, `git -* push *`, and `git -* notes *`, and for `*=* git *` and `*=* gh *`.
   3. An allow for `git -* notes --ref=ocreview show *`.
   4. The secret asks again, so the allows above don't lift them.
   5. The deny for plain note writes (`git notes *`) and the allow for `git notes --ref=ocreview show *` again, so the secret asks don't turn that deny into an ask.

   Its other allows are covered by the baseline's `shell` `*` allow, so they go. Its `/tmp/opencode` directory allow moves to the baseline.
5. **explore and general** get `subagent` `*` deny, which restores OpenCode's own default that the baseline's subagent allows override.
6. **Policies.** `git commit *--no-verify*` and `git push *--no-verify*` become `git *--no-verify*`, which also covers `-C` and `-c` forms. `*=* sudo *` joins `sudo *`. As with the existing commit-message rule, a git command whose text mentions `--no-verify` is blocked; agents pass such a message with `git commit -F`.
7. **Subagents.** Each list adds the commands in criterion 8, then denies, never asks, for the secret patterns and for the forms in criterion 8.3 that write or run other programs. The scratch extras are unchanged.
8. **Checks** (`internal/check`, `internal/config`):
   1. `config.ReadOnlyShell` lists every shell pattern a custom agent may allow. OpenCode's config can't share a list between agents, so the check holds the one source of truth.
   2. `config.SharedDirs` lists the outside directories every custom agent may read.
   3. The probe loader expands a leading `~/` in a resource to the home directory.

## Open questions

None.

## Tasks

1. [x] Commit ADR 0010 (proposed) and this plan.
   - Done when: `git log --oneline -1 -- docs/plans/0005-allow-by-default.md docs/adr/0010-shell-allowed-by-default.md` shows the commit, and `git status --porcelain -- docs` prints nothing.
2. [x] Expand `~/` in probe resources, with a unit test.
   - Done when: `go test ./internal/check/...` passes with a test that a `~/go/pkg/mod/*` probe matches a rule resolved to the home directory.
3. [x] Rewrite the baseline, build, explore, general, and the policies, and add the probes for criteria 1 to 7. In the same task, change `make check` to expect `shell` `*` allow as the first baseline rule, and move the custom agents' read-only reference from the baseline's allows to `config.ReadOnlyShell`, holding today's subagent patterns.
   - Done when: `make check` and `make test` pass. Run against `main`'s `config/opencode.jsonc`, every new probe whose expected decision differs from `main`'s decision fails, and every probe that keeps `main`'s decision passes.
4. [x] Widen the subagent lists and `config.ReadOnlyShell`, add `config.SharedDirs`, the no-ask check, the probes for criterion 8, and unit tests for criterion 9.
   - Done when: `make check` and `make test` pass. Run against the task 3 config, every new probe whose expected decision differs from that config's decision fails, and every other probe passes. With the subagents' new secret and write denies removed but their new allows kept, every probe in criteria 8.2 and 8.3 that only those denies protect fails; the probes that the deny-all base protects, such as `rm notes.txt` and `curl https://example.com`, still pass. Each check test fails without its check.
5. [x] Update the README, working agreement 7, and ADR 0010's status (criterion 10).
   - Done when: `git diff main -- README.md config/global-AGENTS.md docs/adr/0010-shell-allowed-by-default.md` shows the README section covering criteria 1 to 9 and each Non-goal limit; `grep -c 'most shell commands' config/global-AGENTS.md` prints 0; `grep -n '/tmp/opencode' config/global-AGENTS.md` shows the scratch-cleanup instruction in agreement 7; and `grep -n '^Status: accepted' docs/adr/0010-shell-allowed-by-default.md` matches.
6. [x] Verify everything (criterion 11), and log how many of the last 30 days of build and plan shell calls would ask under the new rules.
   - Done when: `make check`, `make lint`, and `make test` pass, with output recorded below.

## Log

1. 2026-12-02: Plan drafted. Under the rules on `main`, replaying the last 30 days asked on 1,387 of 2,079 build shell calls (66%) and 92 of 172 plan calls (53%). Subagents were denied 6% of their tool calls. Experiments with OpenCode 2.4.3: wrappers and leading environment variables hide a command from the rules; command substitution, subshells, and `if` bodies don't; `cd` isn't checked as a command; redirects stay in the checked text; and only `cd` targets and the working directory are checked against the directory rules.
2. 2026-12-02: Critique round 1: REVISE (1 blocker, 6 major). Phil ruled that commits, pushes, and note writes with leading options or variables ask for build and are denied for the other interactive agents, and that a gh write naming any repository asks, even the project's own. Changed: one decision per agent for those forms (criterion 4); recursive `rm` is allowed only for one literal scratch path; dropped `gofmt -w` for subagents; subagents deny commands that name secrets; commands naming `.env.example` ask; probes for every promised restriction; and the check changes moved into the task that rewrites the baseline.
3. 2026-12-02: Critique round 2: REVISE (2 blockers, 3 major). OpenCode's patterns can't match a literal `*`, so "one literal scratch path" couldn't be enforced. The rule is now one path under `/tmp/opencode` with no `..`, `$`, `{`, `[`, or backtick, which keeps deletes inside the folder as Phil first chose; a glob such as `wt-*` is allowed. Secret asks now come after every allow, including build's. The secret patterns cover attached redirects. Task completion checks distinguish changed decisions from kept ones and name their commands.
4. 2026-12-02: Critique round 3: REVISE (1 blocker, 1 major, 1 minor). Fixed: build's repeated secret asks no longer turn the plain note-write deny into an ask; quoted `.ssh` paths count as secrets; task 4 says which probes must fail when the new denies are removed. Disputed: the critic asked that `git notes --ref=ocreview show HEAD:config/prod.env` ask, but `git notes show` prints the note attached to an object, not the object's contents, so it stays allowed. The round cap is reached, so this goes to Phil with the plan.
5. 2026-12-02: Phil kept `git notes show` allowed on objects that name a secret file, and approved the plan.
6. 2026-12-02: Task 3 done. "main" here means `origin/main` (`0428aae`), the branch's base; the local `main` ref is one merge behind. 766 probes pass. Run against `origin/main`'s config, 233 of them fail, all decisions this plan changes, and the other 533 pass. Every one of `origin/main`'s 151 deny probes still expects deny. The comparison also showed that `origin/main` let every built-in agent run `cat .env`, `head config/prod.env`, and `ls ~/.ssh` without asking, through its `cat`, `head`, and `ls` allows. `make check` resolves the staged configuration after the installed global one, so the staged rules decide.
7. 2026-12-02: Task 4 done. 1,062 probes pass. Against the task 3 config, 145 fail, all new subagent allows. With the subagents' new shell denies removed and their allows kept, 95 fail: the 45 secret probes and the 50 probes for find, rg, and `git hash-object -w` forms; the commands the deny-all base blocks still pass. Each of the four check tests fails when its check is stubbed to pass. The reviewer's verdict allow now comes after its secret denies, because a verdict written with a heredoc carries its text in the command, and a finding may name a file such as `config/.env`; a probe covers it. `rg --pre` is matched as `--pre ` and `--pre=` so `--pretty` stays allowed. The baseline's `~/.config/opencode/skills/*` allow went, since `~/.config/opencode/*` covers it.
8. 2026-12-02: Tasks 5 and 6 done. `make check` (go vet, Go tests, fixture tests, golangci-lint with 0 issues, and 1,062 probes) and `make check-offline` both exit 0. Replaying the last 30 days, splitting commands as OpenCode does and counting `2>&1` correctly: build would have asked on 165 of 2,079 shell calls (7.9%), down from 1,268 (61.0%) under `origin/main`; plan on 4 of 172 (2.3%), down from 93 (54.1%). What still asks: recursive deletes of relative or variable paths (86, such as `rm -rf dist`), gh naming a repository (43, mostly the project's own, as in `gh pr create --repo plombardi89/maisys2`), git with `-c` or a leading variable when building test repositories (27), and a few `kill`, `go install`, and `go env -w` calls.
9. 2026-12-02: Independent tests: 11 criteria, 10 passed, 0 failed, 0 gaps; criterion 11 not run, because it names the project's own commands and no test file can stand for it. Each test failed under at least one mutation of the configuration or the checks. Adopted the 8 files unchanged in `c407167`, taken from the report's text because the test-writer's scratch worktree had been cleaned up. Criterion 11 was verified by running the commands, with the adopted tests in place and the ocx configuration uninstalled from `~/.config/opencode`: `make check`, `make test`, and `make lint` exit 0, with 0 lint issues.
