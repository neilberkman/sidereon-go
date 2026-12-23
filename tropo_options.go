package sidereon

import "sidereon.dev/go/v4/internal/native"

// TropoZenithModel selects the zenith troposphere delay model.
type TropoZenithModel uint32

const (
	// TropoZenithSaastamoinen selects the Saastamoinen (1972) hydrostatic and
	// wet zenith delays.
	TropoZenithSaastamoinen TropoZenithModel = TropoZenithModel(native.TropoZenithModelSaastamoinenValue)
	// TropoZenithZWDAltitudeScaled selects the Saastamoinen hydrostatic delay
	// with an altitude-scaled exponential zenith wet-delay profile.
	TropoZenithZWDAltitudeScaled TropoZenithModel = TropoZenithModel(native.TropoZenithModelZWDAltitudeScaledValue)
)

// ZWDProfile is an exponential zenith wet-delay profile. Heights are clamped
// to [AltitudeClampMinM, AltitudeClampMaxM] metres before evaluation.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type ZWDProfile struct {
	// AltitudeClampMinM and AltitudeClampMaxM bound the evaluated height in metres.
	AltitudeClampMinM, AltitudeClampMaxM float64
	// HasAltitudeClampMaxM reports that AltitudeClampMaxM is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero AltitudeClampMaxM.
	HasAltitudeClampMaxM bool
	// HasAltitudeClampMinM reports that AltitudeClampMinM is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero AltitudeClampMinM.
	HasAltitudeClampMinM bool
	// SeaLevelZenithWetDelayM is the sea-level zenith wet delay in metres.
	SeaLevelZenithWetDelayM float64
	// HasSeaLevelZenithWetDelayM reports that SeaLevelZenithWetDelayM is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero SeaLevelZenithWetDelayM.
	HasSeaLevelZenithWetDelayM bool
	// WetScaleHeightM is the exponential scale height in metres.
	WetScaleHeightM float64
}

// TropoZenithOptions selects the zenith model of TropoZenithDelayWithOptions.
type TropoZenithOptions struct {
	// Model selects the zenith model.
	Model TropoZenithModel
	// ZWDProfile is the wet profile of TropoZenithZWDAltitudeScaled; nil
	// selects DefaultZWDProfile. It is refused for TropoZenithSaastamoinen.
	ZWDProfile *ZWDProfile
}

// ZWDSlantOptions configures TropoZWDDelayXYZ.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type ZWDSlantOptions struct {
	// UnixNanos is the epoch in nanoseconds since the Unix epoch, carried with
	// the request.
	UnixNanos int64
	// DayOfYear in 1..366 drives the Niell seasonal term.
	DayOfYear uint16
	// Profile is the altitude-scaled wet profile.
	Profile ZWDProfile
}

func publicZWDProfile(v native.ZwdProfile) ZWDProfile {
	return ZWDProfile{HasAltitudeClampMinM: true, AltitudeClampMinM: v.AltitudeClampMinM, HasAltitudeClampMaxM: true, AltitudeClampMaxM: v.AltitudeClampMaxM, HasSeaLevelZenithWetDelayM: true, SeaLevelZenithWetDelayM: v.SeaLevelZenithWetDelayM, WetScaleHeightM: v.WetScaleHeightM}
}

func nativeZWDProfile(v ZWDProfile) native.ZwdProfile {
	v = zwdProfileDefaults.complete(v)
	return native.ZwdProfile{AltitudeClampMinM: v.AltitudeClampMinM, AltitudeClampMaxM: v.AltitudeClampMaxM, SeaLevelZenithWetDelayM: v.SeaLevelZenithWetDelayM, WetScaleHeightM: v.WetScaleHeightM}
}

// DefaultZWDProfile returns the engine's default zenith wet-delay profile.
func DefaultZWDProfile() (ZWDProfile, error) {
	v, err := native.DefaultZwdProfile()
	return publicZWDProfile(v), publicError(err)
}

// DefaultTropoZenithOptions returns the engine's default zenith options:
// TropoZenithSaastamoinen with no profile.
func DefaultTropoZenithOptions() (TropoZenithOptions, error) {
	v, err := native.DefaultTropoZenithOptions()
	return TropoZenithOptions{Model: TropoZenithModel(v.Model)}, publicError(err)
}

// DefaultZWDSlantOptions returns the engine's default ZWD slant options:
// UnixNanos 0, DayOfYear 1, and DefaultZWDProfile.
func DefaultZWDSlantOptions() (ZWDSlantOptions, error) {
	v, err := native.DefaultZwdSlantOptions()
	return ZWDSlantOptions{UnixNanos: v.UnixNanos, DayOfYear: v.DayOfYear, Profile: publicZWDProfile(v.Profile)}, publicError(err)
}

