//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"fmt"
	"math"
	"testing"
)

func requireStatusEngineError(t *testing.T, label string, err error, code StatusCode, family EngineErrorFamily, kind string) StatusError {
	t.Helper()
	st := requireStatusCode(t, label, err, code)
	if st.Engine == nil {
		t.Fatalf("%s: missing structured EngineError payload (detail=%q)", label, st.Detail)
	}
	if st.Engine.Family != family {
		t.Fatalf("%s: engine family = %v (%q), want %v", label, st.Engine.Family, st.Engine.FamilyName, family)
	}
	if st.Engine.Kind != kind {
		t.Fatalf("%s: engine kind = %q, want %q", label, st.Engine.Kind, kind)
	}
	return st
}

func TestARAIMRefusesOutOfRangeInputs(t *testing.T) {
	invSqrt3 := 1.0 / math.Sqrt(3.0)
	geometry := ARAIMGeometry{
		Rows: []ARAIMRow{
			{SatelliteID: "G01", LineOfSight: LineOfSight{EX: invSqrt3, EY: invSqrt3, EZ: invSqrt3}, System: uint32(GNSSSystemGPS), ElevationRad: math.Pi / 2},
			{SatelliteID: "G02", LineOfSight: LineOfSight{EX: invSqrt3, EY: -invSqrt3, EZ: -invSqrt3}, System: uint32(GNSSSystemGPS), ElevationRad: math.Pi / 2},
			{SatelliteID: "G03", LineOfSight: LineOfSight{EX: -invSqrt3, EY: invSqrt3, EZ: -invSqrt3}, System: uint32(GNSSSystemGPS), ElevationRad: math.Pi / 2},
			{SatelliteID: "G04", LineOfSight: LineOfSight{EX: -invSqrt3, EY: -invSqrt3, EZ: invSqrt3}, System: uint32(GNSSSystemGPS), ElevationRad: math.Pi / 2},
		},
		Receiver:     Geodetic{LatitudeRad: 0, LongitudeRad: 0, HeightM: 0},
		ClockSystems: []uint32{uint32(GNSSSystemGPS)},
	}
	baseConst := ARAIMConstellationISM{
		System:                        uint32(GNSSSystemGPS),
		ConstellationFaultProbability: 0.0,
		DefaultSatellite: ARAIMSatelliteModel{
			SigmaURAM:                 2.0,
			SigmaUREM:                 1.0,
			NominalBiasM:              0.25,
			SatelliteFaultProbability: 0.0,
		},
	}
	baseISM := ARAIMISM{Constellations: []ARAIMConstellationISM{baseConst}}
	baseAlloc := ARAIMAllocation{
		PHMITotal:             1e-7,
		PHMIVertical:          9.8e-8,
		PHMIHorizontal:        2e-9,
		PFAVertical:           3.9e-6,
		PFAHorizontal:         9e-8,
		PThresholdUnmonitored: 0.0,
		PEMT:                  1e-5,
		MaxFaultOrder:         0,
	}

	// Out-of-range sigmas, biases, and tiny nonzero priors return invalid_ism.
	badConstellations := []struct {
		name  string
		build func(ARAIMConstellationISM) ARAIMConstellationISM
	}{
		{"sigma_ura > 1e30", func(c ARAIMConstellationISM) ARAIMConstellationISM { c.DefaultSatellite.SigmaURAM = 1e31; return c }},
		{"effective_sigma_int < 1e-30", func(c ARAIMConstellationISM) ARAIMConstellationISM {
			c.DefaultSatellite.HasEffectiveIntegrity = true
			c.DefaultSatellite.EffectiveIntegrityM = 1e-31
			c.DefaultSatellite.HasEffectiveAccuracy = true
			c.DefaultSatellite.EffectiveAccuracyM = 1.0
			return c
		}},
		{"b_nom > 1e30", func(c ARAIMConstellationISM) ARAIMConstellationISM { c.DefaultSatellite.NominalBiasM = 1e31; return c }},
		{"p_sat < 1e-100", func(c ARAIMConstellationISM) ARAIMConstellationISM {
			c.DefaultSatellite.SatelliteFaultProbability = 1e-101
			return c
		}},
		{"p_const < 1e-100", func(c ARAIMConstellationISM) ARAIMConstellationISM {
			c.ConstellationFaultProbability = 1e-101
			return c
		}},
	}
	for _, tc := range badConstellations {
		ism := ARAIMISM{Constellations: []ARAIMConstellationISM{tc.build(baseConst)}}
		res, err := RunARAIM(geometry, ism, baseAlloc)
		if res != nil {
			_ = res.Close()
		}
		requireStatusEngineError(t, "RunARAIM/"+tc.name, err, StatusInvalidArgument, EngineErrorFamilyAraim, "invalid_ism")
	}

	// Geometry sigma ratio > 1e15 across satellites returns invalid_ism.
	ratioISM := ARAIMISM{
		Constellations: []ARAIMConstellationISM{baseConst},
		Satellites: []ARAIMSatelliteISM{
			{
				SatelliteID: "G01",
				Model: ARAIMSatelliteModel{
					SigmaURAM: 1, SigmaUREM: 1,
					HasEffectiveIntegrity: true, EffectiveIntegrityM: 1e-10,
					HasEffectiveAccuracy: true, EffectiveAccuracyM: 1.0,
				},
			},
			{
				SatelliteID: "G02",
				Model: ARAIMSatelliteModel{
					SigmaURAM: 1, SigmaUREM: 1,
					HasEffectiveIntegrity: true, EffectiveIntegrityM: 1e6,
					HasEffectiveAccuracy: true, EffectiveAccuracyM: 1.0,
				},
			},
		},
	}
	res, err := ARAIMWithAlgorithm(geometry, ratioISM, baseAlloc, ARAIMAlgorithmConservative)
	if res != nil {
		_ = res.Close()
	}
	requireStatusEngineError(t, "ARAIMWithAlgorithm/sigma_ratio", err, StatusInvalidArgument, EngineErrorFamilyAraim, "invalid_ism")

	// Invalid allocations return invalid_allocation.
	badAllocations := []struct {
		name  string
		build func(ARAIMAllocation) ARAIMAllocation
	}{
		{"both phmi zero", func(a ARAIMAllocation) ARAIMAllocation { a.PHMIVertical = 0; a.PHMIHorizontal = 0; return a }},
		{"tiny phmi", func(a ARAIMAllocation) ARAIMAllocation {
			a.PHMITotal = 1e-101
			a.PHMIVertical = 1e-101
			a.PHMIHorizontal = 0
			return a
		}},
		{"tiny p_threshold_unmonitored", func(a ARAIMAllocation) ARAIMAllocation { a.PThresholdUnmonitored = 1e-101; return a }},
		{"tiny p_emt", func(a ARAIMAllocation) ARAIMAllocation { a.PEMT = 1e-101; return a }},
		{"tiny pfa_vert", func(a ARAIMAllocation) ARAIMAllocation { a.PFAVertical = 1e-101; return a }},
	}
	for _, tc := range badAllocations {
		det, err := ARAIMDetailed(geometry, baseISM, tc.build(baseAlloc), ARAIMAlgorithmConservative)
		if det != nil {
			_ = det.Close()
		}
		requireStatusEngineError(t, "ARAIMDetailed/"+tc.name, err, StatusInvalidArgument, EngineErrorFamilyAraim, "invalid_allocation")
	}

	// Zero PFA on active axes is accepted when no fault modes are monitored.
	zeroPFA := baseAlloc
	zeroPFA.PFAVertical = 0.0
	zeroPFA.PFAHorizontal = 0.0
	okRes := orbitalResource[*ARAIMResult](t)(RunARAIM(geometry, baseISM, zeroPFA))
	summary := orbitalResult[ARAIMSummary](t)(okRes.Summary())
	if math.IsNaN(summary.VPLM) || math.IsInf(summary.VPLM, 0) || math.IsNaN(summary.HPLM) || math.IsInf(summary.HPLM, 0) {
		t.Fatalf("zero PFA summary has non-finite protection levels: %+v", summary)
	}
}

