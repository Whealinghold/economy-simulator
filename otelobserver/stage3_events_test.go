package otelobserver_test

import (
	"context"
	"testing"

	economysim "github.com/Whealinghold/economy-sim"
)

// TestStage3_HiresAndLabour verifies the hire instruments: a hire counts by the employer's
// role, a labour round adds the wages by region, the households offered and not hired by
// the worker's role, and the positions left unfilled by the employer's role, and the
// escrow is what the hires put in less what the round paid and refunded and what a hire
// refunds at its end.
//
// Requirement: FR-OBS-105
func TestStage3_HiresAndLabour(t *testing.T) {
	h := newHarness(t)
	h.send(created3())
	tick(h, 0,
		economysim.HireFormed{EmployerRole: 1, Escrowed: 100},
		economysim.LabourRound{Region: 2, Paid: 60, Refunded: 10,
			Workers:   []economysim.LabourRow{{Role: 0, Offered: 5, Hired: 3}},
			Employers: []economysim.VacancyRow{{Role: 1, Unfilled: 4}}})
	got := h.collect()
	check(t, got, "hire.formed", 1, "role", "k1")
	check(t, got, "hire.wage", 60, "region", "r2")
	check(t, got, "labour.unmatched", 2, "role", "k0") // 5 offered - 3 hired
	check(t, got, "vacancy.unfilled", 4, "role", "k1", "reason", "unfilled")
	check(t, got, "hire.escrow", 30, "") // 100 in - 60 paid - 10 refunded
	tick(h, 1, economysim.HireEnded{Refunded: 30})
	check(t, h.collect(), "hire.escrow", 0, "")
}

// TestStage3_RentTitlesAndSettlements verifies the tenure instruments: rent paid and the
// units by tier, the posted rent kept as a held gauge over a silent tick, the refusals by
// reason, a title transfer by cause, and the settlement class, where the founding sets the
// class and is not a change.
//
// Requirement: FR-OBS-105
func TestStage3_RentTitlesAndSettlements(t *testing.T) {
	h := newHarness(t)
	h.send(created3())
	tick(h, 0,
		economysim.RentPaid{Resource: 1, Region: 2, Paid: 50, OwnUnits: 3, CommonsUnits: 4, LetUnits: 5, RentAfter: 7,
			NoTitle: 2, RentFunds: 1},
		economysim.TitleTransferred{Resource: 0, Region: 1, Cause: economysim.CauseRemoval},
		economysim.SettlementClassChanged{Region: 1, To: 2, Cause: economysim.CauseFounded})
	got := h.collect()
	check(t, got, "rent.paid", 50, "resource", "s1", "region", "r2")
	check(t, got, "rent.units", 3, "resource", "s1", "region", "r2", "tier", "own")
	check(t, got, "rent.units", 4, "resource", "s1", "region", "r2", "tier", "commons")
	check(t, got, "rent.units", 5, "resource", "s1", "region", "r2", "tier", "let")
	check(t, got, "rent.rate", 7, "resource", "s1", "region", "r2")
	check(t, got, "rent.refusals", 2, "resource", "s1", "region", "r2", "reason", "no_title")
	check(t, got, "rent.refusals", 1, "resource", "s1", "region", "r2", "reason", "rent_funds")
	check(t, got, "title.transfers", 1, "resource", "s0", "region", "r1", "cause", "removal")
	check(t, got, "settlement.class", 2, "region", "r1")
	absent(t, got, "settlement.changes", "region", "r1")

	tick(h, 1, economysim.SettlementClassChanged{Region: 1, From: 2, To: 3, Cause: economysim.CauseGrew})
	tick(h, 2) // a tick with no event: the held gauges are recorded again
	got = h.collect()
	check(t, got, "settlement.class", 3, "region", "r1")
	check(t, got, "settlement.changes", 1, "region", "r1")
	check(t, got, "rent.rate", 7, "resource", "s1", "region", "r2")
}

