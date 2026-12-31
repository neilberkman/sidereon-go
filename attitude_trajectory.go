package sidereon

import "sidereon.dev/go/v4/internal/native"

// OrbitAttitudeTrajectory owns an orbit and Sun source for GNSS attitude evaluation.
// Its methods may run concurrently with Close. It must not be copied after first use.
type OrbitAttitudeTrajectory struct {
	_      noCopy
	handle *native.OrbitAttitudeTrajectory
}

func (trajectory *OrbitAttitudeTrajectory) nativeHandle() *native.OrbitAttitudeTrajectory {
	if trajectory == nil {
		return nil
	}
	return trajectory.handle
}

// Close releases the trajectory. It is safe to call more than once.
func (trajectory *OrbitAttitudeTrajectory) Close() error {
	return publicError(trajectory.nativeHandle().Close())
}

// Sample returns the GCRF satellite position and geocentric Sun position in
// metres and satellite velocity in metres per second. The epoch is in TDB
// seconds past J2000.
func (trajectory *OrbitAttitudeTrajectory) Sample(tdbSeconds float64) (AttitudeSample, error) {
	value, err := trajectory.nativeHandle().Sample(tdbSeconds)
	return AttitudeSample(value), publicError(err)
}

// WithDEEphemeris sets the Sun ephemeris. Pass nil to restore the analytic
// Sun model. The trajectory retains the data after the ephemeris is closed.
func (trajectory *OrbitAttitudeTrajectory) WithDEEphemeris(ephemeris *DEEphemeris) error {
	return publicError(trajectory.nativeHandle().WithDEEphemeris(nativeDEEphemerisHandle(ephemeris)))
}

// WithVelocityHalfStepS sets the Earth-fixed velocity difference half step
// in seconds of the source time scale. On refusal, it returns an OrbitScoreError
// and retains the previous half step.
func (trajectory *OrbitAttitudeTrajectory) WithVelocityHalfStepS(halfStepS float64) error {
	return publicError(trajectory.nativeHandle().WithVelocityHalfStepS(halfStepS))
}

func publicGNSSAttitude(value native.GNSSAttitude) GNSSAttitude {
	return GNSSAttitude{
		Mode: AttitudeMode(value.Mode), YawRad: value.YawRad, NominalYawRad: value.NominalYawRad,
		BetaRad: value.BetaRad, OrbitAngleRad: value.OrbitAngleRad,
		BodyX: value.BodyX, BodyY: value.BodyY, BodyZ: value.BodyZ,
		HasDYB: value.HasDYB, DYB: publicDYBAxes(value.DYB),
	}
}

// GnssAttitude evaluates a GNSS yaw law at TDB seconds past J2000 and returns
// body and DYB axes in GCRF. Some laws also require coverage around the epoch.
func GnssAttitude(law *GNSSAttitudeLaw, trajectory *OrbitAttitudeTrajectory, tdbSeconds float64) (GNSSAttitude, error) {
	value, err := native.GnssAttitude(nativeGNSSAttitudeLawHandle(law), trajectory.nativeHandle(), tdbSeconds)
	return publicGNSSAttitude(value), publicError(err)
}

// DenseOutput owns the continuous output of a DP5(4) numerical propagation.
// It must not be copied after first use.
type DenseOutput struct {
	_      noCopy
	handle *native.DenseOutput
}

func (output *DenseOutput) nativeHandle() *native.DenseOutput {
	if output == nil {
		return nil
	}
	return output.handle
}

// Close releases the continuous output. It is safe to call more than once.
func (output *DenseOutput) Close() error {
	return publicError(output.nativeHandle().Close())
}

// Coverage returns the inclusive endpoints in chronological order, in TDB
// seconds past J2000, for forward and backward propagation. For empty output,
// both endpoints are zero and ok is false.
func (output *DenseOutput) Coverage() (startTDBSeconds, endTDBSeconds float64, ok bool, err error) {
	start, end, present, err := output.nativeHandle().Coverage()
	return start, end, present, publicError(err)
}

// OrbitAttitudeTrajectoryFromSP3 selects a satellite from a parsed SP3 product.
// Pass nil for the default TDB Earth-orientation provider. The source frame
// must align with the provider’s ITRF. The trajectory retains its inputs.
func OrbitAttitudeTrajectoryFromSP3(product *SP3, satellite string, orientation *IERS2010EarthOrientationProvider) (*OrbitAttitudeTrajectory, error) {
	value, err := native.OrbitAttitudeTrajectoryFromSP3(nativeSP3Handle(product), satellite, nativeIERS2010EarthOrientationProviderHandle(orientation))
	if err != nil {
		return nil, publicError(err)
	}
	return &OrbitAttitudeTrajectory{handle: value}, nil
}

