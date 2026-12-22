//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// tecBits is a double recorded as the hexadecimal form of its IEEE-754 bits.
type tecBits float64

func (b *tecBits) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	raw, err := strconv.ParseUint(text, 0, 64)
	if err != nil {
		return err
	}
	*b = tecBits(math.Float64frombits(raw))
	return nil
}

type tecRefObservation struct {
	SatelliteID string  `json:"satellite_id"`
	AmbiguityID string  `json:"ambiguity_id"`
	P1M         tecBits `json:"p1_m"`
	P2M         tecBits `json:"p2_m"`
	Phi1Cycles  tecBits `json:"phi1_cyc"`
	Phi2Cycles  tecBits `json:"phi2_cyc"`
	F1Hz        tecBits `json:"f1_hz"`
	F2Hz        tecBits `json:"f2_hz"`
	HasLLI1     bool    `json:"has_lli1"`
	LLI1        int64   `json:"lli1"`
	HasLLI2     bool    `json:"has_lli2"`
	LLI2        int64   `json:"lli2"`
}

func (o tecRefObservation) public() PPPDualFrequencyObservation {
	return PPPDualFrequencyObservation{SatelliteID: o.SatelliteID, AmbiguityID: o.AmbiguityID, P1M: float64(o.P1M), P2M: float64(o.P2M),
		Phi1Cycles: float64(o.Phi1Cycles), Phi2Cycles: float64(o.Phi2Cycles), F1Hz: float64(o.F1Hz), F2Hz: float64(o.F2Hz),
		HasLLI1: o.HasLLI1, LLI1: o.LLI1, HasLLI2: o.HasLLI2, LLI2: o.LLI2}
}

type tecRefSlant struct {
	SatelliteID   string  `json:"satellite_id"`
	AmbiguityID   string  `json:"ambiguity_id"`
	GeometryFreeM tecBits `json:"geometry_free_m"`
	SlantTECU     tecBits `json:"slant_tec_tecu"`
}

type tecRefPoint struct {
	LatitudeRad          tecBits `json:"latitude_rad"`
	LongitudeRad         tecBits `json:"longitude_rad"`
	LatitudeDeg          tecBits `json:"latitude_deg"`
	LongitudeDeg         tecBits `json:"longitude_deg"`
	EarthCentralAngleRad tecBits `json:"earth_central_angle_rad"`
	ShellHeightM         tecBits `json:"shell_height_m"`
}

type tecRefConfig struct {
	ShellHeightM tecBits `json:"shell_height_m"`
	EarthRadiusM tecBits `json:"earth_radius_m"`
}

func (c tecRefConfig) public() TECConfig {
	return TECConfig{ShellHeightM: float64(c.ShellHeightM), EarthRadiusM: float64(c.EarthRadiusM)}
}

type tecReference struct {
	Source     string       `json:"source"`
	Config     tecRefConfig `json:"config"`
	ErrorTexts []struct {
		Text string `json:"text"`
	} `json:"error_texts"`
	Observations []struct {
		tecRefObservation
		CodeGeometryFreeM  tecBits     `json:"code_geometry_free_m"`
		PhaseGeometryFreeM tecBits     `json:"phase_geometry_free_m"`
		Code               tecRefSlant `json:"code"`
		Phase              tecRefSlant `json:"phase"`
	} `json:"observations"`
	Slant []struct {
		GeometryFreeM  tecBits `json:"geometry_free_m"`
		F1Hz           tecBits `json:"f1_hz"`
		F2Hz           tecBits `json:"f2_hz"`
		CodeSlantTECU  tecBits `json:"code_slant_tec_tecu"`
		PhaseSlantTECU tecBits `json:"phase_slant_tec_tecu"`
	} `json:"slant"`
	Mapping []struct {
		tecRefConfig
		ElevationRad    tecBits `json:"elevation_rad"`
		MappingFunction tecBits `json:"mapping_function"`
		SlantTECU       tecBits `json:"slant_tec_tecu"`
		VerticalTECU    tecBits `json:"vertical_tec_tecu"`
	} `json:"mapping"`
	Pierce []struct {
		tecRefConfig
		ReceiverLatitudeRad  tecBits     `json:"receiver_latitude_rad"`
		ReceiverLongitudeRad tecBits     `json:"receiver_longitude_rad"`
		ElevationRad         tecBits     `json:"elevation_rad"`
		AzimuthRad           tecBits     `json:"azimuth_rad"`
		Point                tecRefPoint `json:"point"`
	} `json:"pierce"`
	Leveling struct {
		Samples []struct {
			CodeSlantTECU  tecBits `json:"code_slant_tec_tecu"`
			PhaseSlantTECU tecBits `json:"phase_slant_tec_tecu"`
			ElevationRad   tecBits `json:"elevation_rad"`
		} `json:"samples"`
		PhaseBiasTECU tecBits `json:"phase_bias_tecu"`
		Leveled       []struct {
			CodeSlantTECU    tecBits `json:"code_slant_tec_tecu"`
			PhaseSlantTECU   tecBits `json:"phase_slant_tec_tecu"`
			LeveledSlantTECU tecBits `json:"leveled_slant_tec_tecu"`
			MappingFunction  tecBits `json:"mapping_function"`
			VerticalTECU     tecBits `json:"vertical_tec_tecu"`
		} `json:"leveled"`
	} `json:"leveling"`
	Estimate struct {
		Epochs []struct {
			TimeS                tecBits `json:"time_s"`
			ReceiverLatitudeRad  tecBits `json:"receiver_latitude_rad"`
			ReceiverLongitudeRad tecBits `json:"receiver_longitude_rad"`
			Observations         []struct {
				Observation  tecRefObservation `json:"observation"`
				ElevationRad tecBits           `json:"elevation_rad"`
				AzimuthRad   tecBits           `json:"azimuth_rad"`
			} `json:"observations"`
		} `json:"epochs"`
		Arcs []struct {
			SatelliteID   string  `json:"satellite_id"`
			AmbiguityID   string  `json:"ambiguity_id"`
			PhaseBiasTECU tecBits `json:"phase_bias_tecu"`
			Samples       []struct {
				TimeS              tecBits     `json:"time_s"`
				ElevationRad       tecBits     `json:"elevation_rad"`
				AzimuthRad         tecBits     `json:"azimuth_rad"`
				CodeGeometryFreeM  tecBits     `json:"code_geometry_free_m"`
				PhaseGeometryFreeM tecBits     `json:"phase_geometry_free_m"`
				CodeSlantTECU      tecBits     `json:"code_slant_tec_tecu"`
				PhaseSlantTECU     tecBits     `json:"phase_slant_tec_tecu"`
				LeveledSlantTECU   tecBits     `json:"leveled_slant_tec_tecu"`
				MappingFunction    tecBits     `json:"mapping_function"`
				VerticalTECU       tecBits     `json:"vertical_tec_tecu"`
				PiercePoint        tecRefPoint `json:"pierce_point"`
			} `json:"samples"`
		} `json:"arcs"`
	} `json:"estimate"`
}

