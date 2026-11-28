package main_test

import (
	"os"
	"strings"
	"testing"
)

const simulatorDocPath = "../../docs/SIMULATOR.md"

// TestSimulatorDocScheduling keeps the scenario-authoring guide honest about
// which harness methods schedule virtual-time work and where randomness comes
// from.
func TestSimulatorDocScheduling(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(simulatorDocPath)
	if err != nil {
		t.Fatalf("read %s: %v", simulatorDocPath, err)
	}
	doc := strings.Join(strings.Fields(string(raw)), " ")
	for _, anchor := range []string{
		"add no independent RNG source",
		"`Write` and `Delete` route outbound datagrams and timers through the seeded network policy",
		"`ReplaceNode`, `ReplaceNodeWithState` and `AddNode` schedule a startup drive",
		"Only `SetClockOffset` is pure state",
		"consumes no RNG draws and schedules no events",
	} {
		if !strings.Contains(doc, anchor) {
			t.Errorf("%s does not contain %q — the simulator scheduling contract drifted", simulatorDocPath, anchor)
		}
	}
	if strings.Contains(doc, "None of these consume rng draws or schedule events") {
		t.Errorf("%s still says every scenario mutation is event-free", simulatorDocPath)
	}
}
