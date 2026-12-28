//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"fmt"
	"math"
	"testing"
)

func pppRAIMResidual(satellite string, codeM float64) PPPFloatResidual {
	return PPPFloatResidual{SatelliteID: satellite, AmbiguityID: satellite, CodeM: codeM, CodeWeight: 1, PhaseWeight: 1}
}

func pppRAIMThreshold(t *testing.T, threshold float64) PPPRAIMConfig {
	t.Helper()
	config, err := DefaultPPPRAIMConfig()
	if err != nil {
		t.Fatal(err)
	}
	config.HasChiSquareThreshold, config.ChiSquareThreshold = true, threshold
	return config
}

// pppRAIMBits checks a pair of bounds against engine reference bit patterns.
func pppRAIMBits(t *testing.T, label string, got PPPRAIMProtectionLevels, err error, hpl, vpl uint64) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", label, err)
	}
	if math.Float64bits(got.HPLM) != hpl || math.Float64bits(got.VPLM) != vpl {
		t.Fatalf("%s = %#x / %#x, want %#x / %#x", label, math.Float64bits(got.HPLM), math.Float64bits(got.VPLM), hpl, vpl)
	}
}

func TestPPPRAIMGlobalTestValuesAndRefusals(t *testing.T) {
	defaults, err := DefaultPPPRAIMConfig()
	if err != nil {
		t.Fatal(err)
	}
	if defaults != (PPPRAIMConfig{FalseAlarmProbability: 0.001, MissedDetectionProbability: 0.001, MeasurementSigmaM: 1}) {
		t.Fatalf("RAIM defaults = %+v", defaults)
	}
	rows := []PPPFloatResidual{pppRAIMResidual("G01", 1), pppRAIMResidual("G02", 2), pppRAIMResidual("G03", 3)}
	config := pppRAIMThreshold(t, 20)
	result, err := PPPRAIMGlobalTest(rows, 5, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, result)
	values, err := result.Values()
	if err != nil {
		t.Fatal(err)
	}
	if values.Status != PPPRAIMStatusPassed || values.Detected || values.TestStatistic != 14 || !values.HasThreshold || values.Threshold != 20 || values.Redundancy != 1 {
		t.Fatalf("global test = %+v", values)
	}
	if len(values.SatelliteStatistics) != 0 || values.HasMostLikelyFault || values.HasHPLM || values.HasVPLM {
		t.Fatalf("global test without geometry carries geometry outputs: %+v", values)
	}
	same, err := PPPRAIMGlobalTest(rows, 5, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, same)
	if equal, err := result.Equal(same); err != nil || !equal {
		t.Fatalf("repeat equality = %v, %v", equal, err)
	}
	other, err := PPPRAIMGlobalTest(rows, 6, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, other)
	if equal, err := result.Equal(other); err != nil || equal {
		t.Fatalf("different state count compares equal: %v, %v", equal, err)
	}
	detected, err := PPPRAIMGlobalTest(rows, 5, pppRAIMThreshold(t, 10))
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, detected)
	if values, err := detected.Values(); err != nil || values.Status != PPPRAIMStatusFaultDetected || !values.Detected || values.TestStatistic != 14 {
		t.Fatalf("detected global test = %+v, %v", values, err)
	}

	single, err := PPPRAIMGlobalTest([]PPPFloatResidual{pppRAIMResidual("G01", 0)}, 1, pppRAIMThreshold(t, 10))
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, single)
	if values, err := single.Values(); err != nil || values.Status != PPPRAIMStatusPassed || values.Detected || values.TestStatistic != 0 || values.Threshold != 10 || values.Redundancy != 1 {
		t.Fatalf("single-row global test = %+v, %v", values, err)
	}

	invalid := config
	invalid.MeasurementSigmaM = -1
	_, err = PPPRAIMGlobalTest(rows, 5, invalid)
	pppFieldRefusal(t, err, EngineErrorFamilyPPPRaim, "invalid_config", "measurement_sigma_m", "must be positive and finite")
	invalid = config
	invalid.FalseAlarmProbability = 1
	_, err = PPPRAIMGlobalTest(rows, 5, invalid)
	pppFieldRefusal(t, err, EngineErrorFamilyPPPRaim, "invalid_config", "false_alarm_probability", "must be inside (0, 1)")
	weightless := pppRAIMResidual("G01", 0)
	weightless.CodeWeight = 0
	_, err = PPPRAIMGlobalTest([]PPPFloatResidual{weightless}, 1, config)
	pppFieldRefusal(t, err, EngineErrorFamilyPPPRaim, "invalid_residual", "code_weight", "")

	if text, err := PPPRAIMErrorSingularGeometry.Text(); err != nil || text != "singular RAIM geometry" {
		t.Fatalf("RAIM text = %q, %v", text, err)
	}
	if text, err := PPPRAIMErrorUnsupportedDOF.Text(); err != nil || text != "RAIM degrees of freedom 100001 exceed supported maximum 100000" {
		t.Fatalf("RAIM text = %q, %v", text, err)
	}
	if text, err := PPPRAIMFDEErrorRAIM.Text(); err != nil || text != "PPP FDE RAIM check failed: singular RAIM geometry" {
		t.Fatalf("exclusion text = %q, %v", text, err)
	}
	var status *StatusError
	if _, err := PPPRAIMErrorKind(8).Text(); !errors.As(err, &status) || status.Code != StatusInvalidArgument {
		t.Fatalf("unknown RAIM kind error = %v", err)
	}
	if _, err := PPPRAIMFDEErrorKind(2).Text(); !errors.As(err, &status) || status.Code != StatusInvalidArgument {
		t.Fatalf("unknown exclusion kind error = %v", err)
	}
}

