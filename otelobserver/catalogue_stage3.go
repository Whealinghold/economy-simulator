package otelobserver

// The instruments of the Stage 3 modules, appended after the earlier ones in the
// order of the tables of spec-observability.md 6.2 (spec-observability.md FR-OBS-105,
// N-556). The index of an instrument is its constant.
const (
	iEndowmentLost = nBase + iota
	iStorageLimited
	iHireFormed
	iHireWage
	iLabourUnmatched
	iVacancyUnfilled
	iHireEscrow
	iSettlementClass
	iSettlementChanges
	iRentPaid
	iRentUnits
	iRentRate
	iRentRefusals
	iTitleTransfers
	iCreditFormed
	iCreditPrincipal
	iCreditInterest
	iCreditOutstanding
	iCreditDefaults
	iCreditLost
	iCreditRefused
	iCreditLimited
	iFacilityCount
	iFacilityLimited
	iFacilityRefused
	iFacilityRuined
	iRiskStrikes
	iTransportCargoLost
	iStoreLost
	iFiscalCollected
	iFiscalPaid
	iFiscalInKind
	iFiscalUnapplied
	iFiscalLimited
	iFiscalOrderCut
	iRightRefusals
	iControlClamped
	iSavingRequests
	iSavingBarred
	iTechnologyGain
	iTechnologyExperience
	iTechnologyDiscoveries
	iTechnologyClamped
	iPolicyDecisions
	iPolicyEntries
	iPolicyCut
	iPolicyHeld
	iInsurancePolicies
	iInsurancePremium
	iInsurancePayout
	iInsuranceShortfall
	iInsuranceUnpaid
	iInsuranceLiability
	iInsuranceClaims
	iInsuranceRefused
	iInsuranceLimited
	iStoreCount
	iRoomFill
	iTrainingQueue
	iTrainingPlaces
	iTrainingHeld
	iCreditArrears
	iFacilityPending
	iFacilityCondition
	iBodyMembers
	iBodyWaiting
	iSavingGoal
	iSavingBuffer
	iSavingIdle
	nInstruments
)

