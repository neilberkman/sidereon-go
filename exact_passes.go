package sidereon

import (
	"encoding/json"
	"time"

	"sidereon.dev/go/v4/internal/native"
)

// ExactSatellitePass holds one full-precision visibility pass over a ground
// station. Interior event instants (AOS, Culmination, LOS) are split-Julian-date
// Terrestrial Time ClockEpoch values, and window-clipped edges are exact UTC
// ClockEpoch values.
type ExactSatellitePass struct {
	// AOS is the full-precision acquisition-of-signal instant.
	AOS ClockEpoch
	// LOS is the full-precision loss-of-signal instant.
	LOS ClockEpoch
	// Culmination is the full-precision culmination instant.
	Culmination ClockEpoch
	// MaxElevationDeg is the peak elevation at culmination in degrees.
	MaxElevationDeg float64
}

// ExactPassOptions configures full-precision pass search and UT1 validity.
// Initialize with DefaultExactPassOptions before overriding fields.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type ExactPassOptions struct {
	// ElevationMaskDeg is the minimum elevation threshold in degrees.
	ElevationMaskDeg float64
	// StepSeconds is the coarse sampling step in seconds.
	StepSeconds float64
	// HasStepSeconds states StepSeconds when it is zero, which a search refuses.
	HasStepSeconds bool
	// TimeToleranceSeconds selects the search. Zero, the default, finds dips below
	// the mask between two maxima, and for satellites of at most six revolutions per
	// day at apogee also dips and short passes between two samples. It can miss those
	// of at most 0.5 s. A positive value scans and refines the crossings to this
	// tolerance. It can miss dips and short passes of any length between two of its
	// samples; a smaller StepSeconds finds them.
	TimeToleranceSeconds float64
	// PermissiveUT1 selects permissive UT1 fallback when true, or strict table coverage when false.
	PermissiveUT1 bool
}

// LookAngleOptions configures UT1 validity for full-precision instant look-angle queries.
// Initialize with DefaultLookAngleOptions before overriding fields.
type LookAngleOptions struct {
	// PermissiveUT1 selects permissive UT1 fallback when true, or strict table coverage when false.
	PermissiveUT1 bool
}

// FleetExactPass associates a full-precision pass with its fleet-order satellite index.
type FleetExactPass struct {
	// SatelliteIndex is the zero-based index of the satellite in the fleet input.
	SatelliteIndex int
	// Pass holds the full-precision visibility pass.
	Pass ExactSatellitePass
}

// ExactPassList owns full-precision pass rows for a single TLE and must not be
// copied after first use. Read methods may run concurrently with one another
// and with Close. Close is idempotent; methods called after Close return ErrClosed.
type ExactPassList struct {
	_      noCopy
	handle *native.ExactPassList
}

// TLEBatchExactPasses owns batched full-precision pass results across a fleet
// of TLE pairs and must not be copied after first use.
type TLEBatchExactPasses struct {
	_      noCopy
	handle *native.TLEBatchExactPasses
}

// ConstellationExactPasses owns flattened full-precision pass results across a
// SatelliteConstellation and must not be copied after first use.
type ConstellationExactPasses struct {
	_      noCopy
	handle *native.ConstellationExactPasses
}

// TropoMappingModel selects the troposphere mapping function used at an RTKLIB epoch.
type TropoMappingModel uint32

const (
	// TropoMappingModelNiell selects Niell (1996) mapping functions (NMF).
	TropoMappingModelNiell TropoMappingModel = TropoMappingModel(native.TropoMappingModelNiellValue)
	// TropoMappingModelVMF1 selects Vienna Mapping Function 1 (VMF1, site-wise
	// form; Böhm, Werl, and Schuh 2006; IERS Conventions (2010)).
	TropoMappingModelVMF1 TropoMappingModel = TropoMappingModel(native.TropoMappingModelVMF1Value)
)

