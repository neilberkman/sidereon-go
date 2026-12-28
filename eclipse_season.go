package sidereon

import "sidereon.dev/go/v4/internal/native"

// EclipseSeasonLimitKind selects which geometric boundary defines an eclipse
// season.
type EclipseSeasonLimitKind uint32

const (
	// EclipseSeasonLimitPenumbra enters a season when the osculating orbit
	// reaches Earth's penumbra.
	EclipseSeasonLimitPenumbra EclipseSeasonLimitKind = EclipseSeasonLimitKind(native.EclipseSeasonLimitKindPenumbraValue)
	// EclipseSeasonLimitUmbra enters a season when the osculating orbit
	// reaches Earth's umbra.
	EclipseSeasonLimitUmbra EclipseSeasonLimitKind = EclipseSeasonLimitKind(native.EclipseSeasonLimitKindUmbraValue)
	// EclipseSeasonLimitBeta enters a season when |beta| falls below
	// SeasonOptions.LimitBetaRad.
	EclipseSeasonLimitBeta EclipseSeasonLimitKind = EclipseSeasonLimitKind(native.EclipseSeasonLimitKindBetaValue)
)

// BetaLimitKind identifies how a GNSS attitude law triggers yaw-turn departure
// from nominal steering.
type BetaLimitKind uint32

const (
	// BetaLimitFixed triggers below a fixed |beta| angle.
	BetaLimitFixed BetaLimitKind = BetaLimitKind(native.BetaLimitKindFixedValue)
	// BetaLimitYawRate triggers when orbital motion exceeds maximum yaw rate.
	BetaLimitYawRate BetaLimitKind = BetaLimitKind(native.BetaLimitKindYawRateValue)
	// BetaLimitHysteresis triggers with distinct falling and rising |beta| angles.
	BetaLimitHysteresis BetaLimitKind = BetaLimitKind(native.BetaLimitKindHysteresisValue)
)

// SeasonOptions configures eclipse-season and yaw-turn-season searches.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type SeasonOptions struct {
	// LimitKind selects the season boundary criterion.
	LimitKind EclipseSeasonLimitKind
	// LimitBetaRad is the fixed |beta| angle in radians used when LimitKind is EclipseSeasonLimitBeta.
	LimitBetaRad float64
	// EarthModel selects the Earth shadow figure.
	EarthModel EarthShadowModel
	// HasEarthModel reports that EarthModel is stated, also when it is
	// EarthShadowWGS84Oblate. Otherwise the engine's default for seasons
	// applies to that value.
	HasEarthModel bool
	// HasScanStepS reports whether ScanStepS overrides the default scan step.
	HasScanStepS bool
	// ScanStepS is the scan step in seconds;
	// HasScanStepS states it when it is zero.
	ScanStepS float64
	// TimeToleranceS is the root-finding time tolerance in seconds.
	TimeToleranceS float64
	// ShadowPasses enables per-revolution shadow-pass searches inside each eclipse season.
	ShadowPasses bool
	// HasShadowPasses reports that ShadowPasses is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasShadowPasses bool
	// GMM3S2 is the gravitational parameter for osculating orbit elements in m^3/s^2.
	GMM3S2 float64
}

// SeasonSpan describes one interval where |beta| stays below the season limit.
type SeasonSpan struct {
	EntryS           float64
	ExitS            float64
	EntryInWindow    bool
	ExitInWindow     bool
	EntryBetaRad     float64
	ExitBetaRad      float64
	MinAbsBetaRad    float64
	MinAbsBetaEpochS float64
	DurationS        float64
}

// ShadowPass describes one crossing of Earth's penumbra and optional umbra.
type ShadowPass struct {
	PenumbraEntryS float64
	PenumbraExitS  float64
	HasUmbra       bool
	UmbraEntryS    float64
	UmbraExitS     float64
	DeepestS       float64
	BetaRad        float64
	DurationS      float64
	UmbraDurationS float64
}

// SeasonGeometry reports instantaneous orbit and shadow geometry at one sample.
type SeasonGeometry struct {
	BetaRad              float64
	PenumbraFunctionRad  float64
	UmbraFunctionRad     float64
	PenumbraClearanceRad float64
	UmbraClearanceRad    float64
	Eccentricity         float64
	PeriodS              float64
	HasNoonRateRadS      bool
	NoonRateRadS         float64
	HasMidnightRateRadS  bool
	MidnightRateRadS     float64
}

