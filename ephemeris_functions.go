package sidereon

import "sidereon.dev/go/v4/internal/native"

// EphemerisSource gives satellite positions and clocks to the solves and
// predictions. These are ephemeris sources:
//
//   - *SP3, a parsed precise product
//   - *BroadcastEphemeris, the navigation messages
//   - *PreciseEphemerisInterpolant and *PreciseInterpolantArtifact
//   - EphemerisSourceRef, any of them with its options, and broadcast ephemerides
//     with SBAS or SSR corrections
//   - *EphemerisFunctions, a function of the caller
//
// A source must stay open during a call that takes it. A nil or closed source
// returns ErrClosed.
type EphemerisSource interface {
	ephemerisSource() (native.EphemerisSourceRef, error)
}

func (s *SP3) ephemerisSource() (native.EphemerisSourceRef, error) {
	return nativeEphemerisSourceRef(EphemerisSourceFromSP3(s))
}

func (b *BroadcastEphemeris) ephemerisSource() (native.EphemerisSourceRef, error) {
	return nativeEphemerisSourceRef(EphemerisSourceFromBroadcast(b))
}

func (i *PreciseEphemerisInterpolant) ephemerisSource() (native.EphemerisSourceRef, error) {
	return nativeEphemerisSourceRef(EphemerisSourceFromPreciseInterpolant(i))
}

func (a *PreciseInterpolantArtifact) ephemerisSource() (native.EphemerisSourceRef, error) {
	return nativeEphemerisSourceRef(EphemerisSourceFromPreciseArtifact(a))
}

func (r EphemerisSourceRef) ephemerisSource() (native.EphemerisSourceRef, error) {
	return nativeEphemerisSourceRef(r)
}

func (f *EphemerisFunctions) ephemerisSource() (native.EphemerisSourceRef, error) {
	return nativeEphemerisSourceRef(EphemerisSourceFromFunctions(f))
}

func nativeSource(source EphemerisSource) (native.EphemerisSourceRef, error) {
	if source == nil {
		return native.EphemerisSourceRef{}, ErrClosed
	}
	return source.ephemerisSource()
}

// EphemerisFunctions is an ephemeris source whose states come from a function of the
// caller, such as an orbit propagator or a product of another format.
type EphemerisFunctions struct {
	// State returns the state of a satellite, such as "G05", at tJ2000S + remainderS
	// seconds past J2000 in the time scale of the source. remainderS is the part of the
	// time that a float64 of this size cannot hold; a function that hands the time on
	// has to hand on both.
	//
	// The zero state leaves the satellite out as one without ephemeris. An error ends the
	// call, which returns that error as it is. A panic ends the call and is raised again
	// from it.
	//
	// The function runs on the goroutine of the call, many times per satellite, and
	// has to return the same state for the same time. The parallel batches refuse a
	// source with a function.
	//
	// The function may read a handle that the call reads, also while another goroutine
	// waits to close it. What the call changes, such as the filter of
	// FusionFilter.UpdateTight, the function cannot use, and what the call uses it cannot
	// change or close: that returns an error with ErrHandleInUse. This is seen on the
	// goroutine of the call only. A goroutine that the function starts and waits for must
	// not use such a handle: it can wait for the call without end. A function that uses a
	// handle which a call on another goroutine changes waits for that call, so the
	// functions of two such calls must not use what the other call changes: both would
	// wait without end.
	State func(satellite string, tJ2000S, remainderS float64) (EphemerisFunctionState, error)
	// ClockIncludesRelativity says that the clocks contain the relativistic
	// correction. A precise point position adds it itself where this is false.
	ClockIncludesRelativity bool
	// TimeScale is the time scale of the times that State takes. The solves over RINEX
	// observations convert the epochs of the file to it and refuse a source that
	// states none. UTC, which is zero, is stated with HasTimeScale.
	TimeScale TimeScale
	// HasTimeScale states TimeScale when it is UTC.
	HasTimeScale bool
}

