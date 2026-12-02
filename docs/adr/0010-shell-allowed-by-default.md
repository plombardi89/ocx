# 0010: Interactive agents run shell commands without asking

Status: accepted
Date: 2026-12-02
Replaces: none

## Context

The interactive agents (build, plan, explore, general) asked before every shell command that wasn't on an allowlist. Phil was asked for approval every few seconds. Replaying 30 days of his sessions against the widest allowlist so far, about two in three build shell calls and one in two plan calls would still have asked. The misses were a long tail: text tools such as `echo`, `sed`, `awk`, and `sort`, scripts piped to `python3`, `rm`, `timeout`, git with leading options, project scripts, and shell keywords that OpenCode checks as commands, such as `[`, `break`, and `read`. Every project adds its own tools, so the allowlist could never catch up.

OpenCode's own default is to allow every command. Its file snapshots let `/undo` restore files changed inside the project, but not git history, other directories, remote services, or the machine.

## Decision

1. Build, plan, explore, and general run shell commands without asking, except for this list, which asks:
   1. Recursive `rm`, unless its one path is under `/tmp/opencode` and contains no `..`, `$`, `{`, `[`, or backtick. A glob such as `/tmp/opencode/wt-*` is allowed, because it can't reach outside the folder. The folder itself and a path of one character, such as `/tmp/opencode/*`, ask. Plain `rm` runs without asking.
   2. `find -delete`.
   3. `gh` commands that name a repository with `--repo` or `-R`, even the project's own, unless they only read. The rules see only the command's text, not which repository the project is. Also `gh` after a leading environment variable such as `GH_REPO`; creating repositories, forks, and gists; `gh auth` except `status`; installing, upgrading, and removing `gh` extensions; `gh config set`; and `gh repo edit`, `rename`, `archive`, and `unarchive`. Every other `gh` command, including writes to the project's repository, runs without asking.
   4. Reaching other machines: `ssh`, `scp`, `sftp`, `rsync` to a host, and pushing container images.
   5. Changing the machine: package installers that install globally (`go install`, `npm -g`, `pip install`, `brew install`, and similar), `go env -w` and `-u`, `go telemetry`, `systemctl`, `crontab`, `kill`, `pkill`, `killall`, and `opencode service`.
   6. Secrets: commands that name a `.env` file (including `.env.example`, which the read tool still opens), a `.pem` file, or `.ssh`; `printenv`; and `env` on its own.
   7. Running piped input as a script: `sh`, `bash`, or `zsh` with no script.
   8. git with leading options (`git -C`, `git -c`, `git --no-pager`) when it changes config, and any git command after a leading environment variable. The hard blocks match only the plain form.
2. Every git command on the project runs without asking, including `reset --hard`, `clean`, `branch -D`, and `rebase`.
3. Only build commits, pushes, and opens pull requests, and only the reviewer writes review notes:
   1. build runs the plain forms without asking, and asks for forms with leading options or environment variables, which mostly build test repositories.
   2. plan, explore, and general are denied every form.
   3. Every interactive agent is denied plain note writes, and build asks for the other forms.
4. `curl` and `wget` run without asking.
5. Outside the project, the interactive agents may use `/tmp/opencode`, OpenCode's tool output, shell output, and log folders, `~/.config/opencode`, and the Go module cache without asking. Other directories ask.
6. Every hard block in the policies stays.
7. Subagents keep a deny-all base and never ask. Their read-only command lists grow to cover the commands they were denied most often, and they're denied commands that name secret files.

## Alternatives considered

- Keeping ask-by-default and adding about a hundred more commands: every new tool or project script would still ask.
- Allowing everything with no ask list: deleting directory trees, acting on other repositories, and changing the machine would happen without Phil knowing.
- Asking for every `rm`: about three in four `rm` calls clean up scratch folders, and `/undo` restores plain deletions inside the project.
- Allowing `gh` writes that name the project's own repository: global rules can't know which repository that is.

## Consequences

1. Most sessions run without a prompt.
2. OpenCode matches a command's text as written. A wrapper such as `timeout`, `xargs`, `env`, `nice`, `bash -c`, or `find -exec` hides the command it runs from the ask list. A leading environment variable hides it too, except for git and gh. These rules guard against a cooperative agent's mistakes, not a determined one.
3. OpenCode checks only `cd` targets and the shell's working directory against the directory rules. Other paths in a command aren't checked, so a command can write outside the project without asking.
4. A recursive `rm` on a path held in a variable, or on several paths at once, asks.
5. A command that only mentions `.env`, such as a search for `process.env` or a commit message naming the file, also asks. Agents can pass such a message with `git commit -F`.
