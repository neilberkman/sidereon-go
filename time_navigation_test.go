//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"reflect"
	"sync"
	"testing"
)

func TestNavigationRemainingSmoke(t *testing.T) {
	if value, present, err := GNSSWeekEpochJulianDayNumber(GPST); err != nil || !present || value != 2444245 {
		t.Fatalf("GNSS week epoch = %d/%v, %v", value, present, err)
	}
	value, err := GNSSWeekTowNew(GPST, 1, -1)
	if err != nil {
		t.Fatal(err)
	}
	if value.Week != 1 || value.TOWSeconds != -1 {
		t.Fatalf("unexpected GNSS value: %+v", value)
	}
	normalized, err := GNSSWeekTowNormalized(value)
	if err != nil || normalized.Week != 0 || normalized.TOWSeconds != 604799 {
		t.Fatalf("normalized GNSS value: %+v, %v", normalized, err)
	}
	if week, err := GNSSWeekTowUnrolledWeek(GNSSWeekTow{System: GPST, Week: 5}, 2); err != nil || week != 2053 {
		t.Fatalf("unrolled week = %d, %v", week, err)
	}
	if week, present, err := GNSSWeekFromCalendar(GPST, 1980, 1, 6); err != nil || !present || week != 0 {
		t.Fatalf("calendar week = %d/%v, %v", week, present, err)
	}
	if _, err := GNSSWeekTowNew(TimeScale(99), 0, 0); err == nil {
		t.Fatal("invalid time scale unexpectedly accepted")
	}

	leap, err := LeapSecondTableInfo()
	if err != nil || leap.Entries == 0 || leap.SourceLen == 0 || leap.FirstMJD > leap.LastMJD {
		t.Fatalf("leap info = %+v, %v", leap, err)
	}
	leapSource, err := LeapSecondTableSource()
	if err != nil || len(leapSource) != leap.SourceLen {
		t.Fatalf("leap source = %d/%d, %v", len(leapSource), leap.SourceLen, err)
	}
	ut1, err := UT1CoverageInfo()
	if err != nil || ut1.Entries == 0 || ut1.SourceLen == 0 || ut1.FirstMJD > ut1.LastMJD || ut1.FirstJDTT > ut1.LastJDTT {
		t.Fatalf("UT1 info = %+v, %v", ut1, err)
	}
	if covered, err := UT1CoverageCoversJdTt(ut1.FirstJDTT); err != nil || !covered {
		t.Fatalf("UT1 lower boundary = %v, %v", covered, err)
	}
	if covered, err := UT1CoverageCoversJdTt(ut1.LastJDTT + 10000); err != nil || covered {
		t.Fatalf("UT1 outside = %v, %v", covered, err)
	}
	ut1Source, err := UT1CoverageSource()
	if err != nil || len(ut1Source) != ut1.SourceLen {
		t.Fatalf("UT1 source = %d/%d, %v", len(ut1Source), ut1.SourceLen, err)
	}

	parity, err := LNAVParity(make([]byte, 24), 0, 0)
	if err != nil || len(parity) != 6 {
		t.Fatalf("LNAV parity = %v, %v", parity, err)
	}
	if !equalBytes(parity, []byte{0, 0, 0, 0, 0, 0}) {
		t.Fatalf("zero LNAV parity = %v", parity)
	}
	if _, err := LNAVParity(make([]byte, 23), 0, 0); err == nil {
		t.Fatal("short LNAV parity input unexpectedly accepted")
	}
	params := LNAVParams{WeekNumber: 100, L2Code: 0, L2PDataFlag: 0, URAIndex: 0, SVHealth: 0, IODC: 100, TOC: 100000, IODE: 100, Eccentricity: 0.01, SqrtA: 5153.795, TOE: 100000, FitIntervalFlag: 0, AODO: 0, I0: 0.9}
	sf1, sf2, sf3, err := LNAVEncode(params, LNAVOptions{TOW: 100})
	if err != nil || len(sf1) != 300 || len(sf2) != 300 || len(sf3) != 300 {
		t.Fatalf("LNAV encode lengths = %d/%d/%d, %v", len(sf1), len(sf2), len(sf3), err)
	}
	encodedParity, err := LNAVParity(sf1[:24], 0, 0)
	if err != nil || !equalBytes(encodedParity, sf1[24:30]) {
		t.Fatalf("LNAV encoded parity = %v, want %v (err %v)", encodedParity, sf1[24:30], err)
	}
	decoded, err := LNAVDecode(sf1, sf2, sf3)
	if err != nil || decoded.WeekNumber != params.WeekNumber || decoded.IODE != params.IODE {
		t.Fatalf("LNAV decode = %+v, %v", decoded, err)
	}
	if valid, err := LNAVParityValid(sf1[:30], 0, 0); err != nil || !valid {
		t.Fatalf("LNAV parity validation = %v, %v", valid, err)
	}
	if id, err := LNAVSubframeID(sf1); err != nil || id != 1 {
		t.Fatalf("LNAV subframe id = %d, %v", id, err)
	}
	if tow, err := LNAVTOW(sf1); err != nil || tow != 100 {
		t.Fatalf("LNAV TOW = %d, %v", tow, err)
	}

	ray := NequickGRay{Month: 1, UTCHours: 12, StationLonDeg: 0, StationLatDeg: 45, StationHeightM: 100, SatelliteLonDeg: 10, SatelliteLatDeg: 20, SatelliteHeightM: 20200000}
	stec, err := NequickGStecTecu(1, 0, 0, ray)
	if err != nil || math.Float64bits(stec) != 0x3ffcd3ba71594079 {
		t.Fatalf("NeQuick TEC = %.17g (0x%016x), %v, want 0x3ffcd3ba71594079", stec, math.Float64bits(stec), err)
	}
	delay, err := NequickGDelayM(1, 0, 0, ray, 1575420000)
	if err != nil || math.Float64bits(delay) != 0x3fd2b90ee4d2099d {
		t.Fatalf("NeQuick delay = %.17g (0x%016x), %v, want 0x3fd2b90ee4d2099d", delay, math.Float64bits(delay), err)
	}
	galileoDelay, err := GalileoNequickGNative(1, 0, 0, 45, 0, 30, 43200, 100, 1575420000)
	if err != nil || math.Abs(galileoDelay-0.71417989604392706) > 1e-14 {
		t.Fatalf("Galileo NeQuick delay = %v, %v", galileoDelay, err)
	}
	klobucharDelay, err := KlobucharNative([4]float64{0, 0, 0, 0}, [4]float64{0, 0, 0, 0}, 0, 0, 0, 45, 43200, 1575420000)
	if err != nil {
		t.Fatalf("Klobuchar delay = %v, %v", klobucharDelay, err)
	}
	fx := readReferenceFile(t, "products.json")
	checkReferenceFloats(t, "Klobuchar delay", []float64{klobucharDelay}, referenceField[[]referenceFloat](t, fx, "klobuchar_default_m"))
}

