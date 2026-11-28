package main_test

// The DOCS-04/DOCS-07/DOCS-09 machine checks for the operator reference: the
// typed metrics reference, the log-message catalog and the Spec's failure
// table are checked against the binary's observable surface in BOTH
// directions. HONEST SCOPE: these checks prove docs/OPERATIONS.md cannot cite
// a metric family, a label value or a log message the binary does not render
// or emit, and that nothing rendered or emitted is undocumented — they do not
// prove the surface's design is good, and the truth of a runbook's advice
// stays the anchors' and the manual verification's business.
//
// The vocabulary source is metrics.Snapshot over zero-valued sources: the
// family builders render the complete label catalogs at zero state (the
// complete-catalog rule), so no live node is needed. Snapshot dereferences
// its accessor functions, so a bare metrics.Sources{} would panic — the
// closures below mirror internal/metrics' own package-internal zeroSources()
// test helper and return the zero stats.
//
// The log checks parse cmd/sup-kv/main.go with Go's AST: the sloglint
// static-msg discipline keeps every slog message a literal first argument, so
// the AST enumerates the complete (level, literal) set without a source grep.
// The redirected log-package records and the usage path carry their own AST
// call shapes. This is also why the failure table needs no separate
// adapter-renderer lookup: every literal a row can cite resolves through the
// same source (TestOperationsLogCatalog enforces the same set for the catalog).

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Djarvur/sup-kv/internal/app/persist"
	"github.com/Djarvur/sup-kv/internal/app/repl"
	"github.com/Djarvur/sup-kv/internal/metrics"
)

// The three section headings the checks parse, and the honest no-metric form
// the failure table's metric column may carry instead of a family name. The
// em dash in honestNoneMetric is part of the literal.
const (
	metricsReferenceHeading = "## Metrics reference"
	logCatalogHeading       = "## Log-message catalog"
	failureTableHeading     = "## Failure behaviour"
	operationsMainPath      = "main.go"
	honestNoneMetric        = "none — log only"
)

// vacuity floors: the exporter's complete supkv_ surface is 23 families today
// and the reference must carry them plus the five runtime families (the
// plan's "≥24 supkv" estimate was a research miscount — 23 is the real count,
// and direction A still fails on any missing family). The reference/catalog
// floors keep a parse regression from passing vacuously.
const (
	minSupkxFamilies      = 23
	minReferenceRows      = 15
	minCatalogLiterals    = 15
	minLabelValueChecks   = 20
	failureTableRowExpect = 18
)

var (
	// backtickTokenPattern extracts one markdown code span's contents.
	backtickTokenPattern = regexp.MustCompile("`([^`]+)`")
	// labelAssignmentPattern extracts one `class=xxx`-form label citation.
	labelAssignmentPattern = regexp.MustCompile(`(class|type|outcome)=([a-z0-9_]+)`)
)

// familyVocabulary is one exported family's observable surface: the
// exposition type and, per label name, the fixed value catalog.
type familyVocabulary struct {
	typ    string
	labels map[string][]string
}

// zeroMetricsSources mirrors internal/metrics' package-internal zeroSources()
// test helper: every accessor returns the zero value, and the family builders
// still render the complete label catalogs (the complete-catalog rule).
func zeroMetricsSources() metrics.Sources {
	return metrics.Sources{
		Discards:      func() repl.DiscardStats { return repl.DiscardStats{} },
		KnownPeers:    func() uint64 { return 0 },
		Unacked:       func() repl.UnackedStats { return repl.UnackedStats{} },
		Sent:          func() repl.SentByType { return repl.SentByType{} },
		Retransmitted: func() uint64 { return 0 },
		MergeStats:    func() repl.MergeStats { return repl.MergeStats{} },
		DumpStats:     func() persist.DumpStats { return persist.DumpStats{} },
		LoadStats:     func() persist.LoadStats { return persist.LoadStats{} },
		Paced:         func() uint64 { return 0 },
		SendQueue:     func() int { return 0 },
		EgressDropped: func() uint64 { return 0 },
		ReadErrors:    func() uint64 { return 0 },

		ListingDropped:         func() uint64 { return 0 },
		SyncStreamDropped:      func() uint64 { return 0 },
		ListedKeysEvicted:      func() uint64 { return 0 },
		NotificationsRegressed: func() uint64 { return 0 },
	}
}