// TropoMappingOptions configures troposphere mapping at an RTKLIB epoch.
// VMF1Ah and VMF1Aw are read only when Model is TropoMappingModelVMF1.
type TropoMappingOptions struct {
	// Model selects Niell or VMF1 mapping.
	Model TropoMappingModel
	// VMF1Ah is the site-wise VMF1 hydrostatic a coefficient.
	VMF1Ah float64
	// VMF1Aw is the site-wise VMF1 wet a coefficient.
	VMF1Aw float64
}

func publicExactPass(value native.ExactSatellitePass) ExactSatellitePass {
	return ExactSatellitePass{
		AOS:             publicClockEpoch(value.AOS),
		LOS:             publicClockEpoch(value.LOS),
		Culmination:     publicClockEpoch(value.Culmination),
		MaxElevationDeg: value.MaxElevationDeg,
	}
}

func nativeExactPassOptions(options *ExactPassOptions) *native.ExactPassOptions {
	options = exactPassOptionsDefaults.completePointer(options)
	if options == nil {
		return nil
	}
	return &native.ExactPassOptions{
		ElevationMaskDeg:     options.ElevationMaskDeg,
		StepSeconds:          options.StepSeconds,
		TimeToleranceSeconds: options.TimeToleranceSeconds,
		PermissiveUT1:        options.PermissiveUT1,
	}
}

func nativeLookAngleOptions(options *LookAngleOptions) *native.LookAngleOptions {
	if options == nil {
		return nil
	}
	return &native.LookAngleOptions{PermissiveUT1: options.PermissiveUT1}
}

func nativeClockEpochs(instants []ClockEpoch) []native.NativeClockEpoch {
	out := make([]native.NativeClockEpoch, len(instants))
	for i, inst := range instants {
		out[i] = nativeClockEpoch(inst)
	}
	return out
}

// DefaultExactPassOptions returns the engine default full-precision pass-finder
// options (strict UT1 validity).
func DefaultExactPassOptions() (ExactPassOptions, error) {
	v, err := native.DefaultExactPassOptions()
	return ExactPassOptions{
		ElevationMaskDeg:     v.ElevationMaskDeg,
		StepSeconds:          v.StepSeconds,
		HasStepSeconds:       true,
		TimeToleranceSeconds: v.TimeToleranceSeconds,
		PermissiveUT1:        v.PermissiveUT1,
	}, publicError(err)
}

// DefaultLookAngleOptions returns the engine default look-angle validity options
// (strict UT1 validity).
func DefaultLookAngleOptions() (LookAngleOptions, error) {
	v, err := native.DefaultLookAngleOptions()
	return LookAngleOptions{PermissiveUT1: v.PermissiveUT1}, publicError(err)
}

// FindExactPasses returns a full-precision pass list for the half-open UTC
// interval [start, end) under strict UT1 validity. An end before start returns
// StatusInvalidArgument; equal ends hold no pass. Elements that SGP4 refuses, and
// a satellite without an SGP4 state anywhere in the interval, are errors too.
// A search of more than 1e8 sampling steps returns StatusInvalidArgument, for
// instance because of a very long interval or a very small StepSeconds.
func (t *TLE) FindExactPasses(station PassStation, start, end time.Time, options *PassFinderOptions) (*ExactPassList, error) {
	options = passFinderOptionsDefaults.completePointer(options)
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	var nativeOptions *native.PassFinderOptions
	if options != nil {
		nativeOptions = &native.PassFinderOptions{
			ElevationMaskDeg:     options.ElevationMaskDeg,
			StepSeconds:          options.StepSeconds,
			TimeToleranceSeconds: options.TimeToleranceSeconds,
		}
	}
	value, err := t.handle.FindExactPasses(nativePassStation(station), start, end, nativeOptions)
	if err != nil {
		return nil, publicError(err)
	}
	return &ExactPassList{handle: value}, nil
}

