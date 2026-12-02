package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/plombardi89/ocx/internal/config"
	"github.com/plombardi89/ocx/internal/perm"
)

func writeProbes(t *testing.T, probes string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "tests"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, config.ProbesFile), []byte(probes), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

const homeProbes = `probes:
  - { agent: x, action: external_directory, resource: "~/.local/share/opencode/tool-output/*", expect: allow }
  - { agent: x, action: external_directory, resource: "~/.config/opencode/*", expect: allow }
  - { agent: x, action: external_directory, resource: "~/go/pkg/mod/*", expect: allow }
  - { agent: x, action: external_directory, resource: "~/work/other/*", expect: ask }
`

func agentAllowingUnder(home string) map[string]ResolvedAgent {
	return map[string]ResolvedAgent{"x": {ID: "x", Permissions: []perm.Rule{
		{Action: "external_directory", Resource: "*", Effect: perm.Ask},
		{Action: "external_directory", Resource: home + "/.local/share/opencode/tool-output/*", Effect: perm.Allow},
		{Action: "external_directory", Resource: home + "/.config/opencode/*", Effect: perm.Allow},
		{Action: "external_directory", Resource: home + "/go/pkg/mod/*", Effect: perm.Allow},
	}}}
}

func TestProbeWithLeadingTildeIsCheckedAgainstTheHomeDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := writeProbes(t, homeProbes)

	r := CompareResolved("resolved permissions", root, "", &config.Config{}, agentAllowingUnder(home))
	if r.Status != Pass {
		t.Fatalf("status = %s, details = %v", r.Status, r.Details)
	}
}

func TestTildeProbesFollowTheHomeDirectoryOfTheMachine(t *testing.T) {
	rulesHome := t.TempDir()
	otherHome := t.TempDir()
	root := writeProbes(t, homeProbes)
	agents := agentAllowingUnder(rulesHome)

	t.Setenv("HOME", rulesHome)
	if r := CompareResolved("resolved permissions", root, "", &config.Config{}, agents); r.Status != Pass {
		t.Fatalf("rules for the home directory: status = %s, details = %v", r.Status, r.Details)
	}

	t.Setenv("HOME", otherHome)
	if r := CompareResolved("resolved permissions", root, "", &config.Config{}, agents); r.Status != Fail {
		t.Fatalf("rules for a different home directory: status = %s, want FAIL", r.Status)
	}
}
