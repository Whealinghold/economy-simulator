package otelobserver

import (
	economysim "github.com/Whealinghold/economy-sim"
)

// The handlers of the events of the Stage 3 modules. Each feeds the instruments that
// doc/rules/observability-and-logging.md 5.3.1 names for it, and nothing else. A
// handler holds no state of its own except routeCover (observeInsurance).

// cause is the place of a cause in the closed set of economysim.cause, or -1.
func cause(c economysim.Cause) int32 { return closedIndex(keyCause, string(c)) }

// observeStage3 gives e to the Stage 3 groups in turn and reports whether one handled it.
func (o *Observer) observeStage3(e economysim.Event) bool {
	return o.observeCredit(e) || o.observeInsurance(e) || o.observeEmployment(e) || o.observeTenure(e) ||
		o.observeCapital(e) || o.observeFiscal(e) || o.observeGovernance(e) || o.observeProgress(e)
}

// observeCredit handles the events of loans.
func (o *Observer) observeCredit(e economysim.Event) bool {
	switch ev := e.(type) {
	case economysim.LoanFormed:
		if ev.Principal > 0 { // a loan lends at least 1; a zero event is no loan
			o.count(m0(iCreditFormed), 1)
		}
		o.count(m0(iCreditPrincipal), int64(ev.Principal))
		o.count(m0(iCreditOutstanding), int64(ev.Principal))
	case economysim.CreditSettled:
		o.count(m0(iCreditInterest), int64(ev.InterestPaid))
		o.count(m0(iCreditOutstanding), satSub(0, int64(ev.PrincipalPaid)))
		o.count(m0(iCreditDefaults), ev.Defaulted)
	case economysim.LoanEnded:
		o.loanEnded(ev)
	case economysim.CreditRound:
		o.count(m0(iCreditRefused), satAdd(ev.RequestsRefused, ev.OffersRefused))
		o.counts(m1(iCreditLimited, 0), 0, ev.InArrears, ev.Exposure, ev.TooMany, ev.Overflow)
	default:
		return false
	}
	return true
}

// loanEnded feeds the credit instruments from a claim of origin loan and the insurance
// claims from a claim of origin payout (the two are never added, 5.3.1).
func (o *Observer) loanEnded(ev economysim.LoanEnded) {
	if ev.Origin == economysim.OriginPayout {
		o.count(m0(iInsuranceClaims), satSub(0, int64(ev.Principal)))
		return
	}
	o.count(m0(iCreditInterest), int64(ev.PaidInterest))
	o.count(m0(iCreditOutstanding), satSub(0, satAdd(int64(ev.PaidPrincipal), int64(ev.LostPrincipal))))
	o.count(m1(iCreditLost, cause(ev.Cause)), satAdd(int64(ev.LostPrincipal), int64(ev.LostInterest)))
}

// observeInsurance handles the events of cover policies. The largest payout of a route
// cover is not in the event that ends it, so the adapter keeps it by policy from the
// event that formed it: bounded by the policies in force.
func (o *Observer) observeInsurance(e economysim.Event) bool {
	switch ev := e.(type) {
	case economysim.CoverFormed:
		o.count(m1(iInsurancePolicies, closedIndex(keyCoverKind, string(ev.Kind))), 1)
		o.count(m0(iInsurancePremium), int64(ev.Premium))
		if ev.Kind == economysim.CoverRoute {
			o.routeCover[ev.Policy] = int64(ev.MaxPayout)
			o.count(m0(iInsuranceLiability), int64(ev.MaxPayout))
		}
	case economysim.CoverEnded:
		if max, ok := o.routeCover[ev.Policy]; ok {
			delete(o.routeCover, ev.Policy)
			o.count(m0(iInsuranceLiability), satSub(0, max))
		}
		o.count(m0(iInsuranceClaims), int64(ev.Short))
	case economysim.CoverRound:
		o.count(m0(iInsuranceRefused), satAdd(ev.RequestsRefused, ev.OffersRefused))
		o.counts(m1(iInsuranceLimited, 0), 0, ev.InArrears, ev.Exposure, ev.NoRisk, ev.NoOffer, ev.BelowMinimum,
			ev.Funds, ev.TooMany, ev.Overflow)
	case economysim.CoverSettled:
		o.count(m0(iInsurancePayout), int64(ev.Paid))
		o.count(m0(iInsuranceShortfall), int64(ev.Short))
		o.counts(m1(iInsuranceUnpaid, 0), 0, int64(ev.Dropped), int64(ev.Cut))
	default:
		return false
	}
	return true
}

