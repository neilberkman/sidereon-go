//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"testing"
)

func TestLeapSecondFileExpires(t *testing.T) {
	file := eopFixture(t, "iers_leap-seconds.list", EOPFileFormatLeapSecondsList)
	first := orbitalResult[LeapSecondExpiration](t)(file.LeapSecondExpiration(58000))
	if first.State != LeapSecondsValid || first.DaysExpired != 0 || first.ExpiresMJD <= 58000 {
		t.Errorf("%+v", first)
	}
	for days, want := range map[int32]LeapSecondState{0: LeapSecondsValid, 5: LeapSecondsExpired} {
		got := orbitalResult[LeapSecondExpiration](t)(file.LeapSecondExpiration(first.ExpiresMJD + days))
		if got != (LeapSecondExpiration{State: want, ExpiresMJD: first.ExpiresMJD, DaysExpired: days}) {
			t.Errorf("%d days: %+v", days, got)
		}
	}
	file = eopFixture(t, "tai-utc.dat", EOPFileFormatTAIUTCDat)
	if got := orbitalResult[LeapSecondExpiration](t)(file.LeapSecondExpiration(58000)); got != (LeapSecondExpiration{State: LeapSecondsUnspecified}) {
		t.Errorf("%+v", got)
	}
	_, err := c04File(t).LeapSecondExpiration(58000)
	requireStatusCode(t, "a file without leap seconds", err, StatusInvalidArgument)
}

