//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"slices"
	"strconv"
	"testing"
)

func TestRelposOptionsRequireKeyedLiterals(t *testing.T) {
	requireKeyedLiterals(t, RelposOptions{Mode: RelposModeStatic})
}

func TestRTKLIBSatelliteNumbersFixture(t *testing.T) {
	fx := readReferenceFields(t, "relpos")
	type satelliteID struct {
		System string
		PRN    uint16
	}
	systems := map[string]GNSSSystem{
		"Gps":     GNSSSystemGPS,
		"Glonass": GNSSSystemGLONASS,
		"Galileo": GNSSSystemGalileo,
		"BeiDou":  GNSSSystemBeiDou,
		"Qzss":    GNSSSystemQZSS,
		"Navic":   GNSSSystemNavIC,
		"Sbas":    GNSSSystemSBAS,
	}
	ids := referenceField[[]satelliteID](t, fx, "satellite_ids")
	orbitalEqual(t, RTKLIBMaxSat)(len(ids), nil)
	for i, want := range ids {
		sat := uint64(i + 1)
		wantSystem, ok := systems[want.System]
		if !ok {
			t.Fatalf("satellite %d has unknown system %q", sat, want.System)
		}
		system, prn, err := RTKLIBSatelliteSystem(sat)
		if err != nil || system != wantSystem || prn != want.PRN {
			t.Errorf("satellite %d = (%d, %d, %v), want %s PRN %d", sat, system, prn, err, want.System, want.PRN)
		}
		if got, err := RTKLIBSatelliteNumber(wantSystem, want.PRN); err != nil || got != sat {
			t.Errorf("%s PRN %d = (%d, %v), want satellite %d", want.System, want.PRN, got, err, sat)
		}
	}
	if _, _, err := RTKLIBSatelliteSystem(0); err == nil {
		t.Fatal("accepted satellite zero")
	}
	if _, err := RTKLIBSatelliteNumber(GNSSSystemGPS, 0); err == nil {
		t.Fatal("accepted PRN zero")
	}
	for _, status := range []RelposStatus{RelposStatusNone, RelposStatusFixed, RelposStatusFloat, RelposStatusDifferential, RelposStatusSingle} {
		if got, ok := RelposStatusFromRTKLIBCode(status.RTKLIBCode()); !ok || got != status {
			t.Fatalf("code %d decoded as %d, %t", status, got, ok)
		}
	}
	if _, ok := RelposStatusFromRTKLIBCode(3); ok {
		t.Fatal("accepted unknown solution code")
	}
}