// observeEmployment handles the events of hires.
func (o *Observer) observeEmployment(e economysim.Event) bool {
	switch ev := e.(type) {
	case economysim.HireFormed:
		o.count(m1(iHireFormed, ix(ev.EmployerRole)), 1)
		o.count(m0(iHireEscrow), int64(ev.Escrowed))
	case economysim.HireEnded:
		o.count(m0(iHireEscrow), satSub(0, int64(ev.Refunded)))
	case economysim.LabourRound:
		o.labourRound(ev)
	default:
		return false
	}
	return true
}

// labourRound feeds the labour instruments. The formation refusals of the event are not split by
// the employer's role, so they cannot be attributed to a role: economysim.vacancy.unfilled counts
// the positions left unfilled, by employer role, under the reason "unfilled".
func (o *Observer) labourRound(ev economysim.LabourRound) {
	o.count(m1(iHireWage, ix(ev.Region)), int64(ev.Paid))
	o.count(m0(iHireEscrow), satSub(0, satAdd(int64(ev.Paid), int64(ev.Refunded))))
	for _, w := range ev.Workers {
		o.count(m1(iLabourUnmatched, ix(w.Role)), satSub(w.Offered, w.Hired))
	}
	for _, v := range ev.Employers {
		o.count(m2(iVacancyUnfilled, ix(v.Role), o.reason("unfilled")), v.Unfilled)
	}
}

// observeTenure handles the events of endowments' titles, settlements and storage.
func (o *Observer) observeTenure(e economysim.Event) bool {
	switch ev := e.(type) {
	case economysim.RentPaid:
		res, reg := ix(ev.Resource), ix(ev.Region)
		o.count(m2(iRentPaid, res, reg), int64(ev.Paid))
		o.counts(m3(iRentUnits, res, reg, 0), 2, ev.OwnUnits, ev.CommonsUnits, ev.LetUnits)
		o.set(m2(iRentRate, res, reg), int64(ev.RentAfter))
		o.count(m3(iRentRefusals, res, reg, o.reason("no_title")), ev.NoTitle)
		o.count(m3(iRentRefusals, res, reg, o.reason("rent_funds")), ev.RentFunds)
	case economysim.TitleTransferred:
		o.count(m3(iTitleTransfers, ix(ev.Resource), ix(ev.Region), cause(ev.Cause)), 1)
	case economysim.SettlementClassChanged:
		o.set(m1(iSettlementClass, ix(ev.Region)), int64(ev.To))
		if ev.Cause != economysim.CauseFounded {
			o.count(m1(iSettlementChanges, ix(ev.Region)), 1)
		}
	case economysim.RoomLimited:
		o.counts(m3(iStorageLimited, ix(ev.Region), ix(ev.Role), 0), 2, ev.StartsCut, ev.StartsRefused, ev.BidsCut,
			ev.BidsRejected, ev.ShipmentsRefused)
	default:
		return false
	}
	return true
}

// observeCapital handles the events of facilities and of risk.
func (o *Observer) observeCapital(e economysim.Event) bool {
	switch ev := e.(type) {
	case economysim.FacilityChanged:
		class, reg := ix(ev.Class), ix(ev.Region)
		switch ev.Kind {
		case economysim.FacilityAdded, economysim.FacilityBuilt:
			o.count(m2(iFacilityCount, class, reg), 1)
		case economysim.FacilityRuined:
			o.count(m2(iFacilityCount, class, reg), -1)
			o.count(m2(iFacilityRuined, class, cause(ev.Cause)), 1)
		}
	case economysim.FacilityLimited:
		class, reg := ix(ev.Class), ix(ev.Region)
		o.counts(m3(iFacilityLimited, class, reg, 0), 2, ev.Cut, ev.Voided)
		o.count(m2(iFacilityRefused, class, reg), ev.Refused)
	case economysim.StoreLoss:
		o.count(m1(iRiskStrikes, 1), ev.Stores)
		for _, a := range ev.Lost {
			o.count(m2(iStoreLost, ix(a.Commodity), ix(ev.Class)), int64(a.Quantity))
		}
	default:
		return false
	}
	return true
}