// snapshotVocabulary builds the family→{type, labels} map from the zero-state
// snapshot — the exported truth both directions are checked against.
func snapshotVocabulary(t *testing.T) map[string]familyVocabulary {
	t.Helper()
	families := metrics.Snapshot(zeroMetricsSources())
	if len(families) == 0 {
		t.Fatal("metrics.Snapshot over zero sources renders no families — the vocabulary source is broken")
	}
	vocab := make(map[string]familyVocabulary, len(families))
	for _, f := range families {
		if _, dup := vocab[f.Name]; dup {
			t.Fatalf("the snapshot renders family %s twice", f.Name)
		}
		labels := make(map[string][]string)
		for _, s := range f.Samples {
			for _, l := range s.Labels {
				if !slices.Contains(labels[l.Name], l.Value) {
					labels[l.Name] = append(labels[l.Name], l.Value)
				}
			}
		}
		vocab[f.Name] = familyVocabulary{typ: string(f.Type), labels: labels}
	}
	return vocab
}

// readOperationsDoc reads the doc under guard (the doc itself is the input).
func readOperationsDoc(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(operationsDocPath)
	if err != nil {
		t.Fatalf("read %s: %v", operationsDocPath, err)
	}
	return string(raw)
}

// tableRows returns the trimmed lines of one section that start with
// rowPrefix — one markdown table's rows of a known shape.
func tableRows(section, rowPrefix string) []string {
	var rows []string
	for line := range strings.SplitSeq(section, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, rowPrefix) {
			rows = append(rows, trimmed)
		}
	}
	return rows
}

// referenceRow is one parsed row of the metrics reference table.
type referenceRow struct {
	typ    string
	labels map[string][]string
}

// parseReferenceRows parses the reference table's rows: `| \`family\` | type |
// labels | meaning | alert |`, where the labels cell backticks the label name
// first and then its values (an em dash means unlabeled). One row per family.
func parseReferenceRows(t *testing.T, section string) map[string]referenceRow {
	t.Helper()
	rows := tableRows(section, "| `")
	out := make(map[string]referenceRow, len(rows))
	for _, row := range rows {
		cells := strings.Split(row, "|")
		if len(cells) < 6 {
			t.Fatalf("the metrics reference row %q does not have the Family/Type/Labels/Meaning/Alert columns", row)
		}
		nameTokens := backtickTokenPattern.FindAllStringSubmatch(cells[1], -1)
		if len(nameTokens) == 0 {
			t.Fatalf("the metrics reference row %q names no family in backticks", row)
		}
		name := nameTokens[0][1]
		if _, dup := out[name]; dup {
			t.Fatalf("the metrics reference has two rows for %s — one row per family", name)
		}
		typ := strings.TrimSpace(cells[2])
		if typ != "counter" && typ != "gauge" {
			t.Fatalf("the metrics reference row for %s states type %q, want counter or gauge", name, typ)
		}
		labels := make(map[string][]string)
		labelTokens := backtickTokenPattern.FindAllStringSubmatch(cells[3], -1)
		if len(labelTokens) > 0 {
			lname := labelTokens[0][1]
			for _, tok := range labelTokens[1:] {
				labels[lname] = append(labels[lname], tok[1])
			}
		}
		out[name] = referenceRow{typ: typ, labels: labels}
	}
	if len(out) == 0 {
		t.Fatal("the metrics reference section parses to zero rows — the cross-check would pass vacuously")
	}
	return out
}

// checkReferenceFamilies runs direction A (every exported family documented,
// with matching type and complete label values) and the doc-side label
// direction (every documented label name and value exported), returning the
// complaints and the number of label-value comparisons that had teeth.
func checkReferenceFamilies(vocab map[string]familyVocabulary, rows map[string]referenceRow) ([]string, int) {
	var complaints []string
	checked := 0
	for name, want := range vocab {
		row, ok := rows[name]
		if !ok {
			complaints = append(complaints, fmt.Sprintf("exported family %s has no row in the reference (direction A)", name))
			continue
		}
		if row.typ != want.typ {
			complaints = append(complaints, fmt.Sprintf("family %s is documented as type %q, the exporter renders %q", name, row.typ, want.typ))
		}
		for lname, values := range want.labels {
			documented, found := row.labels[lname]
			if !found {
				complaints = append(complaints, fmt.Sprintf("family %s does not document its %q label (direction A)", name, lname))
				continue
			}
			for _, v := range values {
				checked++
				if !slices.Contains(documented, v) {
					complaints = append(complaints, fmt.Sprintf("family %s renders label %s=%s but the reference omits it (direction A)", name, lname, v))
				}
			}
		}
		for lname, documented := range row.labels {
			values, exported := want.labels[lname]
			if !exported {
				complaints = append(complaints, fmt.Sprintf("family %s documents label %q which the exporter does not define (direction B)", name, lname))
				continue
			}
			for _, v := range documented {
				if !slices.Contains(values, v) {
					complaints = append(complaints, fmt.Sprintf("family %s documents label value %s=%s which the exporter does not render (direction B)", name, lname, v))
				}
			}
		}
	}
	return complaints, checked
}