// Without G07 the other six satellites lie on one cone around the zenith, which
// does not determine a position, so no protection level exists.
func TestARAIMSatellitesOnOneConeGiveNoLevel(t *testing.T) {
	// Receiver on the equator at a longitude of 30 degrees, elevation 40 degrees.
	receiver := Geodetic{LongitudeRad: math.Pi / 6}
	sinLon, cosLon := math.Sincos(receiver.LongitudeRad)
	look := func(azimuthDeg, elevationDeg float64) LineOfSight {
		sinAz, cosAz := math.Sincos(azimuthDeg * math.Pi / 180)
		sinEl, cosEl := math.Sincos(elevationDeg * math.Pi / 180)
		east, north, up := cosEl*sinAz, cosEl*cosAz, sinEl
		return LineOfSight{EX: up*cosLon - east*sinLon, EY: up*sinLon + east*cosLon, EZ: north}
	}
	geometry := ARAIMGeometry{Receiver: receiver, ClockSystems: []uint32{uint32(GNSSSystemGPS)}}
	for i, azimuth := range []float64{10, 65, 130, 190, 250, 305} {
		geometry.Rows = append(geometry.Rows, ARAIMRow{SatelliteID: fmt.Sprintf("G%02d", i+1),
			LineOfSight: look(azimuth, 40), System: uint32(GNSSSystemGPS), ElevationRad: 40 * math.Pi / 180})
	}
	geometry.Rows = append(geometry.Rows, ARAIMRow{SatelliteID: "G07",
		LineOfSight: look(100, 80), System: uint32(GNSSSystemGPS), ElevationRad: 80 * math.Pi / 180})
	ism := ARAIMISM{Constellations: []ARAIMConstellationISM{{System: uint32(GNSSSystemGPS),
		DefaultSatellite: ARAIMSatelliteModel{SigmaURAM: 1, SigmaUREM: 0.5, NominalBiasM: 0.5, SatelliteFaultProbability: 1e-5}}}}
	allocation := orbitalResult[ARAIMAllocation](t)(ARAIMAllocationLPV200())

	for _, algorithm := range []ARAIMAlgorithm{ARAIMAlgorithmConservative, ARAIMAlgorithmAddFirstPass, ARAIMAlgorithmMAASTAutomatic} {
		detailed := orbitalResource[*ARAIMDetailedResult](t)(ARAIMDetailed(geometry, ism, allocation, algorithm))
		result := orbitalResource[*ARAIMResult](t)(detailed.Result())
		summary := orbitalResult[ARAIMSummary](t)(result.Summary())
		if summary.Available || !math.IsInf(summary.HPLM, 1) || !math.IsInf(summary.VPLM, 1) {
			t.Fatalf("algorithm %d: %+v", algorithm, summary)
		}
		statuses := orbitalResult[[]FaultModeStatus](t)(detailed.ModeStatuses())
		modes := orbitalResult[[]ARAIMFaultMode](t)(result.FaultModes())
		found := false
		for i, mode := range modes {
			excluded := orbitalResult[[]string](t)(result.ExcludedSatellites(i))
			if len(excluded) != 1 {
				continue
			}
			cone := excluded[0] == "G07"
			found = found || cone
			if mode.Monitorable == cone || (statuses[i] == FaultModeStatusUnmonitorable) != cone {
				t.Fatalf("algorithm %d without %s: monitorable %v, status %d", algorithm, excluded[0], mode.Monitorable, statuses[i])
			}
		}
		if !found {
			t.Fatalf("algorithm %d: no fault mode of G07", algorithm)
		}
	}
}