// OrbitAttitudeTrajectoryFromBroadcast selects a satellite from a broadcast navigation set.
// Pass nil for the default TDB Earth-orientation provider. The source frame
// must align with the provider’s ITRF. The trajectory retains its inputs.
func OrbitAttitudeTrajectoryFromBroadcast(ephemeris *BroadcastEphemeris, satellite string, orientation *IERS2010EarthOrientationProvider) (*OrbitAttitudeTrajectory, error) {
	value, err := native.OrbitAttitudeTrajectoryFromBroadcast(nativeBroadcastEphemerisHandle(ephemeris), satellite, nativeIERS2010EarthOrientationProviderHandle(orientation))
	if err != nil {
		return nil, publicError(err)
	}
	return &OrbitAttitudeTrajectory{handle: value}, nil
}

// OrbitAttitudeTrajectoryFromOrbitSource selects a satellite from a predicted SP3, broadcast orbit or sampled orbit scoring source.
// Pass nil for the default TDB Earth-orientation provider. The source frame
// must align with the provider’s ITRF. The trajectory retains its inputs.
func OrbitAttitudeTrajectoryFromOrbitSource(source OrbitSource, satellite string, orientation *IERS2010EarthOrientationProvider) (*OrbitAttitudeTrajectory, error) {
	value, err := native.OrbitAttitudeTrajectoryFromOrbitSource(nativeOrbitSourceHandle(source), satellite, nativeIERS2010EarthOrientationProviderHandle(orientation))
	if err != nil {
		return nil, publicError(err)
	}
	return &OrbitAttitudeTrajectory{handle: value}, nil
}

// OrbitAttitudeTrajectoryFromEcksteinHechler uses an Eckstein–Hechler propagator defined in GCRF.
// The trajectory retains its input.
func OrbitAttitudeTrajectoryFromEcksteinHechler(propagator *EcksteinHechlerPropagator) (*OrbitAttitudeTrajectory, error) {
	value, err := native.OrbitAttitudeTrajectoryFromEcksteinHechler(nativeEcksteinHechlerPropagatorHandle(propagator))
	if err != nil {
		return nil, publicError(err)
	}
	return &OrbitAttitudeTrajectory{handle: value}, nil
}

// OrbitAttitudeTrajectoryFromBrouwerLyddane uses a Brouwer–Lyddane propagator defined in GCRF.
// The trajectory retains its input.
func OrbitAttitudeTrajectoryFromBrouwerLyddane(propagator *BrouwerLyddanePropagator) (*OrbitAttitudeTrajectory, error) {
	value, err := native.OrbitAttitudeTrajectoryFromBrouwerLyddane(nativeBrouwerLyddanePropagatorHandle(propagator))
	if err != nil {
		return nil, publicError(err)
	}
	return &OrbitAttitudeTrajectory{handle: value}, nil
}

// OrbitAttitudeTrajectoryFromDenseOutput uses continuous numerical propagation output defined in GCRF.
// The trajectory retains its input.
func OrbitAttitudeTrajectoryFromDenseOutput(output *DenseOutput) (*OrbitAttitudeTrajectory, error) {
	value, err := native.OrbitAttitudeTrajectoryFromDenseOutput(output.nativeHandle())
	if err != nil {
		return nil, publicError(err)
	}
	return &OrbitAttitudeTrajectory{handle: value}, nil
}

// TurnTiming selects how GNSS yaw turns are timed. Compare values with ==.
type TurnTiming uint32

const (
	// TurnTimingGeometric solves for the turn start on the trajectory.
	TurnTimingGeometric TurnTiming = iota
	// TurnTimingOrekitSingleEpoch evaluates each epoch with a fresh Orekit turn cache.
	TurnTimingOrekitSingleEpoch
)

// DefaultTurnTiming returns geometric turn timing.
func DefaultTurnTiming() TurnTiming {
	return TurnTiming(native.DefaultTurnTiming())
}

// GNSSAttitudeEvaluation contains yaw geometry and GCRF unit body axes.
type GNSSAttitudeEvaluation struct {
	// Mode is the active yaw law mode.
	Mode AttitudeMode
	// YawRad is yaw in radians.
	YawRad float64
	// NominalYawRad is nominal yaw in radians when defined.
	NominalYawRad OptionalOrbitScalar
	// BetaRad is the Sun elevation above the orbit plane in radians.
	BetaRad float64
	// OrbitAngleRad is the in-plane orbit angle in radians when defined.
	OrbitAngleRad OptionalOrbitScalar
	// BodyX is the X unit axis.
	BodyX [3]float64
	// BodyY is the Y unit axis.
	BodyY [3]float64
	// BodyZ is the Z unit axis.
	BodyZ [3]float64
	// HasDYB reports whether the DYB axes are defined, which they are for every Sun that is
	// not exactly along the radial direction.
	HasDYB bool
	// DYB contains the DYB axes when defined.
	DYB DYBAxes
}