// FindExactPassesValues is the value convenience form of FindExactPasses. It
// closes the temporary native result after copying it.
func (t *TLE) FindExactPassesValues(station PassStation, start, end time.Time, options *PassFinderOptions) ([]ExactSatellitePass, error) {
	passes, err := t.FindExactPasses(station, start, end, options)
	if err != nil {
		return nil, err
	}
	values, valueErr := passes.Values()
	closeErr := passes.Close()
	return values, joinPublicErrors(valueErr, closeErr)
}

// FindExactPassesWithValidity returns a full-precision pass list for [start, end)
// under an explicit UT1 validity mode. The interval, the elements and the number
// of sampling steps are checked as in FindExactPasses.
func (t *TLE) FindExactPassesWithValidity(station PassStation, start, end time.Time, options *ExactPassOptions) (*ExactPassList, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	value, err := t.handle.FindExactPassesWithValidity(nativePassStation(station), start, end, nativeExactPassOptions(options))
	if err != nil {
		return nil, publicError(err)
	}
	return &ExactPassList{handle: value}, nil
}

// Close releases the exact pass list and is idempotent.
func (p *ExactPassList) Close() error {
	if p == nil || p.handle == nil {
		return nil
	}
	return publicError(p.handle.Close())
}

// Count returns the number of passes in the exact pass list.
func (p *ExactPassList) Count() (int, error) {
	if p == nil || p.handle == nil {
		return 0, ErrClosed
	}
	v, err := p.handle.Count()
	return v, publicError(err)
}

// Values copies the full-precision pass rows into detached Go memory.
func (p *ExactPassList) Values() ([]ExactSatellitePass, error) {
	if p == nil || p.handle == nil {
		return nil, ErrClosed
	}
	raw, err := p.handle.Values()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]ExactSatellitePass, len(raw))
	for i, item := range raw {
		out[i] = publicExactPass(item)
	}
	return out, nil
}

// ToUTCPasses converts every pass in the list to its microsecond UTC
// SatellitePass representation through the engine.
func (p *ExactPassList) ToUTCPasses() ([]SatellitePass, error) {
	if p == nil || p.handle == nil {
		return nil, ErrClosed
	}
	raw, err := p.handle.ToUTCPasses()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]SatellitePass, len(raw))
	for i, item := range raw {
		out[i] = publicPass(item)
	}
	return out, nil
}

// UT1Degraded reports any UT1 table degradation recorded when the pass list
// was computed.
func (p *ExactPassList) UT1Degraded() (UT1DegradeReason, error) {
	if p == nil || p.handle == nil {
		return UT1NotDegraded, ErrClosed
	}
	v, err := p.handle.UT1Degraded()
	return UT1DegradeReason(v), publicError(err)
}

// BatchTLEFindExactPasses finds full-precision passes over [start, end) for a
// fleet of TLE pairs. Passing nil options selects strict UT1 defaults.
// The call returns StatusInvalidArgument if end lies before start, or if the
// search for one of the satellites takes more than 1e8 sampling steps. Equal
// ends hold no pass. The interval is checked without satellites too.
//
// A satellite whose lines hold no valid TLE, whose elements SGP4 refuses, or that
// has no SGP4 state anywhere in the interval does not stop the others. An empty
// line, one longer than 128 bytes and one that is not UTF-8 are no valid TLE
// either. PassCount, Values, ToUTCPasses and UT1Degraded return an error for the
// satellite, and ErrorDetail gives the reason. Only a line with a NUL byte ends the
// call: it cannot be passed to the C library.
func BatchTLEFindExactPasses(pairs []TLEPair, station PassStation, start, end time.Time, mode OpsMode, parallel bool, options *ExactPassOptions) (*TLEBatchExactPasses, error) {
	value, err := native.BatchTLEFindExactPasses(
		nativeTLEPairs(append([]TLEPair(nil), pairs...)),
		nativePassStation(station),
		start, end,
		nativeOpsMode(mode), parallel,
		nativeExactPassOptions(options),
	)
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errNilNativeHandle
	}
	return &TLEBatchExactPasses{handle: value}, nil
}

