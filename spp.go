package sidereon

import (
	"errors"

	"sidereon.dev/go/v4/internal/native"
)

// SPPObservation is one measured pseudorange in meters.
type SPPObservation struct {
	// SatelliteID is the GNSS satellite identifier for the measured pseudorange.
	SatelliteID string
	// PseudorangeM is the pseudorange m in metres.
	PseudorangeM float64
}

// QZSSClock selects how QZSS receiver-clock observations are modeled.
type QZSSClock uint32

const (
	// QZSSClockGPS assigns QZSS pseudoranges to the GPS receiver clock.
	QZSSClockGPS QZSSClock = iota
	// QZSSClockSeparate estimates an independent receiver clock for QZSS pseudoranges.
	QZSSClockSeparate
)

// TroposphereModel selects the native troposphere mapping model.
type TroposphereModel uint32

const (
	// TroposphereSaastamoinenNiell uses Saastamoinen zenith delay with Niell mapping. It is the default.
	TroposphereSaastamoinenNiell TroposphereModel = iota
	// TroposphereRTKLIB uses the RTKLIB troposphere model.
	TroposphereRTKLIB
)

// SPPModelOptions selects model variants used by SPP, RINEX, and static solves.
type SPPModelOptions struct {
	// QZSSClock selects the GPS-shared or separate QZSS receiver clock.
	QZSSClock QZSSClock
	// TroposphereModel selects the RTKLIB or Saastamoinen-Niell mapping.
	TroposphereModel TroposphereModel
}

// DefaultSPPModelOptions returns the native QZSS-clock and troposphere defaults.
func DefaultSPPModelOptions() (SPPModelOptions, error) {
	value, err := native.SPPModelOptionsInit()
	if err != nil {
		return SPPModelOptions{}, publicError(err)
	}
	return SPPModelOptions{QZSSClock: QZSSClock(value.QZSSClock), TroposphereModel: TroposphereModel(value.TroposphereModel)}, nil
}

// SPPConfig is the legacy C SPP input surface. Domain validation and all
// numerical behavior remain in the C library.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type SPPConfig struct {
	// Observations contains a detached copy; nil means this field is absent.
	Observations []SPPObservation
	// TRxJ2000S is the receiver epoch in seconds from J2000.
	TRxJ2000S float64
	// TRxSecondOfDayS is the receiver UTC seconds since midnight.
	TRxSecondOfDayS float64
	// DayOfYear is the one-based fractional day of year used by atmospheric models.
	DayOfYear float64
	// InitialGuess is [ECEF x, y, z, receiver clock range bias], all in metres.
	// A solve without a position finds its own start; a clock beside it is accepted
	// and changes nothing.
	InitialGuess [4]float64
	// Ionosphere corrects the ionosphere. It is on in DefaultSPPConfig, and off in
	// a literal that does not state it: single-frequency pseudoranges then keep an
	// error of many metres. It has to be off with PseudorangeCodeIonosphereFree,
	// which has no ionosphere delay left; the solve refuses both together.
	Ionosphere bool
	// Troposphere corrects the troposphere. It is on in DefaultSPPConfig, and off
	// in a literal that does not state it.
	Troposphere bool
	// WithGeodetic has no effect: the solution always has its latitude,
	// longitude and height.
	//
	// Deprecated: the field is not read.
	WithGeodetic bool
	// KlobucharAlpha contains the alpha coefficients [a0, a1, a2, a3] of the GPS
	// Klobuchar set. Eight zeros in KlobucharAlpha and KlobucharBeta state no set:
	// the solve takes that of the navigation product at reception, and is refused
	// where the product has none and a satellite needs it. KlobucharGPS20040101
	// gives a set to state then.
	KlobucharAlpha [4]float64
	// KlobucharBeta contains the beta coefficients [b0, b1, b2, b3] of the GPS set.
	KlobucharBeta [4]float64
	// PressureHPA is the atmospheric pressure at the receiver in hectopascals.
	// PressureHPA, TemperatureK and RelativeHumidity are stated together. All three
	// zero state no weather: the troposphere correction takes the standard
	// atmosphere at the receiver's height. Stated weather is refused without
	// Troposphere, and with TroposphereRTKLIB, which has its own atmosphere. A
	// humidity of 0 beside a pressure and a temperature is dry air.
	PressureHPA float64
	// TemperatureK is the temperature in kelvin; see PressureHPA.
	TemperatureK float64
	// RelativeHumidity is the relative humidity fraction; see PressureHPA.
	RelativeHumidity float64
	// Models selects QZSS clock and troposphere variants.
	Models SPPModelOptions
	// Validation optionally applies C's receiver plausibility gates before the
	// detached solution is returned.
	Validation *SolutionValidationOptions
	// PseudorangeCode states which code the pseudoranges are. The zero value,
	// PseudorangeCodeSingleFrequency, takes the broadcast single-frequency group
	// delay and the uncorrected-ionosphere variance; PseudorangeCodeIonosphereFree
	// takes neither, and takes the combined group delay for a BeiDou broadcast
	// clock. Any other value returns StatusInvalidArgument.
	PseudorangeCode PseudorangeCode
}

