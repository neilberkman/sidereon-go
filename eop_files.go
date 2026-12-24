package sidereon

import (
	"encoding/json"

	"sidereon.dev/go/v4/internal/native"
)

// EOPFileFormat selects an Earth-orientation or leap-second file format for ParseEOPFile.
type EOPFileFormat uint32

const (
	// EOPFileFormatFinals2000A parses IERS finals2000A.{all,daily,data} files.
	EOPFileFormatFinals2000A EOPFileFormat = EOPFileFormat(native.EOPFileFormatFinals2000AValue)
	// EOPFileFormatFinalsIAU1980 parses IERS IAU1980 finals.{all,daily,data} files.
	EOPFileFormatFinalsIAU1980 EOPFileFormat = EOPFileFormat(native.EOPFileFormatFinalsIAU1980Value)
	// EOPFileFormatEOP20C04 parses IERS EOP 20 C04 files.
	EOPFileFormatEOP20C04 EOPFileFormat = EOPFileFormat(native.EOPFileFormatEOP20C04Value)
	// EOPFileFormatEOP14C04 parses IERS EOP 14 C04 and legacy 16-column C04 files.
	EOPFileFormatEOP14C04 EOPFileFormat = EOPFileFormat(native.EOPFileFormatEOP14C04Value)
	// EOPFileFormatLeapSecondsList parses NIST/IETF/IANA/IERS leap-seconds.list files with SHA-1 checksum verification.
	EOPFileFormatLeapSecondsList EOPFileFormat = EOPFileFormat(native.EOPFileFormatLeapSecondsListValue)
	// EOPFileFormatIERSLeapSecondDat parses IERS Bulletin C Leap_Second.dat files.
	EOPFileFormatIERSLeapSecondDat EOPFileFormat = EOPFileFormat(native.EOPFileFormatIERSLeapSecondDatValue)
	// EOPFileFormatTAIUTCDat parses USNO tai-utc.dat files including pre-1972 linear drift rows.
	EOPFileFormatTAIUTCDat EOPFileFormat = EOPFileFormat(native.EOPFileFormatTAIUTCDatValue)
)

// EOPMissingFieldPolicy selects what happens to a day whose length of day or
// celestial pole offsets are blank in the file.
type EOPMissingFieldPolicy uint8

const (
	// EOPMissingFieldKeep keeps the day and marks the value as missing. It is the
	// default. A missing length of day comes from the daily UT1-UTC values; a
	// transformation that needs missing pole offsets is refused.
	EOPMissingFieldKeep EOPMissingFieldPolicy = iota
	// EOPMissingFieldSkipRow leaves the day out.
	EOPMissingFieldSkipRow
	// EOPMissingFieldZero takes the blank value as zero.
	EOPMissingFieldZero
)

// EOPConversionOptions configures how parsed EOP rows project into time tables and Earth orientation providers.
// Always initialize from DefaultEOPConversionOptions before changing a flag: PreferBulletinB,
// IncludePredictions, and UsePoleRates default to true: a zero-value struct has these defaults, and HasX states a false.
// PreferBulletinB and IncludePredictions apply only to finals tables (Finals2000A, FinalsIAU1980);
// UsePoleRates applies only to C04 tables (EOP20C04, EOP14C04) in ToIERS2010Provider;
// the fields for missing values apply only to ToIERS2010Provider. SkipMissingLOD
// beside EOPMissingFieldZero in MissingLOD is refused, and likewise for the pole.
// Changing an inactive flag from its default is refused with StatusInvalidArgument.
type EOPConversionOptions struct {
	// PreferBulletinB selects Bulletin B columns over Bulletin A where available in finals files (default true; finals tables only).
	PreferBulletinB bool
	// HasPreferBulletinB reports that PreferBulletinB is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasPreferBulletinB bool
	// IncludePredictions retains predicted finals rows when true; false keeps only final rows (default true; finals tables only).
	IncludePredictions bool
	// HasIncludePredictions reports that IncludePredictions is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasIncludePredictions bool
	// UsePoleRates forwards EOP 20 C04 pole-rate columns when true (default true; C04 tables in ToIERS2010Provider only).
	UsePoleRates bool
	// HasUsePoleRates reports that UsePoleRates is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasUsePoleRates bool
	// MissingLOD selects what happens to a row with blank LOD (ToIERS2010Provider only).
	MissingLOD EOPMissingFieldPolicy
	// MissingCelestialPole selects what happens to a row with blank dX/dY (ToIERS2010Provider only).
	MissingCelestialPole EOPMissingFieldPolicy
	// SkipMissingLOD means the same as EOPMissingFieldSkipRow in MissingLOD.
	SkipMissingLOD bool
	// SkipMissingCelestialPole means the same as EOPMissingFieldSkipRow in MissingCelestialPole.
	SkipMissingCelestialPole bool
}