// Close releases the batched exact pass handle and is idempotent.
func (b *TLEBatchExactPasses) Close() error {
	if b == nil || b.handle == nil {
		return nil
	}
	return publicError(b.handle.Close())
}

// SatelliteCount returns the number of satellites in the batch result.
func (b *TLEBatchExactPasses) SatelliteCount() (int, error) {
	if b == nil || b.handle == nil {
		return 0, ErrClosed
	}
	v, err := b.handle.SatelliteCount()
	return v, publicError(err)
}

// PassCount returns the number of exact passes for satelliteIndex.
func (b *TLEBatchExactPasses) PassCount(satelliteIndex int) (int, error) {
	if b == nil || b.handle == nil {
		return 0, ErrClosed
	}
	v, err := b.handle.PassCount(satelliteIndex)
	return v, publicError(err)
}

// Values returns detached full-precision passes for satelliteIndex.
func (b *TLEBatchExactPasses) Values(satelliteIndex int) ([]ExactSatellitePass, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	raw, err := b.handle.Values(satelliteIndex)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]ExactSatellitePass, len(raw))
	for i, item := range raw {
		out[i] = publicExactPass(item)
	}
	return out, nil
}

// ToUTCPasses converts the exact passes for satelliteIndex into microsecond
// UTC SatellitePass rows.
func (b *TLEBatchExactPasses) ToUTCPasses(satelliteIndex int) ([]SatellitePass, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	raw, err := b.handle.ToUTCPasses(satelliteIndex)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]SatellitePass, len(raw))
	for i, item := range raw {
		out[i] = publicPass(item)
	}
	return out, nil
}

// UT1Degraded reports any UT1 degradation recorded for satelliteIndex.
func (b *TLEBatchExactPasses) UT1Degraded(satelliteIndex int) (UT1DegradeReason, error) {
	if b == nil || b.handle == nil {
		return UT1NotDegraded, ErrClosed
	}
	v, err := b.handle.UT1Degraded(satelliteIndex)
	return UT1DegradeReason(v), publicError(err)
}

// ErrorPayload copies the reason why satelliteIndex has no result, as JSON. A
// satellite with a result returns StatusInvalidArgument.
func (b *TLEBatchExactPasses) ErrorPayload(satelliteIndex int) ([]byte, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	v, err := b.handle.ErrorPayload(satelliteIndex)
	return v, publicError(err)
}

// ErrorDetail decodes the payload of ErrorPayload and keeps its JSON.
func (b *TLEBatchExactPasses) ErrorDetail(satelliteIndex int) (ConstellationPassErrorDetail, error) {
	payload, err := b.ErrorPayload(satelliteIndex)
	if err != nil {
		return ConstellationPassErrorDetail{}, err
	}
	return decodePassErrorDetail(payload)
}

func decodePassErrorDetail(payload []byte) (ConstellationPassErrorDetail, error) {
	var value ConstellationPassErrorDetail
	if err := json.Unmarshal(payload, &value); err != nil {
		return ConstellationPassErrorDetail{}, err
	}
	value.Raw = append(json.RawMessage(nil), payload...)
	return value, nil
}

// ExactPasses finds full-precision passes over [start, end) for every satellite
// in the constellation, flattened in fleet order. Passing nil options selects
// strict UT1 defaults. An end before start returns StatusInvalidArgument; equal
// ends hold no pass.
//
// The search of a satellite fails when it has no SGP4 state anywhere in the
// interval, for instance because it has decayed, or when it takes more than 1e8
// sampling steps. The others keep their results. Values gives no row and no
// error for a failed satellite; ErrorDetail gives the reason.
func (s *SatelliteConstellation) ExactPasses(station PassStation, start, end time.Time, options *ExactPassOptions) (*ConstellationExactPasses, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	startUS, err := satelliteUnixMicroseconds(start)
	if err != nil {
		return nil, err
	}
	endUS, err := satelliteUnixMicroseconds(end)
	if err != nil {
		return nil, err
	}
	v, err := s.handle.ExactPasses(nativePassStation(station), startUS, endUS, nativeExactPassOptions(options))
	if err != nil {
		return nil, publicError(err)
	}
	return &ConstellationExactPasses{handle: v}, nil
}