// TestMetricsReferenceCatalog is the DOCS-07/DOCS-09 two-directional check:
// the `## Metrics reference` section and metrics.Snapshot over zero sources
// must agree in both directions — an exported family without a row fails, a
// documented family that is not exported fails, and a label value documented
// or omitted wrongly fails.
func TestMetricsReferenceCatalog(t *testing.T) {
	t.Parallel()
	vocab := snapshotVocabulary(t)
	supkvExported := 0
	for name := range vocab {
		if strings.HasPrefix(name, "supkv_") {
			supkvExported++
		}
	}
	if supkvExported < minSupkxFamilies {
		t.Fatalf("the zero-state snapshot renders %d supkv_ families, below the %d-family floor — the exported surface shrank", supkvExported, minSupkxFamilies)
	}
	section, hasSection := docSections(readOperationsDoc(t))[metricsReferenceHeading]
	if !hasSection {
		t.Fatalf("%s carries no %q section — the typed metrics reference the two-directional check needs (DOCS-07)", operationsDocPath, metricsReferenceHeading)
	}
	rows := parseReferenceRows(t, section)
	if len(rows) < minReferenceRows {
		t.Fatalf("the %s section carries %d rows, below the %d-row floor — the cross-check would pass vacuously", metricsReferenceHeading, len(rows), minReferenceRows)
	}
	complaints, labelChecks := checkReferenceFamilies(vocab, rows)
	for _, family := range supkvFamilyPattern.FindAllString(section, -1) {
		if _, exported := vocab[family]; !exported {
			complaints = append(complaints, fmt.Sprintf("the reference names %s, which the exporter does not render (direction B)", family))
		}
	}
	if labelChecks < minLabelValueChecks {
		complaints = append(complaints, fmt.Sprintf("only %d label-value comparisons ran — the label check would pass vacuously", labelChecks))
	}
	if len(complaints) > 0 {
		t.Fatalf("%s: the metrics reference and the exported surface disagree in %d place(s):\n  %s",
			operationsDocPath, len(complaints), strings.Join(complaints, "\n  "))
	}
}

// catalogRow is one parsed row of the log-message catalog.
type catalogRow struct {
	level   string
	literal string
}

// parseCatalogRows parses the catalog table's rows: `| Level | \`message\` |
// where |`. The header and separator rows carry no backticked message and are
// skipped; a malformed row is fatal.
func parseCatalogRows(t *testing.T, section string) []catalogRow {
	t.Helper()
	var rows []catalogRow
	for line := range strings.SplitSeq(section, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "| ") || strings.Contains(trimmed, "---") {
			continue
		}
		cells := strings.Split(trimmed, "|")
		if len(cells) < 4 {
			t.Fatalf("the log catalog row %q does not have the Level/Message/Where columns", trimmed)
		}
		tokens := backtickTokenPattern.FindAllStringSubmatch(cells[2], -1)
		if len(tokens) == 0 {
			continue // the header row carries no backticked message literal.
		}
		rows = append(rows, catalogRow{level: strings.TrimSpace(cells[1]), literal: tokens[0][1]})
	}
	return rows
}

// staticLogCall identifies the logging call shapes in main.go and returns the
// documented level plus the message argument index. log.Print/log.Printf are
// redirected to the slog handler at INFO; fmt.Fprintf(os.Stderr, ...) is the
// plain usage path.
func staticLogCall(call *ast.CallExpr) (string, int, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", 0, false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return "", 0, false
	}
	if pkg.Name == "fmt" && sel.Sel.Name == "Fprintf" && len(call.Args) >= 2 && isStderr(call.Args[0]) {
		return "stderr", 1, true
	}
	var level string
	switch pkg.Name {
	case "slog":
		switch sel.Sel.Name {
		case "Info":
			level = "INFO"
		case "Warn":
			level = "WARN"
		case "Error":
			level = "ERROR"
		case "Debug":
			level = "DEBUG"
		}
	case "log":
		if sel.Sel.Name == "Print" || sel.Sel.Name == "Printf" {
			level = "INFO"
		}
	}
	return level, 0, level != ""
}