// observeFiscal handles the events of the treasuries.
func (o *Observer) observeFiscal(e economysim.Event) bool {
	switch ev := e.(type) {
	case economysim.FiscalFlowApplied:
		o.fiscalFlow(ev)
	case economysim.TreasuryOrdered:
		o.counts(m1(iFiscalOrderCut, 0), 0, ev.CutCash, ev.CutHold, ev.CutStock)
	default:
		return false
	}
	return true
}

// fiscalFlow feeds the five fiscal instruments from one flow of a region and a tick.
// A payout in kind moves units, not money, so it is in in_kind and in no money
// instrument.
func (o *Observer) fiscalFlow(ev economysim.FiscalFlowApplied) {
	flow := o.reason(ev.Flow)
	inKind := ev.Commodity != economysim.NoCommodity
	switch {
	case ev.Kind == economysim.KindPayout && inKind:
		o.count(m2(iFiscalInKind, flow, ix(ev.Commodity)), int64(ev.Applied))
	case ev.Kind == economysim.KindPayout:
		o.count(m1(iFiscalPaid, flow), int64(ev.Applied))
	default:
		o.count(m1(iFiscalCollected, flow), int64(ev.Applied))
	}
	if !inKind {
		o.count(m1(iFiscalUnapplied, flow), satSub(int64(ev.Due), int64(ev.Applied)))
	}
	o.counts(m2(iFiscalLimited, flow, 0), 1, ev.Short, ev.Headroom, ev.Cut)
}

// observeGovernance handles the events of bodies, rights and controls.
func (o *Observer) observeGovernance(e economysim.Event) bool {
	switch ev := e.(type) {
	case economysim.RightRefused:
		o.counts(m2(iRightRefusals, ix(ev.Right), 0), 1, ev.Produce, ev.Sell, ev.Buy, ev.Train)
	case economysim.PriceControlled:
		o.counts(m2(iControlClamped, ix(ev.Control), 0), 1, ev.Bids, ev.Asks)
	case economysim.PolicyDecided:
		a := ix(ev.Actor)
		o.count(m1(iPolicyDecisions, a), 1)
		o.counts(m2(iPolicyEntries, a, 0), 1, ev.Applied, ev.Unchanged, ev.NotHeld, ev.Duplicate, ev.NoClose)
		o.counts(m2(iPolicyCut, a, 0), 1, ev.Clamped, ev.Stepped)
		o.counts(m2(iPolicyHeld, a, 0), 1, ev.InBand, ev.NoReading)
	default:
		return false
	}
	return true
}

// observeProgress handles the events of saving and of technology.
func (o *Observer) observeProgress(e economysim.Event) bool {
	switch ev := e.(type) {
	case economysim.SavingPlanned:
		o.counts(m2(iSavingRequests, ix(ev.Role), 0), 1, ev.Builds, ev.Repairs)
		o.counts(m2(iSavingBarred, ix(ev.Role), 0), 1, ev.NoReturn, ev.Standing, ev.Unreachable, ev.Survival)
	case economysim.TechnologyAdvanced:
		f, reg := ix(ev.Field), ix(ev.Region)
		o.set(m2(iTechnologyGain, f, reg), ev.AfterBP)
		o.count(m2(iTechnologyExperience, f, reg), ev.Executions)
		o.count(m1(iTechnologyDiscoveries, f), ev.Discoveries)
		o.count(m1(iTechnologyClamped, f), ev.ClampedBP)
	case economysim.TechnologyAdjusted:
		o.set(m2(iTechnologyGain, ix(ev.Field), ix(ev.Region)), ev.AfterBP)
	default:
		return false
	}
	return true
}