// TestStage3_RoomLimits verifies that each of the five counts of RoomLimited is its own
// series of economysim.storage.limited, by region, role and room_limit.
//
// Requirement: FR-OBS-105
func TestStage3_RoomLimits(t *testing.T) {
	h := newHarness(t)
	h.send(created3())
	tick(h, 0, economysim.RoomLimited{Region: 1, Role: 0, StartsCut: 1, StartsRefused: 2, BidsCut: 3, BidsRejected: 4,
		ShipmentsRefused: 5})
	got := h.collect()
	for limit, want := range map[string]int64{"start_cut": 1, "start_refused": 2, "bid_cut": 3, "bid_rejected": 4,
		"shipment_refused": 5} {
		check(t, got, "storage.limited", want, "region", "r1", "role", "k0", "room_limit", limit)
	}
}

// TestStage3_CreditAndCoverRounds verifies that the refusals of a round are the requests
// and the offers refused, and that each limit of the round is its own series, for credit
// and for insurance; and that a settled cover counts its payout, its shortfall and what
// was dropped and cut.
//
// Requirement: FR-OBS-105
func TestStage3_CreditAndCoverRounds(t *testing.T) {
	h := newHarness(t)
	h.send(created3())
	tick(h, 0,
		economysim.CreditRound{RequestsRefused: 2, OffersRefused: 1, InArrears: 1, Exposure: 2, TooMany: 3, Overflow: 4},
		economysim.CoverRound{RequestsRefused: 3, OffersRefused: 2, InArrears: 1, Exposure: 2, NoRisk: 3, NoOffer: 4,
			BelowMinimum: 5, Funds: 6, TooMany: 7, Overflow: 8},
		economysim.CoverSettled{Paid: 40, Short: 5, Dropped: 6, Cut: 7})
	got := h.collect()
	check(t, got, "credit.refused", 3, "")
	for limit, want := range map[string]int64{"in_arrears": 1, "exposure": 2, "too_many_claims": 3, "overflow": 4} {
		check(t, got, "credit.limited", want, "credit_limit", limit)
	}
	check(t, got, "insurance.refused", 5, "")
	for limit, want := range map[string]int64{"in_arrears": 1, "exposure": 2, "no_risk": 3, "no_offer": 4,
		"below_minimum": 5, "funds": 6, "too_many": 7, "overflow": 8} {
		check(t, got, "insurance.limited", want, "cover_limit", limit)
	}
	check(t, got, "insurance.payout", 40, "")
	check(t, got, "insurance.shortfall", 5, "")
	check(t, got, "insurance.unpaid", 6, "cover_loss", "dropped")
	check(t, got, "insurance.unpaid", 7, "cover_loss", "cut")
}

// TestStage3_FacilityLimitsAndLosses verifies the capital and risk instruments: the cut
// and voided executions and the refused starts of a facility class, the strikes of a
// route (a shipment with a loss above 0 only) and of a store, the units lost from a store
// and the cargo lost in transit, by line and to an account.
//
// Requirement: FR-OBS-105
func TestStage3_FacilityLimitsAndLosses(t *testing.T) {
	h := newHarness(t)
	h.send(created3())
	tick(h, 0,
		economysim.FacilityLimited{Class: 1, Region: 2, Cut: 3, Voided: 1, Refused: 2},
		economysim.StoreLoss{Class: 0, Stores: 2, Lost: []economysim.Amount{{Commodity: 1, Quantity: 5}}},
		economysim.ShipmentDispatched{Mode: 0, LossBP: 300},
		economysim.ShipmentDispatched{Mode: 1, LossBP: 0},
		economysim.ShipmentArrived{Mode: 0,
			Lines:       []economysim.ArrivedLine{{Commodity: 2, Shipped: 9, Lost: 3}},
			AccountLost: []economysim.Amount{{Commodity: 1, Quantity: 4}}})
	got := h.collect()
	check(t, got, "facility.limited", 3, "facility_class", "road", "region", "r2", "facility_limit", "cut")
	check(t, got, "facility.limited", 1, "facility_class", "road", "region", "r2", "facility_limit", "voided")
	check(t, got, "facility.refused", 2, "facility_class", "road", "region", "r2")
	check(t, got, "risk.strikes", 2, "risk_kind", "store")
	check(t, got, "risk.strikes", 1, "risk_kind", "route") // the shipment with no loss is no strike
	check(t, got, "store.lost", 5, "commodity", "c1", "store_class", "barn")
	check(t, got, "transport.cargo.lost", 3, "commodity", "c2")
	check(t, got, "transport.cargo.lost", 4, "commodity", "c1")
}

