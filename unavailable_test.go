//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"fmt"
	"testing"

	"sidereon.dev/go/v4/internal/native"
)

// TestUnavailableBuildReturnsUnavailable checks one call from each API family
// in a build without the native library.
func TestUnavailableBuildReturnsUnavailable(t *testing.T) {
	epoch := CivilDateTime{Year: 2020, Month: 6, Day: 25}
	calls := []struct {
		family string
		call   func() error
	}{
		{"time", func() error { _, err := CivilToJ2000Seconds(epoch); return err }},
		{"leap seconds", func() error { _, err := TryFindLeapSeconds(2459000.5); return err }},
		{"frames", func() error { _, err := PolarMotionMatrix(0, 0); return err }},
		{"geodesy", func() error { _, err := GeodesicInverse(0, 0, 1, 1); return err }},
		{"orbital elements", func() error {
			_, err := CartesianToClassical(CartesianState{PositionKm: [3]float64{7000, 0, 0}, VelocityKmPerS: [3]float64{0, 7.5, 0}}, 398600.4418)
			return err
		}},
		{"sun and moon", func() error { _, _, err := SunMoonECI(0); return err }},
		{"TLE", func() error { _, err := ParseTLE("", ""); return err }},
		{"OMM", func() error { _, err := ParseOMMKVN([]byte("CCSDS_OMM_VERS = 2.0\n")); return err }},
		{"TDM", func() error { _, err := ParseTDMKVN([]byte("CCSDS_TDM_VERS = 2.0\n")); return err }},
		{"SP3", func() error { _, err := LoadSP3([]byte("#dP")); return err }},
		{"RINEX observation", func() error { _, err := ParseRINEXObservation([]byte("     3.04")); return err }},
		{"broadcast ephemeris", func() error { _, err := ParseBroadcastEphemeris([]byte("     3.04")); return err }},
		{"RINEX clock", func() error { _, err := ParseRINEXClock([]byte("     3.04")); return err }},
		{"IONEX", func() error { _, err := ParseIONEX([]byte("     1.0")); return err }},
		{"BLQ", func() error { _, _, err := ParseBLQ([]byte("$$ BLQ\n")); return err }},
		{"RTCM", func() error { _, err := DecodeRTCM([]byte{0xd3, 0, 0}); return err }},
		{"SSR", func() error { _, err := DecodeSSRMessage([]byte{0x3e, 0xd0}); return err }},
		{"RTKLIB numbering", func() error { _, err := RTKLIBSatelliteNumber(GNSSSystemGPS, 1); return err }},
		{"RTK", func() error { _, err := DefaultRTKFloatOptions(); return err }},
		{"PPP float", func() error { _, err := DefaultPPPFloatOptions(); return err }},
		{"PPP kinematic", func() error { _, err := DefaultPPPKinematicConfig(); return err }},
		{"PPP RAIM", func() error { _, err := PPPRAIMGlobalTest(nil, 4, PPPRAIMConfig{}); return err }},
		{"PPP cycle slip", func() error { _, err := DefaultPPPCycleSlipConfig(); return err }},
		{"PPP velocity", func() error {
			_, err := PredictPPPRangeRateMS(PPPVelocityObservation{}, PPPReceiverVelocityState{})
			return err
		}},
		{"TEC", func() error { _, err := DefaultTECConfig(); return err }},
		{"TEC estimate", func() error { _, err := TECCodeGeometryFreeM(PPPDualFrequencyObservation{}); return err }},
		{"TEC grid", func() error { _, _, err := NewTECGrid(TECGridInput{}); return err }},
		{"event finder", func() error { _, err := EventSignChangeBracketed(-1, 1); return err }},
		{"own forces", func() error { _, err := DefaultSolidEarthTideOptions(); return err }},
		{"atmosphere options", func() error { _, err := DefaultAtmosphereOptions(); return err }},
		{"NMEA writers", func() error { _, err := WriteNMEAHDT("GP", nil); return err }},
		{"scenario checks", func() error { return ScenarioValidateJSON([]byte("{}")) }},
		{"estimation", func() error { _, err := NIS(1, 1); return err }},
		{"fusion", func() error { _, err := DefaultFusionFilterConfig(); return err }},
		{"integrity", func() error { _, err := RunARAIM(ARAIMGeometry{}, ARAIMISM{}, ARAIMAllocation{}); return err }},
		{"orbit parameter names", func() error { _, err := StateParameterNames(); return err }},
		{"orbit fit v2 options", func() error { _, err := OrbitFitOptionsV2Defaults(); return err }},
		{"GNSS attitude provider", func() error { _, err := NewGNSSAttitudeProvider(nil); return err }},
		{"SBAS iono grid", func() error { _, err := NewSBASIonoGrid(1, nil); return err }},
		{"SPP inputs v3", func() error { _, err := SPPInputsV3Init(); return err }},
		{"geometry quality classify", func() error { _, err := ClassifyGeometryQuality(4, 4, 2, 2.0, 1.5, false, nil); return err }},
		{"RTK wide-lane fixed arc config", func() error { _, err := DefaultRTKWideLaneFixedArcConfig(); return err }},
		{"satellite metadata", func() error { _, err := ParseSatelliteMetadata([]byte("%=SNX")); return err }},
		{"satellite metadata SVN", func() error { _, err := ParseSVN("G074"); return err }},
		{"broadcast fit options", func() error { _, err := DefaultBroadcastFitOptions(); return err }},
		{"broadcast fit message", func() error { _, err := BroadcastFitMessageGPSLNAV.NominalFitIntervalS(); return err }},
		{"eclipse season options", func() error { _, err := DefaultSeasonOptions(); return err }},
		{"eclipse season yaw rate limit", func() error { _, err := EclipseSeasonYawRateBetaLimitRad(1e-4, 1e-3); return err }},
		{"prediction span", func() error { _, err := NewPredictionSpan(0, 60, 30); return err }},
		{"prediction receiver grid", func() error { _, err := DefaultReceiverGrid(); return err }},
		{"prediction quality options", func() error { _, err := DefaultPredictionQualityOptions(); return err }},
		{"frame geocentric up", func() error { _, err := FrameGeocentricUp([3]float64{1, 0, 0}); return err }},
		{"integrity ellipse", func() error { _, err := IntegrityErrorEllipse2x2([4]float64{1, 0, 0, 1}, 0.95); return err }},
		{"orbit determination sample orbits", func() error {
			_, err := FitPreciseEphemerisSampleOrbits(nil, nil, nil, PropagationEnvironment{})
			return err
		}},
		{"HAS MT1 decode", func() error { _, err := DecodeHASMT1Message([]byte{0}); return err }},
		{"HAS validity interval", func() error { _, _, err := HASValidityIntervalS(0); return err }},
		{"satellite selection default", func() error { _, err := DefaultSatelliteSelection(); return err }},
		{"gap fit options default", func() error { _, err := DefaultGapFitOptions(); return err }},
		{"SP3 orbit event options default", func() error { _, err := DefaultSP3OrbitEventOptions(); return err }},
		{"clock jump options default", func() error { _, err := DefaultClockJumpOptions(); return err }},
		{"broadcast event options default", func() error { _, err := DefaultBroadcastEventOptions(); return err }},
		{"SP3 orbit events", func() error { _, err := SP3OrbitEvents(nil, nil); return err }},
		{"SP3 clock events", func() error { _, err := SP3ClockEvents(nil, nil); return err }},
		{"clock series jumps", func() error { _, err := ClockSeriesJumps("G03", nil, nil); return err }},
		{"post-event seed history", func() error { _, err := (PostEventSeed{}).HistorySAt(0); return err }},
		{"terrain horizon options", func() error { _, err := DefaultHorizonMaskOptions(); return err }},
		{"geoid PROJ GTX", func() error { _, err := GeoidGridFromPROJGTX(nil, GeoidLengthUnitMeters); return err }},
		{"geodesic ellipsoid", func() error { _, err := NewGeodesicEllipsoid(6378137.0, 0); return err }},
		{"plate motion poles", func() error { _, err := PlateMotionPoles(PlateMotionModelITRF2020PMM); return err }},
		{"extended NMEA parse", func() error { _, err := ParseNMEAMessage([]byte("$HEHDT,10.0,T*00"), nil); return err }},
		{"GNSS almanac parse", func() error { _, err := ParseGNSSAlmanac(nil, GNSSAlmanacFormatSEM, 2450, nil); return err }},
		{"IGS ERP parse", func() error { _, err := ParseIGSERP(nil); return err }},
		{"EOP conversion options", func() error { _, err := DefaultEOPConversionOptions(); return err }},
		{"EOP data product", func() error { _, err := DataEarthOrientationProduct("finals2000a_all"); return err }},
		{"almanac split-JD moon phase", func() error {
			_, err := AlmanacMoonPhaseDegJD(nil, JulianDate{Whole: 2460409}, AlmanacTimeScaleTT)
			return err
		}},
		{"catalog screening options", func() error { _, err := DefaultCatalogScreeningOptions(); return err }},
		{"TLE catalog number", func() error { _, err := EncodeTLECatalogNumber(5); return err }},
		{"catalog pairs", func() error { _, err := ScreenCatalogPairs([][3]float64{{1}}, 1); return err }},
		{"orbit message of data", func() error { _, err := NewOEMFromData(OEMData{}); return err }},
		{"UT1 of a propagation", func() error { _, err := PropagationUT1Degraded(func() error { return nil }); return err }},
		{"source batch", func() error { _, err := LocateSourceBatch(nil, nil, 1, nil, true, true); return err }},
		{"time tables", func() error { _, err := NewTimeTables(nil, nil); return err }},
		{"UT1 validity", func() error {
			_, err := WithUT1Validity(TimeScales{}, false, func(TimeScales) error { return nil })
			return err
		}},
		{"zonal tides", func() error { _, err := ZonalTideUT1SCorrection(0); return err }},
		{"sun elevation options", func() error { _, err := DefaultSunElevationOptions(); return err }},
		{"kernels", func() error { _, err := NewSPKKernels(); return err }},
		{"TCA catalog screening options", func() error { _, err := DefaultTCACatalogScreeningOptions(); return err }},
		{"broadcast options default", func() error { _, err := DefaultBroadcastOptions(); return err }},
		{"LAMBDA search options default", func() error { _, err := DefaultLambdaSearchOptions(); return err }},
		{"relpos v2 options default", func() error { _, err := DefaultRelposOptionsV2(); return err }},
		{"Eckstein-Hechler terms", func() error {
			_, err := EcksteinHechlerOsculatingElementsWithTerms(CircularElements{}, ZonalHarmonics{}, EcksteinHechlerTermsPublished)
			return err
		}},
		{"dense linear least squares options", func() error { _, err := DefaultLinearLeastSquaresOptions(); return err }},
		{"NNLS options", func() error { _, err := DefaultNNLSOptions(); return err }},
		{"dense QP options", func() error { _, err := DefaultDenseQPOptions(); return err }},
		{"TRLS solve options", func() error { _, err := DefaultTRLSSolveOptions(); return err }},
		{"exact pass options", func() error { _, err := DefaultExactPassOptions(); return err }},
		{"look angle options", func() error { _, err := DefaultLookAngleOptions(); return err }},
		{"tropo mapping options", func() error { _, err := DefaultTropoMappingOptions(); return err }},
		{"pass instant to UTC epoch", func() error { _, err := PassInstantToUTCEpoch(ClockEpoch{}); return err }},
		{"frame TEME to GCRS matrix", func() error { _, err := FrameTEMEToGCRSMatrix(TimeScales{}); return err }},
		{"TCA TEME to GCRS covariance", func() error {
			_, err := TCATEMEToGCRSPositionCovariance([3][3]float64{}, JulianDate{})
			return err
		}},
		{"time scales from TT split", func() error { _, err := TimeScalesFromTTSplit(2451545.0, 0.0); return err }},
		{"ISO 8601 parse options", func() error { _, err := DefaultISO8601ParseOptions(); return err }},
		{"ISO 8601 parse instant", func() error { _, err := ParseISO8601Instant("2026-01-01T00:00:00Z", UTC, nil); return err }},
		{"GPS coord seconds", func() error { _, err := NewGPSCoordSeconds(GPST, 0, 0); return err }},
		{"GPS coord days", func() error { _, err := NewGPSCoordDays(GPST, 0, 0); return err }},
		{"MJD split", func() error { _, err := NewModifiedJulianDateSplit(TT, 60000.0, 0.0); return err }},
		{"CCSDS CDS decode options", func() error { _, err := DefaultCCSDSCDSDecodeOptions(); return err }},
		{"CCSDS CUC decode options", func() error { _, err := DefaultCCSDSCUCDecodeOptions(); return err }},
		{"media predict options", func() error { _, err := DefaultMediaPredictOptions(); return err }},
		{"mmap terrain from DTED tile list", func() error { _, err := MMapTerrainFromDTEDTileList(nil); return err }},
		{"mmap terrain from DTED tree", func() error { _, err := MMapTerrainFromDTEDTree("missing"); return err }},
	}
	for _, c := range calls {
		t.Run(c.family, func(t *testing.T) {
			if err := c.call(); !errors.Is(err, native.ErrUnavailable) {
				t.Fatalf("error = %v, want one matching native.ErrUnavailable", err)
			}
		})
	}
}

