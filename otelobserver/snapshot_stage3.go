package otelobserver

import (
	"slices"

	economysim "github.com/Whealinghold/economy-sim"
)

// recordStage3 records the instruments of the Stage 3 modules that are read from a
// snapshot (spec-observability.md 6.2.2): the stores, the facilities, the bodies, the
// overdue claims, the training queue, the room in use and the saving of each role,
// and the level of the settlement and technology gauges.
func (o *Observer) recordStage3(n snapNames, s economysim.Snapshot) {
	m := func(name string) bool { return slices.Contains(s.Modules, name) }
	sn := struct{ storeClass, facilityClass, body []string }{s.Names.StoreClasses, s.Names.FacilityClasses, s.Names.Bodies}
	for _, r := range s.Stores {
		o.gauge(iStoreCount, r.Stores, at(keyRegion, n.region, int(r.Region)), at(keyStoreClass, sn.storeClass, int(r.Class)))
	}
	for _, f := range s.Facilities {
		kv := o.pair(keyFacilityClass, sn.facilityClass, int(f.Class), n.region, int(f.Region))
		o.gauge(iFacilityPending, f.Pending, kv...)
		o.gauge(iFacilityCondition, f.ConditionBP, kv...)
	}
	for _, b := range s.Bodies {
		kv := o.pair(keyBody, sn.body, int(b.Body), n.region, int(b.Region))
		o.gauge(iBodyMembers, b.Members, kv...)
		o.gauge(iBodyWaiting, max(b.Eligible-b.Members, 0), kv...)
	}
	if m("credit") {
		o.recordArrears(n, s.Claims)
	}
	for _, r := range s.Roles {
		o.recordRoleStage3(n, r, m("saving"))
	}
	for _, r := range s.Regions {
		if m("settlements") {
			o.set(m1(iSettlementClass, ix(r.Region)), int64(r.Class))
		}
	}
	if m("technology") {
		for _, t := range s.Tech {
			o.set(m2(iTechnologyGain, ix(t.Field), ix(t.Region)), t.GainBP)
		}
	}
}

// recordArrears records, for every region, the money owed on overdue claims of origin
// loan: 0 for a region with none, so that a cleared arrears does not keep its last value.
func (o *Observer) recordArrears(n snapNames, claims []economysim.ClaimRow) {
	owed := make([]int64, len(n.region))
	for _, c := range claims {
		if r := int(c.Region); c.Origin == economysim.OriginLoan && c.Overdue >= 0 && r >= 0 && r < len(owed) {
			owed[r] = satAdd(owed[r], satAdd(int64(c.PrincipalOwed), int64(c.InterestOwed)))
		}
	}
	for r, v := range owed {
		o.gauge(iCreditArrears, v, at(keyRegion, n.region, r))
	}
}

// recordRoleStage3 records the gauges of one role row: the training queue, the room in
// use and the saving. The training gauges are recorded for a (region, role) cell from the
// first snapshot that shows training in it, and 0 once it is drained, so that a cleared
// queue does not keep its last value; a role with no training is never recorded.
func (o *Observer) recordRoleStage3(n snapNames, r economysim.RoleRow, saving bool) {
	kv := o.pair(keyRole, n.role, int(r.Role), n.region, int(r.Region))
	cell := [2]int{int(r.Region), int(r.Role)}
	if r.Places != 0 || r.PlacesTaken != 0 || r.Queue != 0 || r.Trainers != 0 || r.Held != 0 {
		o.trained[cell] = true
	}
	if o.trained[cell] {
		o.gauge(iTrainingQueue, r.Queue, kv...)
		o.gauge(iTrainingPlaces, r.Places, kv...)
		o.gauge(iTrainingHeld, r.Held, kv...)
	}
	if r.RoomMass > 0 {
		o.gauge(iRoomFill, ratioBP(r.LoadMass, r.RoomMass), at(keyRegion, n.region, int(r.Region)), at(keyRole, n.role, int(r.Role)), at(keyDimension, closed[keyDimension], 0))
	}
	if r.RoomBulk > 0 {
		o.gauge(iRoomFill, ratioBP(r.LoadBulk, r.RoomBulk), at(keyRegion, n.region, int(r.Region)), at(keyRole, n.role, int(r.Role)), at(keyDimension, closed[keyDimension], 1))
	}
	if saving {
		o.gauge(iSavingGoal, int64(r.GoalMoney), kv...)
		o.gauge(iSavingBuffer, int64(r.BufferMoney), kv...)
		o.gauge(iSavingIdle, int64(r.IdleMoney), kv...)
	}
}

// seedStage3 sets the levels of the Stage 3 modules from the snapshot at the restored
// boundary (spec-observability.md 6.4.2): the facilities standing, the principal of the
// loans and of the payout claims owed, the escrow of the hires and the gains. The
// largest payout of the route covers in force is not in the snapshot, so the liability
// of a cover formed before the restore is not seeded: its end takes nothing off.
func (o *Observer) seedStage3(s economysim.Snapshot) {
	for _, f := range s.Facilities {
		o.count(m2(iFacilityCount, ix(f.Class), ix(f.Region)), f.Facilities)
	}
	for _, c := range s.Claims {
		if c.Origin == economysim.OriginPayout {
			o.count(m0(iInsuranceClaims), int64(c.PrincipalOwed))
		} else {
			o.count(m0(iCreditOutstanding), int64(c.PrincipalOwed))
		}
	}
	for _, h := range s.Hires {
		o.count(m0(iHireEscrow), int64(h.Held))
	}
	for _, t := range s.Tech {
		o.set(m2(iTechnologyGain, ix(t.Field), ix(t.Region)), t.GainBP)
	}
	for _, r := range s.Regions {
		if slices.Contains(s.Modules, "settlements") {
			o.set(m1(iSettlementClass, ix(r.Region)), int64(r.Class))
		}
	}
}
