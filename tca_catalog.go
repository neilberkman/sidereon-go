package sidereon

import (
	"encoding/json"

	"sidereon.dev/go/v4/internal/native"
)

// TCACatalogEntry supplies one named TLE record and SGP4 operations mode for all-pairs catalog screening.
type TCACatalogEntry struct {
	// Name identifies the satellite in hits and satellite error diagnostics.
	Name string
	// Line1 is the first TLE line.
	Line1 string
	// Line2 is the second TLE line.
	Line2 string
	// OpsMode selects AFSPC or Improved SGP4 operations mode.
	OpsMode OpsMode
}

// TCACatalogScreeningOptions configures bracketing, working-memory tiling, and execution mode for ScreenTCACatalog.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type TCACatalogScreeningOptions struct {
	// Finder configures coarse step size and time refinement tolerance in seconds.
	Finder TCAFinderOptions
	// MaxGridMemoryBytes limits shared-grid prefilter working memory by time tiling.
	MaxGridMemoryBytes uint64
	// Parallel selects parallel pair screening when true or serial execution when false.
	Parallel bool
}

// TCACatalogHit holds one close approach between two catalog entries identified by their input indices and names.
type TCACatalogHit struct {
	// PrimaryIndex is the zero-based catalog index of the primary satellite.
	PrimaryIndex uint64
	// SecondaryIndex is the zero-based catalog index of the secondary satellite.
	SecondaryIndex uint64
	// PrimaryName is the primary satellite name from the catalog entry.
	PrimaryName string
	// SecondaryName is the secondary satellite name from the catalog entry.
	SecondaryName string
	// Candidate carries the refined TCA epoch, miss distance, and relative state.
	Candidate TCACandidate
}

// TCACatalogStageCounts reports lossless prefilter discard counts and tile statistics for a catalog screen.
type TCACatalogStageCounts struct {
	// PairsTotal is the total number of unordered satellite pairs considered.
	PairsTotal uint64
	// DiscardedRadial is the number of pairs ruled out by radial distance envelopes.
	DiscardedRadial uint64
	// DiscardedOrbitGeometry is the number of pairs ruled out by mutual-node orbit geometry.
	DiscardedOrbitGeometry uint64
	// DiscardedTimeWindow is the number of pairs ruled out by mutual-node time windows.
	DiscardedTimeWindow uint64
	// DiscardedGrid is the number of pairs ruled out by shared-grid position bounds.
	DiscardedGrid uint64
	// SearchedPairs is the number of pairs forwarded to fine TCA bracketing and refinement.
	SearchedPairs uint64
	// UnboundedSatellites is the number of satellites without analytical bounds that bypassed bounding filters.
	UnboundedSatellites uint64
	// TimeTiles is the number of time tiles used to stay within MaxGridMemoryBytes.
	TimeTiles uint64
}

// TCACatalogSatelliteError reports an invalid TLE or SGP4 initialization/decay failure for one catalog entry.
type TCACatalogSatelliteError struct {
	// Index is the zero-based catalog input index of the failed satellite.
	Index uint64 `json:"index"`
	// Name is the satellite name from the catalog input.
	Name string `json:"name"`
	// Kind is "tle" for TLE parse failures or "sgp4" for SGP4 propagation/decay failures.
	Kind string `json:"kind"`
	// Message is the human-readable failure description.
	Message string `json:"message"`
	// Error carries the structured SGP4 error payload when Kind is "sgp4".
	Error json.RawMessage `json:"error,omitempty"`
}

// TCACatalogScreeningReport owns the result of ScreenTCACatalog.
// Read methods may run concurrently. Close is idempotent. The handle must not
// be copied after first use.
type TCACatalogScreeningReport struct {
	_      noCopy
	native *native.TCACatalogScreeningReport
}

// DefaultTCACatalogScreeningOptions returns the engine default options for all-pairs TCA catalog screening.
func DefaultTCACatalogScreeningOptions() (TCACatalogScreeningOptions, error) {
	v, err := native.DefaultTCACatalogScreeningOptions()
	if err != nil {
		return TCACatalogScreeningOptions{}, publicError(err)
	}
	return TCACatalogScreeningOptions{
		Finder: TCAFinderOptions{
			CoarseStepSeconds:    v.Finder.CoarseStepSeconds,
			TimeToleranceSeconds: v.Finder.TimeToleranceSeconds,
		},
		MaxGridMemoryBytes: v.MaxGridMemoryBytes,
		Parallel:           v.Parallel,
	}, nil
}

