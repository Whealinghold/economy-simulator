package otelobserver_test

import (
	"testing"

	economysim "github.com/Whealinghold/economy-sim"
)

// stage3Names are the names of the Stage 3 name tables on top of the mini names.
func stage3Names() economysim.Names {
	n := miniNames()
	n.FacilityClasses = []string{"mill", "road"}
	n.StoreClasses = []string{"barn"}
	n.Bodies = []string{"guild"}
	n.Rights = []string{"craft"}
	n.Controls = []string{"cap"}
	n.TechFields = []string{"tillage"}
	return n
}

func created3() economysim.Event { return economysim.WorldCreated{Names: stage3Names()} }

// TestStage3_EndowmentLost verifies that the units a capacity clamp removed are counted
// from EndowmentChanged and from EndowmentAdjusted, by resource and region.
//
// Requirement: FR-OBS-105
func TestStage3_EndowmentLost(t *testing.T) {
	h := newHarness(t)
	h.send(created3())
	tick(h, 0,
		economysim.EndowmentChanged{Resource: 0, Region: 1, Lost: 4},
		economysim.EndowmentAdjusted{Resource: 0, Region: 1, Lost: 3})
	check(t, h.collect(), "endowment.lost", 7, "resource", "s0", "region", "r1")
}

// TestStage3_FacilityCountAndRuins verifies that the facility count follows added and
// built (+1) and ruined (-1), and that a ruin is counted by class and cause, so that
// "capital fell" can be told from "why".
//
// Requirement: FR-OBS-105
func TestStage3_FacilityCountAndRuins(t *testing.T) {
	h := newHarness(t)
	h.send(created3())
	tick(h, 0,
		economysim.FacilityChanged{Class: 0, Region: 1, Kind: economysim.FacilityAdded, Cause: economysim.CauseInitial},
		economysim.FacilityChanged{Class: 0, Region: 1, Kind: economysim.FacilityBuilt, Cause: economysim.CauseRecipe},
		economysim.FacilityChanged{Class: 0, Region: 1, Kind: economysim.FacilityRepaired, Cause: economysim.CauseRecipe},
		economysim.FacilityChanged{Class: 0, Region: 1, Kind: economysim.FacilityRuined, Cause: economysim.CauseDecay})
	got := h.collect()
	check(t, got, "facility.count", 1, "facility_class", "mill", "region", "r1")
	check(t, got, "facility.ruined", 1, "facility_class", "mill", "cause", "decay")
}

// TestStage3_FiscalSplitsMoneyFromKind verifies that a collected tax counts in
// fiscal.collected, a money payout in fiscal.paid, a payout in kind in fiscal.in_kind
// only (units are not money), that fiscal.unapplied is due less applied for money flows
// only, and that fiscal.limited says why by cause.
//
// Requirement: FR-OBS-105
func TestStage3_FiscalSplitsMoneyFromKind(t *testing.T) {
	h := newHarness(t)
	h.send(created3())
	tick(h, 0,
		economysim.FiscalFlowApplied{Flow: "levy", Kind: economysim.KindTax, Commodity: economysim.NoCommodity, Due: 100, Applied: 70, Short: 3},
		economysim.FiscalFlowApplied{Flow: "dole", Kind: economysim.KindPayout, Commodity: economysim.NoCommodity, Due: 50, Applied: 40, Cut: 2, Headroom: 1},
		economysim.FiscalFlowApplied{Flow: "grain", Kind: economysim.KindPayout, Commodity: 1, Due: 9, Applied: 6})
	got := h.collect()
	check(t, got, "fiscal.collected", 70, "reason", "levy")
	check(t, got, "fiscal.paid", 40, "reason", "dole")
	check(t, got, "fiscal.in_kind", 6, "reason", "grain", "commodity", "c1")
	check(t, got, "fiscal.unapplied", 30, "reason", "levy")
	check(t, got, "fiscal.unapplied", 10, "reason", "dole")
	if _, ok := got.get("fiscal.unapplied", "reason", "grain"); ok {
		t.Errorf("fiscal.unapplied has a series for a payout in kind, want none: units are not money")
	}
	check(t, got, "fiscal.limited", 3, "reason", "levy", "fiscal_limit", "short")
	check(t, got, "fiscal.limited", 2, "reason", "dole", "fiscal_limit", "cut")
	check(t, got, "fiscal.limited", 1, "reason", "dole", "fiscal_limit", "headroom")
}

