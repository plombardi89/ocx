package check

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/plombardi89/ocx/internal/config"
	"github.com/plombardi89/ocx/internal/perm"
)

func freshConfig(t *testing.T) *config.Config {
	t.Helper()
	root, err := config.FindRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(filepath.Join(root, config.ConfigFile))
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func customAgentIDs(cfg *config.Config) []string {
	var ids []string
	for _, id := range cfg.AgentIDs() {
		if !config.BuiltinAgents[id] {
			ids = append(ids, id)
		}
	}
	return ids
}

func withAgentRule(cfg *config.Config, agent string, r perm.Rule) {
	a := cfg.Agents[agent]
	a.Permissions = append(slices.Clone(a.Permissions), r)
	cfg.Agents[agent] = a
}

func withoutBaselineRule(cfg *config.Config, r perm.Rule) {
	cfg.Permissions = slices.DeleteFunc(slices.Clone(cfg.Permissions), func(have perm.Rule) bool { return have == r })
}

func TestTheFiveSubagentsAreCustomAgents(t *testing.T) {
	// The tests below loop over the custom agents; make sure they find these.
	got := customAgentIDs(freshConfig(t))
	for _, want := range subagentIDs {
		if !slices.Contains(got, want) {
			t.Errorf("%s is not a custom agent in %v", want, got)
		}
	}
}

func TestBaselineCheckRequiresShellAllowAsTheFirstRule(t *testing.T) {
	cfg := freshConfig(t)
	if r := checkBaseline(cfg); r.Status != Pass {
		t.Fatalf("repository baseline: %s %v", r.Status, r.Details)
	}
	if first := cfg.Permissions[0]; first != (perm.Rule{Action: "shell", Resource: "*", Effect: perm.Allow}) {
		t.Fatalf("first baseline rule = %+v, want shell * allow", first)
	}

	t.Run("another rule first", func(t *testing.T) {
		cfg := freshConfig(t)
		cfg.Permissions = append([]perm.Rule{{Action: "shell", Resource: "ls *", Effect: perm.Allow}}, cfg.Permissions...)
		if r := checkBaseline(cfg); r.Status != Fail {
			t.Fatalf("status = %s, want FAIL when the shell allow is not first", r.Status)
		}
	})
	t.Run("shell ask first", func(t *testing.T) {
		cfg := freshConfig(t)
		cfg.Permissions[0] = perm.Rule{Action: "shell", Resource: "*", Effect: perm.Ask}
		if r := checkBaseline(cfg); r.Status != Fail {
			t.Fatalf("status = %s, want FAIL when the first rule asks", r.Status)
		}
	})
	t.Run("shell allow missing", func(t *testing.T) {
		cfg := freshConfig(t)
		withoutBaselineRule(cfg, perm.Rule{Action: "shell", Resource: "*", Effect: perm.Allow})
		if r := checkBaseline(cfg); r.Status != Fail {
			t.Fatalf("status = %s, want FAIL without the shell allow", r.Status)
		}
	})
	t.Run("empty baseline", func(t *testing.T) {
		cfg := freshConfig(t)
		cfg.Permissions = nil
		if r := checkBaseline(cfg); r.Status != Fail {
			t.Fatalf("status = %s, want FAIL for an empty baseline", r.Status)
		}
	})
}

func TestBaselineCheckKeepsTheOtherRequiredRules(t *testing.T) {
	required := []perm.Rule{
		{Action: "shell", Resource: "git push *", Effect: perm.Deny},
		{Action: "shell", Resource: "git commit *", Effect: perm.Deny},
		{Action: "shell", Resource: "git notes *", Effect: perm.Deny},
		{Action: "read", Resource: "*.env", Effect: perm.Deny},
		{Action: "edit", Resource: ".git/*", Effect: perm.Deny},
		{Action: "external_directory", Resource: "*", Effect: perm.Ask},
		{Action: "subagent", Resource: "*", Effect: perm.Deny},
	}
	for _, rule := range required {
		cfg := freshConfig(t)
		if !slices.Contains(cfg.Permissions, rule) {
			t.Fatalf("repository baseline lacks %+v", rule)
		}
		withoutBaselineRule(cfg, rule)
		if r := checkBaseline(cfg); r.Status != Fail {
			t.Errorf("baseline without %+v: status = %s, want FAIL", rule, r.Status)
		}
	}
}

func TestShellAllowCheckRejectsAnythingOutsideTheReadOnlyList(t *testing.T) {
	cfg := freshConfig(t)
	if r := checkShellAllowlists(cfg); r.Status != Pass {
		t.Fatalf("repository config: %s %v", r.Status, r.Details)
	}
	for _, id := range customAgentIDs(cfg) {
		for _, command := range []string{"rm *", "curl *", "cp *", "git commit *", "sed -i *"} {
			cfg := freshConfig(t)
			withAgentRule(cfg, id, perm.Rule{Action: "shell", Resource: command, Effect: perm.Allow})
			if r := checkShellAllowlists(cfg); r.Status != Fail {
				t.Errorf("%s allowed %q: status = %s, want FAIL", id, command, r.Status)
			}
		}
	}
}

func TestShellAllowCheckAcceptsEveryReadOnlyListEntry(t *testing.T) {
	for _, id := range customAgentIDs(freshConfig(t)) {
		cfg := freshConfig(t)
		for _, pattern := range config.ReadOnlyShell {
			withAgentRule(cfg, id, perm.Rule{Action: "shell", Resource: pattern, Effect: perm.Allow})
		}
		if r := checkShellAllowlists(cfg); r.Status != Pass {
			t.Errorf("%s allowing the whole read-only list: %s %v", id, r.Status, r.Details)
		}
	}
}

func TestReadOnlyShellListHoldsNoCommandThatWrites(t *testing.T) {
	writers := []string{
		"rm notes.txt", "rm -rf build", "cp a.txt b.txt", "mkdir x", "mv a.txt b.txt",
		"sed -i s/a/b/ main.go", "curl https://example.com", "git commit -m x",
		"git push origin feat/x", "gofmt -w a.go", "ssh host uptime", "chmod +x run.sh",
	}
	for _, pattern := range config.ReadOnlyShell {
		for _, command := range writers {
			if perm.Match(pattern, command) {
				t.Errorf("read-only list entry %q matches %q", pattern, command)
			}
		}
	}
}

func TestReadOnlyShellListCoversTheCommandsSubagentsRun(t *testing.T) {
	for _, group := range [][]string{subagentReadOnlyCommands, subagentProjectCheckCommands} {
		for _, command := range group {
			covered := slices.ContainsFunc(config.ReadOnlyShell, func(pattern string) bool { return perm.Match(pattern, command) })
			if !covered {
				t.Errorf("no read-only list entry matches %q", command)
			}
		}
	}
}

func TestShellAllowCheckKeepsExtrasToTheAgentThatOwnsThem(t *testing.T) {
	cases := []struct {
		agent, pattern string
		wantStatus     string
	}{
		{"reviewer", "git notes --ref=ocreview add *", Pass},
		{"plan-critic", "git notes --ref=ocreview add *", Fail},
		{"debugger", "git notes --ref=ocreview add *", Fail},
		{"debugger", "bash /tmp/opencode/debug/*", Pass},
		{"debugger", "bash /tmp/opencode/tests/*", Fail},
		{"test-writer", "sh /tmp/opencode/tests/*", Pass},
		{"test-writer", "sh /tmp/opencode/reviews/*", Fail},
		{"reviewer", "sh /tmp/opencode/debug/*", Fail},
		{"plan-critic", "bash /tmp/opencode/debug/*", Fail},
		{"consultant", "go run *", Fail},
	}
	for _, c := range cases {
		cfg := freshConfig(t)
		withAgentRule(cfg, c.agent, perm.Rule{Action: "shell", Resource: c.pattern, Effect: perm.Allow})
		if r := checkShellAllowlists(cfg); r.Status != c.wantStatus {
			t.Errorf("%s allowing %q: status = %s %v, want %s", c.agent, c.pattern, r.Status, r.Details, c.wantStatus)
		}
	}
}

func TestSharedDirsAreTheReadOnlyOutsideDirectories(t *testing.T) {
	want := []string{
		"~/go/pkg/mod/*",
		"~/.config/opencode/skills/*",
		"~/.local/share/opencode/tool-output/*",
		"~/.local/share/opencode/shell/*",
	}
	got := slices.Clone(config.SharedDirs)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("config.SharedDirs = %v, want %v", got, want)
	}
}

