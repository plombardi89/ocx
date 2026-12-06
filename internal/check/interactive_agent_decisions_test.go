package check

import (
	"testing"

	"github.com/plombardi89/ocx/internal/perm"
)

var (
	everydayTextAndShellCommands = []string{
		"echo done",
		"printf '%s\\n' a b",
		"sed -n '10,40p' cmd/shop/main.go",
		"sed -i s/a/b/ main.go",
		"awk '{print $1}' names.txt",
		"sort -u names.txt",
		"sort -o sorted.txt names.txt",
		"uniq -c names.txt",
		"tr a-z A-Z",
		"xargs -n1 echo",
		"sleep 2",
		"[ -f go.mod ]",
		"break",
		"read -r line",
		"set -e",
		"wait",
		"command -v go",
		"mktemp -d",
		"chmod +x run.sh",
	}

	everydayProgramCommands = []string{
		"timeout 60 go test ./...",
		"CGO_ENABLED=1 go test -race ./...",
		"python3 - <<'EOF'\nprint(1)\nEOF",
		"python3 -c 'print(1)'",
		"bash tests/run.sh",
		"bin/golangci-lint run ./...",
		"opencode debug agents --standalone",
		"ocx version",
		"podman run --rm alpine true",
		"curl -fsSL https://example.com",
		"npm install",
		"uv sync",
		"make apply",
		"go clean -cache",
	}

	everydayGitCommands = []string{
		"git -C /tmp/opencode/wt status",
		"git --no-pager log --oneline",
		"git checkout -q main",
		"git rebase origin/main",
		"git pull --ff-only",
		"git reset --hard HEAD~1",
		"git branch -D feat/unmerged",
		"git clean -fdx",
		"git stash drop",
		"git merge --no-ff origin/main",
	}

	everydayDeleteCommands = []string{
		"rm notes.txt",
		"rm -f a.txt my-report.txt",
		"rm -rf /tmp/opencode/wt-x",
		"rm -r /tmp/opencode/wt-x",
		"rm -rf /tmp/opencode/wt-*",
	}

	recursiveDeleteCommands = []string{
		"rm -rf build",
		"rm -fr build",
		"rm -r build",
		"rm -R build",
		"rm -f -r build",
		"rm --recursive build",
		`rm -rf "$T"`,
		"rm -rf build /tmp/opencode/wt-x",
		"rm -rf /tmp/opencode/wt-x build",
		"rm -rf /tmp/opencode/a /tmp/opencode/b",
		"rm -rf /tmp/opencode/",
		"rm -rf /tmp/opencode/*",
		"rm -rf /tmp/opencode/$T",
		"rm -rf /tmp/opencode/{a,b}",
		"rm -rf /tmp/opencode/[ab]",
		"rm -rf /tmp/opencode/`cat f`",
		"rm -rf /tmp/opencode/x/../../../home/phil",
		"find . -name '*.tmp' -delete",
	}

	ghNamingRepositoryCommands = []string{
		"gh issue create --repo other/x --title t",
		"gh issue create --repo plombardi89/ocx --title t",
		"gh pr comment 3 -R other/x --body hi",
		"GH_REPO=other/x gh issue create --title t",
		"GH_TOKEN=x gh pr view 1",
	}

	ghCreatingAndSettingsCommands = []string{
		"gh repo create other/x --private",
		"gh repo fork other/x",
		"gh gist create notes.md",
		"gh auth login",
		"gh auth token",
		"gh auth logout",
		"gh extension install owner/gh-x",
		"gh extension upgrade --all",
		"gh ext remove owner/gh-x",
		"gh config set editor vim",
		"gh repo edit --visibility public",
		"gh repo rename shop2",
		"gh repo archive",
		"gh repo unarchive",
	}

	otherMachineCommands = []string{
		"ssh host uptime",
		"scp dist.tar host:/srv/",
		"sftp host",
		"rsync -a dist/ host:/srv/",
		"docker push ghcr.io/x/y",
		"podman push ghcr.io/x/y",
	}

	changingTheMachineCommands = []string{
		"go install golang.org/x/tools/cmd/goimports@latest",
		"npm install -g typescript",
		"npm i -g typescript",
		"pnpm add -g x",
		"yarn global add x",
		"bun add -g x",
		"pip install requests",
		"pip3 install requests",
		"python3 -m pip install requests",
		"pipx install ruff",
		"uv tool install ruff",
		"cargo install ripgrep",
		"gem install rake",
		"brew install jq",
		"apt-get install jq",
		"dnf install jq",
		"mise use -g go@1.25",
		"go env -w GOFLAGS=-mod=mod",
		"go env -u GOFLAGS",
		"go telemetry off",
		"systemctl --user restart x",
		"crontab -e",
		"kill 1234",
		"pkill -f server",
		"killall node",
		"opencode service restart",
	}

	secretNamingCommands = []string{
		"cat .env",
		"cat .env.example",
		"head config/prod.env",
		"grep -n KEY config/.env",
		"source .env",
		"cat .env>out.txt",
		"cat config/prod.env>>out.txt",
		"grep -rn process.env src",
		"openssl x509 -in cert.pem -noout -text",
		"ls ~/.ssh",
		"cat ~/.ssh/id_ed25519.pub",
		`cp -r "$HOME/.ssh" /tmp/opencode/keys`,
		`find "$HOME/.ssh"`,
		"printenv",
		"printenv GH_TOKEN",
		"env",
	}

	pipedInputCommands = []string{
		"sh",
		"bash",
		"zsh",
		"bash -s",
		"sh -s -- --flag",
	}

	gitFormsTheHardBlocksMissCommands = []string{
		"git -C ../other config user.name t",
		"GIT_DIR=../x/.git git log",
	}

	lookalikeCommands = []string{
		"gh issue create --title t --body-file /tmp/opencode/b.md",
		"gh pr comment 12 --body-file /tmp/opencode/b.md",
		"gh run rerun 123",
		"gh release create v1.2.0 --notes x",
		"gh secret set TOKEN",
		"gh pr view 1 --repo other/x",
		"gh issue list -R other/x",
		"gh search code Reserve",
		"gh auth status",
		"gh extension list",
		"rsync -a src/ /tmp/opencode/x/",
		"npm ci",
		"go get golang.org/x/mod@latest",
		"pgrep -f server",
		"env FOO=1 go test ./...",
		"sh -n run.sh",
		"bash -c 'echo hi'",
		"git -c core.pager=cat show HEAD",
	}
)