// DefaultSPPConfig returns the engine's defaults of a position solve: both
// corrections on, and no stated ionosphere coefficients and weather. Set the
// observations, the epoch and what differs.
func DefaultSPPConfig() (SPPConfig, error) {
	inputs, err := SPPInputsV2Init()
	return inputs.Base, err
}

// KlobucharGPS20040101 returns the GPS Klobuchar coefficients of 2004-01-01, which
// RTKLIB takes where it has no set. They are an average ionosphere and not that of
// the day; a solve takes them only where they are stated.
func KlobucharGPS20040101() (alpha, beta [4]float64, err error) {
	alpha, beta, err = native.KlobucharGPS20040101()
	return alpha, beta, publicError(err)
}

// AppliedIonosphere is the model that corrected the ionosphere of a system.
type AppliedIonosphere uint32

const (
	// AppliedIonosphereGPSKlobuchar is the Klobuchar model with the GPS set.
	AppliedIonosphereGPSKlobuchar AppliedIonosphere = 0
	// AppliedIonosphereBeiDouKlobuchar is the Klobuchar model with the BeiDou set.
	AppliedIonosphereBeiDouKlobuchar AppliedIonosphere = 1
	// AppliedIonosphereNeQuickG is NeQuick-G with the Galileo coefficients.
	AppliedIonosphereNeQuickG AppliedIonosphere = 2
	// AppliedIonosphereQZSSWideAreaKlobuchar is the Klobuchar model with the QZSS set for the wide area.
	AppliedIonosphereQZSSWideAreaKlobuchar AppliedIonosphere = 3
	// AppliedIonosphereQZSSJapanAreaKlobuchar is the Klobuchar model with the QZSS set for the area around Japan.
	AppliedIonosphereQZSSJapanAreaKlobuchar AppliedIonosphere = 4
	// AppliedIonosphereNavICKlobuchar is the Klobuchar model with the NavIC set.
	AppliedIonosphereNavICKlobuchar AppliedIonosphere = 5
	// AppliedIonosphereSBASGrid is the SBAS ionosphere grid.
	AppliedIonosphereSBASGrid AppliedIonosphere = 6
)

// SystemIonosphere is the ionosphere model of one system in a position solution.
type SystemIonosphere struct {
	// System identifies the constellation.
	System GNSSSystem
	// Model is the model that corrected its satellites.
	Model AppliedIonosphere
}

func systemIonospheres(values []native.SystemIonosphere) []SystemIonosphere {
	if len(values) == 0 {
		return nil
	}
	out := make([]SystemIonosphere, len(values))
	for i, value := range values {
		out[i] = SystemIonosphere{System: GNSSSystem(value.System), Model: AppliedIonosphere(value.Model)}
	}
	return out
}

// SPPGeometryQuality contains C's geometry diagnostics.
type SPPGeometryQuality struct {
	// Tier is the geometry-quality tier.
	Tier uint32
	// Redundancy is the residual degrees of freedom.
	Redundancy int32
	// Rank is the matrix rank.
	Rank int
	// ConditionNumber is the dimensionless geometry-matrix condition number.
	ConditionNumber float64
	// GDOP is the dimensionless geometric dilution of precision.
	GDOP float64
	// RAIMCheckable reports whether the available redundancy supports a RAIM check.
	RAIMCheckable bool
	// CovarianceValidated reports whether the native covariance passed validation.
	CovarianceValidated bool
}

