package economysim

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoChargeableSize_Guard verifies that no non-test file of the storage module reads
// BulkFactor or the chargeable size: whether a load fits is decided by the (weight,
// volume) pair alone.
//
// Requirement: FR-STO-029
//
// Guard: a text search is the only check that the module never falls back to a single
// chargeable size; a change that did would pass every test that uses a pair that also
// happens to fit by the chargeable size.
func TestNoChargeableSize_Guard(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("storage*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("Glob(storage*.go) = %v, %v, want the storage files", files, err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("ReadFile(%s): %v", f, err)
		}
		low := strings.ToLower(string(src))
		for _, word := range []string{"bulkfactor", "chargeable"} {
			if strings.Contains(low, word) {
				t.Errorf("%s contains %q, want storage to decide fit by the pair only", f, word)
			}
		}
	}
}
