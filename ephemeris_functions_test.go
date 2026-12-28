//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const testLightSpeedMPerS = 299792458.0

// statesOfSP3 hands on the states of an SP3 product with the relativistic term that its
// clocks leave out.
func statesOfSP3(sp3 *SP3) *EphemerisFunctions {
	return &EphemerisFunctions{TimeScale: GPST, State: func(satellite string, t, remainder float64) (EphemerisFunctionState, error) {
		position, clock, hasClock, err := sp3.ObservableState(satellite, t+remainder)
		if err != nil {
			return EphemerisFunctionState{}, nil // no ephemeris of this satellite
		}
		before, _, _, errBefore := sp3.ObservableState(satellite, t+remainder-0.5)
		after, _, _, errAfter := sp3.ObservableState(satellite, t+remainder+0.5)
		if errBefore != nil || errAfter != nil {
			return EphemerisFunctionState{}, nil
		}
		dot := 0.0
		for axis := range position {
			dot += position[axis] * (after[axis] - before[axis])
		}
		return EphemerisFunctionState{HasState: true, PositionECEFM: position, HasClock: hasClock, ClockS: clock, ClockRelativityS: -2 * dot / (testLightSpeedMPerS * testLightSpeedMPerS)}, nil
	}}
}

func distanceM(a, b [3]float64) float64 {
	return math.Hypot(math.Hypot(a[0]-b[0], a[1]-b[1]), a[2]-b[2])
}

func sp3Solve(t *testing.T) (*SP3, *BroadcastEphemeris, SPPInputsV3) {
	t.Helper()
	sp3, _, _ := loadTestSP3AndNav(t)
	nav, input := usualSolve(t)
	input.Base.Base.Ionosphere = false
	return sp3, nav, input
}

func TestFunctionsAreAnEphemerisSource(t *testing.T) {
	sp3, _, input := sp3Solve(t)
	want := orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(sp3, input)).Solution())
	functions := statesOfSP3(sp3)
	for name, source := range map[string]EphemerisSource{"functions": functions, "reference": EphemerisSourceFromFunctions(functions)} {
		got := orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(source, input)).Solution())
		if d := distanceM(got.PositionM, want.PositionM); !(d < 1e-3) {
			t.Errorf("%s: %g m from the solve over the product", name, d)
		}
		if !reflect.DeepEqual(got.UsedSatelliteIDs, want.UsedSatelliteIDs) {
			t.Errorf("%s: used %v, want %v", name, got.UsedSatelliteIDs, want.UsedSatelliteIDs)
		}
	}
	// The same product as a value and through its reference.
	reference := orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(EphemerisSourceFromSP3(sp3), input)).Solution())
	if !reflect.DeepEqual(reference, want) {
		t.Errorf("the reference gives %+v, want %+v", reference, want)
	}
}