func loadTECReference(t *testing.T) tecReference {
	t.Helper()
	data, err := os.ReadFile("testdata/references/tec-sidereon-c.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference tecReference
	if err := json.Unmarshal(data, &reference); err != nil {
		t.Fatal(err)
	}
	if want := "sidereon-c " + LibraryVersion().String; reference.Source != want {
		t.Fatalf("reference source = %q, want %q", reference.Source, want)
	}
	return reference
}

func tecSameBits(t *testing.T, label string, got float64, want tecBits) {
	t.Helper()
	if math.Float64bits(got) != math.Float64bits(float64(want)) {
		t.Errorf("%s = %#016x (%v), reference %#016x (%v)", label, math.Float64bits(got), got, math.Float64bits(float64(want)), float64(want))
	}
}

func tecSamePoint(t *testing.T, label string, got IonosphericPiercePoint, want tecRefPoint) {
	t.Helper()
	tecSameBits(t, label+" latitude rad", got.LatitudeRad, want.LatitudeRad)
	tecSameBits(t, label+" longitude rad", got.LongitudeRad, want.LongitudeRad)
	tecSameBits(t, label+" latitude deg", got.LatitudeDeg, want.LatitudeDeg)
	tecSameBits(t, label+" longitude deg", got.LongitudeDeg, want.LongitudeDeg)
	tecSameBits(t, label+" central angle", got.EarthCentralAngleRad, want.EarthCentralAngleRad)
	tecSameBits(t, label+" shell height", got.ShellHeightM, want.ShellHeightM)
}

func tecReferenceEpochs(reference tecReference) []TECEpoch {
	epochs := make([]TECEpoch, len(reference.Estimate.Epochs))
	for i, epoch := range reference.Estimate.Epochs {
		epochs[i] = TECEpoch{TimeS: float64(epoch.TimeS), ReceiverLatitudeRad: float64(epoch.ReceiverLatitudeRad), ReceiverLongitudeRad: float64(epoch.ReceiverLongitudeRad)}
		for _, row := range epoch.Observations {
			epochs[i].Observations = append(epochs[i].Observations, TECObservation{Observation: row.Observation.public(), ElevationRad: float64(row.ElevationRad), AzimuthRad: float64(row.AzimuthRad)})
		}
	}
	return epochs
}

func tecReferenceArc(reference tecReference) []TECLevelingSample {
	samples := make([]TECLevelingSample, len(reference.Leveling.Samples))
	for i, row := range reference.Leveling.Samples {
		samples[i] = TECLevelingSample{CodeSlantTECU: float64(row.CodeSlantTECU), PhaseSlantTECU: float64(row.PhaseSlantTECU), ElevationRad: float64(row.ElevationRad)}
	}
	return samples
}

func TestTECConstantsAndDefaultConfig(t *testing.T) {
	reference := loadTECReference(t)
	if TECDefaultIonosphericShellHeightM != 350000.0 || TECElectronsPerTECUM2 != 1.0e16 || TECGroupDelayCoefficient != 4.0308e17 {
		t.Fatalf("constants = %v, %v, %v", TECDefaultIonosphericShellHeightM, TECElectronsPerTECUM2, TECGroupDelayCoefficient)
	}
	config, err := DefaultTECConfig()
	if err != nil {
		t.Fatal(err)
	}
	tecSameBits(t, "default shell height", config.ShellHeightM, reference.Config.ShellHeightM)
	tecSameBits(t, "default Earth radius", config.EarthRadiusM, reference.Config.EarthRadiusM)
	if config.ShellHeightM != TECDefaultIonosphericShellHeightM || config.EarthRadiusM != 6371000.0 {
		t.Fatalf("default config = %+v", config)
	}
	if err := config.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestTECSingleObservationReferenceBits(t *testing.T) {
	reference := loadTECReference(t)
	if len(reference.Observations) == 0 {
		t.Fatal("reference has no observations")
	}
	for _, row := range reference.Observations {
		observation := row.public()
		codeGF, err := TECCodeGeometryFreeM(observation)
		if err != nil {
			t.Fatal(err)
		}
		tecSameBits(t, row.SatelliteID+" code geometry-free", codeGF, row.CodeGeometryFreeM)
		phaseGF, err := TECPhaseGeometryFreeM(observation)
		if err != nil {
			t.Fatal(err)
		}
		tecSameBits(t, row.SatelliteID+" phase geometry-free", phaseGF, row.PhaseGeometryFreeM)

		code, err := EstimateCodeSlantTEC(observation)
		if err != nil {
			t.Fatal(err)
		}
		values, err := code.Values()
		if err != nil {
			t.Fatal(err)
		}
		if values.SatelliteID != row.Code.SatelliteID || values.AmbiguityID != row.Code.AmbiguityID {
			t.Errorf("code identifiers = %q, %q", values.SatelliteID, values.AmbiguityID)
		}
		tecSameBits(t, row.SatelliteID+" code estimate geometry-free", values.GeometryFreeM, row.Code.GeometryFreeM)
		tecSameBits(t, row.SatelliteID+" code estimate slant", values.SlantTECU, row.Code.SlantTECU)
		if err := code.Close(); err != nil {
			t.Fatal(err)
		}

		phase, err := EstimatePhaseSlantTEC(observation)
		if err != nil {
			t.Fatal(err)
		}
		values, err = phase.Values()
		if err != nil {
			t.Fatal(err)
		}
		if values.SatelliteID != row.Phase.SatelliteID || values.AmbiguityID != row.Phase.AmbiguityID {
			t.Errorf("phase identifiers = %q, %q", values.SatelliteID, values.AmbiguityID)
		}
		tecSameBits(t, row.SatelliteID+" phase estimate geometry-free", values.GeometryFreeM, row.Phase.GeometryFreeM)
		tecSameBits(t, row.SatelliteID+" phase estimate slant", values.SlantTECU, row.Phase.SlantTECU)
		if err := phase.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTECConversionReferenceBits(t *testing.T) {
	reference := loadTECReference(t)
	if len(reference.Slant) == 0 || len(reference.Mapping) == 0 || len(reference.Pierce) == 0 {
		t.Fatal("reference is incomplete")
	}
	for i, row := range reference.Slant {
		code, err := SlantTECFromCodeGeometryFreeM(float64(row.GeometryFreeM), float64(row.F1Hz), float64(row.F2Hz))
		if err != nil {
			t.Fatal(err)
		}
		tecSameBits(t, "code slant "+strconv.Itoa(i), code, row.CodeSlantTECU)
		phase, err := SlantTECFromPhaseGeometryFreeM(float64(row.GeometryFreeM), float64(row.F1Hz), float64(row.F2Hz))
		if err != nil {
			t.Fatal(err)
		}
		tecSameBits(t, "phase slant "+strconv.Itoa(i), phase, row.PhaseSlantTECU)
	}
	for i, row := range reference.Mapping {
		mapping, err := ThinShellMappingFunction(float64(row.ElevationRad), row.public())
		if err != nil {
			t.Fatal(err)
		}
		tecSameBits(t, "mapping "+strconv.Itoa(i), mapping, row.MappingFunction)
		vertical, err := VerticalTECFromSlantTEC(float64(row.SlantTECU), float64(row.ElevationRad), row.public())
		if err != nil {
			t.Fatal(err)
		}
		tecSameBits(t, "vertical "+strconv.Itoa(i), vertical, row.VerticalTECU)
	}
	for i, row := range reference.Pierce {
		point, err := TECIonosphericPiercePoint(float64(row.ReceiverLatitudeRad), float64(row.ReceiverLongitudeRad), float64(row.ElevationRad), float64(row.AzimuthRad), row.public())
		if err != nil {
			t.Fatal(err)
		}
		tecSamePoint(t, "pierce "+strconv.Itoa(i), point, row.Point)
	}
}

func TestTECLevelingReferenceBits(t *testing.T) {
	reference := loadTECReference(t)
	result, err := LevelSlantTECArc(tecReferenceArc(reference), reference.Config.public())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := result.Close(); err != nil {
			t.Error(err)
		}
	})
	bias, err := result.PhaseBiasTECU()
	if err != nil {
		t.Fatal(err)
	}
	tecSameBits(t, "phase bias", bias, reference.Leveling.PhaseBiasTECU)
	count, err := result.Len()
	if err != nil || count != len(reference.Leveling.Leveled) || count == 0 {
		t.Fatalf("sample count = %d, %v", count, err)
	}
	samples, err := result.Samples()
	if err != nil || len(samples) != count {
		t.Fatalf("samples = %d, %v", len(samples), err)
	}
	for i, want := range reference.Leveling.Leveled {
		label := "leveled " + strconv.Itoa(i)
		tecSameBits(t, label+" code", samples[i].CodeSlantTECU, want.CodeSlantTECU)
		tecSameBits(t, label+" phase", samples[i].PhaseSlantTECU, want.PhaseSlantTECU)
		tecSameBits(t, label+" leveled", samples[i].LeveledSlantTECU, want.LeveledSlantTECU)
		tecSameBits(t, label+" mapping", samples[i].MappingFunction, want.MappingFunction)
		tecSameBits(t, label+" vertical", samples[i].VerticalTECU, want.VerticalTECU)
	}
}

func TestTECEstimateReferenceBits(t *testing.T) {
	reference := loadTECReference(t)
	estimate, err := EstimateTEC(tecReferenceEpochs(reference), reference.Config.public())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := estimate.Close(); err != nil {
			t.Error(err)
		}
	})
	count, err := estimate.ArcCount()
	if err != nil || count != len(reference.Estimate.Arcs) || count == 0 {
		t.Fatalf("arc count = %d, %v", count, err)
	}
	arcs, err := estimate.Arcs()
	if err != nil || len(arcs) != count {
		t.Fatalf("arcs = %d, %v", len(arcs), err)
	}
	for a, want := range reference.Estimate.Arcs {
		arc := arcs[a]
		if arc.SatelliteID != want.SatelliteID || arc.AmbiguityID != want.AmbiguityID {
			t.Fatalf("arc %d identifiers = %q, %q", a, arc.SatelliteID, arc.AmbiguityID)
		}
		tecSameBits(t, want.AmbiguityID+" bias", arc.PhaseBiasTECU, want.PhaseBiasTECU)
		if len(arc.Samples) != len(want.Samples) || len(arc.Samples) == 0 {
			t.Fatalf("arc %d sample count = %d", a, len(arc.Samples))
		}
		for i, sample := range want.Samples {
			got := arc.Samples[i]
			label := want.AmbiguityID + " sample " + strconv.Itoa(i)
			tecSameBits(t, label+" time", got.TimeS, sample.TimeS)
			tecSameBits(t, label+" elevation", got.ElevationRad, sample.ElevationRad)
			tecSameBits(t, label+" azimuth", got.AzimuthRad, sample.AzimuthRad)
			tecSameBits(t, label+" code geometry-free", got.CodeGeometryFreeM, sample.CodeGeometryFreeM)
			tecSameBits(t, label+" phase geometry-free", got.PhaseGeometryFreeM, sample.PhaseGeometryFreeM)
			tecSameBits(t, label+" code slant", got.CodeSlantTECU, sample.CodeSlantTECU)
			tecSameBits(t, label+" phase slant", got.PhaseSlantTECU, sample.PhaseSlantTECU)
			tecSameBits(t, label+" leveled slant", got.LeveledSlantTECU, sample.LeveledSlantTECU)
			tecSameBits(t, label+" mapping", got.MappingFunction, sample.MappingFunction)
			tecSameBits(t, label+" vertical", got.VerticalTECU, sample.VerticalTECU)
			tecSamePoint(t, label, got.PiercePoint, sample.PiercePoint)
		}
	}
	if _, err := estimate.Arc(count); err == nil {
		t.Fatal("an arc index past the end was accepted")
	}
	if _, err := estimate.Arc(-1); err == nil {
		t.Fatal("a negative arc index was accepted")
	}
}

