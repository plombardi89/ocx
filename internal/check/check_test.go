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
