package sidereon

import (
	"encoding/json"
	"errors"
	"time"

	"sidereon.dev/go/v4/internal/native"
)

// NewSGP4SatelliteFromElements prepares a satellite from elements without TLE
// lines. OMM.ToElementSet and SGP4Satellite.Elements give such elements.
func NewSGP4SatelliteFromElements(elements OMMElementSet, mode OpsMode) (*SGP4Satellite, error) {
	return publicSGP4Satellite(native.Sgp4SatelliteFromElements(nativeOMMElementSet(elements), nativeOpsMode(mode)))
}

// SGP4Satellite prepares a satellite with the elements and the operations mode of
// the TLE, for the functions that take one: propagation by minutes and by Julian
// date, and the closest approaches. It is independent of the TLE.
func (t *TLE) SGP4Satellite() (*SGP4Satellite, error) {
	if t == nil {
		return nil, ErrClosed
	}
	return publicSGP4Satellite(t.handle.Sgp4Satellite())
}

func publicSGP4Satellite(handle *native.Sgp4Satellite, err error) (*SGP4Satellite, error) {
	if err != nil {
		return nil, publicError(err)
	}
	epoch, err := handle.Epoch()
	if err != nil {
		return nil, errors.Join(publicError(err), publicError(handle.Close()))
	}
	return &SGP4Satellite{handle: handle, epoch: JulianDate{Whole: epoch.Whole, Fraction: epoch.Fraction}}, nil
}

// Elements returns the elements that the satellite was prepared from.
func (s *SGP4Satellite) Elements() (OMMElementSet, error) {
	if s == nil {
		return OMMElementSet{}, ErrClosed
	}
	value, err := s.handle.Elements()
	if err != nil {
		return OMMElementSet{}, publicError(err)
	}
	return publicOMMElementSet(value), nil
}

// TLE makes a TLE handle of the satellite, for the functions that take one:
// propagation at UTC instants, passes, look angles, ground tracks, visibility,
// coverage, constellations and reduced orbits. It works for a satellite from an
// OMM or from elements too, and is independent of the satellite.
//
// The id names the satellite in a constellation. An empty id takes the catalog
// number, and is refused for a satellite without one. A satellite that did not
// come from TLE lines has none: Lines, Metadata and OMMFromTLE refuse its handle.
func (s *SGP4Satellite) TLE(id string) (*TLE, error) {
	if s == nil {
		return nil, ErrClosed
	}
	handle, err := s.handle.TLE(id)
	if err != nil {
		return nil, publicError(err)
	}
	return &TLE{handle: handle}, nil
}

func nativeOMMElementSet(value OMMElementSet) native.OMMElementSet {
	out := native.OMMElementSet{
		EpochWhole: value.Epoch.Whole, EpochFraction: value.Epoch.Fraction,
		BStar: value.BStar, Eccentricity: value.Eccentricity,
		ArgumentOfPerigeeDeg: value.ArgumentOfPerigeeDeg, InclinationDeg: value.InclinationDeg,
		MeanAnomalyDeg: value.MeanAnomalyDeg, MeanMotionRevPerDay: value.MeanMotionRevPerDay,
		RightAscensionDeg: value.RightAscensionDeg,
	}
	if value.MeanMotionDot != nil {
		out.MeanMotionDotPresent, out.MeanMotionDot = true, *value.MeanMotionDot
	}
	if value.MeanMotionDoubleDot != nil {
		out.MeanMotionDoubleDotPresent, out.MeanMotionDoubleDot = true, *value.MeanMotionDoubleDot
	}
	if value.CatalogNumber != nil {
		out.CatalogNumberPresent, out.CatalogNumber = true, *value.CatalogNumber
	}
	if value.OMMEpochDays != nil {
		out.OMMEpochDaysPresent, out.OMMEpochDays = true, *value.OMMEpochDays
	}
	return out
}

// EncodeTLECatalogNumber writes a catalog number in the five characters of a
// TLE: digits up to 99999, and a letter with four digits (Alpha-5) up to 339999.
// A larger one is refused.
func EncodeTLECatalogNumber(number uint32) (string, error) {
	field, err := native.EncodeTLECatalogNumber(number)
	return field, publicError(err)
}

// DecodeTLECatalogNumber reads the catalog number of a TLE field, in digits or
// in the Alpha-5 form. Blanks at both ends count for nothing.
func DecodeTLECatalogNumber(field string) (uint32, error) {
	number, err := native.DecodeTLECatalogNumber(field)
	return number, publicError(err)
}

// TLELineChecksum returns the checksum digit of a TLE line, from its first 68
// characters.
func TLELineChecksum(line string) (int, error) {
	digit, err := native.TLELineChecksum(line)
	return digit, publicError(err)
}

// EncodeTLE writes the two lines of an element set with their checksums. An item
// whose Has field is false stays blank. A value that its columns cannot hold is
// refused.
func EncodeTLE(elements TLEMetadata) (TLELines, error) {
	lines, err := native.EncodeTLE(native.TLEMetadata(elements))
	return TLELines(lines), publicError(err)
}