// The expected values here are the exact results the engine's own interface
// tests state for these inputs.
func TestTECEngineStatedValues(t *testing.T) {
	observation := PPPDualFrequencyObservation{SatelliteID: "G01", AmbiguityID: "G01", P1M: 20000002.0, P2M: 20000000.0,
		Phi1Cycles: 110000000.0, Phi2Cycles: 85000000.0, F1Hz: 1575420000.0, F2Hz: 1227600000.0}
	if value, err := TECCodeGeometryFreeM(observation); err != nil || value != 2.0 {
		t.Fatalf("code geometry-free = %v, %v", value, err)
	}
	config, err := DefaultTECConfig()
	if err != nil {
		t.Fatal(err)
	}
	if value, err := ThinShellMappingFunction(math.Pi/2, config); err != nil || value != 1.0 {
		t.Fatalf("zenith mapping = %v, %v", value, err)
	}
	if value, err := VerticalTECFromSlantTEC(20.0, math.Pi/2, config); err != nil || value != 20.0 {
		t.Fatalf("zenith vertical = %v, %v", value, err)
	}
	if value, err := SlantTECFromCodeGeometryFreeM(0, 1575420000.0, 1227600000.0); err != nil || value != 0 {
		t.Fatalf("zero code delay = %v, %v", value, err)
	}
	result, err := LevelSlantTECArc([]TECLevelingSample{
		{CodeSlantTECU: 10, PhaseSlantTECU: 13, ElevationRad: math.Pi / 2},
		{CodeSlantTECU: 12, PhaseSlantTECU: 15, ElevationRad: math.Pi / 2},
	}, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := result.Close(); err != nil {
			t.Error(err)
		}
	})
	bias, err := result.PhaseBiasTECU()
	samples, sampleErr := result.Samples()
	if err != nil || sampleErr != nil || bias != 3.0 || len(samples) != 2 || samples[0].VerticalTECU != 10.0 || samples[1].VerticalTECU != 12.0 {
		t.Fatalf("leveling = %v, %+v, %v, %v", bias, samples, err, sampleErr)
	}
	point, err := TECIonosphericPiercePoint(0.4, -1.2, math.Pi/2, 0.7, config)
	if err != nil || point.LatitudeRad != 0.39999999999999997 || point.LongitudeRad != -1.2 || point.ShellHeightM != 350000.0 {
		t.Fatalf("pierce point = %+v, %v", point, err)
	}
}

