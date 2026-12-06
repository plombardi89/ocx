package check

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/plombardi89/ocx/internal/config"
	"github.com/plombardi89/ocx/internal/perm"
)

type recordedProbe struct {
	Agent    string `yaml:"agent"`
	Action   string `yaml:"action"`
	Resource string `yaml:"resource"`
	Expect   string `yaml:"expect"`
}

func loadRecordedProbes(t *testing.T, path string) []recordedProbe {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Probes []recordedProbe `yaml:"probes"`
	}
	if err := yaml.Unmarshal(data, &file); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return file.Probes
}

// Every probe that expected deny before shell commands were allowed by
// default is kept in testdata. Each must still be denied, and must still be
// a deny probe in the repository's permission probes.
func TestEveryEarlierDenyStillDenies(t *testing.T) {
	earlier := loadRecordedProbes(t, filepath.Join("testdata", "hard_block_probes.yaml"))
	if len(earlier) != 151 {
		t.Fatalf("recorded %d deny probes, want 151", len(earlier))
	}

	root, err := config.FindRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	current := map[string]string{}
	for _, p := range loadRecordedProbes(t, filepath.Join(root, config.ProbesFile)) {
		current[p.Agent+"\x00"+p.Action+"\x00"+p.Resource] = p.Expect
	}

	t.Run("probes file", func(t *testing.T) {
		for _, p := range earlier {
			got, ok := current[p.Agent+"\x00"+p.Action+"\x00"+p.Resource]
			if !ok {
				t.Errorf("%s %s %q: no longer probed", p.Agent, p.Action, p.Resource)
			} else if got != perm.Deny {
				t.Errorf("%s %s %q: probe expects %s, want deny", p.Agent, p.Action, p.Resource, got)
			}
		}
	})

	var probes []decisionProbe
	for _, p := range earlier {
		probes = append(probes, decisionProbe{agents: []string{p.Agent}, action: p.Action, resource: p.Resource, want: perm.Deny})
	}
	requireDecisions(t, probes)
}

func TestHardBlocksCoverGitOptionsAndVariablesBeforeTheCommand(t *testing.T) {
	requireDecisions(t, joinProbes(
		shellProbes(interactiveAgents, perm.Deny,
			"git -c x=y commit --no-verify -m x",
			"git -C . push --no-verify origin feat/x",
			"FOO=1 sudo ls",
		),
		shellProbes(subagentIDs, perm.Deny,
			"git -c x=y commit --no-verify -m x",
			"git -C . push --no-verify origin feat/x",
			"FOO=1 sudo ls",
		),
	))
}

func TestPolicyDenyCannotBeLiftedByAnAllow(t *testing.T) {
	// A policy denies whatever the permission rules say, so even rules that
	// allow everything leave the hard blocks in place.
	root, err := config.FindRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(filepath.Join(root, config.ConfigFile))
	if err != nil {
		t.Fatal(err)
	}
	allowAll := []perm.Rule{{Action: "*", Resource: "*", Effect: perm.Allow}}
	for _, command := range []string{
		"git -c x=y commit --no-verify -m x",
		"git -C . push --no-verify origin feat/x",
		"FOO=1 sudo ls",
		"git push origin main",
		"gh pr merge 12 --squash",
	} {
		if got := perm.Decide(allowAll, cfg.Policies, "shell", command); got != perm.Deny {
			t.Errorf("shell %q with every permission allowed: got %s, want deny", command, got)
		}
	}
}