// FindPassesWithValidity is FindPasses with a stated treatment of instants
// outside the UT1 table. Nil options take the defaults, which refuse them. The
// reason tells whether the search used the long-term UT1.
func (t *TLE) FindPassesWithValidity(station PassStation, start, end time.Time, options *ExactPassOptions) (*PassList, UT1DegradeReason, error) {
	if t == nil {
		return nil, UT1NotDegraded, ErrClosed
	}
	epochs, err := timeEpochs([]time.Time{start, end})
	if err != nil {
		return nil, UT1NotDegraded, err
	}
	value, reason, err := t.handle.FindPassesWithValidity(nativePassStation(station), epochs[0], epochs[1], nativeExactPassOptions(options))
	if err != nil {
		return nil, UT1NotDegraded, publicError(err)
	}
	return &PassList{handle: value}, UT1DegradeReason(reason), nil
}

// GroundTrackWithValidity is GroundTrack with a stated treatment of instants
// outside the UT1 table. Nil options refuse them.
func (t *TLE) GroundTrackWithValidity(epochs []time.Time, options *LookAngleOptions) (*GroundTrack, UT1DegradeReason, error) {
	if t == nil {
		return nil, UT1NotDegraded, ErrClosed
	}
	value, reason, err := t.handle.GroundTrackWithValidity(epochs, nativeLookAngleOptions(options))
	if err != nil {
		return nil, UT1NotDegraded, publicError(err)
	}
	return &GroundTrack{handle: value}, UT1DegradeReason(reason), nil
}

// GroundTracksWithValidity computes the ground tracks of several satellites as
// BatchTLEGroundTracks, from their handles and with a stated treatment of
// instants outside the UT1 table. Nil options refuse them. There is one reason
// per satellite. An error of one satellite ends the call.
func GroundTracksWithValidity(tles []*TLE, epochs []time.Time, options *LookAngleOptions, parallel bool) (*TLEBatchGroundTracks, []UT1DegradeReason, error) {
	if err := refuseClosed("tles", tles); err != nil {
		return nil, nil, err
	}
	value, reasons, err := native.GroundTracksWithValidity(nativeTLEs(tles), epochs, nativeLookAngleOptions(options), parallel)
	if err != nil {
		return nil, nil, publicError(err)
	}
	return &TLEBatchGroundTracks{handle: value}, orbitMap(reasons, func(reason uint32) UT1DegradeReason { return UT1DegradeReason(reason) }), nil
}

// Visibility tells whether a satellite is visible at one instant.
type Visibility uint32

const (
	// VisibilityHidden is a satellite below the least elevation.
	VisibilityHidden Visibility = Visibility(native.VisibilityHiddenValue)
	// VisibilityVisible is a satellite at or above the least elevation.
	VisibilityVisible Visibility = Visibility(native.VisibilityVisibleValue)
	// VisibilityFailed is a satellite that has no position at the instant.
	VisibilityFailed Visibility = Visibility(native.VisibilityFailedValue)
)

// VisibilityOutcome is the visibility of one satellite of a list.
type VisibilityOutcome struct {
	// Visibility is whether the satellite is visible, or that it failed.
	Visibility Visibility
	// Satellite has the direction of a visible satellite. Otherwise it is zero.
	Satellite VisibleSatellite
	// Error is the error of a satellite that failed. Otherwise it is empty.
	Error json.RawMessage
}

// VisibilityOutcomes finds the satellites that are visible from a station at one
// instant as VisibleSatellites, and keeps the outcome of each in the order of
// tles: a satellite that cannot be computed does not end the call. Nil ids take
// those of the handles. Nil options refuse an instant outside the UT1 table.
func VisibilityOutcomes(tles []*TLE, ids []string, station PassStation, epoch time.Time, minElevationDeg float64, options *LookAngleOptions) ([]VisibilityOutcome, UT1DegradeReason, error) {
	instant, err := metadataUnixMicroseconds(epoch)
	if err != nil {
		return nil, UT1NotDegraded, err
	}
	if err := refuseClosed("tles", tles); err != nil {
		return nil, UT1NotDegraded, err
	}
	values, reason, err := native.VisibilityOutcomes(nativeTLEs(tles), ids, nativePassStation(station), instant, minElevationDeg, nativeLookAngleOptions(options))
	if err != nil {
		return nil, UT1NotDegraded, publicError(err)
	}
	out := orbitMap(values, func(value native.VisibilityOutcome) VisibilityOutcome {
		return VisibilityOutcome{Visibility: Visibility(value.Code), Satellite: VisibleSatellite(value.Satellite), Error: value.Error}
	})
	return out, UT1DegradeReason(reason), nil
}