func TestPPPRAIMGeometryStatisticsAndProtection(t *testing.T) {
	third := 1 / math.Sqrt(3)
	geometry := []PPPRAIMGeometryRow{
		{SatelliteID: "G01", LineOfSight: LineOfSight{EX: 1}},
		{SatelliteID: "G02", LineOfSight: LineOfSight{EX: -1}},
		{SatelliteID: "G03", LineOfSight: LineOfSight{EY: 1}},
		{SatelliteID: "G04", LineOfSight: LineOfSight{EZ: 1}},
		{SatelliteID: "G05", LineOfSight: LineOfSight{EX: third, EY: third, EZ: third}},
	}
	residuals := make([]PPPFloatResidual, len(geometry))
	for index, row := range geometry {
		residuals[index] = pppRAIMResidual(row.SatelliteID, 0)
	}
	config := pppRAIMThreshold(t, 10)
	result, err := PPPRAIMGlobalTestWithGeometry(residuals, geometry, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, result)
	values, err := result.Values()
	if err != nil {
		t.Fatal(err)
	}
	if values.Status != PPPRAIMStatusPassed || values.TestStatistic != 0 || values.Redundancy != 1 || values.HasMostLikelyFault || values.MostLikelyFault != "" || len(values.SatelliteStatistics) != 5 {
		t.Fatalf("geometry global test = %+v", values)
	}
	for index, statistic := range values.SatelliteStatistics {
		if statistic.SatelliteID != geometry[index].SatelliteID || statistic.Statistic != 0 {
			t.Fatalf("statistic %d = %+v", index, statistic)
		}
	}
	identification, err := PPPRAIMPerSatelliteStatistics(residuals, geometry, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, identification)
	identified, err := identification.Values()
	if err != nil || identified.HasMostLikelyFault || len(identified.Statistics) != 5 {
		t.Fatalf("identification = %+v, %v", identified, err)
	}
	for index, statistic := range identified.Statistics {
		if statistic.SatelliteID != geometry[index].SatelliteID || !statistic.CodeTestable || statistic.PhaseTestable {
			t.Fatalf("identified statistic %d = %+v", index, statistic)
		}
	}
	if equal, err := identification.Equal(identification); err != nil || !equal {
		t.Fatalf("identification self equality = %v, %v", equal, err)
	}

	// A code fault on one satellite is detected and identified.
	faulted := append([]PPPFloatResidual(nil), residuals...)
	faulted[2].CodeM = 50
	faultResult, err := PPPRAIMGlobalTestWithGeometry(faulted, geometry, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, faultResult)
	faultValues, err := faultResult.Values()
	if err != nil || faultValues.Status != PPPRAIMStatusFaultDetected || !faultValues.Detected || faultValues.TestStatistic != 2500 || !faultValues.HasMostLikelyFault || faultValues.MostLikelyFault != "G03" {
		t.Fatalf("faulted global test = %+v, %v", faultValues, err)
	}
	faultIdentification, err := PPPRAIMPerSatelliteStatistics(faulted, geometry, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, faultIdentification)
	if values, err := faultIdentification.Values(); err != nil || !values.HasMostLikelyFault || values.MostLikelyFault != "G03" {
		t.Fatalf("fault identification = %+v, %v", values, err)
	}
	if equal, err := identification.Equal(faultIdentification); err != nil || equal {
		t.Fatalf("identification inequality = %v, %v", equal, err)
	}
	if equal, err := result.Equal(faultResult); err != nil || equal {
		t.Fatalf("result inequality = %v, %v", equal, err)
	}

	receiver := Geodetic{LatitudeRad: 0.7, LongitudeRad: -1.2}
	unit, err := PPPRAIMFaultFreeAccuracyBounds(geometry, []float64{1, 1, 1, 1, 1}, receiver, config)
	pppRAIMBits(t, "unit accuracy bounds", unit, err, 0x4012bd3c2d193ea7, 0x4009d6213b645437)

	_, err = PPPRAIMGlobalTestWithGeometry(residuals, geometry[1:], config)
	pppFieldRefusal(t, err, EngineErrorFamilyPPPRaim, "invalid_geometry", "geometry", "")
	_, err = PPPRAIMPerSatelliteStatistics(residuals, geometry[1:], config)
	_ = pppEngineRefusal(t, err, EngineErrorFamilyPPPRaim, "invalid_geometry")
	_, err = ComputePPPRAIMProtectionLevels(geometry[:2], receiver, config)
	pppFieldRefusal(t, err, EngineErrorFamilyPPPRaim, "invalid_geometry", "geometry", "protection levels require positive redundancy")
	var status *StatusError
	if _, err := ComputePPPRAIMProtectionLevelsWithWeights(geometry, []float64{1}, receiver, config); !errors.As(err, &status) || status.Code != StatusInvalidArgument {
		t.Fatalf("weight count error = %v", err)
	}
	if _, err := PPPRAIMFaultFreeAccuracyBounds(geometry, nil, receiver, config); !errors.As(err, &status) || status.Code != StatusInvalidArgument {
		t.Fatalf("weight count error = %v", err)
	}

	if equal, err := geometry[0].Equal(geometry[0]); err != nil || !equal {
		t.Fatalf("geometry row equality = %v, %v", equal, err)
	}
	if equal, err := geometry[0].Equal(geometry[1]); err != nil || equal {
		t.Fatalf("geometry row inequality = %v, %v", equal, err)
	}
}

