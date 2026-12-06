package docs

import (
	"os"
	"testing"
)

// gendocs writes both files from llmsTxt on every release, so an edit made
// only to a file is undone by the next release.
func TestLLMsTxtFilesMatchTheSource(t *testing.T) {
	for _, path := range []string{"../../llms.txt", "../../docs/llms.txt"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != llmsTxt {
			t.Errorf("%s differs from llmsTxt in docs.go: edit llmsTxt and run `make docs`", path)
		}
	}
}