// Close releases the constellation exact pass handle and is idempotent.
func (p *ConstellationExactPasses) Close() error {
	if p == nil || p.handle == nil {
		return nil
	}
	return publicError(p.handle.Close())
}

// Count returns the total number of flattened exact passes across the fleet.
func (p *ConstellationExactPasses) Count() (int, error) {
	if p == nil || p.handle == nil {
		return 0, ErrClosed
	}
	v, err := p.handle.Count()
	return v, publicError(err)
}

// Values copies flattened fleet exact-pass rows into detached Go memory.
func (p *ConstellationExactPasses) Values() ([]FleetExactPass, error) {
	if p == nil || p.handle == nil {
		return nil, ErrClosed
	}
	raw, err := p.handle.Values()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]FleetExactPass, len(raw))
	for i, item := range raw {
		out[i] = FleetExactPass{
			SatelliteIndex: item.SatelliteIndex,
			Pass:           publicExactPass(item.Pass),
		}
	}
	return out, nil
}

// ToUTCPasses converts every flattened exact pass into its microsecond UTC
// FleetPass representation.
func (p *ConstellationExactPasses) ToUTCPasses() ([]FleetPass, error) {
	if p == nil || p.handle == nil {
		return nil, ErrClosed
	}
	raw, err := p.handle.ToUTCPasses()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]FleetPass, len(raw))
	for i, item := range raw {
		out[i] = FleetPass{
			SatelliteIndex: item.SatelliteIndex,
			Pass:           publicPass(item.Pass),
		}
	}
	return out, nil
}

// UT1Degraded reports any UT1 degradation recorded for satelliteIndex.
func (p *ConstellationExactPasses) UT1Degraded(satelliteIndex int) (UT1DegradeReason, error) {
	if p == nil || p.handle == nil {
		return UT1NotDegraded, ErrClosed
	}
	v, err := p.handle.UT1Degraded(satelliteIndex)
	return UT1DegradeReason(v), publicError(err)
}

// ErrorPayload copies the complete typed pass-search diagnostic for a failed
// satellite exact-pass scan.
func (p *ConstellationExactPasses) ErrorPayload(satelliteIndex int) ([]byte, error) {
	if p == nil || p.handle == nil {
		return nil, ErrClosed
	}
	v, err := p.handle.ErrorPayload(satelliteIndex)
	return v, publicError(err)
}

// ErrorDetail decodes a failed satellite exact-pass scan diagnostic while
// retaining its raw JSON payload.
func (p *ConstellationExactPasses) ErrorDetail(satelliteIndex int) (ConstellationPassErrorDetail, error) {
	payload, err := p.ErrorPayload(satelliteIndex)
	if err != nil {
		return ConstellationPassErrorDetail{}, err
	}
	return decodePassErrorDetail(payload)
}

// LookAnglesAtInstants computes flattened topocentric look-angle arcs over a
// shared grid of full-precision ClockEpoch instants for all satellites in the
// constellation. Passing nil options selects strict UT1 validity.
func (s *SatelliteConstellation) LookAnglesAtInstants(station PassStation, instants []ClockEpoch, parallel bool, options *LookAngleOptions) (*ConstellationLookAngleArcs, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	v, err := s.handle.LookAnglesAtInstants(nativePassStation(station), nativeClockEpochs(instants), parallel, nativeLookAngleOptions(options))
	if err != nil {
		return nil, publicError(err)
	}
	return &ConstellationLookAngleArcs{handle: v}, nil
}