// TestUnavailableBuildPanicsWithoutErrorResult checks that each call without an
// error result whose value comes from the native engine panics with the
// unavailable error instead of returning a zero value.
func TestUnavailableBuildPanicsWithoutErrorResult(t *testing.T) {
	calls := []struct {
		name string
		call func()
	}{
		{"TDBFromTTJ2000Seconds", func() { _ = TDBFromTTJ2000Seconds(8e8) }},
		{"TTFromTDBJ2000Seconds", func() { _ = TTFromTDBJ2000Seconds(8e8) }},
		{"TDBMinusTTSeconds", func() { _ = TDBMinusTTSeconds(8e8) }},
		{"VariationalEpochFromTDBSeconds", func() { _ = VariationalEpochFromTDBSeconds(0, 60) }},
		{"DefaultIntegratorOptions", func() { _ = DefaultIntegratorOptions() }},
		{"CircularElements.Eccentricity", func() { _ = CircularElements{}.Eccentricity() }},
		{"AnalyticTheory.String", func() { _ = AnalyticTheoryBrouwerLyddane.String() }},
		{"DefaultMeanConversionOptionsBrouwerLyddane", func() { _ = DefaultMeanConversionOptionsBrouwerLyddane() }},
		{"DefaultMeanConversionOptionsEcksteinHechler", func() { _ = DefaultMeanConversionOptionsEcksteinHechler() }},
		{"DefaultZonalHarmonics", func() { _ = DefaultZonalHarmonics() }},
		{"ZonalHarmonicsEarth", func() { _ = ZonalHarmonicsEarth() }},
		{"IAU2015SolarRadiusKm", func() { _ = IAU2015SolarRadiusKm() }},
		{"DefaultAtmosphereInput", func() { _ = DefaultAtmosphereInput() }},
		{"AccelerationPartialsZeros", func() { _ = AccelerationPartialsZeros() }},
		{"ECOM1CoefficientCount", func() { _ = ECOM1CoefficientCount() }},
		{"ECOM2D2B1CoefficientCount", func() { _ = ECOM2D2B1CoefficientCount() }},
		{"ECOM2D4B1CoefficientCount", func() { _ = ECOM2D4B1CoefficientCount() }},
		{"DefaultRadiationShadowOptions", func() { _ = DefaultRadiationShadowOptions() }},
		{"DefaultTurnTiming", func() { _ = DefaultTurnTiming() }},
		{"GNSSBlock.String", func() { _ = GNSSBlockGPSIIF.String() }},
		{"BeiDou2OnToYsBetaRad", func() { _ = BeiDou2OnToYsBetaRad() }},
		{"BeiDou2YsToOnBetaRad", func() { _ = BeiDou2YsToOnBetaRad() }},
		{"BeiDou3CASTIGSOTurn", func() { _ = BeiDou3CASTIGSOTurn() }},
		{"BeiDou3CASTMEOTurn", func() { _ = BeiDou3CASTMEOTurn() }},
		{"BeiDou3SECMBeta0Rad", func() { _ = BeiDou3SECMBeta0Rad() }},
		{"GalileoFOCTurn", func() { _ = GalileoFOCTurn() }},
		{"GalileoIOVBetaXRad", func() { _ = GalileoIOVBetaXRad() }},
		{"GalileoIOVBetaYRad", func() { _ = GalileoIOVBetaYRad() }},
		{"GLONASSMDefaultYawRateRadS", func() { _ = GLONASSMDefaultYawRateRadS() }},
		{"GLONASSMShadowLimitRad", func() { _ = GLONASSMShadowLimitRad() }},
		{"GPSIIADefaultYawBiasRad", func() { _ = GPSIIADefaultYawBiasRad() }},
		{"GPSIIFDefaultYawBiasRad", func() { _ = GPSIIFDefaultYawBiasRad() }},
		{"GPSIIFDefaultYawRateRadS", func() { _ = GPSIIFDefaultYawRateRadS() }},
		{"GPSIIIBetaXRad", func() { _ = GPSIIIBetaXRad() }},
		{"GPSIIIBetaYRad", func() { _ = GPSIIIBetaYRad() }},
		{"GPSIIRDefaultYawRateRadS", func() { _ = GPSIIRDefaultYawRateRadS() }},
		{"GPSShadowLimitRad", func() { _ = GPSShadowLimitRad() }},
		{"DefaultARAIMAlgorithm", func() { _ = DefaultARAIMAlgorithm() }},
		{"StateParameterNameCount", func() { _ = StateParameterNameCount() }},
		{"DefaultOrbitParameterFitOptions", func() { _ = DefaultOrbitParameterFitOptions() }},
		{"OrbitParameterFitOptions.Equal", func() { _ = OrbitParameterFitOptions{}.Equal(OrbitParameterFitOptions{}) }},
		{"DefaultNormalizedQROptions", func() { _ = DefaultNormalizedQROptions() }},
		{"DefaultOrbitParameterEstimator", func() { _ = DefaultOrbitParameterEstimator() }},
		{"DefaultOrbitFitEstimator", func() { _ = DefaultOrbitFitEstimator() }},
		{"DefaultTrustRegionSolve", func() { _ = DefaultTrustRegionSolve() }},
		{"OrbitParameterEstimatorNormalizedQR", func() { _ = OrbitParameterEstimatorNormalizedQR(nil) }},
		{"OrbitParameterEstimator.NormalizedQROptions", func() { _, _ = OrbitParameterEstimator{}.NormalizedQROptions() }},
		{"DefaultVelocityHalfStepS", func() { _ = DefaultVelocityHalfStepS() }},
		{"MinVelocityHalfStepS", func() { _ = MinVelocityHalfStepS() }},
		{"DefaultOrbitScoreOptions", func() { _ = DefaultOrbitScoreOptions([]float64{3600}) }},
		{"OrbitRegime.String", func() { _ = OrbitRegimeMEO.String() }},
		{"ScoredProduct.String", func() { _ = ScoredProductSource.String() }},
		{"DefaultRelposOptions", func() { _ = DefaultRelposOptions() }},
		{"StalenessPolicyDays", func() { _ = StalenessPolicyDays(2) }},
		{"StalenessPolicySeconds", func() { _ = StalenessPolicySeconds(7200) }},
		{"StalenessPolicyDefault", func() { _ = StalenessPolicyDefault() }},
		{"DefaultRTKLIBSPPOptions", func() { _ = DefaultRTKLIBSPPOptions() }},
		{"StationTideConstantsDefault", func() { _ = StationTideConstantsDefault() }},
		{"DefaultTDMPolicy", func() { _ = DefaultTDMPolicy() }},
		{"StrictTDMPolicy", func() { _ = StrictTDMPolicy() }},
		{"LenientTDMPolicy", func() { _ = LenientTDMPolicy() }},
		{"DefaultTDMWritePolicy", func() { _ = DefaultTDMWritePolicy() }},
		{"StrictTDMWritePolicy", func() { _ = StrictTDMWritePolicy() }},
		{"LenientTDMWritePolicy", func() { _ = LenientTDMWritePolicy() }},
		{"NewAllanInput", func() { _ = NewAllanInput(AllanSeries{}, 1, nil) }},
		{"DefaultGeometryQualityThresholds", func() { _ = DefaultGeometryQualityThresholds() }},
		{"IntegrityNormalQ", func() { _ = IntegrityNormalQ(0) }},
		{"EngineTolerances", func() { _ = EngineTolerances() }},
		{"HASDCMMultiplier", func() { _ = HASDCMMultiplier(0) }},
	}
	for _, c := range calls {
		t.Run(c.name, func(t *testing.T) {
			err := unavailablePanic(c.call)
			if !errors.Is(err, native.ErrUnavailable) {
				t.Fatalf("panic = %v, want an error matching native.ErrUnavailable", err)
			}
		})
	}
}