func TestTECRefusalsAreTyped(t *testing.T) {
	reference := loadTECReference(t)
	config, err := DefaultTECConfig()
	if err != nil {
		t.Fatal(err)
	}
	good := PPPDualFrequencyObservation{SatelliteID: "G01", AmbiguityID: "G01", P1M: 20000002.0, P2M: 20000000.0,
		Phi1Cycles: 110000000.0, Phi2Cycles: 85000000.0, F1Hz: 1575420000.0, F2Hz: 1227600000.0}
	infinite := good
	infinite.P1M = math.Inf(1)
	row := TECObservation{Observation: good, ElevationRad: 0.5, AzimuthRad: 1}
	cases := []struct {
		kind TECErrorKind
		name string
		call func() error
	}{
		{TECErrorNonFiniteObservation, "non_finite_observation", func() error { _, e := TECCodeGeometryFreeM(infinite); return e }},
		{TECErrorInvalidShellHeight, "invalid_shell_height", func() error {
			_, e := ThinShellMappingFunction(0.5, TECConfig{ShellHeightM: -1, EarthRadiusM: config.EarthRadiusM})
			return e
		}},
		{TECErrorInvalidEarthRadius, "invalid_earth_radius", func() error { return TECConfig{ShellHeightM: config.ShellHeightM}.Validate() }},
		{TECErrorInvalidFrequency, "invalid_frequency", func() error { _, e := SlantTECFromCodeGeometryFreeM(1, -1, 1227600000.0); return e }},
		{TECErrorEqualFrequencies, "equal_frequencies", func() error { _, e := SlantTECFromPhaseGeometryFreeM(1, 5, 5); return e }},
		{TECErrorInvalidReceiverLatitude, "invalid_receiver_latitude", func() error { _, e := TECIonosphericPiercePoint(2, 0, 0.5, 0, config); return e }},
		{TECErrorInvalidReceiverLongitude, "invalid_receiver_longitude", func() error { _, e := TECIonosphericPiercePoint(0, math.NaN(), 0.5, 0, config); return e }},
		{TECErrorInvalidElevation, "invalid_elevation", func() error { _, e := ThinShellMappingFunction(-0.1, config); return e }},
		{TECErrorInvalidAzimuth, "invalid_azimuth", func() error { _, e := TECIonosphericPiercePoint(0, 0, 0.5, math.Inf(-1), config); return e }},
		{TECErrorNonFiniteTEC, "non_finite_tec", func() error { _, e := VerticalTECFromSlantTEC(math.NaN(), 0.5, config); return e }},
		{TECErrorEmptyArc, "empty_arc", func() error { _, e := LevelSlantTECArc(nil, config); return e }},
		{TECErrorNoEpochs, "no_epochs", func() error { _, e := EstimateTEC(nil, config); return e }},
		{TECErrorNoObservations, "no_observations", func() error { _, e := EstimateTEC([]TECEpoch{{}}, config); return e }},
		{TECErrorNonFiniteEpochTime, "non_finite_epoch_time", func() error {
			_, e := EstimateTEC([]TECEpoch{{TimeS: math.NaN(), Observations: []TECObservation{row}}}, config)
			return e
		}},
		{TECErrorEpochsNotOrdered, "epochs_not_ordered", func() error {
			_, e := EstimateTEC([]TECEpoch{{TimeS: 1, Observations: []TECObservation{row}}, {TimeS: 0, Observations: []TECObservation{row}}}, config)
			return e
		}},
		{TECErrorInsufficientArcSamples, "insufficient_arc_samples", func() error {
			_, e := EstimateTEC([]TECEpoch{{Observations: []TECObservation{row}}}, config)
			return e
		}},
	}
	if len(cases) != len(reference.ErrorTexts) {
		t.Fatalf("%d refusal kinds, reference names %d", len(cases), len(reference.ErrorTexts))
	}
	for i, tc := range cases {
		if int(tc.kind) != i || tc.kind.String() != tc.name {
			t.Errorf("kind %d = %d %q", i, tc.kind, tc.kind.String())
		}
		text, err := tc.kind.Text()
		if err != nil || text != reference.ErrorTexts[i].Text {
			t.Errorf("%s text = %q, %v", tc.name, text, err)
		}
		err = tc.call()
		var status *StatusError
		if !errors.As(err, &status) || status.Code != StatusInvalidArgument {
			t.Errorf("%s: error = %v", tc.name, err)
			continue
		}
		var refusal *TECError
		if !errors.As(err, &refusal) {
			t.Errorf("%s: no typed refusal in %v", tc.name, err)
			continue
		}
		if refusal.Kind != tc.kind || refusal.Message != reference.ErrorTexts[i].Text || refusal.Error() != refusal.Message || refusal.Operation == "" ||
			refusal.Engine == nil || refusal.Engine.Family != EngineErrorFamilyTEC || refusal.Engine.Kind != tc.name {
			t.Errorf("%s: refusal = %+v", tc.name, refusal)
		}
	}
	for _, kind := range []TECErrorKind{TECErrorInsufficientArcSamples + 1, TECErrorUnknown, math.MaxUint32} {
		if kind.String() != "unknown" {
			t.Errorf("kind %d name = %q", kind, kind.String())
		}
		text, err := kind.Text()
		var status *StatusError
		if text != "" || !errors.As(err, &status) || status.Code != StatusInvalidArgument {
			t.Errorf("kind %d text = %q, %v", kind, text, err)
		}
	}
	if (*TECError)(nil).Error() == "" {
		t.Error("nil refusal has no text")
	}
	withNUL := good
	withNUL.SatelliteID = "G\x0001"
	if _, err := TECCodeGeometryFreeM(withNUL); err == nil {
		t.Error("an identifier with an embedded NUL was accepted")
	}
	if _, err := EstimateTEC([]TECEpoch{{Observations: []TECObservation{{Observation: withNUL, ElevationRad: 0.5}}}}, config); err == nil {
		t.Error("an epoch identifier with an embedded NUL was accepted")
	}
}