// TestStage3_CreditLevelAndOrigins verifies that credit.outstanding rises with a loan
// formed and falls with the principal paid and lost, that a loss is counted by cause,
// and that a claim of origin payout touches only the insurance claims.
//
// Requirement: FR-OBS-105
func TestStage3_CreditLevelAndOrigins(t *testing.T) {
	h := newHarness(t)
	h.send(created3())
	tick(h, 0,
		economysim.LoanFormed{Principal: 100, Interest: 10},
		economysim.CreditSettled{PrincipalPaid: 30, InterestPaid: 3, Defaulted: 1},
		economysim.LoanEnded{Origin: economysim.OriginLoan, Cause: "written_off", LostPrincipal: 20, LostInterest: 2},
		economysim.LoanEnded{Origin: economysim.OriginPayout, Principal: 40, Cause: "written_off", LostPrincipal: 40})
	got := h.collect()
	check(t, got, "credit.formed", 1, "")
	check(t, got, "credit.principal", 100, "")
	check(t, got, "credit.outstanding", 50, "") // 100 - 30 paid - 20 lost
	check(t, got, "credit.interest", 3, "")
	check(t, got, "credit.defaults", 1, "")
	check(t, got, "credit.lost", 22, "cause", "written_off")
	check(t, got, "insurance.claims", -40, "")
}

// TestStage3_InsuranceLiability verifies that the liability of a route cover is its
// largest payout from its formation to its end, that the end of a cover the adapter
// never saw formed takes nothing off, and that a payout claim formed by an end adds to
// the claims.
//
// Requirement: FR-OBS-105
func TestStage3_InsuranceLiability(t *testing.T) {
	h := newHarness(t)
	h.send(created3())
	tick(h, 0,
		economysim.CoverFormed{Policy: 7, Kind: economysim.CoverRoute, MaxPayout: 500, Premium: 20},
		economysim.CoverFormed{Policy: 8, Kind: economysim.CoverStore, MaxPayout: 900, Premium: 10})
	got := h.collect()
	check(t, got, "insurance.liability", 500, "")
	check(t, got, "insurance.premium", 30, "")
	check(t, got, "insurance.policies", 1, "cover_kind", "route")
	check(t, got, "insurance.policies", 1, "cover_kind", "store")
	tick(h, 1,
		economysim.CoverEnded{Policy: 7, Kind: economysim.CoverRoute, Short: 60},
		economysim.CoverEnded{Policy: 99, Kind: economysim.CoverRoute})
	got = h.collect()
	check(t, got, "insurance.liability", 0, "")
	check(t, got, "insurance.claims", 60, "")
}

// TestStage3_PolicyActorNamedByID verifies that a policy actor is named by its decimal
// ID, because the names table carries no actor names, and that the entry outcomes are
// counted by closed set.
//
// Requirement: FR-OBS-105
func TestStage3_PolicyActorNamedByID(t *testing.T) {
	h := newHarness(t)
	h.send(created3())
	tick(h, 0, economysim.PolicyDecided{Actor: 2, Entries: 5, Applied: 3, Unchanged: 2, Clamped: 1, InBand: 4})
	got := h.collect()
	check(t, got, "policy.decisions", 1, "actor", "2")
	check(t, got, "policy.entries", 3, "actor", "2", "entry_outcome", "applied")
	check(t, got, "policy.cut", 1, "actor", "2", "policy_cut", "clamped")
	check(t, got, "policy.held", 4, "actor", "2", "policy_hold", "in_band")
}

// TestStage3_TrainingGaugesLatchAndDrain verifies that the training gauges are absent for
// a role that never trained, appear from the first snapshot that shows training, and read
// 0 once the queue is drained instead of keeping their last value.
//
// Requirement: FR-OBS-105
func TestStage3_TrainingGaugesLatchAndDrain(t *testing.T) {
	h := newHarness(t)
	n := stage3Names()
	snap := func(queue, places, held int64) economysim.Snapshot {
		return economysim.Snapshot{Names: n, Roles: []economysim.RoleRow{
			{Region: 1, Role: 0, Queue: queue, Places: places, Held: held},
			{Region: 1, Role: 1}}}
	}
	h.obs.RecordSnapshot(snap(0, 0, 0))
	if _, ok := h.collect().get("training.queue", "role", "k0", "region", "r1"); ok {
		t.Fatalf("training.queue recorded for a role that never trained, want absent")
	}
	h.obs.RecordSnapshot(snap(4, 0, 1))
	got := h.collect()
	check(t, got, "training.queue", 4, "role", "k0", "region", "r1")
	check(t, got, "training.places", 0, "role", "k0", "region", "r1")
	check(t, got, "training.held", 1, "role", "k0", "region", "r1")
	h.obs.RecordSnapshot(snap(0, 0, 0))
	check(t, h.collect(), "training.queue", 0, "role", "k0", "region", "r1")
	if _, ok := h.collect().get("training.queue", "role", "k1", "region", "r1"); ok {
		t.Errorf("training.queue recorded for the role with no training, want absent")
	}
}