// BetaLimit describes the beta threshold below which an attitude law departs
// from nominal yaw steering.
type BetaLimit struct {
	Kind        BetaLimitKind
	LimitRad    float64
	YawRateRadS float64
	EnterRad    float64
	ExitRad     float64
}

// TurnLimit describes one optional yaw-turn regime of a GNSS attitude law.
type TurnLimit struct {
	Present bool
	Mode    AttitudeMode
	Limit   BetaLimit
}

// GNSSTurnLimits groups the noon, midnight, and low-beta turn limits of a GNSS
// attitude law.
type GNSSTurnLimits struct {
	Noon     TurnLimit
	Midnight TurnLimit
	LowBeta  TurnLimit
}

// YawTurnSeason describes one yaw-turn season span for a GNSS attitude law.
type YawTurnSeason struct {
	Mode  AttitudeMode
	Limit BetaLimit
	Span  SeasonSpan
}

// EclipseSeasons owns eclipse-season results returned by FindEclipseSeasons or
// ConstellationSeasons.ItemEclipse. Call Close when finished.
type EclipseSeasons struct {
	_      noCopy
	handle *native.EclipseSeasons
}

// GNSSTurnSeasons owns yaw-turn season results returned by FindGNSSTurnSeasons
// or ConstellationSeasons.ItemTurns. Call Close when finished.
type GNSSTurnSeasons struct {
	_      noCopy
	handle *native.GNSSTurnSeasons
}

// ConstellationSeasons owns per-satellite eclipse and yaw-turn season results
// returned by ConstellationSeasonsSerial or ConstellationSeasonsParallel.
// Call Close when finished.
type ConstellationSeasons struct {
	_      noCopy
	handle *native.ConstellationSeasons
}

func seasonOptionsFromNative(v native.SeasonOptions) SeasonOptions {
	return SeasonOptions{
		LimitKind:       EclipseSeasonLimitKind(v.LimitKind),
		LimitBetaRad:    v.LimitBetaRad,
		EarthModel:      publicEarthShadowModel(v.EarthModel),
		HasEarthModel:   true,
		HasScanStepS:    v.HasScanStepS,
		ScanStepS:       v.ScanStepS,
		TimeToleranceS:  v.TimeToleranceS,
		HasShadowPasses: true, ShadowPasses: v.ShadowPasses,
		GMM3S2: v.GMM3S2,
	}
}

func seasonOptionsToNative(v SeasonOptions) native.SeasonOptions {
	v = seasonOptionsDefaults.complete(v)
	return native.SeasonOptions{
		LimitKind:      uint32(v.LimitKind),
		LimitBetaRad:   v.LimitBetaRad,
		EarthModel:     nativeEarthShadowModel(v.EarthModel),
		HasScanStepS:   v.HasScanStepS,
		ScanStepS:      v.ScanStepS,
		TimeToleranceS: v.TimeToleranceS,
		ShadowPasses:   v.ShadowPasses,
		GMM3S2:         v.GMM3S2,
	}
}

func seasonSpanFromNative(v native.SeasonSpan) SeasonSpan {
	return SeasonSpan(v)
}

func shadowPassFromNative(v native.ShadowPass) ShadowPass {
	return ShadowPass(v)
}

func seasonGeometryFromNative(v native.SeasonGeometry) SeasonGeometry {
	return SeasonGeometry(v)
}

func betaLimitFromNative(v native.BetaLimit) BetaLimit {
	return BetaLimit{
		Kind:        BetaLimitKind(v.Kind),
		LimitRad:    v.LimitRad,
		YawRateRadS: v.YawRateRadS,
		EnterRad:    v.EnterRad,
		ExitRad:     v.ExitRad,
	}
}

func turnLimitFromNative(v native.TurnLimit) TurnLimit {
	return TurnLimit{
		Present: v.Present,
		Mode:    AttitudeMode(v.Mode),
		Limit:   betaLimitFromNative(v.Limit),
	}
}