// VisibleWithValidity is Visible with a stated treatment of an instant outside
// the UT1 table. Nil options refuse it.
func (s *SatelliteConstellation) VisibleWithValidity(station PassStation, epoch time.Time, minElevationDeg float64, options *LookAngleOptions) (*VisibleList, UT1DegradeReason, error) {
	if s == nil {
		return nil, UT1NotDegraded, ErrClosed
	}
	instant, err := metadataUnixMicroseconds(epoch)
	if err != nil {
		return nil, UT1NotDegraded, err
	}
	value, reason, err := s.handle.VisibleWithValidity(nativePassStation(station), instant, minElevationDeg, nativeLookAngleOptions(options))
	if err != nil {
		return nil, UT1NotDegraded, publicError(err)
	}
	return &VisibleList{handle: value}, UT1DegradeReason(reason), nil
}

// GroundTracksWithValidity is GroundTracks with a stated treatment of instants
// outside the UT1 table. Nil options refuse them. A satellite that fails has an
// empty track and its error; UT1Degraded of the result has the reason of each.
func (s *SatelliteConstellation) GroundTracksWithValidity(epochs []time.Time, options *LookAngleOptions) (*ConstellationGroundTracks, error) {
	if s == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.GroundTracksWithValidity(epochs, nativeLookAngleOptions(options))
	if err != nil {
		return nil, publicError(err)
	}
	return &ConstellationGroundTracks{handle: value}, nil
}

// UT1Degraded reports whether the ground track of a satellite used the long-term
// UT1.
func (g *ConstellationGroundTracks) UT1Degraded(satelliteIndex int) (UT1DegradeReason, error) {
	if g == nil {
		return UT1NotDegraded, ErrClosed
	}
	reason, err := g.handle.UT1Degraded(satelliteIndex)
	return UT1DegradeReason(reason), publicError(err)
}

// PassesWithValidity is Passes with a stated treatment of instants outside the
// UT1 table. Nil options take the defaults, which refuse them. A satellite that
// fails has no passes and its error; UT1Degraded of the result has the reason of
// each.
func (s *SatelliteConstellation) PassesWithValidity(station PassStation, start, end time.Time, options *ExactPassOptions) (*ConstellationPasses, error) {
	if s == nil {
		return nil, ErrClosed
	}
	epochs, err := timeEpochs([]time.Time{start, end})
	if err != nil {
		return nil, err
	}
	value, err := s.handle.PassesWithValidity(nativePassStation(station), epochs[0], epochs[1], nativeExactPassOptions(options))
	if err != nil {
		return nil, publicError(err)
	}
	return &ConstellationPasses{handle: value}, nil
}

// UT1Degraded reports whether the pass search of a satellite used the long-term
// UT1.
func (p *ConstellationPasses) UT1Degraded(satelliteIndex int) (UT1DegradeReason, error) {
	if p == nil {
		return UT1NotDegraded, ErrClosed
	}
	reason, err := p.handle.UT1Degraded(satelliteIndex)
	return UT1DegradeReason(reason), publicError(err)
}

// CoverageLookAnglesWithValidity is CoverageLookAngles with a stated treatment of
// an instant outside the UT1 table. Nil options refuse it: every cell has the
// error then.
func CoverageLookAnglesWithValidity(tles []*TLE, stations []PassStation, epoch time.Time, options *LookAngleOptions) (*CoverageGrid, UT1DegradeReason, error) {
	instant, err := metadataUnixMicroseconds(epoch)
	if err != nil {
		return nil, UT1NotDegraded, err
	}
	if err := refuseClosed("tles", tles); err != nil {
		return nil, UT1NotDegraded, err
	}
	value, reason, err := native.CoverageLookAnglesWithValidity(nativeTLEs(tles), orbitMap(stations, nativePassStation), instant, nativeLookAngleOptions(options))
	if err != nil {
		return nil, UT1NotDegraded, publicError(err)
	}
	return &CoverageGrid{handle: value}, UT1DegradeReason(reason), nil
}

// VisibleOutcomes returns the visibility of each satellite and station, one row
// of stations per satellite as in VisibleMask. A cell that failed does not hide
// the others.
func (g *CoverageGrid) VisibleOutcomes(minElevationDeg float64) ([]Visibility, error) {
	if g == nil {
		return nil, ErrClosed
	}
	values, err := g.handle.VisibleOutcomes(minElevationDeg)
	return orbitMap(values, func(value uint32) Visibility { return Visibility(value) }), publicError(err)
}

// StationCoverage is the coverage of one station by the satellites of a grid.
type StationCoverage struct {
	// Visible is the number of satellites at the threshold or above it.
	Visible int
	// Failed is the number of satellites without a look angle, which are in neither of
	// the other values.
	Failed int
	// HasMaxElevationDeg reports whether at least one satellite has a look angle.
	HasMaxElevationDeg bool
	// MaxElevationDeg is the largest elevation in degrees.
	MaxElevationDeg float64
}

// StationCoverage returns the coverage of each station. A cell that failed does not hide
// the others, as it does in TryAccessCounts and MaxElevationDeg. A threshold that is not
// finite is refused.
func (g *CoverageGrid) StationCoverage(minElevationDeg float64) ([]StationCoverage, error) {
	if g == nil {
		return nil, ErrClosed
	}
	values, err := g.handle.StationCoverage(minElevationDeg)
	return orbitMap(values, func(value native.StationCoverage) StationCoverage { return StationCoverage(value) }), publicError(err)
}
