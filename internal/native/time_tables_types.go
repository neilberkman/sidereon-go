package native

// LeapSecondEntry is TAI minus UTC from a date on.
type LeapSecondEntry struct {
	MJDUTC       int32
	TAIMinusUTCS float64
}

// UT1Entry is UT1 minus UTC on a date.
type UT1Entry struct {
	MJDUTC       int32
	UT1MinusUTCS float64
}

// CoordinateTimes has TCG and TCB of time scales.
type CoordinateTimes struct {
	JDTCG, TCGFraction, JDTCB, TCBFraction float64
}