func TestPPPRAIMProtectionLevelsMatchEngineReference(t *testing.T) {
	lines := [][3]float64{
		{0.6344032590235116, 0.46455589189480495, 0.6178351950529927},
		{-0.768437944530727, 0.4248832010764284, 0.4785158208966958},
		{0.39884251403596477, -0.7774239880720021, 0.48635027682493903},
		{-0.6862316055536619, -0.5303441482709921, 0.49781650026285734},
		{0.6848692875740128, -0.4734637628313619, 0.5538827711920927},
		{-0.5179745434021694, 0.7419074039750468, 0.42576493081784084},
	}
	geometry := make([]PPPRAIMGeometryRow, len(lines))
	for index, line := range lines {
		geometry[index] = PPPRAIMGeometryRow{SatelliteID: fmt.Sprintf("G0%d", index+1), LineOfSight: LineOfSight{EX: line[0], EY: line[1], EZ: line[2]}}
	}
	weights := []float64{0.1, 0.2, 0.15, 0.3, 0.12, 0.25}
	receiver := Geodetic{LatitudeRad: 0.9729221285256829, LongitudeRad: 0.21862976222017672}
	config, err := DefaultPPPRAIMConfig()
	if err != nil {
		t.Fatal(err)
	}
	unweighted, err := ComputePPPRAIMProtectionLevels(geometry, receiver, config)
	pppRAIMBits(t, "protection levels", unweighted, err, 0x404cf1a74bb8928a, 0x405257bbfa737e22)
	weighted, err := ComputePPPRAIMProtectionLevelsWithWeights(geometry, weights, receiver, config)
	pppRAIMBits(t, "weighted protection levels", weighted, err, 0x4073a217b717f7a6, 0x407d24355786b1f3)
	accuracy, err := PPPRAIMFaultFreeAccuracyBounds(geometry, weights, receiver, config)
	pppRAIMBits(t, "accuracy bounds", accuracy, err, 0x405e0bc04fc1c1a5, 0x40646b0ea7667ac0)
}