func TestExternalDirectoryCheckRejectsAnythingButTheScratchRootAndSharedDirs(t *testing.T) {
	cfg := freshConfig(t)
	if r := checkWriteConfinement(cfg); r.Status != Pass {
		t.Fatalf("repository config: %s %v", r.Status, r.Details)
	}
	for _, id := range customAgentIDs(cfg) {
		for _, dir := range []string{
			"/tmp/opencode/*",
			"/tmp/opencode/ocx-x/*",
			"~/.config/opencode/*",
			"~/.local/share/opencode/log/*",
			"/etc/*",
			"*",
		} {
			cfg := freshConfig(t)
			withAgentRule(cfg, id, perm.Rule{Action: "external_directory", Resource: dir, Effect: perm.Allow})
			if r := checkWriteConfinement(cfg); r.Status != Fail {
				t.Errorf("%s allowed external_directory %q: status = %s, want FAIL", id, dir, r.Status)
			}
		}
	}
}

func TestExternalDirectoryCheckAcceptsSharedDirsForEveryCustomAgent(t *testing.T) {
	for _, id := range customAgentIDs(freshConfig(t)) {
		cfg := freshConfig(t)
		for _, dir := range config.SharedDirs {
			withAgentRule(cfg, id, perm.Rule{Action: "external_directory", Resource: dir, Effect: perm.Allow})
		}
		if r := checkWriteConfinement(cfg); r.Status != Pass {
			t.Errorf("%s allowing every shared directory: %s %v", id, r.Status, r.Details)
		}
	}
}

