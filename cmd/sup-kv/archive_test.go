package main_test

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	releaseConfigPath = "../../.goreleaser.yaml"
	minArchivedDocs   = 25
)

// mandatoryArchiveDocs is the release documentation contract: every operator
// page, the ADR index and ADR 0001..0012, plus the local review linked from the
// deviation registry. Markdown-link closure below adds any future linked page.
var mandatoryArchiveDocs = []string{
	"docs/04-MULTI-NODE.md",
	"docs/API.md",
	"docs/ARCHITECTURE.md",
	"docs/CONFIGURATION.md",
	"docs/DEPLOYMENT.md",
	"docs/EXAMPLES.md",
	"docs/FORMATS.md",
	"docs/IDEA.md",
	"docs/OPERATIONS.md",
	"docs/PERFORMANCE.md",
	"docs/SIMULATOR.md",
	"docs/SPEC-DEVIATIONS.md",
	"docs/adr/README.md",
	"docs/adr/0001-snapshot-load-full-rollback.md",
	"docs/adr/0002-create-if-absent-blocked-by-tombstone.md",
	"docs/adr/0003-dump-policy-unchanged.md",
	"docs/adr/0004-no-conflict-journal.md",
	"docs/adr/0005-interface-closed-until-full-key-list.md",
	"docs/adr/0006-startup-gate-empty-wait.md",
	"docs/adr/0007-public-proto-consumer-zone.md",
	"docs/adr/0008-metrics-off-by-default.md",
	"docs/adr/0009-multi-node-support.md",
	"docs/adr/0010-darwin-development-only.md",
	"docs/adr/0011-value-limit-60kib-kept.md",
	"docs/adr/0012-equal-version-tiebreak.md",
	"docs/reviews/2026-11-19-v1.0/REVIEW.md",
}

var (
	errArchiveFileEntry      = errors.New("archives.files entry is not a string list item")
	errArchiveFileSelector   = errors.New("unsupported archives.files selector")
	errArchiveFileQuote      = errors.New("invalid quoted archives.files selector")
	errNoArchiveFileSelector = errors.New("archives.files contains no string selectors")
	markdownInlineLink       = regexp.MustCompile(`!?\[[^\]]*\]\(\s*(?:<([^>]+)>|([^\s)]+))(?:\s+(?:"[^"]*"|'[^']*'))?\s*\)`)
	markdownReference        = regexp.MustCompile(`(?m)^\s{0,3}\[[^\]]+\]:\s*(?:<([^>]+)>|(\S+))`)
)

// parseArchiveFileGlobs reads the string entries under archives[].files. The
// release config deliberately uses plain string selectors: mappings with dst or
// strip_parent would change archive paths and must be reviewed rather than
// silently treated as equivalent.
func parseArchiveFileGlobs(raw string) ([]string, error) {
	var globs []string
	inArchives := false
	inFiles := false
	filesIndent := 0
	for line := range strings.SplitSeq(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if !inArchives {
			if trimmed == "archives:" && indent == 0 {
				inArchives = true
			}
			continue
		}
		if indent == 0 {
			inArchives = false
			inFiles = false
			continue
		}
		if inFiles && indent > filesIndent {
			if !strings.HasPrefix(trimmed, "- ") {
				return nil, fmt.Errorf("%w: %q", errArchiveFileEntry, trimmed)
			}
			glob, err := archiveFileSelector(strings.TrimSpace(strings.TrimPrefix(trimmed, "- ")))
			if err != nil {
				return nil, err
			}
			globs = append(globs, glob)
			continue
		}
		if inFiles {
			inFiles = false
		}
		if indent == 2 && strings.HasPrefix(trimmed, "-") {
			continue // the next archive list item
		}
		if trimmed == "files:" {
			inFiles = true
			filesIndent = indent
		}
	}
	if len(globs) == 0 {
		return nil, errNoArchiveFileSelector
	}
	return globs, nil
}

