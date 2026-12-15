//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"slices"
	"testing"
)

func TestARAIMAlgorithmsFixture(t *testing.T) {
	fx := readReferenceFields(t, "araim")
	orbitalEqual(t, ARAIMAlgorithmConservative)(DefaultARAIMAlgorithm(), nil)
	orbitalEqual(t, ARAIMAlgorithm(1))(ARAIMAlgorithmAddFirstPass, nil)
	orbitalEqual(t, FaultModeStatus(0))(FaultModeStatusMonitored, nil)
	orbitalEqual(t, FaultModeStatus(1))(FaultModeStatusUnmonitorable, nil)
	orbitalEqual(t, FaultModeStatus(2))(FaultModeStatusRemovedInAllocation, nil)
	geometry := ARAIMGeometry{Receiver: Geodetic{LatitudeRad: .85, LongitudeRad: .15, HeightM: 100},
		ClockSystems: []uint32{uint32(GNSSSystemGPS), uint32(GNSSSystemGalileo)}}
	for _, input := range []struct {
		satellite          string
		system             GNSSSystem
		x, y, z, elevation float64
	}{
		{"G01", GNSSSystemGPS, .6, .3, .7, .7}, {"G02", GNSSSystemGPS, -.5, .5, .7, .65},
		{"G03", GNSSSystemGPS, .2, -.7, .68, .6}, {"G04", GNSSSystemGPS, -.6, -.4, .68, .55},
		{"G05", GNSSSystemGPS, .1, .1, .99, 1.2}, {"E01", GNSSSystemGalileo, .7, -.2, .68, .72},
		{"E02", GNSSSystemGalileo, -.3, .7, .65, .62}, {"E03", GNSSSystemGalileo, -.7, -.1, .7, .68},
		{"E04", GNSSSystemGalileo, .2, .65, .73, .75}, {"E05", GNSSSystemGalileo, -.1, -.7, .7, .66},
	} {
		norm := math.Sqrt(input.x*input.x + input.y*input.y + input.z*input.z)
		geometry.Rows = append(geometry.Rows, ARAIMRow{SatelliteID: input.satellite,
			System: uint32(input.system), LineOfSight: LineOfSight{EX: input.x / norm, EY: input.y / norm, EZ: input.z / norm}, ElevationRad: input.elevation})
	}
	model := ARAIMSatelliteModel{SigmaURAM: 1, SigmaUREM: .5, HasEffectiveIntegrity: true, HasEffectiveAccuracy: true,
		EffectiveIntegrityM: 1, EffectiveAccuracyM: .5, NominalBiasM: .75, SatelliteFaultProbability: 1e-5}
	ism := ARAIMISM{Constellations: []ARAIMConstellationISM{
		{System: uint32(GNSSSystemGPS), ConstellationFaultProbability: 1e-4, DefaultSatellite: model},
		{System: uint32(GNSSSystemGalileo), ConstellationFaultProbability: 1e-4, DefaultSatellite: model},
	}}
	allocation := ARAIMAllocation{PHMITotal: 1e-7, PHMIVertical: 9.8e-8, PHMIHorizontal: 2e-9,
		PFAVertical: 3.9e-6, PFAHorizontal: 9e-8, PThresholdUnmonitored: 8e-8, MaxFaultOrder: 2, PEMT: 1e-5}
	var detailedResults []*ARAIMDetailedResult
	var reports []*ARAIMResult
	for _, entry := range []struct {
		key                  string
		algorithm            ARAIMAlgorithm
		maxFaultOrder        int
		unmonitoredThreshold float64
	}{
		{"conservative", ARAIMAlgorithmConservative, 2, 8e-8},
		{"add_first_pass", ARAIMAlgorithmAddFirstPass, 2, 8e-8},
		{"maast_automatic", ARAIMAlgorithmMAASTAutomatic, 1, 1e-9},
		{"conservative_order_one", ARAIMAlgorithmConservative, 1, 1e-9},
	} {
		want := referenceField[referenceFields](t, fx, entry.key)
		allocation.MaxFaultOrder, allocation.PThresholdUnmonitored = entry.maxFaultOrder, entry.unmonitoredThreshold
		report := orbitalResource[*ARAIMResult](t)(ARAIMWithAlgorithm(geometry, ism, allocation, entry.algorithm))
		detailed := orbitalResource[*ARAIMDetailedResult](t)(ARAIMDetailed(geometry, ism, allocation, entry.algorithm))
		detailedResults = append(detailedResults, detailed)
		reports = append(reports, report)
		extracted := orbitalResource[*ARAIMResult](t)(detailed.Result())
		orbitalEqual(t, true)(report.Equal(extracted))
		orbitalEqual(t, true)(detailed.Equal(detailed))
		wantModes := referenceField[[]string](t, want, "mode_statuses")
		checkARAIMStatuses(t, detailed, wantModes)
		results := []*ARAIMResult{report, extracted}
		if entry.algorithm == DefaultARAIMAlgorithm() {
			results = append(results, orbitalResource[*ARAIMResult](t)(RunARAIM(geometry, ism, allocation)))
		}
		for _, result := range results {
			summary := orbitalResult[ARAIMSummary](t)(result.Summary())
			orbitalEqual(t, len(wantModes))(summary.FaultModeCount, nil)
			orbitalEqual(t, referenceField[bool](t, want, "available"))(summary.Available, nil)
			for key, value := range map[string]float64{"hpl_m": summary.HPLM, "vpl_m": summary.VPLM, "emt_m": summary.EMTM, "p_unmonitored": summary.PUnmonitored} {
				orbitalEqual(t, float64(referenceField[referenceFloat](t, want, key)))(value, nil)
			}
		}
	}
	orbitalEqual(t, false)(detailedResults[0].Equal(detailedResults[1]))
	orbitalEqual(t, false)(reports[0].Equal(reports[1]))
	orbitalEqual(t, false)(reports[2].Equal(reports[3]))
	geometry.Rows = geometry.Rows[:5]
	geometry.ClockSystems = geometry.ClockSystems[:1]
	ism.Constellations = ism.Constellations[:1]
	allocation.PHMITotal, allocation.PHMIVertical, allocation.PHMIHorizontal = 1e-4, 9e-5, 1e-5
	allocation.PThresholdUnmonitored = 1e-12
	allocation.MaxFaultOrder = 2
	small := orbitalResource[*ARAIMDetailedResult](t)(ARAIMDetailed(geometry, ism, allocation, ARAIMAlgorithmConservative))
	checkARAIMStatuses(t, small, referenceField[[]string](t, fx, "small_statuses"))

	_, err := ARAIMWithAlgorithm(geometry, ism, allocation, ARAIMAlgorithm(99))
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_araim_with_algorithm: invalid algorithm 99")
	_, err = ARAIMDetailed(geometry, ism, allocation, ARAIMAlgorithm(99))
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_araim_detailed: invalid algorithm 99")
}

func checkARAIMStatuses(t *testing.T, result *ARAIMDetailedResult, labels []string) {
	t.Helper()
	want := make([]FaultModeStatus, len(labels))
	for i, label := range labels {
		switch label {
		case "monitored":
			want[i] = FaultModeStatusMonitored
		case "unmonitorable":
			want[i] = FaultModeStatusUnmonitorable
		case "removed_in_allocation":
			want[i] = FaultModeStatusRemovedInAllocation
		default:
			t.Fatalf("unknown fault mode status %q", label)
		}
	}
	if got := orbitalResult[[]FaultModeStatus](t)(result.ModeStatuses()); !slices.Equal(got, want) {
		t.Fatalf("fault mode statuses = %v, want %v", got, want)
	}
}