func TestReliabilityFromARAIMEffectiveSigmaBounds(t *testing.T) {
	invSqrt3 := 1.0 / math.Sqrt(3.0)
	geometry := ARAIMGeometry{
		Rows: []ARAIMRow{
			{SatelliteID: "G01", LineOfSight: LineOfSight{EX: invSqrt3, EY: invSqrt3, EZ: invSqrt3}, System: uint32(GNSSSystemGPS), ElevationRad: math.Pi / 2},
			{SatelliteID: "G02", LineOfSight: LineOfSight{EX: invSqrt3, EY: -invSqrt3, EZ: -invSqrt3}, System: uint32(GNSSSystemGPS), ElevationRad: math.Pi / 2},
			{SatelliteID: "G03", LineOfSight: LineOfSight{EX: -invSqrt3, EY: invSqrt3, EZ: -invSqrt3}, System: uint32(GNSSSystemGPS), ElevationRad: math.Pi / 2},
			{SatelliteID: "G04", LineOfSight: LineOfSight{EX: -invSqrt3, EY: -invSqrt3, EZ: invSqrt3}, System: uint32(GNSSSystemGPS), ElevationRad: math.Pi / 2},
			{SatelliteID: "G05", LineOfSight: LineOfSight{EX: 0.2, EY: 0.6, EZ: 0.7745966692414834}, System: uint32(GNSSSystemGPS), ElevationRad: math.Pi / 2},
		},
		Receiver:     Geodetic{LatitudeRad: 0, LongitudeRad: 0, HeightM: 0},
		ClockSystems: []uint32{uint32(GNSSSystemGPS)},
	}
	options, err := DefaultReliabilityOptions()
	if err != nil {
		t.Fatal(err)
	}

	rejected := []struct {
		name  string
		model ARAIMSatelliteModel
	}{
		{"effective int & acc < 1e-30", ARAIMSatelliteModel{SigmaURAM: 2, SigmaUREM: 1, HasEffectiveIntegrity: true, EffectiveIntegrityM: 1e-31, HasEffectiveAccuracy: true, EffectiveAccuracyM: 1e-31, NominalBiasM: 0.25}},
		{"effective acc < 1e-30", ARAIMSatelliteModel{SigmaURAM: 2, SigmaUREM: 1, HasEffectiveIntegrity: true, EffectiveIntegrityM: 1, HasEffectiveAccuracy: true, EffectiveAccuracyM: 1e-31, NominalBiasM: 0.25}},
		{"effective int & acc > 1e30", ARAIMSatelliteModel{SigmaURAM: 2, SigmaUREM: 1, HasEffectiveIntegrity: true, EffectiveIntegrityM: 1e31, HasEffectiveAccuracy: true, EffectiveAccuracyM: 1e31, NominalBiasM: 0.25}},
		{"effective int > 1e30", ARAIMSatelliteModel{SigmaURAM: 2, SigmaUREM: 1, HasEffectiveIntegrity: true, EffectiveIntegrityM: 1e31, HasEffectiveAccuracy: true, EffectiveAccuracyM: 1, NominalBiasM: 0.25}},
		{"derived sigma_ura > 1e30", ARAIMSatelliteModel{SigmaURAM: 1e31, SigmaUREM: 1, NominalBiasM: 0.25}},
		{"effective acc > int", ARAIMSatelliteModel{SigmaURAM: 2, SigmaUREM: 1, HasEffectiveIntegrity: true, EffectiveIntegrityM: 1, HasEffectiveAccuracy: true, EffectiveAccuracyM: 2, NominalBiasM: 0.25}},
	}
	for _, tc := range rejected {
		ism := ARAIMISM{Constellations: []ARAIMConstellationISM{{System: uint32(GNSSSystemGPS), DefaultSatellite: tc.model}}}
		rep, err := ReliabilityFromARAIM(geometry, ism, options)
		if rep != nil {
			_ = rep.Close()
		}
		requireStatusEngineError(t, "ReliabilityFromARAIM/"+tc.name, err, StatusInvalidArgument, EngineErrorFamilyAraim, "invalid_ism")
	}

	// Non-positive elevation is refused as invalid_ism.
	badElGeom := geometry
	badElGeom.Rows = append([]ARAIMRow(nil), geometry.Rows...)
	badElGeom.Rows[0].ElevationRad = 0.0
	validISM := ARAIMISM{Constellations: []ARAIMConstellationISM{{System: uint32(GNSSSystemGPS), DefaultSatellite: ARAIMSatelliteModel{SigmaURAM: 2, SigmaUREM: 1, NominalBiasM: 0.25}}}}
	if rep, err := ReliabilityFromARAIM(badElGeom, validISM, options); err == nil {
		_ = rep.Close()
		t.Fatal("ReliabilityFromARAIM accepted zero elevation")
	} else {
		requireStatusEngineError(t, "ReliabilityFromARAIM/zero_elevation", err, StatusInvalidArgument, EngineErrorFamilyAraim, "invalid_ism")
	}

	// Inclusive [1e-30, 1e30] m effective range-sigma endpoints succeed.
	for _, sigma := range []float64{1e-30, 1e30} {
		ism := ARAIMISM{Constellations: []ARAIMConstellationISM{{
			System: uint32(GNSSSystemGPS),
			DefaultSatellite: ARAIMSatelliteModel{
				SigmaURAM: 2, SigmaUREM: 1,
				HasEffectiveIntegrity: true, EffectiveIntegrityM: sigma,
				HasEffectiveAccuracy: true, EffectiveAccuracyM: sigma,
				NominalBiasM: 0.25,
			},
		}}}
		rep := orbitalResource[*ReliabilityReport](t)(ReliabilityFromARAIM(geometry, ism, options))
		summary := orbitalResult[ReliabilitySummary](t)(rep.Summary())
		if summary.ObservationCount != len(geometry.Rows) {
			t.Fatalf("ReliabilityFromARAIM(sigma=%g) ObservationCount = %d, want %d", sigma, summary.ObservationCount, len(geometry.Rows))
		}
	}
}