func TestTECValueEquality(t *testing.T) {
	reference := loadTECReference(t)
	epochs := tecReferenceEpochs(reference)
	observation := epochs[0].Observations[0]
	if equal, err := observation.Equal(observation); err != nil || !equal {
		t.Fatalf("observation equals itself = %v, %v", equal, err)
	}
	for name, change := range map[string]func(*TECObservation){
		"azimuth":   func(o *TECObservation) { o.AzimuthRad = math.Nextafter(o.AzimuthRad, 10) },
		"satellite": func(o *TECObservation) { o.Observation.SatelliteID = "G08" },
		"lli":       func(o *TECObservation) { o.Observation.HasLLI2 = !o.Observation.HasLLI2 },
		"nan":       func(o *TECObservation) { o.ElevationRad = math.NaN() },
	} {
		other := observation
		change(&other)
		if equal, err := observation.Equal(other); err != nil || equal {
			t.Errorf("%s: equal = %v, %v", name, equal, err)
		}
	}
	nan := observation
	nan.ElevationRad = math.NaN()
	if equal, err := nan.Equal(nan); err != nil || equal {
		t.Errorf("NaN observation equals itself = %v, %v", equal, err)
	}
	if equal, err := epochs[0].Equal(epochs[0]); err != nil || !equal {
		t.Fatalf("epoch equals itself = %v, %v", equal, err)
	}
	if equal, err := epochs[0].Equal(epochs[1]); err != nil || equal {
		t.Fatalf("distinct epochs equal = %v, %v", equal, err)
	}
	shorter := epochs[0]
	shorter.Observations = shorter.Observations[:1]
	if equal, err := epochs[0].Equal(shorter); err != nil || equal {
		t.Fatalf("epochs with different observation counts equal = %v, %v", equal, err)
	}
	if equal, err := (TECEpoch{}).Equal(TECEpoch{}); err != nil || !equal {
		t.Fatalf("empty epochs equal = %v, %v", equal, err)
	}
}