// TestUnavailableBuildKeepsDefinedResults checks calls whose result does not
// depend on the native engine.
func TestUnavailableBuildKeepsDefinedResults(t *testing.T) {
	if got := LibraryVersion(); got != (Version{}) {
		t.Fatalf("LibraryVersion() = %+v, want the zero Version", got)
	}
	options := &AllanOptions{TauGrid: TauGrid{AveragingFactors: []int{1, 2}}}
	var input AllanInput
	if err := unavailablePanic(func() { input = NewAllanInput(AllanSeries{}, 1, options) }); err != nil {
		t.Fatalf("NewAllanInput with options panicked: %v", err)
	}
	if input.Tau0S != 1 || len(input.Options.TauGrid.AveragingFactors) != 2 {
		t.Fatalf("NewAllanInput = %+v, want the supplied options", input)
	}
	var selected bool
	if err := unavailablePanic(func() { _, selected = OrbitParameterEstimatorColumnScaled().NormalizedQROptions() }); err != nil {
		t.Fatalf("column-scaled NormalizedQROptions panicked: %v", err)
	}
	if selected {
		t.Fatal("column-scaled NormalizedQROptions reported normalized QR")
	}
}

// unavailablePanic runs call and returns the error it panicked with, or nil
// when it returned normally.
func unavailablePanic(call func()) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			var ok bool
			if err, ok = recovered.(error); !ok {
				err = fmt.Errorf("non-error panic: %v", recovered)
			}
		}
	}()
	call()
	return nil
}