func TestExternalDirectoryCheckRejectsAnotherAgentsScratchRoot(t *testing.T) {
	cases := []struct{ agent, dir string }{
		{"reviewer", "/tmp/opencode/debug/*"},
		{"reviewer", "/tmp/opencode/tests/*"},
		{"debugger", "/tmp/opencode/reviews/*"},
		{"test-writer", "/tmp/opencode/debug/*"},
		{"plan-critic", "/tmp/opencode/reviews/*"},
		{"consultant", "/tmp/opencode/tests/*"},
	}
	for _, c := range cases {
		cfg := freshConfig(t)
		withAgentRule(cfg, c.agent, perm.Rule{Action: "external_directory", Resource: c.dir, Effect: perm.Allow})
		if r := checkWriteConfinement(cfg); r.Status != Fail {
			t.Errorf("%s allowed %q: status = %s, want FAIL", c.agent, c.dir, r.Status)
		}
	}
}

func TestNoCustomAgentMayAsk(t *testing.T) {
	cfg := freshConfig(t)
	if r := checkNeverAsk(cfg); r.Status != Pass {
		t.Fatalf("repository config: %s %v", r.Status, r.Details)
	}
	for _, id := range customAgentIDs(cfg) {
		for _, rule := range []perm.Rule{
			{Action: "shell", Resource: "ls *", Effect: perm.Ask},
			{Action: "shell", Resource: "*", Effect: perm.Ask},
			{Action: "read", Resource: "*.env", Effect: perm.Ask},
			{Action: "external_directory", Resource: "/etc/*", Effect: perm.Ask},
			{Action: "subagent", Resource: "explore", Effect: perm.Ask},
		} {
			cfg := freshConfig(t)
			withAgentRule(cfg, id, rule)
			if r := checkNeverAsk(cfg); r.Status != Fail {
				t.Errorf("%s with %+v: status = %s, want FAIL", id, rule, r.Status)
			}
		}
	}
}