// DefaultEOPConversionOptions returns the native defaults for EOPConversionOptions.
func DefaultEOPConversionOptions() (EOPConversionOptions, error) {
	v, err := native.DefaultEOPConversionOptions()
	if err != nil {
		return EOPConversionOptions{}, publicError(err)
	}
	return EOPConversionOptions{
		HasPreferBulletinB: true, PreferBulletinB: v.PreferBulletinB,
		HasIncludePredictions: true, IncludePredictions: v.IncludePredictions,
		HasUsePoleRates: true, UsePoleRates: v.UsePoleRates,
		MissingLOD:           EOPMissingFieldPolicy(v.MissingLOD),
		MissingCelestialPole: EOPMissingFieldPolicy(v.MissingCelestialPole),
	}, nil
}

// missingField joins the two ways to state a policy for blank values.
func missingField(policy EOPMissingFieldPolicy, skip bool, name string) (EOPMissingFieldPolicy, error) {
	if !skip {
		return policy, nil
	}
	if policy != EOPMissingFieldKeep && policy != EOPMissingFieldSkipRow {
		return policy, refusedArgument("EOPConversionOptions.Skip" + name + " conflicts with EOPConversionOptions." + name)
	}
	return EOPMissingFieldSkipRow, nil
}

func nativeEOPConversionOptions(options *EOPConversionOptions) (*native.EOPConversionOptions, error) {
	options = eopConversionOptionsDefaults.completePointer(options)
	if options == nil {
		return nil, nil
	}
	lod, err := missingField(options.MissingLOD, options.SkipMissingLOD, "MissingLOD")
	if err != nil {
		return nil, err
	}
	pole, err := missingField(options.MissingCelestialPole, options.SkipMissingCelestialPole, "MissingCelestialPole")
	if err != nil {
		return nil, err
	}
	return &native.EOPConversionOptions{
		PreferBulletinB:      options.PreferBulletinB,
		IncludePredictions:   options.IncludePredictions,
		UsePoleRates:         options.UsePoleRates,
		MissingLOD:           uint8(lod),
		MissingCelestialPole: uint8(pole),
	}, nil
}

// EOPFile owns a parsed Earth-orientation or leap-second table handle.
// Read methods may run concurrently. Close is idempotent. The handle must not
// be copied after first use.
type EOPFile struct {
	_      noCopy
	native *native.EOPFile
}

// ParseEOPFile parses Earth-orientation or leap-second bytes according to format.
func ParseEOPFile(data []byte, format EOPFileFormat) (*EOPFile, error) {
	handle, err := native.ParseEOPFile(data, uint32(format))
	if err != nil {
		return nil, publicError(err)
	}
	return &EOPFile{native: handle}, nil
}

// Close releases the native EOP file handle and is idempotent.
func (f *EOPFile) Close() error {
	if f == nil || f.native == nil {
		return nil
	}
	return publicError(f.native.Close())
}

// InfoJSON returns the native UTF-8 JSON summary of file format metadata and row count.
func (f *EOPFile) InfoJSON() ([]byte, error) {
	if f == nil || f.native == nil {
		return nil, ErrClosed
	}
	raw, err := f.native.InfoJSON()
	return raw, publicError(err)
}

// RowJSON returns the native UTF-8 JSON object for zero-based row index in its published units.
func (f *EOPFile) RowJSON(index int) ([]byte, error) {
	if f == nil || f.native == nil {
		return nil, ErrClosed
	}
	raw, err := f.native.RowJSON(index)
	return raw, publicError(err)
}

// TAIMinusUTCAtMJD looks up TAI minus UTC in seconds from a parsed leap-second file,
// including pre-1972 linear drift when present. The boolean reports whether mjdUTC is covered.
func (f *EOPFile) TAIMinusUTCAtMJD(mjdUTC float64) (float64, bool, error) {
	if f == nil || f.native == nil {
		return 0, false, ErrClosed
	}
	v, ok, err := f.native.TAIMinusUTCAtMJD(mjdUTC)
	return v, ok, publicError(err)
}

// ToIERS2010Provider builds an IERS2010EarthOrientationProvider from this finals or C04 file.
// Passing a nil leapFile uses embedded leap seconds; passing nil options uses defaults.
func (f *EOPFile) ToIERS2010Provider(leapFile *EOPFile, options *EOPConversionOptions) (*IERS2010EarthOrientationProvider, error) {
	if f == nil || f.native == nil {
		return nil, ErrClosed
	}
	var nLeap *native.EOPFile
	if leapFile != nil {
		if leapFile.native == nil {
			return nil, ErrClosed
		}
		nLeap = leapFile.native
	}
	conversion, err := nativeEOPConversionOptions(options)
	if err != nil {
		return nil, err
	}
	provider, err := f.native.ToIERS2010Provider(nLeap, conversion)
	if err != nil {
		return nil, publicError(err)
	}
	return publicIERS2010EarthOrientationProvider(provider), nil
}