func TestFunctionErrorsAndPanicsReachTheCaller(t *testing.T) {
	_, _, input := sp3Solve(t)
	own := errors.New("no orbit today")
	calls := 0
	failing := &EphemerisFunctions{TimeScale: GPST, State: func(string, float64, float64) (EphemerisFunctionState, error) {
		calls++
		return EphemerisFunctionState{}, own
	}}
	receiver := ECEF{X: 3582105.291, Y: 532589.7313, Z: 5232754.8054}
	epoch := input.Base.Base.TRxJ2000S
	satellites := []string{"G05"}
	epochs := []StaticPositionEpochV3{{Inputs: input}, {Inputs: input}}
	code := []DGNSSObservation{}
	velocity := []VelocityObservation{}
	for _, row := range input.Base.Base.Observations {
		code = append(code, DGNSSObservation(row))
		velocity = append(velocity, VelocityObservation{SatelliteID: row.SatelliteID, Value: 100})
	}
	window := GeometrySeriesWindow{StartJ2000S: epoch, EndJ2000S: epoch + 60, StepS: 60}
	selected := GeometrySelection{Satellites: satellites}
	request := []PredictRequest{{SatelliteID: "G05", ReceiverECEF: receiver, TRxJ2000S: epoch}}
	for name, call := range map[string]func() error{
		"SolveSPP":   func() error { _, err := SolveSPP(failing, input.Base.Base); return err },
		"SolveSPPV2": func() error { _, err := SolveSPPV2(failing, input.Base); return err },
		"SolveSPPV3": func() error { _, err := SolveSPPV3(failing, input); return err },
		"SolveFDE":   func() error { _, err := SolveFDEWithSource(failing, input, FDEOptions{}); return err },
		"SolveRobustFDE": func() error {
			_, err := SolveRobustFDEWithSource(failing, input, SPPRobustConfig{}, FDEOptions{})
			return err
		},
		"SolveStaticPosition": func() error { _, _, err := SolveStaticPosition(failing, epochs, nil); return err },
		"SolveDGNSSPositionV3": func() error {
			_, err := SolveDGNSSPositionV3(failing, vectorOfECEF(receiver), code, code, SPPInputsV3{Base: SPPInputsV2{Base: SPPConfig{TRxJ2000S: epoch, InitialGuess: input.Base.Base.InitialGuess}}})
			return err
		},
		"DGNSSPseudorangeCorrections": func() error {
			_, err := DGNSSPseudorangeCorrections(failing, vectorOfECEF(receiver), code, epoch)
			return err
		},
		"SolveWithFallbackV2":       func() error { _, err := SolveWithFallbackV2(nil, failing, input, nil); return err },
		"GeometryVisibleSatellites": func() error { _, err := GeometryVisibleSatellites(failing, receiver, epoch, 5, selected); return err },
		"GeometryVisibilitySeries":  func() error { _, err := GeometryVisibilitySeries(failing, receiver, window, 5, selected); return err },
		"GeometryPasses":            func() error { _, err := GeometryPasses(failing, receiver, window, 5, selected); return err },
		"GeometryDOPAt": func() error {
			_, err := GeometryDOPAt(failing, receiver, epoch, &GeometryDOPOptions{Selection: selected})
			return err
		},
		"GeometryDOPSeries": func() error {
			_, err := GeometryDOPSeries(failing, receiver, window, &GeometryDOPOptions{Satellites: satellites})
			return err
		},
		"ObservableStates":       func() error { _, err := ObservableStates(failing, satellites, []float64{epoch}); return err },
		"ObservableStatesShared": func() error { _, err := ObservableStatesShared(failing, satellites, epoch); return err },
		"EmissionMediaBatch": func() error {
			_, err := EmissionMediaBatch(failing, satellites, []float64{epoch}, receiver, nil)
			return err
		},
		"PredictRanges":          func() error { _, err := PredictRanges(failing, request, nil, false); return err },
		"PredictRangesWithMedia": func() error { _, err := PredictRangesWithMedia(failing, request, nil, false); return err },
		"PseudorangeTransmitState": func() error {
			_, err := PseudorangeTransmitState(failing, "G05", receiver, epoch, 2.2e7, true)
			return err
		},
		"SolveVelocity": func() error {
			_, err := SolveVelocity(failing, velocity, vectorOfECEF(receiver), epoch, nil)
			return err
		},
	} {
		before := calls
		if err := call(); err != own {
			t.Errorf("%s returned %v, want the error of the function", name, err)
		}
		if calls != before+1 {
			t.Errorf("%s asked %d times after the error", name, calls-before-1)
		}
	}

	failing.State = func(string, float64, float64) (EphemerisFunctionState, error) { panic("own panic") }
	func() {
		defer func() {
			if value := recover(); value != "own panic" {
				t.Errorf("recovered %v", value)
			}
		}()
		_, err := SolveSPPV3(failing, input)
		t.Errorf("the solve returned %v after a panic", err)
	}()
	// The library is usable afterwards.
	failing.State = func(string, float64, float64) (EphemerisFunctionState, error) { return EphemerisFunctionState{}, nil }
	if _, err := SolveSPPV3(failing, input); err == nil || errors.Is(err, own) {
		t.Errorf("a source without states gives %v", err)
	}
}