// SPPMetadata contains detached C solver and geometry metadata.
type SPPMetadata struct {
	// Iterations is the native solver iteration count.
	Iterations int
	// Converged reports whether the solution converged.
	Converged bool
	// Status is the native status code.
	Status uint32
	// IonosphereApplied reports whether the ionosphere correction was applied.
	IonosphereApplied bool
	// TroposphereApplied reports whether the troposphere correction was applied.
	TroposphereApplied bool
	// OuterIterations is the number of robust outer-loop iterations.
	OuterIterations int
	// HasFinalRobustScale reports whether FinalRobustScale is valid for the solve.
	HasFinalRobustScale bool
	// FinalRobustScaleM is the final robust scale m in metres.
	FinalRobustScaleM float64
	// UsedCount is the number of observations retained in the solution.
	UsedCount int
	// SystemCount is the number of GNSS systems represented by retained observations.
	SystemCount int
	// Redundancy is the redundancy value.
	Redundancy int64
	// RAIMCheckable reports whether the solution has enough redundancy for RAIM.
	RAIMCheckable bool
	// GeometryQuality is the geometry-quality diagnostics.
	GeometryQuality SPPGeometryQuality
}

// SPPSolution owns only Go memory. It contains no live C solution handle and
// can be copied as a value after SolveSPP returns.
type SPPSolution struct {
	// RTKLIBSingleClockDOP contains shared-clock RTKLIB geometry, or nil when singular.
	RTKLIBSingleClockDOP *DOP
	// PositionM is the position m in metres.
	PositionM [3]float64
	// ReceiverClockS is the receiver clock s in seconds.
	ReceiverClockS float64
	// UsedSatelliteCount is the number of GNSS satellites contributing to the solution.
	UsedSatelliteCount int
	// UsedSatelliteIDs contains a detached copy; nil means this field is absent.
	UsedSatelliteIDs []string
	// ExtrapolatedSatelliteIDs names the used satellites whose state lies outside
	// their records in the product; nil means none. A solve accepts such states up
	// to 900 s past the records, where the orbit error can reach decimetres.
	ExtrapolatedSatelliteIDs []string
	// ResidualsM is the residuals m in metres.
	ResidualsM []float64
	// ResidualRMSM is the root mean square of the residuals of the used satellites
	// in metres, zero without residuals.
	ResidualRMSM float64
	// IonosphereModels has the ionosphere model of each used system, in the order of
	// the used satellites; nil where the ionosphere was not corrected.
	IonosphereModels []SystemIonosphere
	// PseudorangeVariancesM2 contains the estimator variance for each used row.
	PseudorangeVariancesM2 []float64
	// Weights contains each used row's effective solve weight, including robust factors.
	Weights []float64
	// DOP contains a detached copy; nil means this field is absent.
	DOP *DOP
	// Geodetic contains a detached copy; nil means this field is absent.
	Geodetic *Geodetic
	// Metadata is the metadata for this record.
	Metadata SPPMetadata
}

