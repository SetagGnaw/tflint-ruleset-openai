package rules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAll_documented checks that every rule has a documentation page and a row
// in the README, and that every page belongs to a rule.
func TestAll_documented(t *testing.T) {
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}

	names := map[string]bool{}
	for _, rule := range All() {
		name := rule.Name()
		if names[name] {
			t.Errorf("%s is registered twice", name)
		}
		names[name] = true

		if _, err := os.Stat(filepath.Join("..", "docs", "rules", name+".md")); err != nil {
			t.Errorf("%s has no documentation page: %s", name, err)
		}
		if !strings.Contains(string(readme), "](docs/rules/"+name+".md)") {
			t.Errorf("%s is not in the README's rule table", name)
		}
	}

	pages, err := filepath.Glob("../docs/rules/*.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range pages {
		if name := strings.TrimSuffix(filepath.Base(page), ".md"); !names[name] {
			t.Errorf("%s does not belong to a registered rule", page)
		}
	}
}