func archiveFileSelector(entry string) (string, error) {
	if entry == "" || strings.HasPrefix(entry, "{") || strings.Contains(entry, ": ") || strings.Contains(entry, "{{") {
		return "", fmt.Errorf("%w %q — use a plain string glob so archive paths stay predictable", errArchiveFileSelector, entry)
	}
	if strings.HasPrefix(entry, `"`) {
		value, err := strconv.Unquote(entry)
		if err != nil {
			return "", fmt.Errorf("invalid quoted archives.files selector %q: %w", entry, err)
		}
		return value, nil
	}
	if strings.HasPrefix(entry, "'") {
		if len(entry) < 2 || !strings.HasSuffix(entry, "'") {
			return "", fmt.Errorf("%w: %q", errArchiveFileQuote, entry)
		}
		return strings.ReplaceAll(entry[1:len(entry)-1], "''", "'"), nil
	}
	return entry, nil
}

// markdownLinkClosure follows local Markdown links from the shipped README,
// deployment guide and operator pages. External URLs, fragments and non-Markdown
// files are not archive documentation pages.
func markdownLinkClosure(t *testing.T, seeds []string) map[string]struct{} {
	t.Helper()
	seen := make(map[string]struct{})
	queue := slices.Clone(seeds)
	for len(queue) > 0 {
		source := queue[0]
		queue = queue[1:]
		if _, ok := seen[source]; ok {
			continue
		}
		seen[source] = struct{}{}
		raw, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(source)))
		if err != nil {
			t.Fatalf("read %s: %v", source, err)
		}
		for _, match := range markdownInlineLink.FindAllStringSubmatch(string(raw), -1) {
			queue = appendMarkdownTarget(t, source, match[1]+match[2], queue)
		}
		for _, match := range markdownReference.FindAllStringSubmatch(string(raw), -1) {
			queue = appendMarkdownTarget(t, source, match[1]+match[2], queue)
		}
	}
	return seen
}

func appendMarkdownTarget(t *testing.T, source, target string, queue []string) []string {
	t.Helper()
	target = strings.TrimSpace(target)
	if target == "" || strings.HasPrefix(target, "#") || path.IsAbs(target) || strings.Contains(target, "://") {
		return queue
	}
	for _, scheme := range []string{"mailto:", "tel:", "data:"} {
		if strings.HasPrefix(target, scheme) {
			return queue
		}
	}
	target, _, _ = strings.Cut(target, "#")
	target, _, _ = strings.Cut(target, "?")
	if !strings.EqualFold(path.Ext(target), ".md") {
		return queue
	}
	resolved := path.Clean(path.Join(path.Dir(source), target))
	if resolved == ".." || strings.HasPrefix(resolved, "../") {
		t.Errorf("%s links Markdown outside the repository: %q", source, target)
		return queue
	}
	info, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(resolved)))
	if err != nil {
		t.Errorf("%s links missing Markdown page %s: %v", source, resolved, err)
		return queue
	}
	if info.IsDir() {
		t.Errorf("%s links Markdown directory %s, not a page", source, resolved)
		return queue
	}
	return append(queue, resolved)
}

// archiveGlobMatch implements the documented fileglob subset used by the
// release config: path.Match within one segment and ** as zero or more whole
// segments. GoReleaser v2.20.2 calls github.com/goreleaser/fileglob.Glob and
// preserves the matched repo-relative path when dst is unset.
func archiveGlobMatch(pattern, name string) (bool, error) {
	pattern = strings.TrimPrefix(path.Clean(pattern), "./")
	name = strings.TrimPrefix(path.Clean(name), "./")
	return matchArchiveSegments(strings.Split(pattern, "/"), strings.Split(name, "/"))
}

func matchArchiveSegments(pattern, name []string) (bool, error) {
	if len(pattern) == 0 {
		return len(name) == 0, nil
	}
	if pattern[0] == "**" {
		matched, err := matchArchiveSegments(pattern[1:], name)
		if err != nil || matched {
			return matched, err
		}
		if len(name) == 0 {
			return false, nil
		}
		return matchArchiveSegments(pattern, name[1:])
	}
	if len(name) == 0 {
		return false, nil
	}
	matched, err := path.Match(pattern[0], name[0])
	if err != nil {
		return false, fmt.Errorf("invalid archive glob segment %q: %w", pattern[0], err)
	}
	if !matched {
		return false, nil
	}
	return matchArchiveSegments(pattern[1:], name[1:])
}