func publicSPPSolution(result native.SPPSolution) SPPSolution {
	out := SPPSolution{
		PositionM: result.PositionM, ReceiverClockS: result.ReceiverClockS,
		UsedSatelliteCount:       result.UsedSatelliteCount,
		UsedSatelliteIDs:         append([]string(nil), result.UsedSatelliteIDs...),
		ExtrapolatedSatelliteIDs: append([]string(nil), result.ExtrapolatedSatelliteIDs...),
		ResidualsM:               append([]float64(nil), result.ResidualsM...),
		ResidualRMSM:             result.ResidualRMSM,
		IonosphereModels:         systemIonospheres(result.IonosphereModels),
		PseudorangeVariancesM2:   append([]float64(nil), result.PseudorangeVariancesM2...),
		Weights:                  append([]float64(nil), result.Weights...),
		Metadata: SPPMetadata{
			Iterations: result.Metadata.Iterations, Converged: result.Metadata.Converged, Status: result.Metadata.Status,
			IonosphereApplied: result.Metadata.IonosphereApplied, TroposphereApplied: result.Metadata.TroposphereApplied,
			OuterIterations: result.Metadata.OuterIterations, HasFinalRobustScale: result.Metadata.HasFinalRobustScale,
			FinalRobustScaleM: result.Metadata.FinalRobustScaleM, UsedCount: result.Metadata.UsedCount,
			SystemCount: result.Metadata.SystemCount, Redundancy: result.Metadata.Redundancy,
			RAIMCheckable: result.Metadata.RAIMCheckable,
			GeometryQuality: SPPGeometryQuality{
				Tier: result.Metadata.GeometryQuality.Tier, Redundancy: result.Metadata.GeometryQuality.Redundancy,
				Rank: result.Metadata.GeometryQuality.Rank, ConditionNumber: result.Metadata.GeometryQuality.ConditionNumber,
				GDOP: result.Metadata.GeometryQuality.GDOP, RAIMCheckable: result.Metadata.GeometryQuality.RAIMCheckable,
				CovarianceValidated: result.Metadata.GeometryQuality.CovarianceValidated,
			},
		},
	}
	if result.RTKLIBSingleClockDOP != nil {
		v := result.RTKLIBSingleClockDOP
		out.RTKLIBSingleClockDOP = &DOP{GDOP: v.GDOP, PDOP: v.PDOP, HDOP: v.HDOP, VDOP: v.VDOP, TDOP: v.TDOP}
	}
	if result.DOP != nil {
		out.DOP = &DOP{GDOP: result.DOP.GDOP, PDOP: result.DOP.PDOP, HDOP: result.DOP.HDOP, VDOP: result.DOP.VDOP, TDOP: result.DOP.TDOP}
	}
	if result.Geodetic != nil {
		out.Geodetic = &Geodetic{LatitudeRad: result.Geodetic.LatitudeRad, LongitudeRad: result.Geodetic.LongitudeRad, HeightM: result.Geodetic.HeightM}
	}
	return out
}

// SolveSPP solves one single-point positioning epoch through the C ABI.
func SolveSPP(sp3 *SP3, config SPPConfig) (SPPSolution, error) {
	if sp3 == nil || sp3.handle == nil {
		return SPPSolution{}, ErrClosed
	}
	if err := checkModes(anyUse, config); err != nil {
		return SPPSolution{}, err
	}
	if config.Models != (SPPModelOptions{}) || config.Validation != nil {
		input := SPPInputsV2{Base: config, Models: config.Models}
		input.Base.Validation = nil
		policy := SPPSolvePolicy{}
		if config.Validation != nil {
			policy.UseValidationOptions = true
			policy.Validation = *config.Validation
		}
		input.Policy = policy
		handle, err := SolveSPPV2(sp3, input)
		if err != nil {
			return SPPSolution{}, err
		}
		solution, solveErr := handle.Solution()
		closeErr := handle.Close()
		return solution, errors.Join(solveErr, closeErr)
	}
	result, err := sp3.handle.Solve(nativeSPPConfig(config))
	if err != nil {
		return SPPSolution{}, publicError(err)
	}
	return publicSPPSolution(result), nil
}