// ScreenTCACatalog screens every unordered pair (i, j) with i < j in catalog over [start, end]
// for close approaches at or below missDistanceThresholdKm. Invalid TLE or SGP4 records are
// reported in the report's Errors without aborting the screen. Passing nil options uses engine defaults.
func ScreenTCACatalog(catalog []TCACatalogEntry, start, end JulianDate, missDistanceThresholdKm float64, options *TCACatalogScreeningOptions) (*TCACatalogScreeningReport, error) {
	entries := make([]native.TCACatalogEntry, len(catalog))
	for i, e := range catalog {
		entries[i] = native.TCACatalogEntry{
			Name:    e.Name,
			Line1:   e.Line1,
			Line2:   e.Line2,
			OpsMode: nativeOpsMode(e.OpsMode),
		}
	}
	handle, err := native.ScreenTCACatalog(entries, start.Whole, start.Fraction, end.Whole, end.Fraction, missDistanceThresholdKm, nativeTCACatalogOptions(options))
	if err != nil {
		return nil, publicError(err)
	}
	return &TCACatalogScreeningReport{native: handle}, nil
}

func nativeTCACatalogOptions(options *TCACatalogScreeningOptions) *native.TCACatalogScreeningOptions {
	return orbitOptional(tcaCatalogScreeningOptionsDefaults.completePointer(options), func(value TCACatalogScreeningOptions) native.TCACatalogScreeningOptions {
		return native.TCACatalogScreeningOptions{
			Finder:             native.TCAFinderOptions(value.Finder),
			MaxGridMemoryBytes: value.MaxGridMemoryBytes,
			Parallel:           value.Parallel,
		}
	})
}

// Close releases the native catalog screening report and is idempotent.
func (r *TCACatalogScreeningReport) Close() error {
	if r == nil || r.native == nil {
		return nil
	}
	return publicError(r.native.Close())
}

// Hits returns all close-approach hits in deterministic (PrimaryIndex, SecondaryIndex, TCA) order,
// populated with both primary and secondary satellite names.
func (r *TCACatalogScreeningReport) Hits() ([]TCACatalogHit, error) {
	if r == nil || r.native == nil {
		return nil, ErrClosed
	}
	raw, err := r.native.Hits()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]TCACatalogHit, len(raw))
	for i, hit := range raw {
		primaryName, err := r.native.HitName(i, false)
		if err != nil {
			return nil, publicError(err)
		}
		secondaryName, err := r.native.HitName(i, true)
		if err != nil {
			return nil, publicError(err)
		}
		out[i] = TCACatalogHit{
			PrimaryIndex:   hit.PrimaryIndex,
			SecondaryIndex: hit.SecondaryIndex,
			PrimaryName:    primaryName,
			SecondaryName:  secondaryName,
			Candidate:      publicTCACandidate(hit.Candidate),
		}
	}
	return out, nil
}

// HitName returns the primary (secondary false) or secondary (secondary true) satellite name for hitIndex.
func (r *TCACatalogScreeningReport) HitName(hitIndex int, secondary bool) (string, error) {
	if r == nil || r.native == nil {
		return "", ErrClosed
	}
	name, err := r.native.HitName(hitIndex, secondary)
	return name, publicError(err)
}

// ErrorsJSON returns the native JSON array of per-satellite screening errors ordered by input index.
func (r *TCACatalogScreeningReport) ErrorsJSON() ([]byte, error) {
	if r == nil || r.native == nil {
		return nil, ErrClosed
	}
	raw, err := r.native.ErrorsJSON()
	return raw, publicError(err)
}

// Errors returns the decoded per-satellite screening errors ordered by input index.
func (r *TCACatalogScreeningReport) Errors() ([]TCACatalogSatelliteError, error) {
	raw, err := r.ErrorsJSON()
	if err != nil {
		return nil, err
	}
	var out []TCACatalogSatelliteError
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// StageCounts returns the lossless prefilter discard counts and tile statistics for this screen.
func (r *TCACatalogScreeningReport) StageCounts() (TCACatalogStageCounts, error) {
	if r == nil || r.native == nil {
		return TCACatalogStageCounts{}, ErrClosed
	}
	v, err := r.native.StageCounts()
	return TCACatalogStageCounts{
		PairsTotal:             v.PairsTotal,
		DiscardedRadial:        v.DiscardedRadial,
		DiscardedOrbitGeometry: v.DiscardedOrbitGeometry,
		DiscardedTimeWindow:    v.DiscardedTimeWindow,
		DiscardedGrid:          v.DiscardedGrid,
		SearchedPairs:          v.SearchedPairs,
		UnboundedSatellites:    v.UnboundedSatellites,
		TimeTiles:              v.TimeTiles,
	}, publicError(err)
}
