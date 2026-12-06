package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

var namedCommand = regexp.MustCompile("(?m)(?:^|[\\s`(\"])linkbreakers(?:-cli)?((?:[ \\t]+[a-z][a-z0-9-]*)+)")

// commandsNamedIn returns every `linkbreakers <words>` the text names.
func commandsNamedIn(text string) [][]string {
	var named [][]string
	for _, m := range namedCommand.FindAllStringSubmatch(text, -1) {
		named = append(named, strings.Fields(m[1]))
	}
	return named
}

// resolves walks the words down the command tree: while the command has
// subcommands, the next word must be one of them.
func resolves(root *cobra.Command, words []string) bool {
	cmd := root
	for _, w := range words {
		if !cmd.HasSubCommands() {
			return true
		}
		var next *cobra.Command
		for _, sub := range cmd.Commands() {
			if sub.Name() == w || sub.HasAlias(w) {
				next = sub
				break
			}
		}
		if next == nil {
			return false
		}
		cmd = next
	}
	return true
}

func TestEveryNamedCommandExists(t *testing.T) {
	root := (&app{}).newRootCommand()
	root.InitDefaultHelpCmd()

	sources := map[string]string{"--help example": root.Example}
	files, err := filepath.Glob("../../docs/commands/*.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no command docs found: %v", err)
	}
	files = append(files, "../../README.md", "../../llms.txt", "../../docs/llms.txt", "../../npm/README.md")
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		sources[f] = string(data)
	}

	useTempConfig(t)
	claimed := false
	host := fakeAgentHost(t, &claimed)
	defer host.Close()
	t.Setenv("LINKBREAKERS_AGENT_BASE_URL", host.URL)
	sources["signup output"] = captureStdout(t, func() {
		if err := runCLI(t, "signup", "--email", "you@example.com"); err != nil {
			t.Fatalf("signup: %v", err)
		}
	})

	checked := 0
	for source, text := range sources {
		for _, words := range commandsNamedIn(text) {
			checked++
			if !resolves(root, words) {
				t.Errorf("%s names `linkbreakers %s`, which is not a command", source, strings.Join(words, " "))
			}
		}
	}
	if checked < 20 {
		t.Fatalf("only %d commands found in the docs: the pattern no longer matches them", checked)
	}
}