// TestReleaseArchiveDocumentationCoverage parses the real goreleaser files
// globs and requires every mandatory or locally linked documentation page to
// match at least one selector.
func TestReleaseArchiveDocumentationCoverage(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(releaseConfigPath)
	if err != nil {
		t.Fatalf("read %s: %v", releaseConfigPath, err)
	}
	globs, err := parseArchiveFileGlobs(string(raw))
	if err != nil {
		t.Fatalf("parse %s: %v", releaseConfigPath, err)
	}
	if len(globs) < 7 {
		t.Fatalf("%s yields %d archive file selectors, want at least 7", releaseConfigPath, len(globs))
	}
	required := make(map[string]struct{}, len(mandatoryArchiveDocs)+5)
	for _, doc := range mandatoryArchiveDocs {
		required[doc] = struct{}{}
	}
	seeds := append([]string{"README.md", "docs/DEPLOYMENT.md"}, mandatoryArchiveDocs...)
	for doc := range markdownLinkClosure(t, seeds) {
		if strings.HasPrefix(doc, "docs/") {
			required[doc] = struct{}{}
		}
	}
	if len(required) < minArchivedDocs {
		t.Fatalf("archive documentation set has %d pages, below the %d-page floor", len(required), minArchivedDocs)
	}
	for _, file := range []string{"README.md", "AGENTS.md", "LICENSE", "CHANGELOG.md", "deploy/sup-kv.service"} {
		required[file] = struct{}{}
	}
	var problems []string
	for file := range required {
		_, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(file)))
		if err != nil {
			problems = append(problems, fmt.Sprintf("required archive file %s is missing: %v", file, err))
			continue
		}
		covered := false
		for _, glob := range globs {
			matched, err := archiveGlobMatch(glob, file)
			if err != nil {
				t.Fatalf("validate archive glob %q: %v", glob, err)
			}
			if matched {
				covered = true
				break
			}
		}
		if !covered {
			problems = append(problems, fmt.Sprintf("required archive file %s matches no archives.files glob", file))
		}
	}
	if len(problems) > 0 {
		t.Fatalf("%s: archive documentation coverage failed:\n  %s", releaseConfigPath, strings.Join(problems, "\n  "))
	}
	t.Logf("all %d required archive documentation pages match the configured files globs", len(required)-5)
}

// TestArchiveGlobSemantics pins the selector behavior the coverage test relies
// on, including the non-recursive `*` and recursive `**` forms.
func TestArchiveGlobSemantics(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		pattern string
		name    string
		want    bool
	}{
		{pattern: "docs/*.md", name: "docs/API.md", want: true},
		{pattern: "docs/*.md", name: "docs/adr/README.md"},
		{pattern: "docs/adr/*.md", name: "docs/adr/0012-equal-version-tiebreak.md", want: true},
		{pattern: "docs/**/*.md", name: "docs/API.md", want: true},
		{pattern: "docs/**/*.md", name: "docs/adr/README.md", want: true},
		{pattern: "README.md", name: "README.md", want: true},
		{pattern: "README.md", name: "docs/README.md"},
	} {
		t.Run(tt.pattern+"/"+tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := archiveGlobMatch(tt.pattern, tt.name)
			if err != nil {
				t.Fatalf("archiveGlobMatch(%q, %q): %v", tt.pattern, tt.name, err)
			}
			if got != tt.want {
				t.Fatalf("archiveGlobMatch(%q, %q) = %t, want %t", tt.pattern, tt.name, got, tt.want)
			}
		})
	}
}

// TestReleaseBodyPolicy prevents the generated commit changelog from returning
// to this release line while retaining the hand-written CHANGELOG slice header.
func TestReleaseBodyPolicy(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(releaseConfigPath)
	if err != nil {
		t.Fatalf("read %s: %v", releaseConfigPath, err)
	}
	config := string(raw)
	disabled := regexp.MustCompile(`(?m)^changelog:\n[ \t]+disable:[ \t]+true[ \t]*$`)
	if !disabled.MatchString(config) {
		t.Fatalf("%s must set changelog.disable: true so no generated commit section is appended", releaseConfigPath)
	}
	for _, anchor := range []string{"header: '{{ $full := mustReadFile \"CHANGELOG.md\" }}", "## [1.1.0]"} {
		if !strings.Contains(config, anchor) {
			t.Fatalf("%s lost release-body anchor %q — the hand-written 1.1.0 slice must remain the complete body", releaseConfigPath, anchor)
		}
	}
}