func TestPPPRAIMDegreesOfFreedomLimit(t *testing.T) {
	base := []LineOfSight{{EX: 1}, {EY: 1}, {EZ: 1}, {EX: -1, EY: -1, EZ: -1}}
	geometry := make([]PPPRAIMGeometryRow, 100005)
	for index := range geometry {
		geometry[index] = PPPRAIMGeometryRow{SatelliteID: fmt.Sprintf("G%02d", index%4+1), LineOfSight: base[index%4]}
	}
	config, err := DefaultPPPRAIMConfig()
	if err != nil {
		t.Fatal(err)
	}
	_, err = ComputePPPRAIMProtectionLevels(geometry, Geodetic{}, config)
	refusal := pppEngineRefusal(t, err, EngineErrorFamilyPPPRaim, "unsupported_dof")
	var fields struct {
		DOF int `json:"dof"`
		Max int `json:"max"`
	}
	if err := refusal.UnmarshalFields(&fields); err != nil || fields.DOF != 100001 || fields.Max != 100000 {
		t.Fatalf("degrees-of-freedom refusal = %+v, %v", fields, err)
	}
}

func TestPPPRAIMExclusionSolveMatchesFloatEpoch(t *testing.T) {
	sp3, config, _, _ := pppFixture(t)
	raim, err := DefaultPPPRAIMConfig()
	if err != nil {
		t.Fatal(err)
	}
	reference, err := SolvePPPFloatEpoch(sp3, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, reference)
	for name, solve := range map[string]func(EphemerisSource, PPPFloatConfig, PPPRAIMConfig) (*PPPRAIMFDEResult, error){"exclusion": PPPRAIMFDEFloatEpoch, "solve": SolvePPPFloatEpochWithRAIM} {
		result, err := solve(sp3, config, raim)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		closeAfterTest(t, result)
		status, err := result.Status()
		if err != nil || status != PPPRAIMFDEStatusClean {
			t.Fatalf("%s status = %d, %v", name, status, err)
		}
		excluded, err := result.ExcludedSatellites()
		if err != nil || len(excluded) != 0 {
			t.Fatalf("%s excluded = %v, %v", name, excluded, err)
		}
		solution, err := result.Solution()
		if err != nil {
			t.Fatal(err)
		}
		closeAfterTest(t, solution)
		if equal, err := solution.Equal(reference); err != nil || !equal {
			t.Fatalf("%s solution differs from the float epoch solve: %v, %v", name, equal, err)
		}
		final, err := result.RAIM()
		if err != nil {
			t.Fatal(err)
		}
		closeAfterTest(t, final)
		values, err := final.Values()
		if err != nil || values.Status != PPPRAIMStatusPassed || values.Detected || values.Redundancy != 2 {
			t.Fatalf("%s final RAIM = %+v, %v", name, values, err)
		}
		residualRows, err := reference.Residuals()
		if err != nil {
			t.Fatal(err)
		}
		standalone, err := PPPRAIMGlobalTest(residualRows, 10, raim)
		if err != nil {
			t.Fatal(err)
		}
		closeAfterTest(t, standalone)
		standaloneValues, err := standalone.Values()
		if err != nil || math.Float64bits(standaloneValues.TestStatistic) != math.Float64bits(values.TestStatistic) || math.Float64bits(standaloneValues.Threshold) != math.Float64bits(values.Threshold) {
			t.Fatalf("%s final RAIM statistic %.17g / threshold %.17g, standalone %+v (%v)", name, values.TestStatistic, values.Threshold, standaloneValues, err)
		}
		if equal, err := result.Equal(result); err != nil || !equal {
			t.Fatalf("%s self equality = %v, %v", name, equal, err)
		}
	}

	// A refused float solve is reported as the exclusion solve's cause.
	weightless := config
	weightless.Weights.Code = -1
	for _, solve := range []func(EphemerisSource, PPPFloatConfig, PPPRAIMConfig) (*PPPRAIMFDEResult, error){PPPRAIMFDEFloatEpoch, SolvePPPFloatEpochWithRAIM} {
		_, err := solve(sp3, weightless, raim)
		refusal := pppEngineRefusal(t, err, EngineErrorFamilyPPPRaim, "solve")
		var fields struct {
			Cause struct {
				Kind string `json:"kind"`
			} `json:"cause"`
		}
		if err := refusal.UnmarshalFields(&fields); err != nil || fields.Cause.Kind != "invalid_input" {
			t.Fatalf("exclusion refusal cause = %+v, %v", fields, err)
		}
	}
	if _, err := PPPRAIMFDEFloatEpoch(nil, config, raim); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil SP3 error = %v", err)
	}
}

