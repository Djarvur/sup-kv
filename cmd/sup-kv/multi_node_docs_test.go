package main_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestMultiNodeDocAsBuilt keeps the Phase-4 multi-node reference aligned with
// the Phase-7 metrics and drift semantics it hands off to. The document is a
// shipped operator reference; stale "test-visible, not published" or "drift is
// not counted" prose must fail the same doc-anchor gate as the other docs.
func TestMultiNodeDocAsBuilt(t *testing.T) {
	t.Parallel()
	path := filepath.Join(repoRoot, "docs", "04-MULTI-NODE.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	doc := string(raw)
	for _, anchor := range []string{
		"supkv_replication_listings_dropped_total",
		"supkv_replication_sync_streams_dropped_total",
		"supkv_replication_listed_keys_evicted_total",
		"supkv_replication_notifications_regressed_total",
		"supkv_clock_drift_warnings_total",
		"Listing drift is counted once per offending part",
		"TestMergeStats_listingAndStaleExcluded",
	} {
		if !strings.Contains(doc, anchor) {
			t.Fatalf("%s lost as-built anchor %q", path, anchor)
		}
	}
	for _, stale := range []string{
		"test-visible today, not yet published",
		"Listing drift is not in MergeStats",
	} {
		if strings.Contains(doc, stale) {
			t.Fatalf("%s still carries stale Phase-4/7 handoff prose %q", path, stale)
		}
	}
}