func TestNRLMSISE00DomainLimitsAndApHistoryBitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "request_options.json"), "atmosphere_ap_history")

	// Domain limits: doy outside 1..=366, lat outside [-90, 90], negative ap_array.
	base := DefaultAtmosphereInput()
	base.Year = 2024
	base.DayOfYear = 100
	base.Second = 3600.0
	base.AltitudeKm = 400.0
	base.LatitudeDeg = 30.0
	base.LongitudeDeg = -90.0

	checkAtmError := func(label string, in AtmosphereInput, wantKind, wantField string) {
		t.Helper()
		_, err := NRLMSISE00(in)
		st := requireStatusEngineError(t, label, err, StatusInvalidArgument, EngineErrorFamilyAtmosphere, wantKind)
		gotField, ok := st.Engine.TypedFields["field"]
		if !ok || gotField.Kind != EngineJSONString || gotField.String != wantField {
			t.Fatalf("%s: error field = %+v, want %q", label, gotField, wantField)
		}
	}

	for _, badDOY := range []int{-1, 0, 367} {
		in := base
		in.DayOfYear = badDOY
		checkAtmError("doy", in, "out_of_domain", "doy")
	}
	for _, badLat := range []float64{-90.001, 90.001} {
		in := base
		in.LatitudeDeg = badLat
		checkAtmError("g_lat", in, "out_of_domain", "g_lat")
	}
	negAp := base
	negAp.HasApArray = true
	negAp.ApArray = [7]float64{4, 4, -1, 4, 4, 4, 4}
	checkAtmError("ap_array/negative", negAp, "out_of_domain", "ap_array")

	for _, badAp := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		in := base
		in.HasApArray = true
		in.ApArray = [7]float64{4, 4, badAp, 4, 4, 4, 4}
		checkAtmError("ap_array/non_finite", in, "non_finite_input", "ap_array")
	}

	// Inactive ApArray is not validated when HasApArray is false.
	ignoredAp := base
	ignoredAp.HasApArray = false
	ignoredAp.ApArray = [7]float64{math.NaN(), math.Inf(1), -1, 0, 0, 0, 0}
	if out, err := NRLMSISE00(ignoredAp); err != nil || out.DensityKgM3 <= 0 || out.TemperatureK <= 0 {
		t.Fatalf("NRLMSISE00(HasApArray=false with invalid ApArray) = (%+v, %v)", out, err)
	}

	// Inclusive domain endpoints succeed.
	for _, tc := range []struct {
		doy int
		lat float64
	}{{1, -90.0}, {366, 90.0}} {
		in := base
		in.DayOfYear = tc.doy
		in.LatitudeDeg = tc.lat
		out, err := NRLMSISE00(in)
		if err != nil || out.DensityKgM3 <= 0 || out.TemperatureK <= 0 {
			t.Fatalf("NRLMSISE00(doy=%d, lat=%g) = (%+v, %v)", tc.doy, tc.lat, out, err)
		}
	}

	// 3-hour Ap-history mode matches engine gtd7d(switches[9] = -1) by bits and differs from daily scalar Ap.
	quiet := DefaultAtmosphereInput()
	quiet.Year = 2020
	quiet.DayOfYear = 175
	quiet.Second = 43200.0
	quiet.AltitudeKm = 400.0
	quiet.LatitudeDeg = 55.0
	quiet.LongitudeDeg = 12.0

	storm := quiet
	storm.HasApArray = true
	storm.ApArray = [7]float64{100, 80, 90, 110, 70, 60, 50}

	stormMod := storm
	stormMod.ApArray[6] = 200.0

	stormLST := storm
	stormLST.HasLST = true
	stormLST.LST = 14.25

	quietOut, err := NRLMSISE00(quiet)
	if err != nil {
		t.Fatal(err)
	}
	stormOut, err := NRLMSISE00(storm)
	if err != nil {
		t.Fatal(err)
	}
	stormModOut, err := NRLMSISE00(stormMod)
	if err != nil {
		t.Fatal(err)
	}
	stormLSTOut, err := NRLMSISE00(stormLST)
	if err != nil {
		t.Fatal(err)
	}

	checkAtm := func(name string, got AtmosphereOutput) {
		t.Helper()
		requireBit(t, name+".density_kg_m3", got.DensityKgM3, jsonAt(t, fx, name, "density_kg_m3"))
		requireBit(t, name+".temperature_k", got.TemperatureK, jsonAt(t, fx, name, "temperature_k"))
	}
	checkAtm("quiet", quietOut)
	checkAtm("storm", stormOut)
	checkAtm("storm_modified", stormModOut)
	checkAtm("storm_explicit_lst", stormLSTOut)

	if math.Float64bits(stormOut.DensityKgM3) == math.Float64bits(quietOut.DensityKgM3) ||
		math.Float64bits(stormOut.TemperatureK) == math.Float64bits(quietOut.TemperatureK) {
		t.Fatalf("Ap-history mode did not differ from daily scalar Ap: quiet=%+v storm=%+v", quietOut, stormOut)
	}
	if stormOut.DensityKgM3 <= quietOut.DensityKgM3 {
		t.Fatalf("storm density %g not greater than quiet density %g", stormOut.DensityKgM3, quietOut.DensityKgM3)
	}
	if math.Float64bits(stormModOut.DensityKgM3) == math.Float64bits(stormOut.DensityKgM3) {
		t.Fatalf("modifying trailing ApArray[6] did not alter density: %+v vs %+v", stormModOut, stormOut)
	}
}