func TestBuiltInAgentsMayStillAsk(t *testing.T) {
	cfg := freshConfig(t)
	withAgentRule(cfg, "build", perm.Rule{Action: "shell", Resource: "ssh *", Effect: perm.Ask})
	if r := checkNeverAsk(cfg); r.Status != Pass {
		t.Fatalf("build with an ask: %s %v", r.Status, r.Details)
	}
}

// copyRepositoryFiles copies what the repository checks read into dir.
func copyRepositoryFiles(t *testing.T, from, dir string) {
	t.Helper()
	for _, rel := range []string{
		config.PromptsDir, config.InstructionsFile, config.SkillsDir, config.CommandsDir,
		config.ScenariosDir, config.FixturesDir, "templates", "README.md", "AGENTS.md",
	} {
		src := filepath.Join(from, rel)
		if _, err := os.Stat(src); err != nil {
			continue
		}
		err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			target := filepath.Join(dir, mustRel(t, from, path))
			if d.IsDir() {
				return os.MkdirAll(target, 0o755)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			return os.WriteFile(target, data, 0o644)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func mustRel(t *testing.T, base, path string) string {
	t.Helper()
	rel, err := filepath.Rel(base, path)
	if err != nil {
		t.Fatal(err)
	}
	return rel
}

// runChecksOnMutatedConfig runs every check that doesn't need OpenCode on a
// copy of the repository whose configuration was changed by mutate.
func runChecksOnMutatedConfig(t *testing.T, mutate func(cfg *config.Config)) []Result {
	t.Helper()
	root, err := config.FindRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	copyRepositoryFiles(t, root, dir)

	cfg := freshConfig(t)
	mutate(cfg)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "config"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, config.ConfigFile), data, 0o644); err != nil {
		t.Fatal(err)
	}
	return Run(dir, Options{Offline: true})
}

func failedChecks(results []Result) []string {
	var failed []string
	for _, r := range results {
		if r.Status == Fail {
			failed = append(failed, r.Name)
		}
	}
	return failed
}

func TestChecksRunByMakeCheckEnforceTheNewShape(t *testing.T) {
	if failed := failedChecks(runChecksOnMutatedConfig(t, func(*config.Config) {})); len(failed) != 0 {
		t.Fatalf("unchanged configuration fails %v", failed)
	}

	cases := []struct {
		name   string
		mutate func(cfg *config.Config)
	}{
		{"baseline starts with a shell ask", func(cfg *config.Config) {
			cfg.Permissions[0] = perm.Rule{Action: "shell", Resource: "*", Effect: perm.Ask}
		}},
		{"baseline loses its first rule", func(cfg *config.Config) {
			cfg.Permissions = cfg.Permissions[1:]
		}},
		{"reviewer allows rm", func(cfg *config.Config) {
			withAgentRule(cfg, "reviewer", perm.Rule{Action: "shell", Resource: "rm *", Effect: perm.Allow})
		}},
		{"reviewer allows all of the scratch directory", func(cfg *config.Config) {
			withAgentRule(cfg, "reviewer", perm.Rule{Action: "external_directory", Resource: "/tmp/opencode/*", Effect: perm.Allow})
		}},
		{"plan-critic asks", func(cfg *config.Config) {
			withAgentRule(cfg, "plan-critic", perm.Rule{Action: "shell", Resource: "ls *", Effect: perm.Ask})
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if failed := failedChecks(runChecksOnMutatedConfig(t, c.mutate)); len(failed) == 0 {
				t.Fatal("no check failed")
			}
		})
	}
}
