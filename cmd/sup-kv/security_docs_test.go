package main_test

import (
	"os"
	"strings"
	"testing"
)

const securityDocPath = "../../SECURITY.md"

// TestSecurityDocTrustModel keeps the security policy's summary aligned with
// the scoped data-path trust model and the separate metrics mTLS client
// authentication surface.
func TestSecurityDocTrustModel(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(securityDocPath)
	if err != nil {
		t.Fatalf("read %s: %v", securityDocPath, err)
	}
	doc := strings.Join(strings.Fields(string(raw)), " ")
	for _, anchor := range []string{
		"On the replication and gRPC data paths",
		"no replication peer or gRPC client identity is verified",
		"requires and verifies a client certificate issued under the configured CA",
		"the only TLS surface the binary has",
	} {
		if !strings.Contains(doc, anchor) {
			t.Errorf("%s does not contain %q — the scoped trust model or metrics client authentication disclosure drifted", securityDocPath, anchor)
		}
	}
	if strings.Contains(doc, "no client or peer identity is verified anywhere in the binary") {
		t.Errorf("%s still claims no identity is verified anywhere, contradicting metrics mTLS client authentication", securityDocPath)
	}
}
