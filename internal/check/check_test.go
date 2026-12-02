package check

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/plombardi89/ocx/internal/config"
	"github.com/plombardi89/ocx/internal/perm"
)

func TestLetterListItem(t *testing.T) {
	cases := map[string]bool{
		"   a. sub step":        true,
		"b) option":             true,
		"iv. fourth":            true,
		"I. Introduction":       true,
		"1. first":              false,
		"   2. nested":          false,
		"- bullet":              false,
		"a.k.a. something":      false,
		"e.g. an example":       false,
		"Use a. as a separator": false,
	}
	for line, want := range cases {
		if got := letterListItem.MatchString(line); got != want {
			t.Errorf("letterListItem(%q) = %v, want %v", line, got, want)
		}
	}
}

func TestCoupledGoComments(t *testing.T) {
	src := "package x\n" +
		"\n" +
		"// Implements task 2 of the pagination work.\n" +
		"func a() {}\n" +
		"\n" +
		"// Cap the page size so one request can't return the whole catalog.\n" +
		"func b() {\n" +
		"\ts := \"// see docs/plans/0001-x.md\" // Fix for review finding 2.\n" +
		"\t_ = s\n" +
		"\t/* planned capacity is 100, as requested */\n" +
		"\tadr := \"docs/adr/0001-x.md\" // The cap comes from docs/adr/0002-limits.md.\n" +
		"\t_ = adr\n" +
		"}\n"
	lines, err := coupledGoComments("x.go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{3, 8, 10, 11}; !slices.Equal(lines, want) {
		t.Fatalf("lines = %v, want %v", lines, want)
	}
}

// OpenCode expands a leading ~ in path rules when it loads them, so probes
// written with ~ must be expanded the same way to pass on any machine. Shell
// commands stay as written, as OpenCode matches them.
func TestProbesExpandHomeInPathsOnly(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := t.TempDir()
	probes := `probes:
  - { agent: x, action: external_directory, resource: "~/go/pkg/mod/*", expect: allow }
  - { agent: x, action: read, resource: "~/notes/todo.md", expect: allow }
  - { agent: x, action: shell, resource: "ls ~/.ssh", expect: ask }
`
	if err := os.MkdirAll(filepath.Join(root, "tests"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, config.ProbesFile), []byte(probes), 0o644); err != nil {
		t.Fatal(err)
	}
	agents := map[string]ResolvedAgent{"x": {ID: "x", Permissions: []perm.Rule{
		{Action: "*", Resource: "*", Effect: perm.Ask},
		{Action: "external_directory", Resource: home + "/go/pkg/mod/*", Effect: perm.Allow},
		{Action: "read", Resource: home + "/notes/*", Effect: perm.Allow},
		{Action: "shell", Resource: home + "/.ssh*", Effect: perm.Allow},
	}}}
	r := CompareResolved("resolved permissions", root, "", &config.Config{}, agents)
	if r.Status != Pass {
		t.Fatalf("status = %s, details = %v", r.Status, r.Details)
	}
}

func repoConfig(t *testing.T) *config.Config {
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

func addRule(cfg *config.Config, agent string, r perm.Rule) {
	a := cfg.Agents[agent]
	a.Permissions = append(slices.Clone(a.Permissions), r)
	cfg.Agents[agent] = a
}

func TestBaselineMustStartByAllowingShell(t *testing.T) {
	cfg := repoConfig(t)
	if r := checkBaseline(cfg); r.Status != Pass {
		t.Fatalf("repository config: %s %v", r.Status, r.Details)
	}
	cfg.Permissions[0] = perm.Rule{Action: "shell", Resource: "*", Effect: perm.Ask}
	if r := checkBaseline(cfg); r.Status != Fail {
		t.Fatalf("baseline starting with shell * ask: status = %s, want FAIL", r.Status)
	}
}

func TestCustomAgentShellAllowsMustBeReadOnly(t *testing.T) {
	cfg := repoConfig(t)
	if r := checkShellAllowlists(cfg); r.Status != Pass {
		t.Fatalf("repository config: %s %v", r.Status, r.Details)
	}
	addRule(cfg, "reviewer", perm.Rule{Action: "shell", Resource: "rm *", Effect: perm.Allow})
	if r := checkShellAllowlists(cfg); r.Status != Fail {
		t.Fatalf("reviewer allowed rm *: status = %s, want FAIL", r.Status)
	}
}

func TestCustomAgentsReachOnlySharedDirsAndTheirScratchRoot(t *testing.T) {
	cfg := repoConfig(t)
	if r := checkWriteConfinement(cfg); r.Status != Pass {
		t.Fatalf("repository config: %s %v", r.Status, r.Details)
	}
	addRule(cfg, "reviewer", perm.Rule{Action: "external_directory", Resource: "/tmp/opencode/*", Effect: perm.Allow})
	if r := checkWriteConfinement(cfg); r.Status != Fail {
		t.Fatalf("reviewer allowed all of /tmp/opencode: status = %s, want FAIL", r.Status)
	}
}

func TestCustomAgentsNeverAsk(t *testing.T) {
	cfg := repoConfig(t)
	if r := checkNeverAsk(cfg); r.Status != Pass {
		t.Fatalf("repository config: %s %v", r.Status, r.Details)
	}
	addRule(cfg, "plan-critic", perm.Rule{Action: "shell", Resource: "ls *", Effect: perm.Ask})
	if r := checkNeverAsk(cfg); r.Status != Fail {
		t.Fatalf("plan-critic asks: status = %s, want FAIL", r.Status)
	}
}
