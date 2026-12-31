package bundle

import (
	"strings"
	"testing"
)

func TestSnapshotMatchesSource(t *testing.T) {
	drift, err := SnapshotDrift("../..")
	if err != nil {
		// Outside a checkout (for example a module zip) there is nothing to compare.
		t.Skipf("source tree unavailable: %v", err)
	}
	if len(drift) > 0 {
		t.Fatalf("embedded copy-in snapshot is stale; run `go generate ./internal/bundle`:\n%s", strings.Join(drift, "\n"))
	}
}
