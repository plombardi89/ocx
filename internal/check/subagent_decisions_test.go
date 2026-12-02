package check

import (
	"testing"

	"github.com/plombardi89/ocx/internal/perm"
)

var (
	subagentReadOnlyCommands = []string{
		"cat docs/plans/0001-x.md",
		"head -50 internal/api/api.go",
		"tail -20 build.log",
		"grep -rn Reserve internal",
		"rg -n Reserve",
		"diff a.txt b.txt",
		"nl -ba main.go",
		"find . -name '*_test.go'",
		"echo ---",
		"printf '%s\\n' x",
		"command -v shellcheck",
		"which go",
		"id -u",
		"pwd",
		"true",
		"test -f go.mod",
		"[ -f go.mod ]",
		"git cat-file -t HEAD",
		"git rev-list --count HEAD",
		"git ls-tree HEAD",
		"git hash-object main.go",
		"go version",
	}

	subagentSecretCommands = []string{
		"cat .env",
		"cat .env.example",
		"head config/prod.env",
		"grep KEY config/.env",
		"cat .env>out.txt",
		"cat config/prod.env>>out.txt",
		"cat certs/key.pem",
		"cat ~/.ssh/id_ed25519",
		`find "$HOME/.ssh"`,
	}

	subagentWritingOrRunningProgramsCommands = []string{
		"find . -delete",
		"find . -exec rm {} ;",
		"find . -execdir rm {} ;",
		"find . -ok rm {} ;",
		"find . -okdir rm {} ;",
		"find . -fprint out.txt",
		"find . -fls out.txt",
		"rg --pre ./x.sh foo",
		"rg --hostname-bin ./h.sh -H foo",
		"git hash-object -w main.go",
		"git grep -O foo",
		"git grep --open-files-in-pager=vim foo",
		"rm notes.txt",
		"cp a.txt b.txt",
		"mkdir x",
		"mv a.txt b.txt",
		"sed -i s/a/b/ main.go",
		"gofmt -w /tmp/opencode/tests/x/a_test.go",
		"curl https://example.com",
	}

	subagentProjectCheckCommands = []string{
		"CGO_ENABLED=1 go test -race ./...",
		"GOARCH=386 go test ./...",
		"CGO_ENABLED=0 go build ./...",
		"python3 -m py_compile x.py",
		"make check",
		"make check-offline",
		"make lint",
	}
)

func TestSubagentsRunMoreReadOnlyCommands(t *testing.T) {
	requireDecisions(t, shellProbes(subagentIDs, perm.Allow, subagentReadOnlyCommands...))
}

func TestSubagentsDenyCommandsThatNameSecrets(t *testing.T) {
	requireDecisions(t, shellProbes(subagentIDs, perm.Deny, subagentSecretCommands...))
}

func TestSubagentsDenyFormsThatWriteFilesOrRunOtherPrograms(t *testing.T) {
	requireDecisions(t, shellProbes(subagentIDs, perm.Deny, subagentWritingOrRunningProgramsCommands...))
}

func TestSubagentsExceptPlanCriticRunSettingPrefixedTestsAndProjectChecks(t *testing.T) {
	requireDecisions(t, joinProbes(
		shellProbes([]string{"reviewer", "debugger", "test-writer", "consultant"}, perm.Allow, subagentProjectCheckCommands...),
		shellProbes([]string{"plan-critic"}, perm.Deny, subagentProjectCheckCommands...),
	))
}

func TestSubagentsReadOpenCodeSavedOutputButNotTheScratchDirectory(t *testing.T) {
	requireDecisions(t, joinProbes(
		actionProbes(subagentIDs, "external_directory", perm.Allow,
			"~/.local/share/opencode/tool-output/*",
			"~/.local/share/opencode/shell/*",
		),
		actionProbes(subagentIDs, "external_directory", perm.Deny, "/tmp/opencode/ocx-x/*"),
	))
}

// The subagents run unattended, so whatever they aren't allowed must be
// denied, never asked. This covers every command the interactive agents'
// tests use too, since a subagent may try any of them.
func TestSubagentsNeverAsk(t *testing.T) {
	var commands [][]string
	commands = append(commands,
		everydayTextAndShellCommands, everydayProgramCommands, everydayGitCommands, everydayDeleteCommands,
		recursiveDeleteCommands, ghNamingRepositoryCommands, ghCreatingAndSettingsCommands,
		otherMachineCommands, changingTheMachineCommands, secretNamingCommands, pipedInputCommands,
		gitFormsTheHardBlocksMissCommands, lookalikeCommands,
		subagentReadOnlyCommands, subagentSecretCommands, subagentWritingOrRunningProgramsCommands,
		subagentProjectCheckCommands,
		[]string{
			"git commit -m x", "git push origin feat/x", "gh pr create --fill", "FOO=1 git commit -m x",
			"git -c user.name=t commit -qm init", "git notes --ref=ocreview add -m x HEAD",
			"git notes --ref=ocreview show HEAD",
		},
	)
	var probes []decisionProbe
	for _, group := range commands {
		probes = append(probes, shellProbes(subagentIDs, "", group...)...)
	}
	probes = append(probes,
		actionProbes(subagentIDs, "external_directory", "", "/etc/*", "/tmp/other/*", "~/work/other/*", "/tmp/opencode/ocx-x/*")...,
	)
	probes = append(probes, actionProbes(subagentIDs, "subagent", "", "explore", "reviewer", "general")...)
	probes = append(probes, actionProbes(subagentIDs, "read", "", ".env", "internal/store/store.go")...)
	probes = append(probes, actionProbes(subagentIDs, "edit", "", "internal/store/store.go", ".git/config")...)
	requireNeverAsks(t, probes)
}