func yawTurnSeasonFromNative(v native.YawTurnSeason) YawTurnSeason {
	return YawTurnSeason{
		Mode:  AttitudeMode(v.Mode),
		Limit: betaLimitFromNative(v.Limit),
		Span:  seasonSpanFromNative(v.Span),
	}
}

// DefaultSeasonOptions returns the engine default eclipse-season options.
func DefaultSeasonOptions() (SeasonOptions, error) {
	v, err := native.SeasonOptionsDefault()
	if err != nil {
		return SeasonOptions{}, publicError(err)
	}
	return seasonOptionsFromNative(v), nil
}

// EclipseSeasonYawRateBetaLimitRad computes the rate-limited turn beta limit
// atan(orbitalRateRadS / yawRateRadS) in radians.
func EclipseSeasonYawRateBetaLimitRad(orbitalRateRadS, yawRateRadS float64) (float64, error) {
	v, err := native.EclipseSeasonYawRateBetaLimitRad(orbitalRateRadS, yawRateRadS)
	return v, publicError(err)
}

// EclipseSeasonGNSSTurnLimits returns the beta limits at which a GNSS attitude
// law departs from nominal yaw steering.
func EclipseSeasonGNSSTurnLimits(law *GNSSAttitudeLaw) (GNSSTurnLimits, error) {
	if law == nil {
		return GNSSTurnLimits{}, ErrClosed
	}
	v, err := native.EclipseSeasonGNSSTurnLimits(nativeGNSSAttitudeLawHandle(law))
	if err != nil {
		return GNSSTurnLimits{}, publicError(err)
	}
	return GNSSTurnLimits{
		Noon:     turnLimitFromNative(v.Noon),
		Midnight: turnLimitFromNative(v.Midnight),
		LowBeta:  turnLimitFromNative(v.LowBeta),
	}, nil
}

// EclipseSeasonGeometry evaluates orbit and shadow geometry at one attitude
// sample. Passing nil for options uses DefaultSeasonOptions. Only EarthModel and
// GMM3S2 apply; the limit and the steps are refused when stated. No shadow passes
// are searched, whatever ShadowPasses says.
func EclipseSeasonGeometry(sample AttitudeSample, options *SeasonOptions) (SeasonGeometry, error) {
	if err := checkModes(seasonGeometry, options); err != nil {
		return SeasonGeometry{}, err
	}
	var nOpts *native.SeasonOptions
	if options != nil {
		converted := seasonOptionsToNative(*options)
		nOpts = &converted
	}
	v, err := native.EclipseSeasonGeometry(nativeAttitudeSample(sample), nOpts)
	if err != nil {
		return SeasonGeometry{}, publicError(err)
	}
	return seasonGeometryFromNative(v), nil
}

// FindEclipseSeasons finds eclipse seasons and optional per-revolution shadow
// passes of trajectory over [startS, endS] in TDB seconds past J2000. Passing
// nil for options uses DefaultSeasonOptions. An endS before startS returns
// StatusInvalidArgument; equal ends give the season under way at that instant.
func FindEclipseSeasons(trajectory *OrbitAttitudeTrajectory, startS, endS float64, options *SeasonOptions) (*EclipseSeasons, error) {
	if trajectory == nil {
		return nil, ErrClosed
	}
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	var nOpts *native.SeasonOptions
	if options != nil {
		converted := seasonOptionsToNative(*options)
		nOpts = &converted
	}
	handle, err := native.FindEclipseSeasons(trajectory.nativeHandle(), startS, endS, nOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &EclipseSeasons{handle: handle}, nil
}

// Close releases the native eclipse-seasons handle. Repeated calls are safe.
func (s *EclipseSeasons) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return publicError(s.handle.Close())
}

// Count returns the number of eclipse seasons in the result.
func (s *EclipseSeasons) Count() (int, error) {
	if s == nil || s.handle == nil {
		return 0, ErrClosed
	}
	n, err := s.handle.Count()
	return n, publicError(err)
}

// Span returns the season span for eclipse season index.
func (s *EclipseSeasons) Span(index int) (SeasonSpan, error) {
	if s == nil || s.handle == nil {
		return SeasonSpan{}, ErrClosed
	}
	v, err := s.handle.Span(index)
	return seasonSpanFromNative(v), publicError(err)
}