// UT1Degraded reports any UT1 degradation recorded for satelliteIndex in a
// constellation look-angle result.
func (a *ConstellationLookAngleArcs) UT1Degraded(satelliteIndex int) (UT1DegradeReason, error) {
	if a == nil || a.handle == nil {
		return UT1NotDegraded, ErrClosed
	}
	v, err := a.handle.UT1Degraded(satelliteIndex)
	return UT1DegradeReason(v), publicError(err)
}

// LookAngleAtInstant computes a single topocentric look angle at one
// full-precision ClockEpoch instant under strict UT1 validity.
func (t *TLE) LookAngleAtInstant(station PassStation, instant ClockEpoch) (Topocentric, error) {
	if t == nil || t.handle == nil {
		return Topocentric{}, ErrClosed
	}
	v, err := t.handle.LookAngleAtInstant(nativePassStation(station), nativeClockEpoch(instant))
	return Topocentric{AzimuthDeg: v.AzimuthDeg, ElevationDeg: v.ElevationDeg, RangeKm: v.RangeKm}, publicError(err)
}

// LookAngleAtInstantWithValidity computes a single topocentric look angle at
// one full-precision ClockEpoch instant under an explicit UT1 validity mode.
func (t *TLE) LookAngleAtInstantWithValidity(station PassStation, instant ClockEpoch, options *LookAngleOptions) (Topocentric, UT1DegradeReason, error) {
	if t == nil || t.handle == nil {
		return Topocentric{}, UT1NotDegraded, ErrClosed
	}
	v, deg, err := t.handle.LookAngleAtInstantWithValidity(nativePassStation(station), nativeClockEpoch(instant), nativeLookAngleOptions(options))
	return Topocentric{AzimuthDeg: v.AzimuthDeg, ElevationDeg: v.ElevationDeg, RangeKm: v.RangeKm}, UT1DegradeReason(deg), publicError(err)
}

// LookAnglesAtInstants computes topocentric look angles over a slice of
// full-precision ClockEpoch instants under strict UT1 validity.
func (t *TLE) LookAnglesAtInstants(station PassStation, instants []ClockEpoch) (*LookAngles, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	v, err := t.handle.LookAnglesAtInstants(nativePassStation(station), nativeClockEpochs(instants))
	if err != nil {
		return nil, publicError(err)
	}
	return &LookAngles{handle: v}, nil
}

// LookAnglesAtInstantsWithValidity computes topocentric look angles over a
// slice of full-precision ClockEpoch instants under an explicit UT1 validity mode.
func (t *TLE) LookAnglesAtInstantsWithValidity(station PassStation, instants []ClockEpoch, options *LookAngleOptions) (*LookAngles, UT1DegradeReason, error) {
	if t == nil || t.handle == nil {
		return nil, UT1NotDegraded, ErrClosed
	}
	v, deg, err := t.handle.LookAnglesAtInstantsWithValidity(nativePassStation(station), nativeClockEpochs(instants), nativeLookAngleOptions(options))
	if err != nil {
		return nil, UT1NotDegraded, publicError(err)
	}
	return &LookAngles{handle: v}, UT1DegradeReason(deg), nil
}

// BatchTLELookAnglesAtInstants computes satellite-major topocentric look angles
// for a fleet of TLE pairs over a shared grid of full-precision ClockEpoch
// instants under strict UT1 validity.
func BatchTLELookAnglesAtInstants(pairs []TLEPair, station PassStation, instants []ClockEpoch, mode OpsMode, parallel bool) (*TLEBatchLookAngles, error) {
	v, err := native.BatchTLELookAnglesAtInstants(
		nativeTLEPairs(append([]TLEPair(nil), pairs...)),
		nativePassStation(station),
		nativeClockEpochs(instants),
		nativeOpsMode(mode), parallel,
	)
	if err != nil {
		return nil, publicError(err)
	}
	if v == nil {
		return nil, errNilNativeHandle
	}
	return &TLEBatchLookAngles{handle: v}, nil
}

