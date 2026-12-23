package sidereon

import "sidereon.dev/go/v4/internal/native"

// GNSSAlmanacFormat selects SEM (.al3) or YUMA (.alm) GNSS almanac serialization.
type GNSSAlmanacFormat uint32

const (
	// GNSSAlmanacFormatSEM selects the SEM (.al3) almanac format.
	GNSSAlmanacFormatSEM GNSSAlmanacFormat = GNSSAlmanacFormat(native.GNSSAlmanacFormatSEMValue)
	// GNSSAlmanacFormatYUMA selects the YUMA (.alm) almanac format.
	GNSSAlmanacFormatYUMA GNSSAlmanacFormat = GNSSAlmanacFormat(native.GNSSAlmanacFormatYUMAValue)
)

// GNSSAlmanacParseOptions configures constellation defaults and week rollover handling for ParseGNSSAlmanac.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type GNSSAlmanacParseOptions struct {
	// DefaultSystem selects the constellation assigned to standard PRNs.
	DefaultSystem GNSSSystem
	// AutoDetectQZSSPRNs maps PRNs 193 through 202 in combined GPS archives to QZSS when true.
	AutoDetectQZSSPRNs bool
	// HasAutoDetectQZSSPRNs reports that AutoDetectQZSSPRNs is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasAutoDetectQZSSPRNs bool
	// RolloverModulus sets the raw week rollover modulus (1024 for GPS/QZSS).
	RolloverModulus uint32
}

// GNSSAlmanacRecord contains one SEM or YUMA satellite almanac entry.
type GNSSAlmanacRecord struct {
	// System identifies the satellite constellation.
	System GNSSSystem
	// SatellitePRN is the constellation-local satellite PRN number.
	SatellitePRN uint8
	// FilePRN is the PRN stored in the almanac file (0 selects the canonical file PRN on input).
	FilePRN uint16
	// SVN is the space vehicle number, or -1 when absent.
	SVN int32
	// URA is the user range accuracy index, or -1 when absent.
	URA int32
	// SatelliteConfig is the SEM satellite configuration code, or -1 when absent.
	SatelliteConfig int32
	// Health is the raw almanac health byte.
	Health uint8
	// Week is the continuous constellation week number.
	Week uint32
	// RawWeek is the unrolled week number as stated in the file.
	RawWeek uint32
	// TOAS is the almanac time of applicability in seconds of week.
	TOAS float64
	// Eccentricity is the orbital eccentricity (dimensionless).
	Eccentricity float64
	// InclinationRad is the orbital inclination in radians.
	InclinationRad float64
	// OmegaDotRadS is the rate of right ascension in radians per second.
	OmegaDotRadS float64
	// SqrtAMSqrt is the square root of the semi-major axis in metres^(1/2).
	SqrtAMSqrt float64
	// Omega0Rad is the longitude of ascending node at weekly epoch in radians.
	Omega0Rad float64
	// ArgumentOfPerigeeRad is the argument of perigee in radians.
	ArgumentOfPerigeeRad float64
	// MeanAnomalyRad is the mean anomaly at TOAS in radians.
	MeanAnomalyRad float64
	// Af0S is the satellite clock bias coefficient in seconds.
	Af0S float64
	// Af1SS is the satellite clock drift coefficient in seconds per second.
	Af1SS float64
}

// GNSSAlmanacState holds one evaluated satellite ECEF position, clock bias, and time offset from TOA.
type GNSSAlmanacState struct {
	// PositionECEFM is the satellite ECEF position [x, y, z] in metres.
	PositionECEFM [3]float64
	// ClockBiasS is the satellite clock bias in seconds.
	ClockBiasS float64
	// TkS is the elapsed time from the almanac time of applicability in seconds.
	TkS float64
}

// GNSSAlmanac owns a parsed or constructed SEM/YUMA GNSS almanac handle.
// Read methods may run concurrently. Close is idempotent. The handle must not
// be copied after first use.
type GNSSAlmanac struct {
	_      noCopy
	native *native.GNSSAlmanac
}

func nativeGNSSAlmanacRecord(v GNSSAlmanacRecord) native.GNSSAlmanacRecord {
	return native.GNSSAlmanacRecord{
		System:               uint32(v.System),
		SatellitePRN:         v.SatellitePRN,
		FilePRN:              v.FilePRN,
		SVN:                  v.SVN,
		URA:                  v.URA,
		SatelliteConfig:      v.SatelliteConfig,
		Health:               v.Health,
		Week:                 v.Week,
		RawWeek:              v.RawWeek,
		TOAS:                 v.TOAS,
		Eccentricity:         v.Eccentricity,
		InclinationRad:       v.InclinationRad,
		OmegaDotRadS:         v.OmegaDotRadS,
		SqrtAMSqrt:           v.SqrtAMSqrt,
		Omega0Rad:            v.Omega0Rad,
		ArgumentOfPerigeeRad: v.ArgumentOfPerigeeRad,
		MeanAnomalyRad:       v.MeanAnomalyRad,
		Af0S:                 v.Af0S,
		Af1SS:                v.Af1SS,
	}
}

