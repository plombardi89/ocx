package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/plombardi89/ocx/internal/config"
)

func repositoryFile(t *testing.T, rel string) string {
	t.Helper()
	root, err := config.FindRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestShellAllowedByDefaultDecisionIsAccepted(t *testing.T) {
	adr := repositoryFile(t, "docs/adr/0010-shell-allowed-by-default.md")
	hasStatus := false
	for line := range strings.SplitSeq(adr, "\n") {
		if strings.HasPrefix(line, "Status: ") {
			hasStatus = true
			if line != "Status: accepted" {
				t.Errorf("status line = %q, want %q", line, "Status: accepted")
			}
		}
	}
	if !hasStatus {
		t.Error("the decision record has no Status line")
	}
}

func TestFileToolAgreementNoLongerSaysMostShellCommandsAsk(t *testing.T) {
	agreements := repositoryFile(t, config.InstructionsFile)
	if strings.Contains(agreements, "most shell commands") {
		t.Error("the working agreements still say most shell commands ask")
	}

	var seven string
	for line := range strings.SplitSeq(agreements, "\n") {
		if strings.HasPrefix(line, "7. ") {
			seven = line
		}
	}
	if seven == "" {
		t.Fatal("working agreement 7 not found")
	}
	if !strings.Contains(seven, "Use the file tools") {
		t.Errorf("agreement 7 is %q, want the one about the file tools", seven)
	}
	for _, want := range []string{"/tmp/opencode", "scratch", "literal"} {
		if !strings.Contains(seven, want) {
			t.Errorf("agreement 7 doesn't mention %q: %s", want, seven)
		}
	}
}

func permissionsModelSection(t *testing.T) string {
	t.Helper()
	readme := repositoryFile(t, "README.md")
	_, rest, ok := strings.Cut(readme, "\n## Permissions model\n")
	if !ok {
		t.Fatal(`README.md has no "Permissions model" section`)
	}
	section, _, _ := strings.Cut(rest, "\n## ")
	return section
}

func TestReadmeDescribesTheShellRules(t *testing.T) {
	section := strings.ToLower(permissionsModelSection(t))
	for _, want := range []string{
		"without asking",
		"recursive",
		"`gh`",
		"ssh",
		".env",
		"kill",
		"bash",
		"never ask",
		"config.readonlyshell",
		"config.shareddirs",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("the Permissions model section doesn't mention %q", want)
		}
	}
}

func TestReadmeDescribesWhatTheShellRulesCannotSee(t *testing.T) {
	section := strings.ToLower(permissionsModelSection(t))
	for _, want := range []string{
		"timeout",
		"xargs",
		"bash -c",
		"cd",
		"working directory",
		"redirect",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("the Permissions model section doesn't mention the limit %q", want)
		}
	}
}
