package main_test

import (
	"os"
	"strings"
	"testing"
)

// TestCIDocumentation pins the contributor-facing trigger and macOS matrix
// descriptions to the workflow's actual shape: pull requests plus pushes to
// master, a native macos-15 full gate, and a separate darwin-amd64 cross cell.
func TestCIDocumentation(t *testing.T) {
	t.Parallel()

	for _, check := range []struct {
		path      string
		anchors   []string
		forbidden []string
	}{
		{
			path: "../../CONTRIBUTING.md",
			anchors: []string{
				"on pull requests and pushes to `master`",
				"CI runs on pull requests and pushes to `master`",
			},
			forbidden: []string{"on every push and PR", "CI runs on every push and every PR"},
		},
		{
			path:      "../../.claude/CLAUDE.md",
			anchors:   []string{"CI runs on pull requests and pushes to `master`"},
			forbidden: []string{"CI on every push and PR"},
		},
		{
			path: "../../README.md",
			anchors: []string{
				"native full gate on `macos-15` (`go vet ./...` plus `go test -race ./...`)",
				"separate `darwin-amd64-cross` cell runs on Linux and only cross-builds and vets",
				"it runs no tests",
			},
			forbidden: []string{"CI keeps the macos cells as cross-compile legs"},
		},
	} {
		raw, err := os.ReadFile(check.path)
		if err != nil {
			t.Fatalf("read %s: %v", check.path, err)
		}
		doc := strings.Join(strings.Fields(string(raw)), " ")
		for _, anchor := range check.anchors {
			if !strings.Contains(doc, anchor) {
				t.Errorf("%s does not contain %q — the CI trigger or platform description drifted", check.path, anchor)
			}
		}
		for _, stale := range check.forbidden {
			if strings.Contains(doc, stale) {
				t.Errorf("%s still contains %q — the documented CI shape is stale", check.path, stale)
			}
		}
	}
}