// TestStage3_SnapshotGauges verifies the gauges read from a snapshot: the arrears of
// overdue loans only (0 for a region with none), the stores, the facilities, the body
// queue, and the room in use by dimension.
//
// Requirement: FR-OBS-105
func TestStage3_SnapshotGauges(t *testing.T) {
	h := newHarness(t)
	h.obs.RecordSnapshot(economysim.Snapshot{
		Names: stage3Names(), Modules: []string{"credit", "saving"},
		Claims: []economysim.ClaimRow{
			{Origin: economysim.OriginLoan, Region: 1, PrincipalOwed: 70, InterestOwed: 5, Overdue: 3},
			{Origin: economysim.OriginLoan, Region: 1, PrincipalOwed: 900, Overdue: -1},
			{Origin: economysim.OriginPayout, Region: 1, PrincipalOwed: 800, Overdue: 3}},
		Stores:     []economysim.StoreRow{{Region: 2, Class: 0, Stores: 6}},
		Facilities: []economysim.FacilityRow{{Region: 0, Class: 1, Pending: 2, ConditionBP: 12_000}},
		Bodies:     []economysim.BodyRow{{Region: 0, Body: 0, Members: 3, Eligible: 10}},
		Roles: []economysim.RoleRow{{Region: 0, Role: 1, RoomMass: 200, LoadMass: 50, RoomBulk: 0,
			GoalMoney: 9, BufferMoney: 8, IdleMoney: 7}},
	})
	got := h.collect()
	check(t, got, "credit.arrears", 75, "region", "r1")
	check(t, got, "credit.arrears", 0, "region", "r0")
	check(t, got, "store.count", 6, "region", "r2", "store_class", "barn")
	check(t, got, "facility.pending", 2, "facility_class", "road", "region", "r0")
	check(t, got, "facility.condition", 12_000, "facility_class", "road", "region", "r0")
	check(t, got, "body.members", 3, "body", "guild", "region", "r0")
	check(t, got, "body.waiting", 7, "body", "guild", "region", "r0")
	check(t, got, "room.fill", 2_500, "region", "r0", "role", "k1", "dimension", "mass")
	if _, ok := got.get("room.fill", "region", "r0", "role", "k1", "dimension", "bulk"); ok {
		t.Errorf("room.fill has a bulk series for a role with no bulk room, want absent")
	}
	check(t, got, "saving.goal", 9, "role", "k1", "region", "r0")
}

// TestStage3_RestoreSeedsLevels verifies that a world restored with facilities, claims
// and hires in flight starts the levels at what the snapshot holds, so that the end of
// each of them takes the level to 0 and not below.
//
// Requirement: FR-OBS-105
func TestStage3_RestoreSeedsLevels(t *testing.T) {
	h := newHarness(t)
	h.send(economysim.WorldRestored{Names: stage3Names(), Snapshot: economysim.Snapshot{
		Names:      stage3Names(),
		Facilities: []economysim.FacilityRow{{Region: 1, Class: 0, Facilities: 3}},
		Claims: []economysim.ClaimRow{
			{Origin: economysim.OriginLoan, PrincipalOwed: 80},
			{Origin: economysim.OriginPayout, PrincipalOwed: 25}},
		Hires: []economysim.HireRow{{Held: 12}},
	}})
	tick(h, 0,
		economysim.FacilityChanged{Class: 0, Region: 1, Kind: economysim.FacilityRuined, Cause: economysim.CauseUse},
		economysim.LoanEnded{Origin: economysim.OriginLoan, Cause: "written_off", LostPrincipal: 80},
		economysim.LoanEnded{Origin: economysim.OriginPayout, Principal: 25},
		economysim.HireEnded{Refunded: 12})
	got := h.collect()
	check(t, got, "facility.count", 2, "facility_class", "mill", "region", "r1")
	check(t, got, "credit.outstanding", 0, "")
	check(t, got, "insurance.claims", 0, "")
	check(t, got, "hire.escrow", 0, "")
}