// Passes returns the shadow passes for eclipse season index.
func (s *EclipseSeasons) Passes(index int) ([]ShadowPass, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	rows, err := s.handle.Passes(index)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]ShadowPass, len(rows))
	for i, row := range rows {
		out[i] = shadowPassFromNative(row)
	}
	return out, nil
}

// LongestPass returns the longest shadow pass of eclipse season index when
// shadow passes were computed and at least one pass exists.
func (s *EclipseSeasons) LongestPass(index int) (ShadowPass, bool, error) {
	if s == nil || s.handle == nil {
		return ShadowPass{}, false, ErrClosed
	}
	v, ok, err := s.handle.LongestPass(index)
	return shadowPassFromNative(v), ok, publicError(err)
}

// FindGNSSTurnSeasons finds noon, midnight, and low-beta yaw-turn seasons of a
// GNSS satellite under law over [startS, endS] in TDB seconds past J2000.
// Passing nil for options uses DefaultSeasonOptions. The limit and the Earth
// model do not apply and are refused when stated. No shadow passes are searched,
// whatever ShadowPasses says.
func FindGNSSTurnSeasons(law *GNSSAttitudeLaw, trajectory *OrbitAttitudeTrajectory, startS, endS float64, options *SeasonOptions) (*GNSSTurnSeasons, error) {
	if law == nil || trajectory == nil {
		return nil, ErrClosed
	}
	if err := checkModes(turnSeasons, options); err != nil {
		return nil, err
	}
	var nOpts *native.SeasonOptions
	if options != nil {
		converted := seasonOptionsToNative(*options)
		nOpts = &converted
	}
	handle, err := native.FindGNSSTurnSeasons(nativeGNSSAttitudeLawHandle(law), trajectory.nativeHandle(), startS, endS, nOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &GNSSTurnSeasons{handle: handle}, nil
}

// Close releases the native yaw-turn seasons handle. Repeated calls are safe.
func (t *GNSSTurnSeasons) Close() error {
	if t == nil || t.handle == nil {
		return nil
	}
	return publicError(t.handle.Close())
}

func yawTurnSeasonSliceFromNative(rows []native.YawTurnSeason) []YawTurnSeason {
	out := make([]YawTurnSeason, len(rows))
	for i, row := range rows {
		out[i] = yawTurnSeasonFromNative(row)
	}
	return out
}

// Noon returns noon yaw-turn seasons.
func (t *GNSSTurnSeasons) Noon() ([]YawTurnSeason, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	rows, err := t.handle.Noon()
	if err != nil {
		return nil, publicError(err)
	}
	return yawTurnSeasonSliceFromNative(rows), nil
}

// Midnight returns midnight/shadow yaw-turn seasons.
func (t *GNSSTurnSeasons) Midnight() ([]YawTurnSeason, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	rows, err := t.handle.Midnight()
	if err != nil {
		return nil, publicError(err)
	}
	return yawTurnSeasonSliceFromNative(rows), nil
}

// LowBeta returns low-beta yaw-turn seasons.
func (t *GNSSTurnSeasons) LowBeta() ([]YawTurnSeason, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	rows, err := t.handle.LowBeta()
	if err != nil {
		return nil, publicError(err)
	}
	return yawTurnSeasonSliceFromNative(rows), nil
}

func nativeConstellationSeasonHandles(laws []*GNSSAttitudeLaw, trajectories []*OrbitAttitudeTrajectory) ([]*native.GNSSAttitudeLaw, []*native.OrbitAttitudeTrajectory, error) {
	if laws != nil && len(laws) != len(trajectories) {
		return nil, nil, invalidArgument("constellation seasons laws and trajectories lengths differ")
	}
	if err := refuseClosed("trajectories", trajectories); err != nil {
		return nil, nil, err
	}
	if err := refuseClosedField("laws", "", laws, func(law **GNSSAttitudeLaw) *GNSSAttitudeLaw { return *law }); err != nil {
		return nil, nil, err
	}
	nTrajs := make([]*native.OrbitAttitudeTrajectory, len(trajectories))
	for i, traj := range trajectories {
		nTrajs[i] = traj.nativeHandle()
	}
	var nLaws []*native.GNSSAttitudeLaw
	if laws != nil {
		nLaws = make([]*native.GNSSAttitudeLaw, len(laws))
		for i, law := range laws {
			if law != nil {
				nLaws[i] = law.handle
			}
		}
	}
	return nLaws, nTrajs, nil
}

// ConstellationSeasonsSerial computes eclipse and optional yaw-turn seasons
// serially across a constellation over [startS, endS] in TDB seconds past J2000.
// laws may be nil (no attitude laws) or match len(trajectories) with optional
// nil entries. Passing nil for options uses DefaultSeasonOptions. An endS before
// startS returns StatusInvalidArgument, also without satellites.
func ConstellationSeasonsSerial(laws []*GNSSAttitudeLaw, trajectories []*OrbitAttitudeTrajectory, startS, endS float64, options *SeasonOptions) (*ConstellationSeasons, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	nLaws, nTrajs, err := nativeConstellationSeasonHandles(laws, trajectories)
	if err != nil {
		return nil, err
	}
	var nOpts *native.SeasonOptions
	if options != nil {
		converted := seasonOptionsToNative(*options)
		nOpts = &converted
	}
	handle, err := native.ConstellationSeasonsSerial(nLaws, nTrajs, startS, endS, nOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &ConstellationSeasons{handle: handle}, nil
}

// ConstellationSeasonsParallel computes eclipse and optional yaw-turn seasons
// in parallel across a constellation over [startS, endS] in TDB seconds past
// J2000. laws may be nil (no attitude laws) or match len(trajectories) with
// optional nil entries. Passing nil for options uses DefaultSeasonOptions. The
// interval is checked as in ConstellationSeasonsSerial.
func ConstellationSeasonsParallel(laws []*GNSSAttitudeLaw, trajectories []*OrbitAttitudeTrajectory, startS, endS float64, options *SeasonOptions) (*ConstellationSeasons, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	nLaws, nTrajs, err := nativeConstellationSeasonHandles(laws, trajectories)
	if err != nil {
		return nil, err
	}
	var nOpts *native.SeasonOptions
	if options != nil {
		converted := seasonOptionsToNative(*options)
		nOpts = &converted
	}
	handle, err := native.ConstellationSeasonsParallel(nLaws, nTrajs, startS, endS, nOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &ConstellationSeasons{handle: handle}, nil
}

// Close releases the native constellation-seasons handle. Repeated calls are safe.
func (c *ConstellationSeasons) Close() error {
	if c == nil || c.handle == nil {
		return nil
	}
	return publicError(c.handle.Close())
}

// Count returns the number of satellite entries in the constellation result.
func (c *ConstellationSeasons) Count() (int, error) {
	if c == nil || c.handle == nil {
		return 0, ErrClosed
	}
	n, err := c.handle.Count()
	return n, publicError(err)
}

// ItemStatus reports whether satellite index succeeded. When ok is false and
// err is nil, errMessage carries the engine SeasonError description.
func (c *ConstellationSeasons) ItemStatus(index int) (ok bool, errMessage string, err error) {
	if c == nil || c.handle == nil {
		return false, "", ErrClosed
	}
	ok, msg, callErr := c.handle.ItemStatus(index)
	return ok, msg, publicError(callErr)
}

// ItemEclipse returns an owned EclipseSeasons handle for satellite index when
// that satellite succeeded.
func (c *ConstellationSeasons) ItemEclipse(index int) (*EclipseSeasons, bool, error) {
	if c == nil || c.handle == nil {
		return nil, false, ErrClosed
	}
	handle, ok, err := c.handle.ItemEclipse(index)
	if err != nil || !ok {
		return nil, ok, publicError(err)
	}
	return &EclipseSeasons{handle: handle}, true, nil
}

// ItemTurns returns an owned GNSSTurnSeasons handle for satellite index when
// that satellite succeeded.
func (c *ConstellationSeasons) ItemTurns(index int) (*GNSSTurnSeasons, bool, error) {
	if c == nil || c.handle == nil {
		return nil, false, ErrClosed
	}
	handle, ok, err := c.handle.ItemTurns(index)
	if err != nil || !ok {
		return nil, ok, publicError(err)
	}
	return &GNSSTurnSeasons{handle: handle}, true, nil
}
