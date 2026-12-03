package economysim

import "testing"

// TestFiscal_PoolTaxAfterRelief verifies that the fiscal tax position P1.7b, where a tax
// on a pool is collected, runs after the estates relief of P1.6 and before the entry
// step of P7.1 in the position list that the position golden pins.
//
// Requirement: FR-FIS-026
//
// Guard: a pool tax collected before the relief would tax a balance the relief is about
// to change; the order lives only in positionList, so moving the entry would otherwise
// pass every tax test that has no relief.
func TestFiscal_PoolTaxAfterRelief(t *testing.T) {
	t.Parallel()
	idx := map[string]int{}
	for i, p := range positionList {
		idx[p.id] = i
	}
	relief, tax, entry := idx["P1.6"], idx["P1.7b"], idx["P7.1"]
	if !(relief < tax && tax < entry) {
		t.Errorf("positions P1.6, P1.7b, P7.1 at %d, %d, %d, want strictly increasing", relief, tax, entry)
	}
}
