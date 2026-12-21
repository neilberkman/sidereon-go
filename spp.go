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
	// TroposphereRTKLIB uses the RTKLIB troposphere model.
	TroposphereRTKLIB TroposphereModel = iota
	// TroposphereSaastamoinenNiell uses Saastamoinen zenith delay with Niell mapping.
	TroposphereSaastamoinenNiell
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
	InitialGuess [4]float64
	// Ionosphere requests the Klobuchar ionosphere correction.
	Ionosphere bool
	// Troposphere requests the configured troposphere correction.
	Troposphere bool
	// WithGeodetic requests latitude, longitude, and height alongside the ECEF result.
	WithGeodetic bool
	// KlobucharAlpha contains the four Klobuchar alpha coefficients [a0, a1, a2, a3].
	KlobucharAlpha [4]float64
	// KlobucharBeta contains the four Klobuchar beta coefficients [b0, b1, b2, b3].
	KlobucharBeta [4]float64
	// PressureHPA is the atmospheric pressure in hectopascals.
	PressureHPA float64
	// TemperatureK is the temperature k in kelvin.
	TemperatureK float64
	// RelativeHumidity is the relative humidity fraction.
	RelativeHumidity float64
	// Models selects QZSS clock and troposphere variants for model-aware routes.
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
	// ResidualsM is the residuals m in metres.
	ResidualsM []float64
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
		UsedSatelliteCount:     result.UsedSatelliteCount,
		UsedSatelliteIDs:       append([]string(nil), result.UsedSatelliteIDs...),
		ResidualsM:             append([]float64(nil), result.ResidualsM...),
		PseudorangeVariancesM2: append([]float64(nil), result.PseudorangeVariancesM2...),
		Weights:                append([]float64(nil), result.Weights...),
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
	if config.Models != (SPPModelOptions{}) {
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
	nativeConfig := native.SPPConfig{
		TRxJ2000S:        config.TRxJ2000S,
		TRxSecondOfDayS:  config.TRxSecondOfDayS,
		DayOfYear:        config.DayOfYear,
		InitialGuess:     config.InitialGuess,
		Ionosphere:       config.Ionosphere,
		Troposphere:      config.Troposphere,
		WithGeodetic:     config.WithGeodetic,
		KlobucharAlpha:   config.KlobucharAlpha,
		KlobucharBeta:    config.KlobucharBeta,
		PressureHPA:      config.PressureHPA,
		TemperatureK:     config.TemperatureK,
		RelativeHumidity: config.RelativeHumidity,
		Models:           native.NativeSPPModelOptions{QZSSClock: uint32(config.Models.QZSSClock), TroposphereModel: uint32(config.Models.TroposphereModel)},
		PseudorangeCode:  uint32(config.PseudorangeCode),
	}
	if config.Validation != nil {
		value := native.NativeSolutionValidationOptions{HasMaxGDOP: config.Validation.HasMaxGDOP, MaxGDOP: config.Validation.MaxGDOP, HasMaxPDOP: config.Validation.HasMaxPDOP, MaxPDOP: config.Validation.MaxPDOP, MinPlausibleRadiusM: config.Validation.MinPlausibleRadiusM, MaxPlausibleRadiusM: config.Validation.MaxPlausibleRadiusM, MaxConvergedResidualRMSM: config.Validation.MaxConvergedResidualRMSM}
		nativeConfig.Validation = &value
	}
	nativeConfig.Observations = make([]native.SPPObservation, len(config.Observations))
	for i, observation := range config.Observations {
		nativeConfig.Observations[i] = native.SPPObservation{
			SatelliteID:  observation.SatelliteID,
			PseudorangeM: observation.PseudorangeM,
		}
	}
	result, err := sp3.handle.Solve(nativeConfig)
	if err != nil {
		return SPPSolution{}, publicError(err)
	}
	return publicSPPSolution(result), nil
}

func nativeSPPConfig(config SPPConfig) native.SPPConfig {
	out := native.SPPConfig{
		TRxJ2000S:        config.TRxJ2000S,
		TRxSecondOfDayS:  config.TRxSecondOfDayS,
		DayOfYear:        config.DayOfYear,
		InitialGuess:     config.InitialGuess,
		Ionosphere:       config.Ionosphere,
		Troposphere:      config.Troposphere,
		WithGeodetic:     config.WithGeodetic,
		KlobucharAlpha:   config.KlobucharAlpha,
		KlobucharBeta:    config.KlobucharBeta,
		PressureHPA:      config.PressureHPA,
		TemperatureK:     config.TemperatureK,
		RelativeHumidity: config.RelativeHumidity,
		Models:           native.NativeSPPModelOptions{QZSSClock: uint32(config.Models.QZSSClock), TroposphereModel: uint32(config.Models.TroposphereModel)},
		PseudorangeCode:  uint32(config.PseudorangeCode),
	}
	if config.Validation != nil {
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
		PositionM:              result.PositionM,
		ReceiverClockS:         result.ReceiverClockS,
		UsedSatelliteCount:     result.UsedSatelliteCount,
		UsedSatelliteIDs:       append([]string(nil), result.UsedSatelliteIDs...),
		ResidualsM:             append([]float64(nil), result.ResidualsM...),
		PseudorangeVariancesM2: append([]float64(nil), result.PseudorangeVariancesM2...),
		Weights:                append([]float64(nil), result.Weights...),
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