// Equal compares attitude values, including optional angles and DYB axes when defined.
func (value GNSSAttitudeEvaluation) Equal(other GNSSAttitudeEvaluation) bool {
	return value.Mode == other.Mode && value.YawRad == other.YawRad &&
		value.NominalYawRad.Equal(other.NominalYawRad) && value.BetaRad == other.BetaRad &&
		value.OrbitAngleRad.Equal(other.OrbitAngleRad) && value.BodyX == other.BodyX &&
		value.BodyY == other.BodyY && value.BodyZ == other.BodyZ &&
		value.HasDYB == other.HasDYB && (!value.HasDYB || value.DYB == other.DYB)
}

func publicGNSSAttitudeEvaluation(value native.GNSSAttitudeEvaluation) GNSSAttitudeEvaluation {
	return GNSSAttitudeEvaluation{
		Mode: AttitudeMode(value.Mode), YawRad: value.YawRad, NominalYawRad: OptionalOrbitScalar(value.NominalYawRad),
		BetaRad: value.BetaRad, OrbitAngleRad: OptionalOrbitScalar(value.OrbitAngleRad),
		BodyX: value.BodyX, BodyY: value.BodyY, BodyZ: value.BodyZ, HasDYB: value.HasDYB, DYB: publicDYBAxes(value.DYB),
	}
}

// GNSSAttitudeWithTurnTiming evaluates the selected yaw law and timing at TDB seconds past J2000.
func GNSSAttitudeWithTurnTiming(law *GNSSAttitudeLaw, trajectory *OrbitAttitudeTrajectory, tdbSeconds float64, timing TurnTiming) (GNSSAttitudeEvaluation, error) {
	value, err := native.GNSSAttitudeWithTurnTiming(nativeGNSSAttitudeLawHandle(law), trajectory.nativeHandle(), tdbSeconds, uint32(timing))
	return publicGNSSAttitudeEvaluation(value), publicError(err)
}

// OrekitGNSSAttitudeProvider retains GNSS turn spans across calls.
// Its methods serialize cache access. Call Attitude in the desired sequence.
// It must not be copied after first use.
type OrekitGNSSAttitudeProvider struct {
	_      noCopy
	handle *native.OrekitGNSSAttitudeProvider
}

// NewOrekitGNSSAttitudeProvider initializes an empty turn cache for the supplied law.
func NewOrekitGNSSAttitudeProvider(law *GNSSAttitudeLaw) (*OrekitGNSSAttitudeProvider, error) {
	handle, err := native.NewOrekitGNSSAttitudeProvider(nativeGNSSAttitudeLawHandle(law))
	if err != nil {
		return nil, publicError(err)
	}
	return &OrekitGNSSAttitudeProvider{handle: handle}, nil
}

func (provider *OrekitGNSSAttitudeProvider) nativeHandle() *native.OrekitGNSSAttitudeProvider {
	if provider == nil {
		return nil
	}
	return provider.handle
}

// Close releases the provider. It is safe to call more than once.
func (provider *OrekitGNSSAttitudeProvider) Close() error {
	return publicError(provider.nativeHandle().Close())
}

// Attitude evaluates the law at TDB seconds past J2000 and updates the turn cache.
func (provider *OrekitGNSSAttitudeProvider) Attitude(trajectory *OrbitAttitudeTrajectory, tdbSeconds float64) (GNSSAttitudeEvaluation, error) {
	value, err := provider.nativeHandle().Attitude(trajectory.nativeHandle(), tdbSeconds)
	return publicGNSSAttitudeEvaluation(value), publicError(err)
}

// AttitudeBatch evaluates the law at every epoch in tdbSeconds (TDB seconds past
// J2000), retaining Orekit turn spans across calls in order.
func (provider *OrekitGNSSAttitudeProvider) AttitudeBatch(trajectory *OrbitAttitudeTrajectory, tdbSeconds []float64) ([]GNSSAttitudeEvaluation, error) {
	values, err := provider.nativeHandle().AttitudeBatch(trajectory.nativeHandle(), tdbSeconds)
	if err != nil {
		return nil, publicError(err)
	}
	return orbitMap(values, publicGNSSAttitudeEvaluation), nil
}

// GNSSAttitudeBatch evaluates a GNSS yaw law at every epoch in tdbSeconds
// (TDB seconds past J2000) using geometric turn timing and reusing solved turn
// windows across epochs on trajectory.
func GNSSAttitudeBatch(law *GNSSAttitudeLaw, trajectory *OrbitAttitudeTrajectory, tdbSeconds []float64) ([]GNSSAttitude, error) {
	values, err := native.GNSSAttitudeBatch(nativeGNSSAttitudeLawHandle(law), trajectory.nativeHandle(), tdbSeconds)
	if err != nil {
		return nil, publicError(err)
	}
	return orbitMap(values, publicGNSSAttitude), nil
}

