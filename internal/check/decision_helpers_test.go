package check

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/plombardi89/ocx/internal/config"
	"github.com/plombardi89/ocx/internal/perm"
)

// Agent groups used by the decision tests.
var (
	interactiveAgents = []string{"build", "plan", "explore", "general"}
	buildAndPlan      = []string{"build", "plan"}
	buildOnly         = []string{"build"}
	notBuild          = []string{"plan", "explore", "general"}
	exploreAndGeneral = []string{"explore", "general"}
	subagentIDs       = []string{"reviewer", "plan-critic", "debugger", "test-writer", "consultant"}
)

// decisionProbe is one question: what does each agent get for this action on
// this resource?
type decisionProbe struct {
	agents   []string
	action   string
	resource string
	want     string
}

func shellProbes(agents []string, want string, commands ...string) []decisionProbe {
	probes := make([]decisionProbe, 0, len(commands))
	for _, c := range commands {
		probes = append(probes, decisionProbe{agents: agents, action: "shell", resource: c, want: want})
	}
	return probes
}

func actionProbes(agents []string, action, want string, resources ...string) []decisionProbe {
	probes := make([]decisionProbe, 0, len(resources))
	for _, r := range resources {
		probes = append(probes, decisionProbe{agents: agents, action: action, resource: r, want: want})
	}
	return probes
}

func joinProbes(groups ...[]decisionProbe) []decisionProbe {
	var all []decisionProbe
	for _, g := range groups {
		all = append(all, g...)
	}
	return all
}

// decisionEvaluator answers what an agent is told for an action. canDecide
// says whether it can answer for that agent and action at all.
type decisionEvaluator struct {
	name      string
	canDecide func(agent, action string) bool
	decide    func(agent, action, resource string) string
}

func isPathAction(action string) bool {
	switch action {
	case "read", "edit", "external_directory":
		return true
	default:
		return false
	}
}

// expandHome expands a leading ~/ the way OpenCode does for path rules.
func expandHome(action, resource, home string) string {
	if !isPathAction(action) {
		return resource
	}
	rest, ok := strings.CutPrefix(resource, "~/")
	if !ok {
		return resource
	}
	return filepath.ToSlash(home) + "/" + rest
}

func expandRules(rules []perm.Rule, home string) []perm.Rule {
	out := make([]perm.Rule, 0, len(rules))
	for _, r := range rules {
		r.Resource = expandHome(r.Action, r.Resource, home)
		out = append(out, r)
	}
	return out
}

var (
	resolvedOnce      sync.Once
	resolvedAgents    map[string]ResolvedAgent
	errResolvedAgents error
)

// decisionEvaluators returns the ways to decide a probe. The configuration is
// always read as data: baseline rules followed by the agent's own rules, with
// the policies on top. That is exact for custom agents, whose first rule
// denies everything, and for the shell, external_directory, and subagent
// actions of the built-in agents, which the baseline covers with a rule for
// every resource. Other built-in actions also depend on OpenCode's own
// defaults, so those are decided only from the configuration OpenCode
// resolves, which is used as well when OCX_TEST_OPENCODE=1.
func decisionEvaluators(t *testing.T) []decisionEvaluator {
	t.Helper()
	root, err := config.FindRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(filepath.Join(root, config.ConfigFile))
	if err != nil {
		t.Fatal(err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("no home directory: %v", err)
	}

	fromConfig := decisionEvaluator{
		name: "configuration",
		canDecide: func(agent, action string) bool {
			if !config.BuiltinAgents[agent] {
				return true
			}
			switch action {
			case "shell", "external_directory", "subagent":
				return true
			default:
				return false
			}
		},
		decide: func(agent, action, resource string) string {
			rules := expandRules(cfg.Permissions, home)
			if a, ok := cfg.Agents[agent]; ok {
				rules = append(rules, expandRules(a.Permissions, home)...)
			}
			return perm.Decide(rules, cfg.Policies, action, expandHome(action, resource, home))
		},
	}
	evaluators := []decisionEvaluator{fromConfig}

	if os.Getenv("OCX_TEST_OPENCODE") == "1" {
		resolvedOnce.Do(func() { resolvedAgents, errResolvedAgents = Resolve(root) })
		if errResolvedAgents != nil {
			t.Fatalf("resolving the agents with OpenCode: %v", errResolvedAgents)
		}
		evaluators = append(evaluators, decisionEvaluator{
			name:      "opencode",
			canDecide: func(string, string) bool { return true },
			decide: func(agent, action, resource string) string {
				a, ok := resolvedAgents[agent]
				if !ok {
					return "unknown agent " + agent
				}
				return perm.Decide(a.Permissions, cfg.Policies, action, expandHome(action, resource, home))
			},
		})
	}
	return evaluators
}

// requireDecisions checks every probe against every available evaluator.
func requireDecisions(t *testing.T, probes []decisionProbe) {
	t.Helper()
	for _, ev := range decisionEvaluators(t) {
		t.Run(ev.name, func(t *testing.T) {
			for _, p := range probes {
				for _, agent := range p.agents {
					if !ev.canDecide(agent, p.action) {
						continue
					}
					if got := ev.decide(agent, p.action, p.resource); got != p.want {
						t.Errorf("%s %s %q: got %s, want %s", agent, p.action, p.resource, got, p.want)
					}
				}
			}
		})
	}
}

// requireNeverAsks checks that no probe gets an "ask" decision for the
// subagents, which run unattended and so must be told allow or deny.
func requireNeverAsks(t *testing.T, probes []decisionProbe) {
	t.Helper()
	for _, ev := range decisionEvaluators(t) {
		t.Run(ev.name, func(t *testing.T) {
			for _, p := range probes {
				for _, agent := range subagentIDs {
					if !ev.canDecide(agent, p.action) {
						continue
					}
					if got := ev.decide(agent, p.action, p.resource); got == perm.Ask {
						t.Errorf("%s %s %q: got ask, want allow or deny", agent, p.action, p.resource)
					}
				}
			}
		})
	}
}