// TestStage3_GovernanceAndTreasuryOrders verifies the units cut from a treasury's orders
// by clamp, the refusals of a right by activity, and the orders lowered and raised by a
// control, by side.
//
// Requirement: FR-OBS-105
func TestStage3_GovernanceAndTreasuryOrders(t *testing.T) {
	h := newHarness(t)
	h.send(created3())
	tick(h, 0,
		economysim.TreasuryOrdered{CutCash: 1, CutHold: 2, CutStock: 3},
		economysim.RightRefused{Right: 0, Produce: 1, Sell: 2, Buy: 3, Train: 4},
		economysim.PriceControlled{Control: 0, Bids: 5, Asks: 6})
	got := h.collect()
	for clamp, want := range map[string]int64{"cash": 1, "hold": 2, "stock": 3} {
		check(t, got, "fiscal.order.cut", want, "clamp", clamp)
	}
	for activity, want := range map[string]int64{"produce": 1, "sell": 2, "buy": 3, "train": 4} {
		check(t, got, "right.refusals", want, "right", "craft", "activity", activity)
	}
	check(t, got, "control.clamped", 5, "control", "cap", "side", "bid")
	check(t, got, "control.clamped", 6, "control", "cap", "side", "ask")
}

// TestStage3_SavingAndTechnology verifies the saving requests by project and the bars by
// kind, and the technology instruments: the gain is the last one set by an advance or an
// adjustment, kept over a silent tick, and experience, discoveries and the part cut by
// the cap are counted.
//
// Requirement: FR-OBS-105
func TestStage3_SavingAndTechnology(t *testing.T) {
	h := newHarness(t)
	h.send(created3())
	tick(h, 0,
		economysim.SavingPlanned{Role: 1, Builds: 2, Repairs: 1, NoReturn: 1, Standing: 2, Unreachable: 3, Survival: 4},
		economysim.TechnologyAdvanced{Field: 0, Region: 1, AfterBP: 250, Executions: 9, Discoveries: 2, ClampedBP: 30})
	got := h.collect()
	check(t, got, "saving.requests", 2, "role", "k1", "project", "build")
	check(t, got, "saving.requests", 1, "role", "k1", "project", "repair")
	for bar, want := range map[string]int64{"no_return": 1, "standing": 2, "unreachable": 3, "survival": 4} {
		check(t, got, "saving.barred", want, "role", "k1", "bar", bar)
	}
	check(t, got, "technology.gain", 250, "field", "tillage", "region", "r1")
	check(t, got, "technology.experience", 9, "field", "tillage", "region", "r1")
	check(t, got, "technology.discoveries", 2, "field", "tillage")
	check(t, got, "technology.clamped", 30, "field", "tillage")
	tick(h, 1, economysim.TechnologyAdjusted{Field: 0, Region: 1, AfterBP: 300})
	tick(h, 2)
	check(t, h.collect(), "technology.gain", 300, "field", "tillage", "region", "r1")
}