// EphemerisFunctionState is the state of one satellite that the function of an
// EphemerisFunctions returns. A value is stated by its switch; one that is not zero is
// stated without it.
type EphemerisFunctionState struct {
	// HasState says that there is a state for this satellite and time. A position that is
	// not zero says so too.
	HasState bool
	// PositionECEFM is the Earth-fixed position in metres.
	PositionECEFM [3]float64
	// HasClock states ClockS when it is zero. A position solve needs a clock.
	HasClock bool
	// ClockS is the clock offset in seconds, positive when the clock is ahead.
	ClockS float64
	// HasVelocity states VelocityECEFMPerS when it is zero.
	HasVelocity bool
	// VelocityECEFMPerS is the Earth-fixed velocity in metres per second. Without it the
	// velocity comes from the positions half a second before and after.
	VelocityECEFMPerS [3]float64
	// HasGroupDelay states GroupDelayS when it is zero.
	HasGroupDelay bool
	// GroupDelayS is the group delay in seconds that a single-frequency pseudorange takes.
	GroupDelayS float64
	// HasClockRelativity states ClockRelativityS when it is zero.
	HasClockRelativity bool
	// ClockRelativityS is the relativistic term in seconds that a position solve adds to
	// ClockS: -2 r.v / c^2 for a clock that leaves it out, as the clocks of SP3 products
	// do. Leave it out for a clock that contains it.
	ClockRelativityS float64
	// VarianceM2 is the variance of the range error from position and clock in square
	// metres. Zero states no error.
	VarianceM2 float64
}

// EphemerisSourceFromFunctions returns an EphemerisSourceRef over a function of the
// caller. It is for the options of EphemerisSourceRef; *EphemerisFunctions is an
// EphemerisSource itself.
func EphemerisSourceFromFunctions(functions *EphemerisFunctions) EphemerisSourceRef {
	return EphemerisSourceRef{Kind: EphemerisSourceFunctions, Functions: functions}
}

func nativeEphemerisFunctions(functions *EphemerisFunctions) (*native.EphemerisFunctions, error) {
	if functions.State == nil {
		return nil, refusedArgument("EphemerisFunctions.State is required")
	}
	state := functions.State
	return &native.EphemerisFunctions{
		State: func(satellite string, tJ2000S, remainderS float64) (native.EphemerisFunctionState, error) {
			v, err := state(satellite, tJ2000S, remainderS)
			if err != nil {
				return native.EphemerisFunctionState{}, err
			}
			return native.EphemerisFunctionState{
				HasState: v.HasState || v.PositionECEFM != [3]float64{}, PositionECEFM: v.PositionECEFM,
				HasClock: v.HasClock || v.ClockS != 0, ClockS: v.ClockS,
				HasVelocity: v.HasVelocity || v.VelocityECEFMPerS != [3]float64{}, VelocityECEFMS: v.VelocityECEFMPerS,
				HasGroupDelay: v.HasGroupDelay || v.GroupDelayS != 0, GroupDelayS: v.GroupDelayS,
				HasClockRelativity: v.HasClockRelativity || v.ClockRelativityS != 0, ClockRelativityS: v.ClockRelativityS,
				VarianceM2: v.VarianceM2,
			}, nil
		},
		ClockIncludesRelativity: functions.ClockIncludesRelativity,
		HasTimeScale:            functions.HasTimeScale || functions.TimeScale != 0,
		TimeScale:               uint32(functions.TimeScale),
	}, nil
}

// KlobucharCoeffs contains one set of broadcast Klobuchar coefficients.
type KlobucharCoeffs struct {
	// Alpha holds the amplitude terms.
	Alpha [4]float64
	// Beta holds the period terms.
	Beta [4]float64
}

// BroadcastIonosphere contains the broadcast ionosphere coefficients of all systems. A
// set that is nil is not stated, and neither is a Klobuchar set of eight zeros.
type BroadcastIonosphere struct {
	// GPS is the GPS set, on L1. It serves every system without a set of its own.
	GPS *KlobucharCoeffs
	// BeiDou is the BeiDou set, on B1I.
	BeiDou *KlobucharCoeffs
	// Galileo is the set of Galileo's NeQuick-G.
	Galileo *GalileoNeQuickCoeffs
	// QZSSWideArea is the QZSS set for receivers from 60 degrees south to 60 degrees
	// north and from 90 to 180 degrees east, on L1.
	QZSSWideArea *KlobucharCoeffs
	// QZSSJapanArea is the QZSS set for receivers from 22 to 50 degrees north and from
	// 110 to 160 degrees east, on L1. It comes before the one for the wide area.
	QZSSJapanArea *KlobucharCoeffs
	// NavIC is the NavIC set for receivers from the equator to 40 degrees north and from
	// 60 to 105 degrees east, on L5.
	NavIC *KlobucharCoeffs
	// NavICL1 is the NavIC set of the L1 message for receivers in the area it states, on L5
	// too. Inside its area it comes before NavIC.
	NavICL1 *NavICL1Klobuchar
}