// BatchTLELookAnglesAtInstantsWithValidity computes satellite-major topocentric
// look angles for a fleet of TLE pairs over full-precision ClockEpoch instants
// under an explicit UT1 validity mode.
func BatchTLELookAnglesAtInstantsWithValidity(pairs []TLEPair, station PassStation, instants []ClockEpoch, mode OpsMode, parallel bool, options *LookAngleOptions) (*TLEBatchLookAngles, UT1DegradeReason, error) {
	v, deg, err := native.BatchTLELookAnglesAtInstantsWithValidity(
		nativeTLEPairs(append([]TLEPair(nil), pairs...)),
		nativePassStation(station),
		nativeClockEpochs(instants),
		nativeOpsMode(mode), parallel,
		nativeLookAngleOptions(options),
	)
	if err != nil {
		return nil, UT1NotDegraded, publicError(err)
	}
	if v == nil {
		return nil, UT1NotDegraded, errNilNativeHandle
	}
	return &TLEBatchLookAngles{handle: v}, UT1DegradeReason(deg), nil
}

// PassInstantToUTCEpoch converts a full-precision pass event ClockEpoch into a
// UTC RTKLIBEpoch, preserving its binary64 second fraction without nanosecond
// truncation.
func PassInstantToUTCEpoch(instant ClockEpoch) (RTKLIBEpoch, error) {
	v, err := native.PassInstantToUTCEpoch(nativeClockEpoch(instant))
	return RTKLIBEpoch(v), publicError(err)
}

// DefaultTropoMappingOptions returns the engine default troposphere mapping
// options (Niell mapping).
func DefaultTropoMappingOptions() (TropoMappingOptions, error) {
	v, err := native.DefaultTropoMappingOptions()
	return TropoMappingOptions{
		Model:  TropoMappingModel(v.Model),
		VMF1Ah: v.VMF1Ah,
		VMF1Aw: v.VMF1Aw,
	}, publicError(err)
}

func nativeTropoMappingOptions(options *TropoMappingOptions) *native.TropoMappingOptions {
	if options == nil {
		return nil
	}
	return &native.TropoMappingOptions{
		Model:  uint32(options.Model),
		VMF1Ah: options.VMF1Ah,
		VMF1Aw: options.VMF1Aw,
	}
}

// TropoMappingFactorsAtRTKLIBEpoch returns hydrostatic and wet troposphere
// mapping factors at a UTC RTKLIBEpoch. Passing nil options selects Niell mapping.
func TropoMappingFactorsAtRTKLIBEpoch(elevationRad float64, receiver Geodetic, epoch RTKLIBEpoch, options *TropoMappingOptions) (MappingFactors, error) {
	if err := checkModes(anyUse, options); err != nil {
		return MappingFactors{}, err
	}
	v, err := native.TropoMappingFactorsAtRTKLIBEpoch(
		elevationRad,
		native.Geodetic{LatitudeRad: receiver.LatitudeRad, LongitudeRad: receiver.LongitudeRad, HeightM: receiver.HeightM},
		native.RTKLIBEpoch(epoch),
		nativeTropoMappingOptions(options),
	)
	return MappingFactors{Dry: v.Dry, Wet: v.Wet}, publicError(err)
}