func TestInteractiveAgentsRunEverydayShellCommandsWithoutAsking(t *testing.T) {
	requireDecisions(t, joinProbes(
		shellProbes(interactiveAgents, perm.Allow, everydayTextAndShellCommands...),
		shellProbes(interactiveAgents, perm.Allow, everydayProgramCommands...),
		shellProbes(interactiveAgents, perm.Allow, everydayGitCommands...),
		shellProbes(interactiveAgents, perm.Allow, everydayDeleteCommands...),
		shellProbes(interactiveAgents, perm.Allow, "echo done", "sed -n '1,5p' go.mod", "git -C /tmp/opencode/wt status"),
	))
}

func TestInteractiveAgentsAskBeforeRecursiveDeletes(t *testing.T) {
	requireDecisions(t, shellProbes(interactiveAgents, perm.Ask, recursiveDeleteCommands...))
}

func TestInteractiveAgentsAskBeforeGhNamesARepository(t *testing.T) {
	requireDecisions(t, shellProbes(interactiveAgents, perm.Ask, ghNamingRepositoryCommands...))
}

func TestInteractiveAgentsAskBeforeGhCreatesOrChangesSettings(t *testing.T) {
	requireDecisions(t, shellProbes(interactiveAgents, perm.Ask, ghCreatingAndSettingsCommands...))
}

func TestInteractiveAgentsAskBeforeReachingOtherMachines(t *testing.T) {
	requireDecisions(t, shellProbes(interactiveAgents, perm.Ask, otherMachineCommands...))
}

func TestInteractiveAgentsAskBeforeChangingTheMachine(t *testing.T) {
	requireDecisions(t, shellProbes(interactiveAgents, perm.Ask, changingTheMachineCommands...))
}