func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestLNAVFullSubframeRestoresComplementedHOW(t *testing.T) {
	setBits := func(bits []byte, start, length int, value uint64) {
		for index := 0; index < length; index++ {
			bits[start+index] = byte(value >> (length - 1 - index) & 1)
		}
	}
	sourceHOW := make([]byte, 30)
	setBits(sourceHOW, 0, 17, 54_321)
	setBits(sourceHOW, 19, 3, 1)
	subframe := make([]byte, 300)
	subframe[29] = 1
	for index := 0; index < 24; index++ {
		subframe[30+index] = sourceHOW[index] ^ 1
	}
	copy(subframe[54:60], sourceHOW[24:30])
	if tow, err := LNAVTOW(subframe); err != nil || tow != 54_321 {
		t.Fatalf("complemented full-subframe TOW = %d, %v", tow, err)
	}
	if id, err := LNAVSubframeID(subframe); err != nil || id != 1 {
		t.Fatalf("complemented full-subframe ID = %d, %v", id, err)
	}
}

func TestPropagatedEphemerisOwnershipAndClose(t *testing.T) {
	config, err := DefaultPropagationConfig()
	if err != nil {
		t.Fatal(err)
	}
	config.PositionKm = [3]float64{7000, 0, 0}
	config.VelocityKmPerS = [3]float64{0, 7.5, 0}
	times := []float64{0, 60, 120}
	e, err := PropagateState(config, times)
	if err != nil {
		t.Fatal(err)
	}
	times[1] = 999999
	if count, err := e.EpochCount(); err != nil || count != 3 {
		t.Fatalf("epoch count = %d, %v", count, err)
	}
	actualTimes, err := e.TimesS()
	if err != nil || len(actualTimes) != 3 || actualTimes[1] != 60 {
		t.Fatalf("times = %v, %v", actualTimes, err)
	}
	states, err := e.States()
	if err != nil || len(states) != 3 || states[0].PositionKm != config.PositionKm {
		t.Fatalf("states = %+v, %v", states, err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = e.EpochCount(); _, _ = e.States() }()
	}
	wg.Add(1)
	go func() { defer wg.Done(); _ = e.Close() }()
	wg.Wait()
	if _, err := e.EpochCount(); !errors.Is(err, ErrClosed) {
		t.Fatalf("EpochCount after Close = %v", err)
	}
}