func TestSamplesOfAFileMakeItsProviders(t *testing.T) {
	for name, format := range map[string]EOPFileFormat{
		"eopc04_20_excerpt.txt":         EOPFileFormatEOP20C04,
		"finals2000A_daily_excerpt.txt": EOPFileFormatFinals2000A,
	} {
		file := eopFixture(t, name, format)
		ut1 := orbitalResult[[]UT1Entry](t)(file.UT1Entries(nil))
		poles := orbitalResult[[]PolarMotionSample](t)(file.PolarMotionSamples(nil, nil))
		days := orbitalResult[[]IERS2010EopSample](t)(file.IERS2010Samples(nil))
		if len(ut1) < 2 || len(poles) < 2 || len(days) < 2 || ut1[0].UT1MinusUTCS != days[0].Ut1MinusUTCS {
			t.Fatalf("%s: %d, %d and %d rows", name, len(ut1), len(poles), len(days))
		}
		tables := orbitalResource[*TimeTables](t)(file.TimeTables(nil, nil))
		made := orbitalResource[*EOPPolarMotionProvider](t)(NewEOPPolarMotionProvider(poles, tables, false))
		ofFile := orbitalResource[*EOPPolarMotionProvider](t)(file.ToPolarMotionProvider(nil, nil))
		middle := 0.5 * (poles[0].EpochTDBSeconds + poles[1].EpochTDBSeconds)
		a := orbitalResult[EarthOrientation](t)(made.OrientationAtTDBSeconds(middle))
		if b := orbitalResult[EarthOrientation](t)(ofFile.OrientationAtTDBSeconds(middle)); a != b {
			t.Errorf("%s: %+v, want %+v", name, a, b)
		}
		pole := orbitalResult[PolarMotionSample](t)(made.PolarMotionAtTDBSeconds(middle))
		if math.Abs(pole.XpRad-0.5*(poles[0].XpRad+poles[1].XpRad)) > 1e-18 || [2]float64{pole.XpRad, pole.YpRad} != a.PolarMotionRad {
			t.Errorf("%s: pole %+v", name, pole)
		}
		for count := range 2 {
			if _, err := NewEOPPolarMotionProvider(poles[:count], nil, false); err == nil {
				t.Errorf("%s: %d samples accepted", name, count)
			}
		}
		own := orbitalResource[*IERS2010EarthOrientationProvider](t)(NewIERS2010EarthOrientationProviderWithTables(days, tables))
		whole := orbitalResource[*IERS2010EarthOrientationProvider](t)(file.ToIERS2010Provider(nil, nil))
		if a, b := orbitalResult[EarthOrientation](t)(own.OrientationAtTDBSeconds(middle)), orbitalResult[EarthOrientation](t)(whole.OrientationAtTDBSeconds(middle)); a != b {
			t.Errorf("%s: %+v, want %+v", name, a, b)
		}
		// Without samples only a permissive provider has an orientation.
		none := orbitalResource[*IERS2010EarthOrientationProvider](t)(NewIERS2010EarthOrientationProviderWithTables(nil, tables))
		if err := second(none.OrientationAtTDBSeconds(middle)); err == nil {
			t.Errorf("%s: an orientation without samples", name)
		}
		permissive := orbitalResource[*IERS2010EarthOrientationProvider](t)(none.WithValidity(true))
		if err := second(permissive.OrientationAtTDBSeconds(middle)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func norm3(v [3]float64) float64 { return math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2]) }

func TestStatesKeepTheRotationOfTheEarth(t *testing.T) {
	scales := orbitalResult[TimeScales](t)(TimeScalesFromTime(timeOfC04))
	position := [3]float64{4000, -2500, 4400}
	near := func(label string, got, want [3]float64) {
		t.Helper()
		for i := range got {
			if math.Abs(got[i]-want[i]) > 1e-9 {
				t.Errorf("%s: %v, want %v", label, got, want)
				return
			}
		}
	}
	// A point at rest on the ground moves with 7.292e-5 rad/s about the axis.
	speed := 7.292115e-5 * math.Hypot(position[0], position[1])

	orientation, reason, err := EarthOrientationFromTimeScales(scales, 0.1, 0.3, false)
	if err != nil || reason != UT1NotDegraded {
		t.Fatalf("%v, %v", reason, err)
	}
	inertial, velocity, err := ITRFToGCRFStateKm(position, [3]float64{}, scales, 0.1, 0.3)
	if err != nil {
		t.Fatal(err)
	}
	var turned [3]float64
	for i, row := range orientation.ITRFToGCRFMatrix {
		turned[i] = row[0]*position[0] + row[1]*position[1] + row[2]*position[2]
	}
	near("position", inertial, turned)
	if ratio := norm3(velocity) / speed; math.Abs(ratio-1) > 1e-4 {
		t.Errorf("speed ratio %v", ratio)
	}
	back, rest, err := GCRFToITRFStateKm(inertial, velocity, scales, 0.1, 0.3)
	if err != nil {
		t.Fatal(err)
	}
	near("position back", back, position)
	near("velocity back", rest, [3]float64{})

	file := c04File(t)
	provider := orbitalResource[*IERS2010EarthOrientationProvider](t)(file.ToIERS2010Provider(nil, nil))
	samples := orbitalResult[[]PolarMotionSample](t)(file.PolarMotionSamples(nil, nil))
	epoch := samples[len(samples)/2].EpochTDBSeconds
	inertial, velocity, err = provider.ITRFToGCRFStateKmAtTDBSeconds(position, [3]float64{}, epoch)
	if err != nil {
		t.Fatal(err)
	}
	if ratio := norm3(velocity) / speed; math.Abs(ratio-1) > 1e-4 {
		t.Errorf("speed ratio of the provider %v", ratio)
	}
	back, rest, err = provider.GCRFToITRFStateKmAtTDBSeconds(inertial, velocity, epoch)
	if err != nil {
		t.Fatal(err)
	}
	near("position back from the provider", back, position)
	near("velocity back from the provider", rest, [3]float64{})

	late, _, err := TimeScalesFromTimeWithTables(timeLate, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	ut1Modes(t, "orientation", StatusUT1OutsideCoverage, func(permissive bool) (UT1DegradeReason, error) {
		_, reason, err := EarthOrientationFromTimeScales(late, 0, 0, permissive)
		return reason, err
	})
}

func TestIGSERPAtInstantsAndAsSamples(t *testing.T) {
	file := orbitalResource[*IGSERP](t)(ParseIGSERP(readSpaceFixture(t, "igs_erp/IGS0OPSFIN_20240350000_07D_01D_ERP.ERP")))
	// 2024-02-05T12:00:00Z, a record of the file, in two time scales.
	const seconds, mjd = 1_707_134_400, 60_345.5
	want := orbitalResult[IGSERPValue](t)(file.EvaluateAtUTCMJD(mjd, nil))
	for _, scale := range []TimeScale{UTC, GPST} {
		instant := orbitalResult[ClockEpoch](t)(InstantFromUTCUnixSeconds(scale, seconds))
		got := orbitalResult[IGSERPValue](t)(file.Evaluate(instant, nil))
		if math.Abs(got.MJDUTC-mjd) > 1e-9 || math.Abs(got.XpRad-want.XpRad) > 1e-15 || math.Abs(got.UT1MinusUTCS-want.UT1MinusUTCS) > 1e-9 {
			t.Errorf("%v: %+v, want %+v", scale, got, want)
		}
	}
	found := false
	for _, sample := range orbitalResult[[]PolarMotionSample](t)(file.PolarMotionSamples()) {
		found = found || sample.XpRad == want.XpRad
	}
	if !found {
		t.Error("the record is not among the samples")
	}
	if orbitalResult[bool](t)(file.HasZonalTidesRemoved()) {
		t.Error("zonal tides removed from UT1")
	}
}

func TestZonalTidesAreRestored(t *testing.T) {
	removed := orbitalResource[*IGSERP](t)(ParseIGSERP(readSpaceFixture(t, "igs_erp/jpl10007.erp")))
	restored := orbitalResource[*IGSERP](t)(removed.RestoreZonalTides())
	if !orbitalResult[bool](t)(removed.HasZonalTidesRemoved()) || orbitalResult[bool](t)(restored.HasZonalTidesRemoved()) {
		t.Error("state of the zonal tides")
	}
	_, err := removed.IERS2010Samples(false, EOPMissingFieldKeep)
	requireStatusCode(t, "samples without the tides", err, StatusInvalidArgument)
	a := orbitalResult[[]IERS2010EopSample](t)(removed.IERS2010Samples(true, EOPMissingFieldKeep))
	b := orbitalResult[[]IERS2010EopSample](t)(restored.IERS2010Samples(false, EOPMissingFieldKeep))
	if len(a) == 0 || len(a) != len(b) {
		t.Fatalf("%d and %d samples", len(a), len(b))
	}
	for i := range a {
		if math.Abs(a[i].Ut1MinusUTCS-b[i].Ut1MinusUTCS) > 1e-12 {
			t.Errorf("sample %d: %v and %v", i, a[i].Ut1MinusUTCS, b[i].Ut1MinusUTCS)
		}
	}
	// The values printed with the IERS Conventions 2010, chapter 8, for this time.
	const centuries = 0.07995893223819302
	all := orbitalResult[ZonalTideCorrection](t)(ZonalTideUT1SCorrection(centuries))
	if math.Abs(all.UT1S-7.983287678576557e-2) > 1e-13 || math.Abs(all.LODSPerDay-5.035331113978199e-5) > 1e-15 || math.Abs(all.RotationRateRadPerS+4.249711616463017e-14) > 1e-25 {
		t.Errorf("%+v", all)
	}
	// Periods up to 35 days change UT1 by at most 2.5 ms.
	if short := orbitalResult[ZonalTideCorrection](t)(ZonalTideUT1RCorrection(centuries)); short.UT1S == 0 || math.Abs(short.UT1S) > 2.5e-3 {
		t.Errorf("%+v", short)
	}
	arguments := orbitalResult[[5]float64](t)(LunisolarFundamentalArguments(0))
	// The mean elongation of the Moon at J2000 is 297.85 degrees.
	if math.Abs(math.Mod(arguments[3]*180/math.Pi+360, 360)-297.85) > 0.01 {
		t.Errorf("arguments %v", arguments)
	}
	for name, call := range map[string]func(float64) error{
		"UT1R":      func(v float64) error { return second(ZonalTideUT1RCorrection(v)) },
		"UT1S":      func(v float64) error { return second(ZonalTideUT1SCorrection(v)) },
		"arguments": func(v float64) error { return second(LunisolarFundamentalArguments(v)) },
	} {
		requireStatusCode(t, name, call(math.Inf(1)), StatusInvalidArgument)
	}
}

func TestFrameParametersAtAYear(t *testing.T) {
	from, to := TerrestrialFrameITRF2020, TerrestrialFrameITRF2014
	entry := orbitalResult[HelmertTransform](t)(FrameCatalogEntry(from, to))
	if got := orbitalResult[HelmertParameters](t)(FrameCatalogParametersAt(from, to, entry.ReferenceYear)); got != entry.Parameters {
		t.Errorf("%+v, want %+v", got, entry.Parameters)
	}
	later := orbitalResult[HelmertParameters](t)(FrameCatalogParametersAt(from, to, entry.ReferenceYear+10))
	for axis, value := range later.TranslationMm {
		if want := entry.Parameters.TranslationMm[axis] + 10*entry.Rates.TranslationMmPerYear[axis]; math.Abs(value-want) > 1e-12 {
			t.Errorf("axis %d: %v, want %v", axis, value, want)
		}
	}
	requireStatusCode(t, "equal frames", second(FrameCatalogParametersAt(from, from, 2020)), StatusInvalidArgument)
	requireStatusCode(t, "year", second(FrameCatalogParametersAt(from, to, math.NaN())), StatusInvalidArgument)
}