func isStderr(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Stderr" {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "os"
}

// staticLogLiterals parses main.go and returns the exact set of static
// (level, literal) records. Literals use Go-escaped content so a format
// string's final newline is visible in the Markdown catalog as `\n`.
func staticLogLiterals(t *testing.T, source []byte) map[catalogRow]struct{} {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), operationsMainPath, source, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", operationsMainPath, err)
	}
	literals := make(map[catalogRow]struct{})
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		level, index, ok := staticLogCall(call)
		if !ok {
			return true
		}
		if len(call.Args) <= index {
			t.Errorf("%s: %s call has no message argument", operationsMainPath, level)
			return true
		}
		literal, ok := call.Args[index].(*ast.BasicLit)
		if !ok || literal.Kind != token.STRING {
			t.Errorf("%s: %s call must use a static string literal so the catalog stays exhaustive", operationsMainPath, level)
			return true
		}
		value, err := strconv.Unquote(literal.Value)
		if err != nil {
			t.Errorf("%s: unquote %s literal: %v", operationsMainPath, level, err)
			return true
		}
		quoted := strconv.Quote(value)
		literals[catalogRow{level: level, literal: quoted[1 : len(quoted)-1]}] = struct{}{}
		return true
	})
	return literals
}

// logCatalogProblems compares the source and documented sets in both
// directions and rejects duplicate catalog rows.
func logCatalogProblems(source map[catalogRow]struct{}, documented []catalogRow) []string {
	docSet := make(map[catalogRow]struct{}, len(documented))
	var problems []string
	for _, row := range documented {
		if _, duplicate := docSet[row]; duplicate {
			problems = append(problems, fmt.Sprintf("catalog repeats %s %#q", row.level, row.literal))
			continue
		}
		docSet[row] = struct{}{}
		if _, emitted := source[row]; !emitted {
			problems = append(problems, fmt.Sprintf("catalog literal %#q is documented at %s but main.go has no such static call", row.literal, row.level))
		}
	}
	for row := range source {
		if _, documented := docSet[row]; !documented {
			problems = append(problems, fmt.Sprintf("main.go emits %#q at %s but the catalog has no row", row.literal, row.level))
		}
	}
	return problems
}

// TestOperationsLogCatalog requires exact set equality between main.go's
// static log literals and the catalog, with floors on both sides.
func TestOperationsLogCatalog(t *testing.T) {
	t.Parallel()
	mainSrc, err := os.ReadFile(operationsMainPath)
	if err != nil {
		t.Fatalf("read %s: %v", operationsMainPath, err)
	}
	section, hasSection := docSections(readOperationsDoc(t))[logCatalogHeading]
	if !hasSection {
		t.Fatalf("%s carries no %q section — the log-message catalog the level check needs (DOCS-07)", operationsDocPath, logCatalogHeading)
	}
	rows := parseCatalogRows(t, section)
	if len(rows) < minCatalogLiterals {
		t.Fatalf("the %s section carries %d literal rows, below the %d-literal floor — the check would pass vacuously", logCatalogHeading, len(rows), minCatalogLiterals)
	}
	source := staticLogLiterals(t, mainSrc)
	if len(source) < minCatalogLiterals {
		t.Fatalf("main.go yields %d static log literals, below the %d-literal floor — the AST parse would pass vacuously", len(source), minCatalogLiterals)
	}
	if problems := logCatalogProblems(source, rows); len(problems) > 0 {
		t.Fatalf("%s: the log-message catalog and main.go disagree in %d place(s):\n  %s",
			operationsDocPath, len(problems), strings.Join(problems, "\n  "))
	}
}