func TestCWPropagateZeroElapsedAndOverflowRefusal(t *testing.T) {
	in := CartesianState{
		EpochTDBSeconds: 1234.5,
		PositionKm:      [3]float64{0.125, -0.5, 0.25},
		VelocityKmPerS:  [3]float64{-1e-4, 2e-4, -3e-4},
	}
	got, err := CWPropagate(in, 0.001, 0.0)
	if err != nil {
		t.Fatalf("CWPropagate(dt=0): %v", err)
	}
	for i := 0; i < 3; i++ {
		if math.Float64bits(got.PositionKm[i]) != math.Float64bits(in.PositionKm[i]) {
			t.Fatalf("CWPropagate(dt=0) pos[%d] bits differ", i)
		}
		if math.Float64bits(got.VelocityKmPerS[i]) != math.Float64bits(in.VelocityKmPerS[i]) {
			t.Fatalf("CWPropagate(dt=0) vel[%d] bits differ", i)
		}
	}

	huge := CartesianState{PositionKm: [3]float64{1e308, 0, 0}}
	_, err = CWPropagate(huge, 0.001, 1000.0)
	requireStatusEngineError(t, "CWPropagate/overflow", err, StatusInvalidArgument, EngineErrorFamilyRtnFrame, "invalid_input")
	var st *StatusError
	if !errors.As(err, &st) {
		t.Fatalf("CWPropagate overflow error %T is not *StatusError", err)
	}
}