// EOPPolarMotionProvider owns a Skyfield-style Earth orientation provider backed by
// caller-loaded polar motion and UT1 tables. Read methods may run concurrently.
// Close is idempotent. The handle must not be copied after first use.
type EOPPolarMotionProvider struct {
	_      noCopy
	native *native.EOPPolarMotionProvider
}

// ToPolarMotionProvider builds an EOPPolarMotionProvider from this finals or C04 file.
// Passing a nil leapFile uses embedded leap seconds; passing nil options uses defaults.
func (f *EOPFile) ToPolarMotionProvider(leapFile *EOPFile, options *EOPConversionOptions) (*EOPPolarMotionProvider, error) {
	if f == nil || f.native == nil {
		return nil, ErrClosed
	}
	var nLeap *native.EOPFile
	if leapFile != nil {
		if leapFile.native == nil {
			return nil, ErrClosed
		}
		nLeap = leapFile.native
	}
	conversion, err := nativeEOPConversionOptions(options)
	if err != nil {
		return nil, err
	}
	provider, err := f.native.ToPolarMotionProvider(nLeap, conversion)
	if err != nil {
		return nil, publicError(err)
	}
	return &EOPPolarMotionProvider{native: provider}, nil
}

// Close releases the native polar-motion provider handle and is idempotent.
func (p *EOPPolarMotionProvider) Close() error {
	if p == nil || p.native == nil {
		return nil
	}
	return publicError(p.native.Close())
}

// OrientationAtTDBSeconds evaluates terrestrial Earth orientation at TDB seconds since J2000.
func (p *EOPPolarMotionProvider) OrientationAtTDBSeconds(epochTDBSeconds float64) (EarthOrientation, error) {
	if p == nil || p.native == nil {
		return EarthOrientation{}, ErrClosed
	}
	v, err := p.native.OrientationAtTDBSeconds(epochTDBSeconds)
	return publicEarthOrientation(v), publicError(err)
}

// TimeScalesFromScaleWithEOP resolves split time scales for civil in scale using a loaded
// Earth-orientation table and optional leap-second file. Passing a nil leapFile uses embedded
// leap seconds; passing nil options uses defaults.
func TimeScalesFromScaleWithEOP(scale TimeScale, civil CivilDateTime, file, leapFile *EOPFile, options *EOPConversionOptions) (TimeScales, error) {
	if file == nil || file.native == nil {
		return TimeScales{}, ErrClosed
	}
	var nLeap *native.EOPFile
	if leapFile != nil {
		if leapFile.native == nil {
			return TimeScales{}, ErrClosed
		}
		nLeap = leapFile.native
	}
	conversion, err := nativeEOPConversionOptions(options)
	if err != nil {
		return TimeScales{}, err
	}
	result, err := native.TimeScalesFromScaleWithEOP(uint32(scale), native.CivilDateTime{
		Year: civil.Year, Month: civil.Month, Day: civil.Day,
		Hour: civil.Hour, Minute: civil.Minute, Second: civil.Second,
	}, file.native, nLeap, conversion)
	return TimeScales{
		JDWhole: result.JDWhole, UT1Fraction: result.UT1Fraction, TTFraction: result.TTFraction,
		TDBFraction: result.TDBFraction, JDUT1: result.JDUT1, JDTT: result.JDTT, JDTDB: result.JDTDB,
		UT1Degraded: result.UT1Degraded,
	}, publicError(err)
}

// EarthOrientationProductInfo holds the catalog code, filename, archive URL, and cache path for an EOP or leap-second product.
type EarthOrientationProductInfo struct {
	Code         string `json:"code"`
	Filename     string `json:"filename"`
	ArchiveURL   string `json:"archive_url"`
	CacheRelpath string `json:"cache_relpath"`
}

// DataEarthOrientationProductJSON resolves an Earth-orientation or leap-second product by catalog code and returns the native UTF-8 JSON bytes.
func DataEarthOrientationProductJSON(code string) ([]byte, error) {
	raw, err := native.DataEarthOrientationProductJSON(code)
	return raw, publicError(err)
}

// DataEarthOrientationProduct resolves an Earth-orientation or leap-second product by catalog code.
func DataEarthOrientationProduct(code string) (EarthOrientationProductInfo, error) {
	raw, err := DataEarthOrientationProductJSON(code)
	if err != nil {
		return EarthOrientationProductInfo{}, err
	}
	var info EarthOrientationProductInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return EarthOrientationProductInfo{}, err
	}
	return info, nil
}