func TestExplicitGravityTideSystemRoutes(t *testing.T) {
	config, err := DefaultPropagationConfig()
	if err != nil {
		t.Fatal(err)
	}
	config.PositionKm = [3]float64{7000, 0, 0}
	config.VelocityKmPerS = [3]float64{0, 7.5, 0}
	config.ForceModel = PropagationForceModelTwoBodyJ2
	times := []float64{0, 60, 120}
	legacy, err := PropagateState(config, times)
	if err != nil {
		t.Fatal(err)
	}
	explicit, err := PropagateStateWithTideSystem(config, times, GravityTideSystemTideFree)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, legacy)
	closeAfterTest(t, explicit)
	legacyStates, err := legacy.States()
	if err != nil {
		t.Fatal(err)
	}
	explicitStates, err := explicit.States()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(legacyStates, explicitStates) {
		t.Fatalf("explicit tide-free states differ from legacy default: legacy=%+v explicit=%+v", legacyStates, explicitStates)
	}
	if _, err := PropagateStateWithTideSystem(config, times, GravityTideSystem(999)); err == nil {
		t.Fatal("unknown gravity tide system unexpectedly succeeded")
	}
	covariance, err := CovarianceFromDiagonal([]float64{1, 2, 3, 4, 5, 6})
	if err != nil {
		t.Fatal(err)
	}
	legacyCovariance, err := PropagateCovariance(config, covariance, times, CovarianceInertial, CovarianceInertial, ProcessNoise{})
	if err != nil {
		t.Fatal(err)
	}
	explicitCovariance, err := PropagateCovarianceWithTideSystem(config, covariance, times, CovarianceInertial, CovarianceInertial, ProcessNoise{}, GravityTideSystemTideFree)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, legacyCovariance)
	closeAfterTest(t, explicitCovariance)
	legacyMatrix, err := legacyCovariance.CovarianceAt(120)
	if err != nil {
		t.Fatal(err)
	}
	explicitMatrix, err := explicitCovariance.CovarianceAt(120)
	if err != nil {
		t.Fatal(err)
	}
	if legacyMatrix != explicitMatrix {
		t.Fatalf("explicit tide-free covariance differs from legacy default: legacy=%+v explicit=%+v", legacyMatrix, explicitMatrix)
	}
}