func TestPPPRAIMHandlesCloseCleanly(t *testing.T) {
	config := pppRAIMThreshold(t, 10)
	rows := []PPPFloatResidual{pppRAIMResidual("G01", 0)}
	result, err := PPPRAIMGlobalTest(rows, 1, config)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := result.Close(); err != nil {
			t.Fatal(err)
		}
	}
	closedCalls := map[string]func() error{
		"result values":        func() error { _, err := result.Values(); return err },
		"result equal":         func() error { _, err := result.Equal(result); return err },
		"identification":       func() error { _, err := (*PPPRAIMIdentification)(nil).Values(); return err },
		"identification equal": func() error { _, err := (*PPPRAIMIdentification)(nil).Equal(nil); return err },
		"exclusion status":     func() error { _, err := (*PPPRAIMFDEResult)(nil).Status(); return err },
		"exclusion excluded":   func() error { _, err := (*PPPRAIMFDEResult)(nil).ExcludedSatellites(); return err },
		"exclusion RAIM":       func() error { _, err := (*PPPRAIMFDEResult)(nil).RAIM(); return err },
		"exclusion solution":   func() error { _, err := (*PPPRAIMFDEResult)(nil).Solution(); return err },
		"exclusion equal":      func() error { _, err := (*PPPRAIMFDEResult)(nil).Equal(nil); return err },
	}
	for name, call := range closedCalls {
		if err := call(); !errors.Is(err, ErrClosed) {
			t.Errorf("%s after close = %v, want ErrClosed", name, err)
		}
	}
	if err := (*PPPRAIMIdentification)(nil).Close(); err != nil {
		t.Fatal(err)
	}
	if err := (*PPPRAIMFDEResult)(nil).Close(); err != nil {
		t.Fatal(err)
	}
}