func TestSourcesThatCannotBeRead(t *testing.T) {
	sp3, _, input := sp3Solve(t)
	var noProduct *SP3
	var noFunctions *EphemerisFunctions
	for name, source := range map[string]EphemerisSource{"nil": nil, "nil product": noProduct, "nil functions": noFunctions, "empty reference": EphemerisSourceRef{}} {
		if _, err := SolveSPPV3(source, input); !errors.Is(err, ErrClosed) {
			t.Errorf("%s: %v, want ErrClosed", name, err)
		}
	}
	_, err := SolveSPPV3(&EphemerisFunctions{}, input)
	requireStatusCode(t, "functions without State", err, StatusInvalidArgument)
	reference := EphemerisSourceFromSP3(sp3)
	reference.Functions = statesOfSP3(sp3)
	_, err = SolveSPPV3(reference, input)
	requireStatusCode(t, "functions beside a product", err, StatusInvalidArgument)
	_, err = SolveSPPBatchParallelV3(statesOfSP3(sp3), []SPPInputsV3{input}, false, SPPSolvePolicy{})
	requireStatusCode(t, "functions in a parallel batch", err, StatusInvalidArgument)
	_, err = GeometryVisibleSatellites(statesOfSP3(sp3), ECEF{X: 3582105, Y: 532589, Z: 5232754}, input.Base.Base.TRxJ2000S, 5, GeometrySelection{})
	if status := requireStatusCode(t, "all satellites of a function", err, StatusInvalidArgument); !strings.Contains(status.Detail, "satellites") {
		t.Errorf("detail %q", status.Detail)
	}
}

// Coefficients of the source take the place of those of its product, and those of the
// inputs come first.
func TestIonosphereOfASource(t *testing.T) {
	nav, input := usualSolve(t)
	at := input.Base.Base.TRxJ2000S
	product := orbitalResult[BroadcastIonosphere](t)(IonosphereSetsAt(nav, at))
	if product.GPS == nil || product.Galileo == nil || product.BeiDou != nil {
		t.Fatalf("sets of the product = %+v", product)
	}
	stated := BroadcastIonosphere{
		GPS: &KlobucharCoeffs{Alpha: [4]float64{1e-8, 2e-8, -3e-8, 4e-8}, Beta: [4]float64{1e5, 2e4, -3e4, 4e4}}, Galileo: &GalileoNeQuickCoeffs{AI0: 80, AI1: 0.5, AI2: 0.001},
		QZSSWideArea: &KlobucharCoeffs{Alpha: [4]float64{1e-8}, Beta: [4]float64{8e4}}, NavIC: &KlobucharCoeffs{Alpha: [4]float64{2e-8}, Beta: [4]float64{9e4}},
	}
	source := EphemerisSourceFromBroadcast(nav)
	source.Ionosphere = &stated
	if got := orbitalResult[BroadcastIonosphere](t)(IonosphereSetsAt(source, at)); !reflect.DeepEqual(got, stated) {
		t.Errorf("sets of the source = %+v, want %+v", got, stated)
	}
	position := func(source EphemerisSource, input SPPInputsV3) [3]float64 {
		t.Helper()
		return orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(source, input)).Solution()).PositionM
	}
	usual, other := position(nav, input), position(source, input)
	if usual == other {
		t.Error("the coefficients of the source do not reach the solve")
	}
	written := input
	written.Base.Base.KlobucharAlpha, written.Base.Base.KlobucharBeta = stated.GPS.Alpha, stated.GPS.Beta
	written.GalileoNeQuickEnabled, written.GalileoNeQuick = true, *stated.Galileo
	if got := position(nav, written); got != other {
		t.Errorf("the same coefficients in the inputs give %v, want %v", got, other)
	}
	sp3, _, _ := loadTestSP3AndNav(t)
	if got := orbitalResult[BroadcastIonosphere](t)(IonosphereSetsAt(sp3, at)); got != (BroadcastIonosphere{}) {
		t.Errorf("sets of a precise product = %+v", got)
	}
}