// GNSSAttitudeBatchWithTurnTiming evaluates a GNSS yaw law at every epoch in
// tdbSeconds (TDB seconds past J2000) with an explicit turn-timing convention.
func GNSSAttitudeBatchWithTurnTiming(law *GNSSAttitudeLaw, trajectory *OrbitAttitudeTrajectory, tdbSeconds []float64, timing TurnTiming) ([]GNSSAttitudeEvaluation, error) {
	values, err := native.GNSSAttitudeBatchWithTurnTiming(nativeGNSSAttitudeLawHandle(law), trajectory.nativeHandle(), tdbSeconds, uint32(timing))
	if err != nil {
		return nil, publicError(err)
	}
	return orbitMap(values, publicGNSSAttitudeEvaluation), nil
}

// GNSSAttitudeProvider retains solved geometric turn windows across calls.
// Its methods serialize cache access. Call ClearCache before reusing a provider
// with a different trajectory. It must not be copied after first use.
type GNSSAttitudeProvider struct {
	_      noCopy
	handle *native.GNSSAttitudeProvider
}

// NewGNSSAttitudeProvider creates a stateful geometric GNSS attitude provider
// with an empty turn cache for the supplied law.
func NewGNSSAttitudeProvider(law *GNSSAttitudeLaw) (*GNSSAttitudeProvider, error) {
	handle, err := native.NewGNSSAttitudeProvider(nativeGNSSAttitudeLawHandle(law))
	if err != nil {
		return nil, publicError(err)
	}
	return &GNSSAttitudeProvider{handle: handle}, nil
}

func (provider *GNSSAttitudeProvider) nativeHandle() *native.GNSSAttitudeProvider {
	if provider == nil {
		return nil
	}
	return provider.handle
}

// Close releases the provider. It is safe to call more than once.
func (provider *GNSSAttitudeProvider) Close() error {
	return publicError(provider.nativeHandle().Close())
}

// Law copies the attitude law configured on the provider. Close the returned law after use.
func (provider *GNSSAttitudeProvider) Law() (*GNSSAttitudeLaw, error) {
	value, err := provider.nativeHandle().Law()
	if err != nil {
		return nil, publicError(err)
	}
	return publicGNSSAttitudeLaw(value), nil
}

// ClearCache clears all cached half-orbit and turn solutions on the provider.
func (provider *GNSSAttitudeProvider) ClearCache() error {
	return publicError(provider.nativeHandle().ClearCache())
}

// Attitude evaluates the law at TDB seconds past J2000, reusing and updating
// the provider's geometric turn cache.
func (provider *GNSSAttitudeProvider) Attitude(trajectory *OrbitAttitudeTrajectory, tdbSeconds float64) (GNSSAttitude, error) {
	value, err := provider.nativeHandle().Attitude(trajectory.nativeHandle(), tdbSeconds)
	return publicGNSSAttitude(value), publicError(err)
}

// AttitudeBatch evaluates the law at every epoch in tdbSeconds (TDB seconds past
// J2000), reusing solved geometric turn windows across calls.
func (provider *GNSSAttitudeProvider) AttitudeBatch(trajectory *OrbitAttitudeTrajectory, tdbSeconds []float64) ([]GNSSAttitude, error) {
	values, err := provider.nativeHandle().AttitudeBatch(trajectory.nativeHandle(), tdbSeconds)
	if err != nil {
		return nil, publicError(err)
	}
	return orbitMap(values, publicGNSSAttitude), nil
}

// Evaluation evaluates the law with optional nominal yaw and orbit angle at TDB
// seconds past J2000, reusing and updating the provider's geometric turn cache.
func (provider *GNSSAttitudeProvider) Evaluation(trajectory *OrbitAttitudeTrajectory, tdbSeconds float64) (GNSSAttitudeEvaluation, error) {
	value, err := provider.nativeHandle().Evaluation(trajectory.nativeHandle(), tdbSeconds)
	return publicGNSSAttitudeEvaluation(value), publicError(err)
}

// EvaluationBatch evaluates the law with optional nominal yaw and orbit angle at
// every epoch in tdbSeconds (TDB seconds past J2000), reusing solved geometric
// turn windows across calls.
func (provider *GNSSAttitudeProvider) EvaluationBatch(trajectory *OrbitAttitudeTrajectory, tdbSeconds []float64) ([]GNSSAttitudeEvaluation, error) {
	values, err := provider.nativeHandle().EvaluationBatch(trajectory.nativeHandle(), tdbSeconds)
	if err != nil {
		return nil, publicError(err)
	}
	return orbitMap(values, publicGNSSAttitudeEvaluation), nil
}