// TestOperationsLogCatalogDeletedRowMutation is the requested negative
// control: deleting a real catalog row must produce a source-side complaint.
func TestOperationsLogCatalogDeletedRowMutation(t *testing.T) {
	t.Parallel()
	mainSrc, err := os.ReadFile(operationsMainPath)
	if err != nil {
		t.Fatalf("read %s: %v", operationsMainPath, err)
	}
	section, hasSection := docSections(readOperationsDoc(t))[logCatalogHeading]
	if !hasSection {
		t.Fatalf("%s carries no %q section", operationsDocPath, logCatalogHeading)
	}
	rows := parseCatalogRows(t, section)
	const deleted = "Orphan temp sweep removed files"
	mutated := make([]catalogRow, 0, len(rows)-1)
	for _, row := range rows {
		if row.literal != deleted {
			mutated = append(mutated, row)
		}
	}
	if len(mutated) != len(rows)-1 {
		t.Fatalf("mutation setup did not remove exactly the %q catalog row", deleted)
	}
	problems := logCatalogProblems(staticLogLiterals(t, mainSrc), mutated)
	found := false
	for _, problem := range problems {
		if strings.Contains(problem, deleted) && strings.Contains(problem, "catalog has no row") {
			found = true
		}
	}
	if !found {
		t.Fatalf("deleting the %q row produced no source-side complaint: %v", deleted, problems)
	}
}

// labelRendered reports whether one of the metric cell's cited families
// renders the label=value citation (a family missing from the vocabulary
// already drew its own complaint).
func labelRendered(families []string, vocab map[string]familyVocabulary, name, value string) bool {
	for _, fam := range families {
		fv, ok := vocab[fam]
		if !ok {
			continue
		}
		if slices.Contains(fv.labels[name], value) {
			return true
		}
	}
	return false
}

// TestOperationsFailureTable is the failure table's two-column check: the
// `## Failure behaviour` section carries exactly the Spec's 18 rows keyed
// S-FAIL-01…S-FAIL-18 in registry order; per row, the metric column cites
// only exported families and label values (or carries the honest
// `none — log only` form), and the log column's backticked literals are
// main.go call-site messages — no row can send an operator hunting for a
// signal the binary does not produce.
func TestOperationsFailureTable(t *testing.T) {
	t.Parallel()
	vocab := snapshotVocabulary(t)
	mainSrc, err := os.ReadFile(operationsMainPath)
	if err != nil {
		t.Fatalf("read %s: %v", operationsMainPath, err)
	}
	src := string(mainSrc)
	section, hasSection := docSections(readOperationsDoc(t))[failureTableHeading]
	if !hasSection {
		t.Fatalf("%s carries no %q section — the Spec's 18-row failure-behavior table (DOCS-04)", operationsDocPath, failureTableHeading)
	}
	rows := tableRows(section, "| S-FAIL-")
	if len(rows) != failureTableRowExpect {
		t.Fatalf("the %s section carries %d S-FAIL rows, want exactly the Spec's %d", failureTableHeading, len(rows), failureTableRowExpect)
	}
	var complaints []string
	for i, row := range rows {
		id := fmt.Sprintf("S-FAIL-%02d", i+1)
		cells := strings.Split(row, "|")
		if len(cells) < 9 {
			complaints = append(complaints, fmt.Sprintf("row %d does not have the ID/Symptom/Behavior/Recovery/Bound/Metric/Log-line columns", i+1))
			continue
		}
		if got := strings.TrimSpace(cells[1]); got != id {
			complaints = append(complaints, fmt.Sprintf("row %d is keyed %q, want %s — the table must follow the registry order", i+1, got, id))
			continue
		}
		metricCell := strings.TrimSpace(cells[6])
		logCell := strings.TrimSpace(cells[7])
		families := supkvFamilyPattern.FindAllString(metricCell, -1)
		for _, fam := range families {
			if _, exported := vocab[fam]; !exported {
				complaints = append(complaints, fmt.Sprintf("row %s's metric column cites %s, which the exporter does not render", id, fam))
			}
		}
		if len(families) == 0 && !strings.Contains(metricCell, honestNoneMetric) {
			complaints = append(complaints, fmt.Sprintf("row %s's metric column cites no metric and is not the honest %q form", id, honestNoneMetric))
		}
		for _, m := range labelAssignmentPattern.FindAllStringSubmatch(metricCell, -1) {
			if !labelRendered(families, vocab, m[1], m[2]) {
				complaints = append(complaints, fmt.Sprintf("row %s's metric column cites label %s=%s, which no cited family renders", id, m[1], m[2]))
			}
		}
		for _, tok := range backtickTokenPattern.FindAllStringSubmatch(logCell, -1) {
			if !strings.Contains(src, tok[1]) {
				complaints = append(complaints, fmt.Sprintf("row %s's log column cites %q, which main.go does not emit", id, tok[1]))
			}
		}
	}
	if len(complaints) > 0 {
		t.Fatalf("%s: the failure table disagrees with the binary in %d place(s):\n  %s",
			operationsDocPath, len(complaints), strings.Join(complaints, "\n  "))
	}
}