func nativeGeodetic(receiver Geodetic) native.Geodetic {
	return native.Geodetic{LatitudeRad: receiver.LatitudeRad, LongitudeRad: receiver.LongitudeRad, HeightM: receiver.HeightM}
}

// TropoZenithDelayWithOptions returns the hydrostatic and wet zenith delays
// in metres under the zenith model of options; nil options select
// Saastamoinen, as TropoZenithDelay does.
func TropoZenithDelayWithOptions(receiver Geodetic, met Met, options *TropoZenithOptions) (ZenithDelay, error) {
	met = metDefaults.complete(met)
	var nativeOptions *native.TropoZenithOptions
	if options != nil {
		value := native.TropoZenithOptions{Model: uint32(options.Model)}
		switch {
		case options.ZWDProfile != nil && options.Model == TropoZenithSaastamoinen:
			return ZenithDelay{}, refusedArgument("TropoZenithOptions.ZWDProfile applies only to TropoZenithZWDAltitudeScaled")
		case options.ZWDProfile != nil:
			value.Profile = nativeZWDProfile(*options.ZWDProfile)
		case options.Model == TropoZenithZWDAltitudeScaled:
			profile, err := native.DefaultZwdProfile()
			if err != nil {
				return ZenithDelay{}, publicError(err)
			}
			value.Profile = profile
		}
		nativeOptions = &value
	}
	v, err := native.TropoZenithDelayWithOptions(nativeGeodetic(receiver), native.Met{PressureHPa: met.PressureHPa, TemperatureK: met.TemperatureK, RelativeHumidity: met.RelativeHumidity}, nativeOptions)
	return ZenithDelay{DryM: v.DryM, WetM: v.WetM}, publicError(err)
}

// ZWDZenithWetDelay returns the zenith wet delay in metres of profile at
// heightM metres; a nil profile selects DefaultZWDProfile.
func ZWDZenithWetDelay(profile *ZWDProfile, heightM float64) (float64, error) {
	var p *native.ZwdProfile
	if profile != nil {
		value := nativeZWDProfile(*profile)
		p = &value
	}
	v, err := native.TropoZwdZenithWetDelay(p, heightM)
	return v, publicError(err)
}

// TropoZWDDelayXYZ returns the altitude-scaled wet slant delay in metres
// between a satellite and a receiver given in ECEF metres. receiverLonLatHeight,
// when non-nil, gives the receiver's longitude and latitude in degrees and
// ellipsoidal height in metres; nil derives them from receiverECEFM.
func TropoZWDDelayXYZ(options ZWDSlantOptions, satelliteECEFM, receiverECEFM [3]float64, receiverLonLatHeight *[3]float64) (float64, error) {
	options = zwdSlantOptionsDefaults.complete(options)
	v, err := native.TropoZwdDelayXYZ(native.ZwdSlantOptions{UnixNanos: options.UnixNanos, DayOfYear: options.DayOfYear, Profile: nativeZWDProfile(options.Profile)}, satelliteECEFM, receiverECEFM, receiverLonLatHeight)
	return v, publicError(err)
}

// TropoMappingFactorsWithOptions returns Niell or VMF1 dry and wet mapping
// factors at a split Julian date in scale. Passing nil options selects
// Niell, as TropoMappingFactors does.
func TropoMappingFactorsWithOptions(elevationRad float64, receiver Geodetic, scale TimeScale, jdWhole, jdFraction float64, options *TropoMappingOptions) (MappingFactors, error) {
	if err := checkModes(anyUse, options); err != nil {
		return MappingFactors{}, err
	}
	value, err := native.TropoMappingFactorsWithOptions(elevationRad, nativeGeodetic(receiver), uint32(scale), jdWhole, jdFraction, nativeTropoMappingOptions(options))
	return MappingFactors{Dry: value.Dry, Wet: value.Wet}, publicError(err)
}

// TropoMappingFactorsCheckedWithOptions is TropoMappingFactorsWithOptions
// with the typed low-elevation detail.
func TropoMappingFactorsCheckedWithOptions(elevationRad float64, receiver Geodetic, scale TimeScale, jdWhole, jdFraction float64, options *TropoMappingOptions) (MappingFactors, TropoMappingError, error) {
	if err := checkModes(anyUse, options); err != nil {
		return MappingFactors{}, TropoMappingError{}, err
	}
	value, detail, err := native.TropoMappingFactorsCheckedWithOptions(elevationRad, nativeGeodetic(receiver), uint32(scale), jdWhole, jdFraction, nativeTropoMappingOptions(options))
	return MappingFactors{Dry: value.Dry, Wet: value.Wet}, TropoMappingError{Kind: TropoMappingErrorKind(detail.Kind), ElevationRad: detail.ElevationRad, MinElevationRad: detail.MinElevationRad}, publicError(err)
}