// stage3 holds the rows of the Stage 3 instruments, indexed from nBase.
var stage3 = [nInstruments - nBase]spec{
	iEndowmentLost - nBase:         {name: "economysim.endowment.lost", kind: kCounter, unit: "{unit}", desc: "Units a capacity clamp removed from an endowment.", attrs: []string{keyResource, keyRegion}},
	iStorageLimited - nBase:        {name: "economysim.storage.limited", kind: kCounter, unit: "{case}", desc: "Cases in which the room of a store cut or refused a start, a bid or a shipment.", attrs: []string{keyRegion, keyRole, keyRoomLimit}},
	iHireFormed - nBase:            {name: "economysim.hire.formed", kind: kCounter, unit: "{hire}", desc: "Hires formed, by the employer's role.", attrs: []string{keyRole}},
	iHireWage - nBase:              {name: "economysim.hire.wage", kind: kCounter, unit: "{minor_unit}", desc: "Wages released to workers, by region.", attrs: []string{keyRegion}},
	iLabourUnmatched - nBase:       {name: "economysim.labour.unmatched", kind: kCounter, unit: "{household}", desc: "Households offered for work and not hired, by the worker's role.", attrs: []string{keyRole}},
	iVacancyUnfilled - nBase:       {name: "economysim.vacancy.unfilled", kind: kCounter, unit: "{position}", desc: "Positions left unfilled and formations refused, by employer role and reason.", attrs: []string{keyRole, keyReason}},
	iHireEscrow - nBase:            {name: "economysim.hire.escrow", kind: kUpDown, unit: "{minor_unit}", desc: "Money held in escrow for hires in progress.", attrs: []string{}},
	iSettlementClass - nBase:       {name: "economysim.settlement.class", kind: kGauge, unit: "{class}", desc: "Settlement class of a region after the last change.", attrs: []string{keyRegion}},
	iSettlementChanges - nBase:     {name: "economysim.settlement.changes", kind: kCounter, unit: "{change}", desc: "Changes of the settlement class of a region, except its founding.", attrs: []string{keyRegion}},
	iRentPaid - nBase:              {name: "economysim.rent.paid", kind: kCounter, unit: "{minor_unit}", desc: "Rent paid for units of an endowment.", attrs: []string{keyResource, keyRegion}},
	iRentUnits - nBase:             {name: "economysim.rent.units", kind: kCounter, unit: "{unit}", desc: "Units of an endowment drawn, by tier.", attrs: []string{keyResource, keyRegion, keyTier}},
	iRentRate - nBase:              {name: "economysim.rent.rate", kind: kGauge, unit: "{minor_unit}", desc: "Posted rent of an endowment after the last step.", attrs: []string{keyResource, keyRegion}},
	iRentRefusals - nBase:          {name: "economysim.rent.refusals", kind: kCounter, unit: "{request}", desc: "Requests refused for want of a title or of rent funds.", attrs: []string{keyResource, keyRegion, keyReason}},
	iTitleTransfers - nBase:        {name: "economysim.title.transfers", kind: kCounter, unit: "{transfer}", desc: "Titles of an endowment that changed hands, by cause.", attrs: []string{keyResource, keyRegion, keyCause}},
	iCreditFormed - nBase:          {name: "economysim.credit.formed", kind: kCounter, unit: "{claim}", desc: "Loans formed.", attrs: []string{}},
	iCreditPrincipal - nBase:       {name: "economysim.credit.principal", kind: kCounter, unit: "{minor_unit}", desc: "Principal lent.", attrs: []string{}},
	iCreditInterest - nBase:        {name: "economysim.credit.interest", kind: kCounter, unit: "{minor_unit}", desc: "Interest paid on loans.", attrs: []string{}},
	iCreditOutstanding - nBase:     {name: "economysim.credit.outstanding", kind: kUpDown, unit: "{minor_unit}", desc: "Principal of loans not yet repaid or lost.", attrs: []string{}},
	iCreditDefaults - nBase:        {name: "economysim.credit.defaults", kind: kCounter, unit: "{claim}", desc: "Loans that went overdue.", attrs: []string{}},
	iCreditLost - nBase:            {name: "economysim.credit.lost", kind: kCounter, unit: "{minor_unit}", desc: "Principal and interest lost on loans that ended unpaid, by cause.", attrs: []string{keyCause}},
	iCreditRefused - nBase:         {name: "economysim.credit.refused", kind: kCounter, unit: "{request}", desc: "Loan requests and offers refused at admission.", attrs: []string{}},
	iCreditLimited - nBase:         {name: "economysim.credit.limited", kind: kCounter, unit: "{case}", desc: "Cases in which arrears, exposure or a cap limited credit.", attrs: []string{keyCreditLimit}},
	iFacilityCount - nBase:         {name: "economysim.facility.count", kind: kUpDown, unit: "{facility}", desc: "Facilities standing, by class and region.", attrs: []string{keyFacilityClass, keyRegion}},
	iFacilityLimited - nBase:       {name: "economysim.facility.limited", kind: kCounter, unit: "{execution}", desc: "Executions cut or voided by the limits of facilities.", attrs: []string{keyFacilityClass, keyRegion, keyFacilityLimit}},
	iFacilityRefused - nBase:       {name: "economysim.facility.refused", kind: kCounter, unit: "{start}", desc: "Starts refused by the limits of facilities.", attrs: []string{keyFacilityClass, keyRegion}},
	iFacilityRuined - nBase:        {name: "economysim.facility.ruined", kind: kCounter, unit: "{facility}", desc: "Facilities ruined, by class and cause.", attrs: []string{keyFacilityClass, keyCause}},
	iRiskStrikes - nBase:           {name: "economysim.risk.strikes", kind: kCounter, unit: "{strike}", desc: "Routes and stores struck by a loss.", attrs: []string{keyRiskKind}},
	iTransportCargoLost - nBase:    {name: "economysim.transport.cargo.lost", kind: kCounter, unit: "{unit}", desc: "Units of cargo lost in transit.", attrs: []string{keyCommodity}},
	iStoreLost - nBase:             {name: "economysim.store.lost", kind: kCounter, unit: "{unit}", desc: "Units lost from stores, by commodity and store class.", attrs: []string{keyCommodity, keyStoreClass}},
	iFiscalCollected - nBase:       {name: "economysim.fiscal.collected", kind: kCounter, unit: "{minor_unit}", desc: "Money collected by a tax, a duty or a toll.", attrs: []string{keyReason}},
	iFiscalPaid - nBase:            {name: "economysim.fiscal.paid", kind: kCounter, unit: "{minor_unit}", desc: "Money paid out by a fiscal payout.", attrs: []string{keyReason}},
	iFiscalInKind - nBase:          {name: "economysim.fiscal.in_kind", kind: kCounter, unit: "{unit}", desc: "Units paid out in kind by a fiscal payout.", attrs: []string{keyReason, keyCommodity}},
	iFiscalUnapplied - nBase:       {name: "economysim.fiscal.unapplied", kind: kCounter, unit: "{minor_unit}", desc: "Money a fiscal flow was due and did not move.", attrs: []string{keyReason}},
	iFiscalLimited - nBase:         {name: "economysim.fiscal.limited", kind: kCounter, unit: "{household}", desc: "Households cut by a fiscal flow, by cause.", attrs: []string{keyReason, keyFiscalLimit}},
	iFiscalOrderCut - nBase:        {name: "economysim.fiscal.order.cut", kind: kCounter, unit: "{unit}", desc: "Units cut from the orders of a treasury, by clamp.", attrs: []string{keyClamp}},
	iRightRefusals - nBase:         {name: "economysim.right.refusals", kind: kCounter, unit: "{refusal}", desc: "Starts, orders and places refused for want of a right, by activity.", attrs: []string{keyRight, keyActivity}},
	iControlClamped - nBase:        {name: "economysim.control.clamped", kind: kCounter, unit: "{clamp}", desc: "Orders lowered to a cap or raised to a floor, by control.", attrs: []string{keyControl, keySide}},
	iSavingRequests - nBase:        {name: "economysim.saving.requests", kind: kCounter, unit: "{request}", desc: "Build and repair requests that saving funded.", attrs: []string{keyRole, keyProject}},
	iSavingBarred - nBase:          {name: "economysim.saving.barred", kind: kCounter, unit: "{household}", desc: "Households barred from saving for a project, by bar.", attrs: []string{keyRole, keyBar}},
	iTechnologyGain - nBase:        {name: "economysim.technology.gain", kind: kGauge, unit: "{basis_point}", desc: "Gain of a technology field in a region, in basis points.", attrs: []string{keyField, keyRegion}},
	iTechnologyExperience - nBase:  {name: "economysim.technology.experience", kind: kCounter, unit: "{execution}", desc: "Executions that counted as experience of a field.", attrs: []string{keyField, keyRegion}},
	iTechnologyDiscoveries - nBase: {name: "economysim.technology.discoveries", kind: kCounter, unit: "{discovery}", desc: "Discoveries of a technology field.", attrs: []string{keyField}},
	iTechnologyClamped - nBase:     {name: "economysim.technology.clamped", kind: kCounter, unit: "{basis_point}", desc: "Gain cut by the cap of a field, in basis points.", attrs: []string{keyField}},
	iPolicyDecisions - nBase:       {name: "economysim.policy.decisions", kind: kCounter, unit: "{decision}", desc: "Decisions of a policy actor.", attrs: []string{keyActor}},
	iPolicyEntries - nBase:         {name: "economysim.policy.entries", kind: kCounter, unit: "{entry}", desc: "Entries a policy actor returned, by outcome.", attrs: []string{keyActor, keyEntryOutcome}},
	iPolicyCut - nBase:             {name: "economysim.policy.cut", kind: kCounter, unit: "{entry}", desc: "Entries cut by the bounds or the step limit.", attrs: []string{keyActor, keyPolicyCut}},
	iPolicyHeld - nBase:            {name: "economysim.policy.held", kind: kCounter, unit: "{reaction}", desc: "Reactions of a rule that returned no entry.", attrs: []string{keyActor, keyPolicyHold}},
	iInsurancePolicies - nBase:     {name: "economysim.insurance.policies", kind: kCounter, unit: "{policy}", desc: "Cover policies formed, by kind.", attrs: []string{keyCoverKind}},
	iInsurancePremium - nBase:      {name: "economysim.insurance.premium", kind: kCounter, unit: "{minor_unit}", desc: "Premium paid on cover policies.", attrs: []string{}},
	iInsurancePayout - nBase:       {name: "economysim.insurance.payout", kind: kCounter, unit: "{minor_unit}", desc: "Money paid out on cover policies.", attrs: []string{}},
	iInsuranceShortfall - nBase:    {name: "economysim.insurance.shortfall", kind: kCounter, unit: "{minor_unit}", desc: "Payouts due and not paid at once.", attrs: []string{}},
	iInsuranceUnpaid - nBase:       {name: "economysim.insurance.unpaid", kind: kCounter, unit: "{minor_unit}", desc: "Payouts dropped or cut and never paid.", attrs: []string{keyCoverLoss}},
	iInsuranceLiability - nBase:    {name: "economysim.insurance.liability", kind: kUpDown, unit: "{minor_unit}", desc: "Largest payout of the route covers in force.", attrs: []string{}},
	iInsuranceClaims - nBase:       {name: "economysim.insurance.claims", kind: kUpDown, unit: "{minor_unit}", desc: "Payout claims the underwriters still owe.", attrs: []string{}},
	iInsuranceRefused - nBase:      {name: "economysim.insurance.refused", kind: kCounter, unit: "{request}", desc: "Cover requests and offers refused at admission.", attrs: []string{}},
	iInsuranceLimited - nBase:      {name: "economysim.insurance.limited", kind: kCounter, unit: "{case}", desc: "Cases in which a limit stopped a cover from forming.", attrs: []string{keyCoverLimit}},
	iStoreCount - nBase:            {name: "economysim.store.count", kind: kGauge, unit: "{store}", desc: "Stores standing, by region and class.", attrs: []string{keyRegion, keyStoreClass}},
	iRoomFill - nBase:              {name: "economysim.room.fill", kind: kGauge, unit: "{basis_point}", desc: "Share of the room of the limited agents of a role that is in use, in basis points.", attrs: []string{keyRegion, keyRole, keyDimension}},
	iTrainingQueue - nBase:         {name: "economysim.training.queue", kind: kGauge, unit: "{agent}", desc: "Applicants queued for a role with training.", attrs: []string{keyRole, keyRegion}},
	iTrainingPlaces - nBase:        {name: "economysim.training.places", kind: kGauge, unit: "{place}", desc: "Places open to the queue of a role with training.", attrs: []string{keyRole, keyRegion}},
	iTrainingHeld - nBase:          {name: "economysim.training.held", kind: kGauge, unit: "{agent}", desc: "Trainees held at the end of training for want of headroom.", attrs: []string{keyRole, keyRegion}},
	iCreditArrears - nBase:         {name: "economysim.credit.arrears", kind: kGauge, unit: "{minor_unit}", desc: "Money owed on overdue loans, by region.", attrs: []string{keyRegion}},
	iFacilityPending - nBase:       {name: "economysim.facility.pending", kind: kGauge, unit: "{facility}", desc: "Store facilities waiting for storage to give the store.", attrs: []string{keyFacilityClass, keyRegion}},
	iFacilityCondition - nBase:     {name: "economysim.facility.condition", kind: kGauge, unit: "{basis_point}", desc: "Condition of the facilities of a class, in basis points of durability, summed.", attrs: []string{keyFacilityClass, keyRegion}},
	iBodyMembers - nBase:           {name: "economysim.body.members", kind: kGauge, unit: "{household}", desc: "Households that are members of a body.", attrs: []string{keyBody, keyRegion}},
	iBodyWaiting - nBase:           {name: "economysim.body.waiting", kind: kGauge, unit: "{household}", desc: "Eligible households of a body that are not members.", attrs: []string{keyBody, keyRegion}},
	iSavingGoal - nBase:            {name: "economysim.saving.goal", kind: kGauge, unit: "{minor_unit}", desc: "Goal money of the saving households of a role.", attrs: []string{keyRole, keyRegion}},
	iSavingBuffer - nBase:          {name: "economysim.saving.buffer", kind: kGauge, unit: "{minor_unit}", desc: "Buffer money above the reserve of a role.", attrs: []string{keyRole, keyRegion}},
	iSavingIdle - nBase:            {name: "economysim.saving.idle", kind: kGauge, unit: "{minor_unit}", desc: "Idle money of the households of a role.", attrs: []string{keyRole, keyRegion}},
}

// catalogue is the one table every instrument is built from (New): the rows of the
// earlier modules, then those of Stage 3.
var catalogue = joinRows()

func joinRows() (out [nInstruments]spec) {
	copy(out[:], baseRows[:])
	copy(out[nBase:], stage3[:])
	return out
}

// keyFiscalLimit is the closed set of the causes that cut a fiscal flow.
const keyFiscalLimit = "economysim.fiscal_limit"