// TestStage3_SnapshotGaugesOfLevels verifies the gauges a snapshot sets that no event
// sets: the buffer and the idle money of saving, the settlement class and the technology
// gain of a region, each only while its module is in the snapshot's list.
//
// Requirement: FR-OBS-105
func TestStage3_SnapshotGaugesOfLevels(t *testing.T) {
	snap := func(mods ...string) economysim.Snapshot {
		return economysim.Snapshot{Names: stage3Names(), Modules: mods,
			Regions: []economysim.RegionRow{{Region: 1, Class: 2}},
			Tech:    []economysim.TechRow{{Field: 0, Region: 1, GainBP: 400}},
			Roles:   []economysim.RoleRow{{Region: 0, Role: 1, BufferMoney: 8, IdleMoney: 7}}}
	}
	h := newHarness(t)
	h.send(created3()) // the held gauges read the names of the event stream
	h.obs.RecordSnapshot(snap("settlements", "technology", "saving"))
	tick(h, 0) // the held gauges of the levels are sent at TickEnded
	got := h.collect()
	check(t, got, "settlement.class", 2, "region", "r1")
	check(t, got, "technology.gain", 400, "field", "tillage", "region", "r1")
	check(t, got, "saving.buffer", 8, "role", "k1", "region", "r0")
	check(t, got, "saving.idle", 7, "role", "k1", "region", "r0")

	off := newHarness(t)
	off.send(created3())
	off.obs.RecordSnapshot(snap())
	tick(off, 0)
	got = off.collect()
	absent(t, got, "settlement.class", "region", "r1")
	absent(t, got, "technology.gain", "field", "tillage", "region", "r1")
	absent(t, got, "saving.buffer", "role", "k1", "region", "r0")
}

// TestStage3_RestoreSeedsClassAndGain verifies that a restored world starts the
// settlement class and the technology gain at what its snapshot holds, so a region that
// has no event after the restore still reads its level.
//
// Requirement: FR-OBS-105
func TestStage3_RestoreSeedsClassAndGain(t *testing.T) {
	h := newHarness(t)
	h.send(economysim.WorldRestored{Names: stage3Names(), Snapshot: economysim.Snapshot{
		Names: stage3Names(), Modules: []string{"settlements", "technology"},
		Regions: []economysim.RegionRow{{Region: 2, Class: 1}},
		Tech:    []economysim.TechRow{{Field: 0, Region: 2, GainBP: 90}}}})
	tick(h, 0)
	got := h.collect()
	check(t, got, "settlement.class", 1, "region", "r2")
	check(t, got, "technology.gain", 90, "field", "tillage", "region", "r2")
}

// TestEndToEnd_Stage3SettlementsAgreeWithSnapshot verifies, on a real world with the
// settlements module on, run for 10 ticks, that the adapter reads the founding of each
// region from the events a world emits: the class series equals the class of the
// snapshot's region rows, and the founding is not counted as a change.
//
// Requirement: FR-OBS-105
//
// Guard: the unit tests of this file feed hand-built events; only a real world proves
// that a module's events, once on, reach the Stage 3 handlers with names the adapter can
// resolve.
func TestEndToEnd_Stage3SettlementsAgreeWithSnapshot(t *testing.T) {
	if testing.Short() {
		t.Skip("end-to-end test, skipped with -short")
	}
	cfg := miniConfig()
	s := economysim.DefaultSettlements()
	// 20 households a region (two roles of 10): 15 puts every region in the second class.
	s.Classes = []economysim.SettlementClass{{ID: "hamlet", Enter: 0}, {ID: "town", Enter: 15}}
	cfg.Modules.Settlements = &s
	w, h, _ := e2eWith(t, cfg)
	if _, err := w.Run(context.Background(), 10); err != nil {
		t.Fatalf("Run(10) error = %v, want nil", err)
	}
	snap, err := w.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot() error = %v, want nil", err)
	}
	h.obs.RecordSnapshot(snap)
	got := h.collect()
	for _, r := range snap.Regions {
		check(t, got, "settlement.class", int64(r.Class), "region", snap.Names.Regions[r.Region])
		absent(t, got, "settlement.changes", "region", snap.Names.Regions[r.Region])
	}
	if want := int64(1); snap.Regions[0].Class != 1 {
		t.Errorf("Regions[0].Class = %d, want %d: the setup should found both regions in the town class", snap.Regions[0].Class, want)
	}
}
