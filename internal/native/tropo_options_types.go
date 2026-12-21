package native

const (
	TropoZenithModelSaastamoinenValue      uint32 = 0
	TropoZenithModelZWDAltitudeScaledValue uint32 = 1
)

// ZwdProfile is the altitude-scaled exponential zenith wet-delay profile.
type ZwdProfile struct {
	AltitudeClampMinM, AltitudeClampMaxM float64
	SeaLevelZenithWetDelayM              float64
	WetScaleHeightM                      float64
}

// TropoZenithOptions selects the zenith model; Profile is read only for the
// altitude-scaled wet profile.
type TropoZenithOptions struct {
	Model   uint32
	Profile ZwdProfile
}

// ZwdSlantOptions carries the epoch metadata and profile of the XYZ wet
// slant delay.
type ZwdSlantOptions struct {
	UnixNanos int64
	DayOfYear uint16
	Profile   ZwdProfile
}