// TropoMappingFactorsCheckedAtRTKLIBEpoch returns hydrostatic and wet
// troposphere mapping factors at a UTC RTKLIBEpoch together with typed
// low-elevation error details. Passing nil options selects Niell mapping.
func TropoMappingFactorsCheckedAtRTKLIBEpoch(elevationRad float64, receiver Geodetic, epoch RTKLIBEpoch, options *TropoMappingOptions) (MappingFactors, TropoMappingError, error) {
	if err := checkModes(anyUse, options); err != nil {
		return MappingFactors{}, TropoMappingError{}, err
	}
	v, detail, err := native.TropoMappingFactorsCheckedAtRTKLIBEpoch(
		elevationRad,
		native.Geodetic{LatitudeRad: receiver.LatitudeRad, LongitudeRad: receiver.LongitudeRad, HeightM: receiver.HeightM},
		native.RTKLIBEpoch(epoch),
		nativeTropoMappingOptions(options),
	)
	return MappingFactors{Dry: v.Dry, Wet: v.Wet}, TropoMappingError{
		Kind:            TropoMappingErrorKind(detail.Kind),
		ElevationRad:    detail.ElevationRad,
		MinElevationRad: detail.MinElevationRad,
	}, publicError(err)
}

// TropoSlantDelayAtRTKLIBEpoch returns the total Saastamoinen/Niell slant
// troposphere delay in meters at a UTC RTKLIBEpoch.
func TropoSlantDelayAtRTKLIBEpoch(elevationRad float64, receiver Geodetic, met Met, epoch RTKLIBEpoch) (float64, error) {
	met = metDefaults.complete(met)
	v, err := native.TropoSlantDelayAtRTKLIBEpoch(
		elevationRad,
		native.Geodetic{LatitudeRad: receiver.LatitudeRad, LongitudeRad: receiver.LongitudeRad, HeightM: receiver.HeightM},
		native.Met{PressureHPa: met.PressureHPa, TemperatureK: met.TemperatureK, RelativeHumidity: met.RelativeHumidity},
		native.RTKLIBEpoch(epoch),
	)
	return v, publicError(err)
}

// SlantDelayAtRTKLIBEpoch evaluates an IONEX slant delay in meters at a UTC
// RTKLIBEpoch under the engine default policy, preserving receiver ellipsoidal
// height and the binary64 second fraction.
func (i *IONEX) SlantDelayAtRTKLIBEpoch(receiver Geodetic, elevationRad, azimuthRad float64, epoch RTKLIBEpoch, frequencyHz float64) (float64, *IONEXEpochError, error) {
	if i == nil || i.handle == nil {
		return 0, nil, ErrClosed
	}
	delay, detail, err := i.handle.SlantDelayAtRTKLIBEpoch(
		native.Geodetic{LatitudeRad: receiver.LatitudeRad, LongitudeRad: receiver.LongitudeRad, HeightM: receiver.HeightM},
		elevationRad, azimuthRad,
		native.RTKLIBEpoch(epoch),
		frequencyHz,
	)
	return delay, publicIONEXEpochError(detail), publicError(err)
}

// SlantDelayWithPolicyAtRTKLIBEpoch evaluates an IONEX slant delay at a UTC
// RTKLIBEpoch with explicit coverage, missing-node, and mapping policies.
func (i *IONEX) SlantDelayWithPolicyAtRTKLIBEpoch(receiver Geodetic, elevationRad, azimuthRad float64, epoch RTKLIBEpoch, frequencyHz float64, policy IONEXSlantPolicy) (IONEXSlantDelayEvaluation, *IONEXSlantError, *IONEXEpochError, error) {
	if i == nil || i.handle == nil {
		return IONEXSlantDelayEvaluation{}, nil, nil, ErrClosed
	}
	eval, slantDetail, epochDetail, err := i.handle.SlantDelayWithPolicyAtRTKLIBEpoch(
		native.Geodetic{LatitudeRad: receiver.LatitudeRad, LongitudeRad: receiver.LongitudeRad, HeightM: receiver.HeightM},
		elevationRad, azimuthRad,
		native.RTKLIBEpoch(epoch),
		frequencyHz,
		nativeIONEXPolicy(policy),
	)
	return publicIONEXEvaluation(eval), publicIONEXSlantError(slantDetail), publicIONEXEpochError(epochDetail), publicError(err)
}