func publicGNSSAlmanacRecord(v native.GNSSAlmanacRecord) GNSSAlmanacRecord {
	return GNSSAlmanacRecord{
		System:               GNSSSystem(v.System),
		SatellitePRN:         v.SatellitePRN,
		FilePRN:              v.FilePRN,
		SVN:                  v.SVN,
		URA:                  v.URA,
		SatelliteConfig:      v.SatelliteConfig,
		Health:               v.Health,
		Week:                 v.Week,
		RawWeek:              v.RawWeek,
		TOAS:                 v.TOAS,
		Eccentricity:         v.Eccentricity,
		InclinationRad:       v.InclinationRad,
		OmegaDotRadS:         v.OmegaDotRadS,
		SqrtAMSqrt:           v.SqrtAMSqrt,
		Omega0Rad:            v.Omega0Rad,
		ArgumentOfPerigeeRad: v.ArgumentOfPerigeeRad,
		MeanAnomalyRad:       v.MeanAnomalyRad,
		Af0S:                 v.Af0S,
		Af1SS:                v.Af1SS,
	}
}

// ParseGNSSAlmanac parses SEM or YUMA almanac bytes using the supplied continuous reference week.
// Passing nil options selects GPS with QZSS PRN auto-detection and a 1024-week rollover modulus.
func ParseGNSSAlmanac(data []byte, format GNSSAlmanacFormat, referenceWeek uint32, options *GNSSAlmanacParseOptions) (*GNSSAlmanac, error) {
	options = gnssAlmanacParseOptionsDefaults.completePointer(options)
	var nOpts *native.GNSSAlmanacParseOptions
	if options != nil {
		nOpts = &native.GNSSAlmanacParseOptions{
			DefaultSystem:      uint32(options.DefaultSystem),
			AutoDetectQZSSPRNs: options.AutoDetectQZSSPRNs,
			RolloverModulus:    options.RolloverModulus,
		}
	}
	handle, err := native.ParseGNSSAlmanac(data, uint32(format), referenceWeek, nOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &GNSSAlmanac{native: handle}, nil
}

// NewGNSSAlmanac constructs an owned GNSS almanac from caller-supplied records.
func NewGNSSAlmanac(format GNSSAlmanacFormat, records []GNSSAlmanacRecord) (*GNSSAlmanac, error) {
	nRecords := make([]native.GNSSAlmanacRecord, len(records))
	for i, r := range records {
		nRecords[i] = nativeGNSSAlmanacRecord(r)
	}
	handle, err := native.NewGNSSAlmanac(uint32(format), nRecords)
	if err != nil {
		return nil, publicError(err)
	}
	return &GNSSAlmanac{native: handle}, nil
}

// Close releases the native almanac handle and is idempotent.
func (a *GNSSAlmanac) Close() error {
	if a == nil || a.native == nil {
		return nil
	}
	return publicError(a.native.Close())
}

// Records returns detached copies of all almanac records in file order.
func (a *GNSSAlmanac) Records() ([]GNSSAlmanacRecord, error) {
	if a == nil || a.native == nil {
		return nil, ErrClosed
	}
	raw, err := a.native.Records()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]GNSSAlmanacRecord, len(raw))
	for i := range raw {
		out[i] = publicGNSSAlmanacRecord(raw[i])
	}
	return out, nil
}

// Write serializes the almanac to SEM or YUMA UTF-8 bytes.
// When weekModulo1024 is true, weeks are emitted modulo 1024; otherwise continuous weeks are written.
// For SEM, passing a nil title uses the input title or "CURRENT.ALM"; for YUMA, title must be nil.
func (a *GNSSAlmanac) Write(format GNSSAlmanacFormat, weekModulo1024 bool, title *string) ([]byte, error) {
	if a == nil || a.native == nil {
		return nil, ErrClosed
	}
	out, err := a.native.Write(uint32(format), weekModulo1024, title)
	return out, publicError(err)
}

// SatelliteStateAt evaluates the record at zero-based index at the scale-tagged epoch.
func (a *GNSSAlmanac) SatelliteStateAt(index int, epoch ClockEpoch) (GNSSAlmanacState, error) {
	if a == nil || a.native == nil {
		return GNSSAlmanacState{}, ErrClosed
	}
	v, err := a.native.SatelliteStateAt(index, nativeClockEpoch(epoch))
	return GNSSAlmanacState{
		PositionECEFM: v.PositionECEFM,
		ClockBiasS:    v.ClockBiasS,
		TkS:           v.TkS,
	}, publicError(err)
}