func TestRTKLIBRelposFixture(t *testing.T) {
	fx := readReferenceFields(t, "relpos")
	options := DefaultRelposOptions()
	_, err := NewRTKLIBRelpos(options)
	requireModelError(t, err, EngineErrorFamilyRelpos, "invalid_options")
	options.Dynamics = false
	options.Frequencies = 1
	options.Systems = 1 << GNSSSystemGPS
	options.AmbiguityMode = RelposAmbiguityOff
	options.GLONASSAmbiguityMode = RelposGLONASSOff
	options.BaseECEFM = [3]float64{6378137, 0, 0}
	filter := orbitalResource[*RTKLIBRelpos](t)(NewRTKLIBRelpos(options))
	epoch := RTKLIBEpoch{WholeJ2000S: 646272000, FractionS: .25}
	fix := NewRelposRoverFix(true, epoch, options.BaseECEFM)
	orbitalEqual(t, RelposStatusSingle)(fix.Status, nil)
	orbitalEqual(t, RelposStatusNone)(NewRelposRoverFix(false, epoch, options.BaseECEFM).Status, nil)
	var observations []RelposObservation
	positions := referenceField[[][3]float64](t, fx, "positions")
	for _, receiver := range []RelposReceiver{RelposRover, RelposBase} {
		for i, position := range positions {
			row := NewRelposObservation(GNSSSystemGPS, uint16(i+1), receiver, epoch)
			orbitalEqual(t, int32(-1))(row.SatelliteHealth, nil)
			row.SatellitePositionM = position
			row.SatelliteHealth = 0
			row.Codes[0] = 1
			row.FrequencyHz[0] = 1575420000
			row.PseudorangeM[0] = 21000000 + float64(i)*500000
			row.CarrierPhaseCycles[0] = 110000000 + float64(i)*2500000
			if receiver == RelposRover {
				angle := orbitalResult[AzimuthElevationRad](t)(AzimuthElevationRTKLIB(options.BaseECEFM, position))
				fix.AzimuthElevationRad = append(fix.AzimuthElevationRad, angle)
				row.PseudorangeM[0] += .125 * float64(i)
				row.CarrierPhaseCycles[0] += .625 * float64(i)
			}
			observations = append(observations, row)
		}
	}
	input := NewRelposEpoch(observations, fix)
	orbitalEqual(t, true)(filter.Update(input))
	result := orbitalResult[RelposSolution](t)(filter.Solution())
	orbitalEqual(t, options.BaseECEFM)(result.BaseECEFM, nil)
	orbitalEqual(t, referenceField[RelposStatus](t, fx, "status"))(result.Status, nil)
	orbitalEqual(t, referenceField[uint8](t, fx, "satellites"))(result.Satellites, nil)
	orbitalEqual(t, referenceField[int32](t, fx, "fix_count"))(result.FixCount, nil)
	orbitalEqual(t, referenceField[uint64](t, fx, "epochs"))(result.RelativeEpochs, nil)
	checkReferenceFloats(t, "ratio", []float64{float64(result.Ratio)}, []referenceFloat{referenceField[referenceFloat](t, fx, "ratio")})
	checkReferenceVector(t, fx, "position", result.PositionECEFM)
	checkReferenceVector(t, fx, "fixed_state", result.FixedState)
	checkReferenceFloats(t, "fixed covariance", result.FixedCovariance[:], referenceField[[]referenceFloat](t, fx, "fixed_covariance"))
	valid := referenceField[[]uint64](t, fx, "valid")
	for sat := uint64(1); sat <= RTKLIBMaxSat; sat++ {
		orbitalEqual(t, slices.Contains(valid, sat))(filter.ValidSatellite(sat, 0))
	}
	checkBuffer := func(fields referenceFields, key string, n int, values []float64) {
		t.Helper()
		want := make([]referenceFloat, n)
		for k, v := range referenceField[map[string]referenceFloat](t, fields, key) {
			i, err := strconv.Atoi(k)
			if err != nil {
				t.Fatal(err)
			}
			want[i] = v
		}
		checkReferenceFloats(t, key, values, want)
	}
	const n = 3 + RTKLIBMaxSat
	state := orbitalResult[[]float64](t)(filter.State())
	checkBuffer(fx, "state", n, state)
	checkBuffer(fx, "covariance", n*n, orbitalResult[[]float64](t)(filter.Covariance()))
	state[0] = math.NaN()
	short := input
	short.RoverFix.AzimuthElevationRad = fix.AzimuthElevationRad[:len(positions)-1]
	_, err = filter.Update(short)
	requireModelError(t, err, EngineErrorFamilyRelpos, "rover_angles")
	orbitalEqual(t, result)(filter.Solution())
	invalid := input
	invalid.Observations = slices.Clone(observations)
	invalid.Observations[0].PseudorangeM[0] = math.NaN()
	_, err = filter.Update(invalid)
	requireModelError(t, err, EngineErrorFamilyRelpos, "non_finite_observation")
	orbitalEqual(t, result)(filter.Solution())
	checkBuffer(fx, "state", n, orbitalResult[[]float64](t)(filter.State()))
	checkBuffer(fx, "covariance", n*n, orbitalResult[[]float64](t)(filter.Covariance()))

	// At the next epoch only the first rover signal loses lock.
	next := referenceField[referenceFields](t, fx, "next")
	input.RoverFix.Time = orbitalResult[RTKLIBEpoch](t)(epoch.CheckedAddSeconds(30))
	for i := range input.Observations {
		input.Observations[i].Time = input.RoverFix.Time
	}
	input.Observations[0].LLI[0] = 1
	orbitalEqual(t, true)(filter.Update(input))
	result = orbitalResult[RelposSolution](t)(filter.Solution())
	orbitalEqual(t, referenceField[RelposStatus](t, next, "status"))(result.Status, nil)
	orbitalEqual(t, referenceField[uint64](t, next, "epochs"))(result.RelativeEpochs, nil)
	checkReferenceVector(t, next, "position", result.PositionECEFM)
	checkBuffer(next, "state", n, orbitalResult[[]float64](t)(filter.State()))
	checkBuffer(next, "covariance", n*n, orbitalResult[[]float64](t)(filter.Covariance()))
	if err := filter.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := filter.State(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed state error = %v", err)
	}
}