func TestInteractiveAgentsAskBeforeCommandsThatNameSecrets(t *testing.T) {
	requireDecisions(t, shellProbes(interactiveAgents, perm.Ask, secretNamingCommands...))
}

func TestInteractiveAgentsAskBeforeRunningPipedInput(t *testing.T) {
	requireDecisions(t, shellProbes(interactiveAgents, perm.Ask, pipedInputCommands...))
}

func TestInteractiveAgentsAskBeforeGitFormsTheHardBlocksMiss(t *testing.T) {
	requireDecisions(t, shellProbes(interactiveAgents, perm.Ask, gitFormsTheHardBlocksMissCommands...))
}

func TestLookalikesOfRiskyCommandsRunWithoutAsking(t *testing.T) {
	requireDecisions(t, shellProbes(interactiveAgents, perm.Allow, lookalikeCommands...))
}

func TestOnlyBuildCommitsPushesAndOpensPullRequests(t *testing.T) {
	forbidden := []string{
		"git commit -m x",
		"git -C . commit -m x",
		"FOO=1 git commit -m x",
		"git push -u origin feat/x",
		"git -C ../other push origin feat/x",
		"FOO=1 git push origin feat/x",
		"gh pr create --fill",
		"GH_REPO=other/x gh pr create --fill",
		"git -c user.name=r notes --ref=ocreview add -m x HEAD",
		"FOO=1 git notes --ref=ocreview add -m x HEAD",
	}
	requireDecisions(t, joinProbes(
		shellProbes(buildOnly, perm.Allow,
			"git commit -m x",
			"git push -u origin feat/x",
			"gh pr create --fill",
		),
		shellProbes(buildOnly, perm.Ask,
			"git -c user.name=t -c user.email=t@t commit -qm init",
			"FOO=1 git commit -m x",
			"git -C ../other push origin feat/x",
			"git --no-pager push origin feat/x",
			"FOO=1 git push --force origin feat/x",
			"git -c user.name=r notes --ref=ocreview add -m x HEAD",
			"gh pr create --repo other/x --fill",
			"GH_REPO=other/x gh pr create --fill",
			"gh pr create --body-file .env",
			"git commit -F config/prod.env",
		),
		shellProbes(notBuild, perm.Deny, forbidden...),
	))
}

func TestEveryInteractiveAgentDeniesWritingReviewNotesButMayShowThem(t *testing.T) {
	requireDecisions(t, joinProbes(
		shellProbes(interactiveAgents, perm.Deny,
			"git notes --ref=ocreview add -m x HEAD",
			"git notes --ref=ocreview add -F config/prod.env HEAD",
		),
		shellProbes(interactiveAgents, perm.Allow,
			"git notes --ref=ocreview show HEAD",
			"git --no-pager notes --ref=ocreview show HEAD",
			"git notes --ref=ocreview show HEAD:config/prod.env",
		),
	))
}

func TestInteractiveAgentsReachOnlyTheDirectoriesOutsideTheProjectTheyMay(t *testing.T) {
	requireDecisions(t, joinProbes(
		actionProbes(interactiveAgents, "external_directory", perm.Allow,
			"/tmp/opencode/ocx-x/*",
			"~/.local/share/opencode/tool-output/*",
			"~/.local/share/opencode/shell/*",
			"~/.local/share/opencode/log/*",
			"~/.config/opencode/*",
			"~/go/pkg/mod/*",
		),
		actionProbes(interactiveAgents, "external_directory", perm.Ask,
			"/etc/*",
			"/tmp/other/*",
			"~/work/other/*",
		),
		actionProbes(interactiveAgents, "external_directory", perm.Deny, "/mnt/c/*"),
	))
}

func TestOnlyBuildAndPlanLaunchSubagents(t *testing.T) {
	launchable := []string{"explore", "reviewer", "plan-critic", "debugger", "consultant", "test-writer"}
	requireDecisions(t, joinProbes(
		actionProbes(buildAndPlan, "subagent", perm.Allow, launchable...),
		actionProbes(exploreAndGeneral, "subagent", perm.Deny, "reviewer", "explore", "test-writer"),
	))
}