// KlobucharArea is the area that a broadcast Klobuchar set is for, by the geodetic
// position of the receiver. The limits belong to the area.
type KlobucharArea struct {
	// LongitudeDeg and LatitudeDeg hold the least and the greatest value in degrees.
	LongitudeDeg, LatitudeDeg [2]float64
}

// Contains reports whether a receiver is in the area. An area with a limit that is not
// finite, or with a least limit above the greatest, is refused.
func (area KlobucharArea) Contains(receiver Geodetic) (bool, error) {
	contains, err := native.KlobucharAreaContains(native.KlobucharArea(area), native.Geodetic{LatitudeRad: receiver.LatitudeRad, LongitudeRad: receiver.LongitudeRad, HeightM: receiver.HeightM})
	return contains, publicError(err)
}

// NavICL1Klobuchar is the Klobuchar set of the NavIC L1 message, with the area that the
// message states for it.
type NavICL1Klobuchar struct {
	KlobucharCoeffs
	Area KlobucharArea
}

func nativeBroadcastIonosphere(sets *BroadcastIonosphere) *native.BroadcastIonosphere {
	if sets == nil {
		return nil
	}
	one := func(set *KlobucharCoeffs) native.KlobucharSet {
		if set == nil {
			return native.KlobucharSet{}
		}
		return native.KlobucharSet{Present: true, Alpha: set.Alpha, Beta: set.Beta}
	}
	out := &native.BroadcastIonosphere{
		GPS: one(sets.GPS), BeiDou: one(sets.BeiDou),
		QZSSWideArea: one(sets.QZSSWideArea), QZSSJapanArea: one(sets.QZSSJapanArea), NavIC: one(sets.NavIC),
	}
	if set := sets.NavICL1; set != nil {
		out.NavICL1, out.NavICL1Area = one(&set.KlobucharCoeffs), native.KlobucharArea(set.Area)
	}
	if sets.Galileo != nil {
		out.GalileoPresent = true
		out.Galileo = [3]float64{sets.Galileo.AI0, sets.Galileo.AI1, sets.Galileo.AI2}
	}
	return out
}

// IonosphereSetsAt returns the broadcast ionosphere coefficients that a solve over the
// source takes at an instant, in seconds past J2000 of GPS time: those of the
// navigation product, or those of EphemerisSourceRef.Ionosphere. A source without a
// navigation product states none.
func IonosphereSetsAt(source EphemerisSource, tGPSTJ2000S float64) (BroadcastIonosphere, error) {
	src, err := nativeSource(source)
	if err != nil {
		return BroadcastIonosphere{}, err
	}
	sets, err := native.EphemerisSourceIonosphereAt(src, tGPSTJ2000S)
	if err != nil {
		return BroadcastIonosphere{}, publicError(err)
	}
	one := func(set native.KlobucharSet) *KlobucharCoeffs {
		if !set.Present {
			return nil
		}
		return &KlobucharCoeffs{Alpha: set.Alpha, Beta: set.Beta}
	}
	out := BroadcastIonosphere{
		GPS: one(sets.GPS), BeiDou: one(sets.BeiDou),
		QZSSWideArea: one(sets.QZSSWideArea), QZSSJapanArea: one(sets.QZSSJapanArea), NavIC: one(sets.NavIC),
	}
	if set := one(sets.NavICL1); set != nil {
		out.NavICL1 = &NavICL1Klobuchar{KlobucharCoeffs: *set, Area: KlobucharArea(sets.NavICL1Area)}
	}
	if sets.GalileoPresent {
		out.Galileo = &GalileoNeQuickCoeffs{AI0: sets.Galileo[0], AI1: sets.Galileo[1], AI2: sets.Galileo[2]}
	}
	return out, nil
}