func nativeSPPConfig(config SPPConfig) native.SPPConfig {
	config = sppConfigDefaults.complete(config)
	out := native.SPPConfig{
		TRxJ2000S:        config.TRxJ2000S,
		TRxSecondOfDayS:  config.TRxSecondOfDayS,
		DayOfYear:        config.DayOfYear,
		InitialGuess:     config.InitialGuess,
		Ionosphere:       config.Ionosphere,
		Troposphere:      config.Troposphere,
		WithGeodetic:     true,
		KlobucharAlpha:   config.KlobucharAlpha,
		KlobucharBeta:    config.KlobucharBeta,
		PressureHPA:      config.PressureHPA,
		TemperatureK:     config.TemperatureK,
		RelativeHumidity: config.RelativeHumidity,
		Models:           native.NativeSPPModelOptions{QZSSClock: uint32(config.Models.QZSSClock), TroposphereModel: uint32(config.Models.TroposphereModel)},
		PseudorangeCode:  uint32(config.PseudorangeCode),
	}
	if config.Validation != nil {
		config.Validation = solutionValidationOptionsDefaults.completePointer(config.Validation)
		value := native.NativeSolutionValidationOptions{HasMaxGDOP: config.Validation.HasMaxGDOP, MaxGDOP: config.Validation.MaxGDOP, HasMaxPDOP: config.Validation.HasMaxPDOP, MaxPDOP: config.Validation.MaxPDOP, MinPlausibleRadiusM: config.Validation.MinPlausibleRadiusM, MaxPlausibleRadiusM: config.Validation.MaxPlausibleRadiusM, MaxConvergedResidualRMSM: config.Validation.MaxConvergedResidualRMSM}
		out.Validation = &value
	}
	out.Observations = make([]native.SPPObservation, len(config.Observations))
	for i, observation := range config.Observations {
		out.Observations[i] = native.SPPObservation{
			SatelliteID:  observation.SatelliteID,
			PseudorangeM: observation.PseudorangeM,
		}
	}
	return out
}

func fromNativeSPPSolution(result native.SPPSolution) SPPSolution {
	out := SPPSolution{
		PositionM:                result.PositionM,
		ReceiverClockS:           result.ReceiverClockS,
		UsedSatelliteCount:       result.UsedSatelliteCount,
		UsedSatelliteIDs:         append([]string(nil), result.UsedSatelliteIDs...),
		ExtrapolatedSatelliteIDs: append([]string(nil), result.ExtrapolatedSatelliteIDs...),
		ResidualsM:               append([]float64(nil), result.ResidualsM...),
		ResidualRMSM:             result.ResidualRMSM,
		IonosphereModels:         systemIonospheres(result.IonosphereModels),
		PseudorangeVariancesM2:   append([]float64(nil), result.PseudorangeVariancesM2...),
		Weights:                  append([]float64(nil), result.Weights...),
		Metadata: SPPMetadata{
			Iterations:          result.Metadata.Iterations,
			Converged:           result.Metadata.Converged,
			Status:              result.Metadata.Status,
			IonosphereApplied:   result.Metadata.IonosphereApplied,
			TroposphereApplied:  result.Metadata.TroposphereApplied,
			OuterIterations:     result.Metadata.OuterIterations,
			HasFinalRobustScale: result.Metadata.HasFinalRobustScale,
			FinalRobustScaleM:   result.Metadata.FinalRobustScaleM,
			UsedCount:           result.Metadata.UsedCount,
			SystemCount:         result.Metadata.SystemCount,
			Redundancy:          result.Metadata.Redundancy,
			RAIMCheckable:       result.Metadata.RAIMCheckable,
			GeometryQuality: SPPGeometryQuality{
				Tier:                result.Metadata.GeometryQuality.Tier,
				Redundancy:          result.Metadata.GeometryQuality.Redundancy,
				Rank:                result.Metadata.GeometryQuality.Rank,
				ConditionNumber:     result.Metadata.GeometryQuality.ConditionNumber,
				GDOP:                result.Metadata.GeometryQuality.GDOP,
				RAIMCheckable:       result.Metadata.GeometryQuality.RAIMCheckable,
				CovarianceValidated: result.Metadata.GeometryQuality.CovarianceValidated,
			},
		},
	}
	if result.RTKLIBSingleClockDOP != nil {
		v := result.RTKLIBSingleClockDOP
		out.RTKLIBSingleClockDOP = &DOP{GDOP: v.GDOP, PDOP: v.PDOP, HDOP: v.HDOP, VDOP: v.VDOP, TDOP: v.TDOP}
	}
	if result.DOP != nil {
		out.DOP = &DOP{
			GDOP: result.DOP.GDOP,
			PDOP: result.DOP.PDOP,
			HDOP: result.DOP.HDOP,
			VDOP: result.DOP.VDOP,
			TDOP: result.DOP.TDOP,
		}
	}
	if result.Geodetic != nil {
		out.Geodetic = &Geodetic{
			LatitudeRad:  result.Geodetic.LatitudeRad,
			LongitudeRad: result.Geodetic.LongitudeRad,
			HeightM:      result.Geodetic.HeightM,
		}
	}
	return out
}