func TestTECHandleEqualityAndLifetime(t *testing.T) {
	reference := loadTECReference(t)
	config := reference.Config.public()
	first, second := reference.Observations[0].public(), reference.Observations[1].public()

	codeA, err := EstimateCodeSlantTEC(first)
	if err != nil {
		t.Fatal(err)
	}
	codeB, err := EstimateCodeSlantTEC(first)
	if err != nil {
		t.Fatal(err)
	}
	codeC, err := EstimateCodeSlantTEC(second)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		other *TECCodeSlantEstimate
		want  bool
	}{{codeA, true}, {codeB, true}, {codeC, false}} {
		if equal, err := codeA.Equal(tc.other); err != nil || equal != tc.want {
			t.Errorf("code estimate equal = %v, %v, want %v", equal, err, tc.want)
		}
	}
	phaseA, err := EstimatePhaseSlantTEC(first)
	if err != nil {
		t.Fatal(err)
	}
	phaseB, err := EstimatePhaseSlantTEC(first)
	if err != nil {
		t.Fatal(err)
	}
	phaseC, err := EstimatePhaseSlantTEC(second)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		other *TECPhaseSlantEstimate
		want  bool
	}{{phaseA, true}, {phaseB, true}, {phaseC, false}} {
		if equal, err := phaseA.Equal(tc.other); err != nil || equal != tc.want {
			t.Errorf("phase estimate equal = %v, %v, want %v", equal, err, tc.want)
		}
	}
	arc := tecReferenceArc(reference)
	levelA, err := LevelSlantTECArc(arc, config)
	if err != nil {
		t.Fatal(err)
	}
	levelB, err := LevelSlantTECArc(arc, config)
	if err != nil {
		t.Fatal(err)
	}
	levelC, err := LevelSlantTECArc(arc[:len(arc)-1], config)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		other *TECLevelingResult
		want  bool
	}{{levelA, true}, {levelB, true}, {levelC, false}} {
		if equal, err := levelA.Equal(tc.other); err != nil || equal != tc.want {
			t.Errorf("leveling equal = %v, %v, want %v", equal, err, tc.want)
		}
	}
	epochs := tecReferenceEpochs(reference)
	estimateA, err := EstimateTEC(epochs, config)
	if err != nil {
		t.Fatal(err)
	}
	estimateB, err := EstimateTEC(epochs, config)
	if err != nil {
		t.Fatal(err)
	}
	estimateC, err := EstimateTEC(epochs, TECConfig{ShellHeightM: 450000, EarthRadiusM: config.EarthRadiusM})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		other *TECEstimate
		want  bool
	}{{estimateA, true}, {estimateB, true}, {estimateC, false}} {
		if equal, err := estimateA.Equal(tc.other); err != nil || equal != tc.want {
			t.Errorf("estimate equal = %v, %v, want %v", equal, err, tc.want)
		}
	}

	// A closed or nil handle reports ErrClosed from every accessor, on either
	// side of a comparison, and Close stays safe to repeat.
	for _, closer := range []interface{ Close() error }{codeB, codeC, phaseB, phaseC, levelB, levelC, estimateB, estimateC, codeB, phaseB, levelB, estimateB} {
		if err := closer.Close(); err != nil {
			t.Fatal(err)
		}
	}
	closed := func(label string, err error) {
		t.Helper()
		if !errors.Is(err, ErrClosed) {
			t.Errorf("%s: error = %v, want ErrClosed", label, err)
		}
	}
	_, err = codeB.Values()
	closed("closed code values", err)
	_, err = codeA.Equal(codeB)
	closed("code equal closed", err)
	_, err = codeB.Equal(codeA)
	closed("closed code equal", err)
	_, err = codeA.Equal(nil)
	closed("code equal nil", err)
	_, err = phaseB.Values()
	closed("closed phase values", err)
	_, err = phaseA.Equal(phaseB)
	closed("phase equal closed", err)
	_, err = phaseA.Equal(nil)
	closed("phase equal nil", err)
	_, err = levelB.PhaseBiasTECU()
	closed("closed leveling bias", err)
	_, err = levelB.Len()
	closed("closed leveling length", err)
	_, err = levelB.Samples()
	closed("closed leveling samples", err)
	_, err = levelA.Equal(levelB)
	closed("leveling equal closed", err)
	_, err = levelA.Equal(nil)
	closed("leveling equal nil", err)
	_, err = estimateB.ArcCount()
	closed("closed estimate arc count", err)
	_, err = estimateB.Arc(0)
	closed("closed estimate arc", err)
	_, err = estimateB.Arcs()
	closed("closed estimate arcs", err)
	_, err = estimateA.Equal(estimateB)
	closed("estimate equal closed", err)
	_, err = estimateA.Equal(nil)
	closed("estimate equal nil", err)

	var nilCode *TECCodeSlantEstimate
	var nilPhase *TECPhaseSlantEstimate
	var nilLevel *TECLevelingResult
	var nilEstimate *TECEstimate
	if nilCode.Close() != nil || nilPhase.Close() != nil || nilLevel.Close() != nil || nilEstimate.Close() != nil {
		t.Error("closing a nil handle failed")
	}
	_, err = nilCode.Values()
	closed("nil code values", err)
	_, err = nilPhase.Values()
	closed("nil phase values", err)
	_, err = nilLevel.Samples()
	closed("nil leveling samples", err)
	_, err = nilEstimate.ArcCount()
	closed("nil estimate arc count", err)

	for _, closer := range []interface{ Close() error }{codeA, phaseA, levelA, estimateA} {
		if err := closer.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// Handles that are dropped without Close are released by their cleanups, and
// handles in use from several goroutines stay valid until the last Close.
func TestTECHandlesReleaseWithoutClose(t *testing.T) {
	reference := loadTECReference(t)
	config := reference.Config.public()
	epochs := tecReferenceEpochs(reference)
	arc := tecReferenceArc(reference)
	observation := reference.Observations[0].public()
	for i := 0; i < 200; i++ {
		if _, err := EstimateCodeSlantTEC(observation); err != nil {
			t.Fatal(err)
		}
		if _, err := EstimatePhaseSlantTEC(observation); err != nil {
			t.Fatal(err)
		}
		if _, err := LevelSlantTECArc(arc, config); err != nil {
			t.Fatal(err)
		}
		if _, err := EstimateTEC(epochs, config); err != nil {
			t.Fatal(err)
		}
	}
	runtime.GC()
	runtime.GC()

	estimate, err := EstimateTEC(epochs, config)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 8)
	for i := 0; i < cap(done); i++ {
		go func() {
			var first error
			for j := 0; j < 50; j++ {
				if _, err := estimate.Arcs(); err != nil && !errors.Is(err, ErrClosed) && first == nil {
					first = err
				}
			}
			done <- first
		}()
	}
	if err := estimate.Close(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < cap(done); i++ {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}

func TestTECInputsRejectPositionalLiterals(t *testing.T) {
	for _, value := range []any{PPPDualFrequencyObservation{}, TECConfig{}, TECObservation{}, TECEpoch{}, TECLevelingSample{}} {
		typ := reflect.TypeOf(value)
		if field, exists := typ.FieldByName("_"); !exists || field.IsExported() {
			t.Errorf("%s permits positional literals", typ)
		}
	}
}

// Comparing two handles in both argument orders while both are being closed
// always finishes: every comparison returns a value or ErrClosed.
func TestTECHandleEqualInBothOrdersDuringClose(t *testing.T) {
	reference := loadTECReference(t)
	config := reference.Config.public()
	epochs := tecReferenceEpochs(reference)
	arc := tecReferenceArc(reference)
	observation := reference.Observations[0].public()
	type pair struct {
		forward, backward     func() (bool, error)
		closeLeft, closeRight func() error
	}
	kinds := map[string]func() (pair, error){
		"code": func() (pair, error) {
			a, err := EstimateCodeSlantTEC(observation)
			if err != nil {
				return pair{}, err
			}
			b, err := EstimateCodeSlantTEC(observation)
			return pair{func() (bool, error) { return a.Equal(b) }, func() (bool, error) { return b.Equal(a) }, a.Close, b.Close}, err
		},
		"phase": func() (pair, error) {
			a, err := EstimatePhaseSlantTEC(observation)
			if err != nil {
				return pair{}, err
			}
			b, err := EstimatePhaseSlantTEC(observation)
			return pair{func() (bool, error) { return a.Equal(b) }, func() (bool, error) { return b.Equal(a) }, a.Close, b.Close}, err
		},
		"leveling": func() (pair, error) {
			a, err := LevelSlantTECArc(arc, config)
			if err != nil {
				return pair{}, err
			}
			b, err := LevelSlantTECArc(arc, config)
			return pair{func() (bool, error) { return a.Equal(b) }, func() (bool, error) { return b.Equal(a) }, a.Close, b.Close}, err
		},
		"estimate": func() (pair, error) {
			a, err := EstimateTEC(epochs, config)
			if err != nil {
				return pair{}, err
			}
			b, err := EstimateTEC(epochs, config)
			return pair{func() (bool, error) { return a.Equal(b) }, func() (bool, error) { return b.Equal(a) }, a.Close, b.Close}, err
		},
	}
	for name, build := range kinds {
		failures := make(chan error, 1)
		report := func(err error) {
			select {
			case failures <- err:
			default:
			}
		}
		finished := make(chan struct{})
		go func() {
			defer close(finished)
			for i := 0; i < 100; i++ {
				handles, err := build()
				if err != nil {
					report(err)
					return
				}
				var group, running sync.WaitGroup
				compare := func(equal func() (bool, error)) {
					defer group.Done()
					for first := true; ; first = false {
						same, err := equal()
						if first {
							running.Done()
						}
						if errors.Is(err, ErrClosed) {
							return
						}
						if err != nil {
							report(err)
							return
						}
						if !same {
							report(errors.New("handles of the same input compare unequal"))
						}
					}
				}
				shut := func(closeHandle func() error) {
					defer group.Done()
					running.Wait()
					if err := closeHandle(); err != nil {
						report(err)
					}
				}
				for g := 0; g < 4; g++ {
					group.Add(2)
					running.Add(2)
					go compare(handles.forward)
					go compare(handles.backward)
				}
				group.Add(2)
				go shut(handles.closeLeft)
				go shut(handles.closeRight)
				group.Wait()
			}
		}()
		select {
		case <-finished:
		case <-time.After(60 * time.Second):
			t.Fatalf("%s: comparisons and closes did not finish", name)
		}
		select {
		case err := <-failures:
			t.Errorf("%s: %v", name, err)
		default:
		}
	}
}

// A leveled arc whose bias or leveled values leave the double range is
// refused with the engine's non-finite TEC kind; finite results of large
// inputs are still returned.
func TestTECLevelingRefusesNonFiniteResults(t *testing.T) {
	reference := loadTECReference(t)
	config := reference.Config.public()
	wantText, err := TECErrorNonFiniteTEC.Text()
	if err != nil {
		t.Fatal(err)
	}
	_, engineRefusal := SlantTECFromCodeGeometryFreeM(1e308, reference.Observations[0].public().F1Hz, reference.Observations[0].public().F2Hz)
	var engineStatus *StatusError
	if !errors.As(engineRefusal, &engineStatus) {
		t.Fatalf("engine overflow refusal = %v", engineRefusal)
	}
	// The engine names the operation in its own refusals of the same calls.
	// The engine names the operation and the entry point in its own refusals
	// of the same calls.
	type origin struct{ operation, entry string }
	engineOrigin := func(err error) origin {
		t.Helper()
		var status *StatusError
		var refusal *TECError
		if !errors.As(err, &status) || !errors.As(err, &refusal) || refusal.Engine == nil {
			t.Fatalf("engine refusal = %v", err)
		}
		entry, _, found := strings.Cut(status.Detail, ": ")
		if !found {
			t.Fatalf("engine refusal detail = %q", status.Detail)
		}
		return origin{refusal.Operation, entry}
	}
	_, emptyArc := LevelSlantTECArc(nil, config)
	_, noEpochs := EstimateTEC(nil, config)
	levelOrigin, estimateOrigin := engineOrigin(emptyArc), engineOrigin(noEpochs)
	checkRefusal := func(label string, want origin, err error) {
		t.Helper()
		var status *StatusError
		if !errors.As(err, &status) || status.Code != engineStatus.Code || status.Text != engineStatus.Text || status.Detail != want.entry+": "+wantText {
			t.Errorf("%s: error = %v, want detail %q", label, err, want.entry+": "+wantText)
			return
		}
		var refusal *TECError
		if !errors.As(err, &refusal) || refusal.Kind != TECErrorNonFiniteTEC || refusal.Message != wantText || refusal.Operation != want.operation || refusal.Engine != nil {
			t.Errorf("%s: refusal = %+v in %v, want operation %q", label, refusal, err, want.operation)
		}
	}
	for label, samples := range map[string][]TECLevelingSample{
		"sum of differences overflows": {
			{CodeSlantTECU: 1.7e308, PhaseSlantTECU: 1, ElevationRad: 1},
			{CodeSlantTECU: 1.7e308, PhaseSlantTECU: 1, ElevationRad: 1},
		},
		"difference overflows": {
			{CodeSlantTECU: 1.7e308, PhaseSlantTECU: -1.7e308, ElevationRad: 1},
			{CodeSlantTECU: 1.7e308, PhaseSlantTECU: -1.7e308, ElevationRad: 1},
		},
		"leveled sample overflows": {
			{CodeSlantTECU: -1.7e308, PhaseSlantTECU: 0, ElevationRad: 1},
			{CodeSlantTECU: -1.7e308, PhaseSlantTECU: -1.7e308, ElevationRad: 1},
		},
	} {
		result, err := LevelSlantTECArc(samples, config)
		if result != nil {
			t.Errorf("%s: a result was returned", label)
			_ = result.Close()
		}
		checkRefusal(label, levelOrigin, err)
	}

	large := []TECLevelingSample{
		{CodeSlantTECU: 1e300, PhaseSlantTECU: 1, ElevationRad: 1},
		{CodeSlantTECU: 1e300, PhaseSlantTECU: 1, ElevationRad: 1},
	}
	result, err := LevelSlantTECArc(large, config)
	if err != nil {
		t.Fatalf("large finite arc: %v", err)
	}
	t.Cleanup(func() {
		if err := result.Close(); err != nil {
			t.Error(err)
		}
	})
	bias, err := result.PhaseBiasTECU()
	if err != nil || math.IsInf(bias, 0) || math.IsNaN(bias) {
		t.Errorf("large finite arc bias = %v, %v", bias, err)
	}

	// A stream whose code slant TEC is finite but whose arc sum is not.
	observation := reference.Observations[0].public()
	perMetre, err := SlantTECFromCodeGeometryFreeM(1, observation.F1Hz, observation.F2Hz)
	if err != nil {
		t.Fatal(err)
	}
	observation.P1M = observation.P2M + 1.7e308/perMetre
	if _, err := SlantTECFromCodeGeometryFreeM(observation.P1M-observation.P2M, observation.F1Hz, observation.F2Hz); err != nil {
		t.Fatalf("code slant TEC of the stream is not finite: %v", err)
	}
	row := TECObservation{Observation: observation, ElevationRad: 1}
	estimate, err := EstimateTEC([]TECEpoch{{TimeS: 0, Observations: []TECObservation{row}}, {TimeS: 30, Observations: []TECObservation{row}}}, config)
	if estimate != nil {
		t.Error("stream: an estimate was returned")
		_ = estimate.Close()
	}
	checkRefusal("stream", estimateOrigin, err)
}
