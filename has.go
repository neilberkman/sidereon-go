package sidereon

import "sidereon.dev/go/v4/internal/native"

const (
	// HASOrbitRadialInvalid is the HAS orbit delta radial unavailable sentinel (-4096).
	HASOrbitRadialInvalid int16 = native.HASOrbitRadialInvalidValue
	// HASOrbitAlongCrossInvalid is the HAS orbit delta along-track and cross-track unavailable sentinel (-2048).
	HASOrbitAlongCrossInvalid int16 = native.HASOrbitAlongCrossInvalidValue
	// HASClockInvalid is the HAS clock delta data-unavailable sentinel (-4096).
	HASClockInvalid int16 = native.HASClockInvalidValue
	// HASClockDoNotUse is the HAS clock delta shall-not-be-used sentinel (+4095).
	HASClockDoNotUse int16 = native.HASClockDoNotUseValue
	// HASCodeBiasInvalid is the HAS code-bias unavailable sentinel (-1024).
	HASCodeBiasInvalid int16 = native.HASCodeBiasInvalidValue
	// HASPhaseBiasInvalid is the HAS phase-bias unavailable sentinel (-1024).
	HASPhaseBiasInvalid int16 = native.HASPhaseBiasInvalidValue
)

// HASPhaseBiasConversionKind reports the outcome of converting an HAS phase
// bias from cycles to meters.
type HASPhaseBiasConversionKind uint32

const (
	// HASPhaseBiasConversionAvailable indicates conversion succeeded with a known carrier frequency.
	HASPhaseBiasConversionAvailable HASPhaseBiasConversionKind = HASPhaseBiasConversionKind(native.HASPhaseBiasConversionAvailableValue)
	// HASPhaseBiasConversionTransmittedUnavailable indicates the phase bias was transmitted as unavailable.
	HASPhaseBiasConversionTransmittedUnavailable HASPhaseBiasConversionKind = HASPhaseBiasConversionKind(native.HASPhaseBiasConversionTransmittedUnavailableValue)
	// HASPhaseBiasConversionUnknownSignal indicates the carrier frequency is unknown for the satellite and signal.
	HASPhaseBiasConversionUnknownSignal HASPhaseBiasConversionKind = HASPhaseBiasConversionKind(native.HASPhaseBiasConversionUnknownSignalValue)
	// HASPhaseBiasConversionInvalidInput indicates non-finite or invalid numerical input.
	HASPhaseBiasConversionInvalidInput HASPhaseBiasConversionKind = HASPhaseBiasConversionKind(native.HASPhaseBiasConversionInvalidInputValue)
)

// HASIngestionActionReason reports the ingestion decision for one HAS bias
// record evaluated by SSRCorrectionStore.IngestHASMT1WithReport.
type HASIngestionActionReason uint32

const (
	// HASIngestionReasonAcceptedInitialRecord indicates an initial record was accepted into the store.
	HASIngestionReasonAcceptedInitialRecord HASIngestionActionReason = HASIngestionActionReason(native.HASIngestionReasonAcceptedInitialRecordValue)
	// HASIngestionReasonAcceptedNewerRecord indicates a newer record replaced an older entry.
	HASIngestionReasonAcceptedNewerRecord HASIngestionActionReason = HASIngestionActionReason(native.HASIngestionReasonAcceptedNewerRecordValue)
	// HASIngestionReasonAcceptedUsableOverUnavailable indicates a usable record replaced an equal-epoch unavailable entry.
	HASIngestionReasonAcceptedUsableOverUnavailable HASIngestionActionReason = HASIngestionActionReason(native.HASIngestionReasonAcceptedUsableOverUnavailableValue)
	// HASIngestionReasonAcceptedUpdatedRecord indicates an updated record was accepted at an equal epoch.
	HASIngestionReasonAcceptedUpdatedRecord HASIngestionActionReason = HASIngestionActionReason(native.HASIngestionReasonAcceptedUpdatedRecordValue)
	// HASIngestionReasonAcceptedFirstUnavailableWithMetadata indicates a first unavailable record was stored with metadata.
	HASIngestionReasonAcceptedFirstUnavailableWithMetadata HASIngestionActionReason = HASIngestionActionReason(native.HASIngestionReasonAcceptedFirstUnavailableWithMetadataValue)
	// HASIngestionReasonAcceptedUnavailableClearingOlderHAS indicates a newer unavailable record cleared an older HAS record.
	HASIngestionReasonAcceptedUnavailableClearingOlderHAS HASIngestionActionReason = HASIngestionActionReason(native.HASIngestionReasonAcceptedUnavailableClearingOlderHASValue)
	// HASIngestionReasonRetainedActiveRTCMOnHASUnavailable indicates an active RTCM record was retained when HAS sent unavailable.
	HASIngestionReasonRetainedActiveRTCMOnHASUnavailable HASIngestionActionReason = HASIngestionActionReason(native.HASIngestionReasonRetainedActiveRTCMOnHASUnavailableValue)
	// HASIngestionReasonRetainedEquivalentUnavailable indicates an equivalent equal-epoch unavailable record was retained.
	HASIngestionReasonRetainedEquivalentUnavailable HASIngestionActionReason = HASIngestionActionReason(native.HASIngestionReasonRetainedEquivalentUnavailableValue)
	// HASIngestionReasonRefusedOlderThanWatermark indicates a record older than the HAS watermark was refused.
	HASIngestionReasonRefusedOlderThanWatermark HASIngestionActionReason = HASIngestionActionReason(native.HASIngestionReasonRefusedOlderThanWatermarkValue)
	// HASIngestionReasonRefusedEqualEpochUnavailableUnderUsable indicates an equal-epoch unavailable record was refused under a usable record.
	HASIngestionReasonRefusedEqualEpochUnavailableUnderUsable HASIngestionActionReason = HASIngestionActionReason(native.HASIngestionReasonRefusedEqualEpochUnavailableUnderUsableValue)
	// HASIngestionReasonUnknown indicates a future engine ingestion reason.
	HASIngestionReasonUnknown HASIngestionActionReason = HASIngestionActionReason(native.HASIngestionReasonUnknownValue)
)

// HASActiveProvenanceStatus reports the resulting active entry status in an
// SSRCorrectionStore after evaluating an HAS bias record.
type HASActiveProvenanceStatus uint32

const (
	// HASActiveProvenanceActiveHASUsable indicates an active usable Galileo HAS entry.
	HASActiveProvenanceActiveHASUsable HASActiveProvenanceStatus = HASActiveProvenanceStatus(native.HASActiveProvenanceActiveHASUsableValue)
	// HASActiveProvenanceActiveHASUnavailable indicates an active unavailable Galileo HAS entry.
	HASActiveProvenanceActiveHASUnavailable HASActiveProvenanceStatus = HASActiveProvenanceStatus(native.HASActiveProvenanceActiveHASUnavailableValue)
	// HASActiveProvenanceActiveRTCMUsable indicates an active usable RTCM SSR entry.
	HASActiveProvenanceActiveRTCMUsable HASActiveProvenanceStatus = HASActiveProvenanceStatus(native.HASActiveProvenanceActiveRTCMUsableValue)
	// HASActiveProvenanceNoActiveEntry indicates no active entry is present.
	HASActiveProvenanceNoActiveEntry HASActiveProvenanceStatus = HASActiveProvenanceStatus(native.HASActiveProvenanceNoActiveEntryValue)
)

// HASMT1Header holds the 32-bit Galileo HAS MT1 message header fields.
type HASMT1Header struct {
	TOHS         uint16
	Mask         bool
	Orbit        bool
	ClockFullSet bool
	ClockSubset  bool
	CodeBias     bool
	PhaseBias    bool
	Reserved     uint8
	MaskID       uint8
	IODSetID     uint8
}

// HASGNSSMaskMeta describes one GNSS entry inside an HAS MT1 mask block.
type HASGNSSMaskMeta struct {
	System         GNSSSystem
	SatelliteCount int
	SignalCount    int
	HasCellMask    bool
	CellMaskCount  int
	NavMessage     uint8
}

// HASOrbitCorrection holds one satellite's HAS orbit correction record.
type HASOrbitCorrection struct {
	Satellite  string
	NavMessage uint8
	IODE       uint32
	HasRadialM bool
	RadialM    float64
	HasAlongM  bool
	AlongM     float64
	HasCrossM  bool
	CrossM     float64
}

// HASClockSystem holds one constellation's delta clock multiplier entry.
type HASClockSystem struct {
	System          GNSSSystem
	MultiplierIndex uint8
}

// HASClockCorrection holds one satellite's HAS clock correction record.
type HASClockCorrection struct {
	Satellite      string
	NavMessage     uint8
	HasCorrectionM bool
	CorrectionM    float64
	DoNotUse       bool
}

// HASCodeBias holds one satellite signal's HAS code-bias record.
type HASCodeBias struct {
	Satellite string
	SignalID  uint8
	HasBiasM  bool
	BiasM     float64
}

// HASPhaseBias holds one satellite signal's HAS phase-bias record.
type HASPhaseBias struct {
	Satellite              string
	SignalID               uint8
	HasBiasCycles          bool
	BiasCycles             float64
	DiscontinuityIndicator uint8
}

// HASPhaseBiasConversion holds the result of converting an HAS phase bias from
// cycles to meters.
type HASPhaseBiasConversion struct {
	Kind        HASPhaseBiasConversionKind
	BiasM       float64
	FrequencyHz float64
}

// HASCodeBiasIngestionRecord holds one diagnostic row for an ingested HAS code
// bias record.
type HASCodeBiasIngestionRecord struct {
	Satellite          string
	RawSignalID        uint8
	HasPhysicalSignal  bool
	PhysicalSignalCode string
	Source             SSRSource
	ProviderID         uint16
	SolutionID         uint8
	RefEpochJ2000S     float64
	HasNativeBiasM     bool
	NativeBiasM        float64
	Reason             HASIngestionActionReason
	ResultingStatus    HASActiveProvenanceStatus
}

// HASPhaseBiasIngestionRecord holds one diagnostic row for an ingested HAS
// phase bias record.
type HASPhaseBiasIngestionRecord struct {
	Satellite            string
	RawSignalID          uint8
	HasPhysicalSignal    bool
	PhysicalSignalCode   string
	Source               SSRSource
	ProviderID           uint16
	SolutionID           uint8
	RefEpochJ2000S       float64
	HasNativeCycles      bool
	NativeCycles         float64
	PDI                  uint8
	HasContinuityToken   bool
	ContinuityGeneration uint32
	Reason               HASIngestionActionReason
	ResultingStatus      HASActiveProvenanceStatus
}

// HASMT1Message owns a decoded or caller-built Galileo HAS MT1 payload. Call
// Close when finished.
type HASMT1Message struct {
	_      noCopy
	handle *native.HASMT1Message
}

// HASMT1Context owns an immutable validated HAS MT1 mask context yielded when
// decoding a message with an inline mask block. Call Close when finished.
type HASMT1Context struct {
	_      noCopy
	handle *native.HASMT1Context
}

// HASIngestionReport owns the detailed report returned by
// SSRCorrectionStore.IngestHASMT1WithReport. Call Close when finished.
type HASIngestionReport struct {
	_      noCopy
	handle *native.HASIngestionReport
}

// HASDCMMultiplier returns the delta clock multiplier for a 2-bit HAS DCM
// index.
func HASDCMMultiplier(value uint8) float64 {
	return native.HASDCMMultiplier(value)
}

// HASMT1ReferenceJ2000S resolves an HAS MT1 time-of-hour in seconds to J2000
// seconds using the GST reception epoch.
func HASMT1ReferenceJ2000S(receptionGST GNSSWeekTow, tohS uint16) (float64, error) {
	nWeek, err := nativeWeek(receptionGST)
	if err != nil {
		return 0, err
	}
	v, err := native.HASMT1ReferenceJ2000S(nWeek, tohS)
	return v, publicError(err)
}

// HASValidityIntervalS returns the HAS validity interval in seconds for a 4-bit
// validity-interval index, reporting ok=false for undefined indices.
func HASValidityIntervalS(index uint8) (float64, bool, error) {
	v, ok, err := native.HASValidityIntervalS(index)
	return v, ok, publicError(err)
}

// Conversion converts the HAS phase-bias record from cycles to meters and
// carrier frequency.
func (p HASPhaseBias) Conversion() (HASPhaseBiasConversion, error) {
	v, err := native.HASPhaseBiasConversionOf(native.HASPhaseBias(p))
	if err != nil {
		return HASPhaseBiasConversion{}, publicError(err)
	}
	return HASPhaseBiasConversion{
		Kind:        HASPhaseBiasConversionKind(v.Kind),
		BiasM:       v.BiasM,
		FrequencyHz: v.FrequencyHz,
	}, nil
}

// BiasM converts the HAS phase-bias record to meters when available.
func (p HASPhaseBias) BiasM() (float64, bool, error) {
	v, ok, err := native.HASPhaseBiasMOf(native.HASPhaseBias(p))
	return v, ok, publicError(err)
}

// NewHASMT1Message constructs an empty Galileo HAS MT1 message with header.
func NewHASMT1Message(header HASMT1Header) (*HASMT1Message, error) {
	handle, err := native.NewHASMT1Message(native.HASMT1Header(header))
	if err != nil {
		return nil, publicError(err)
	}
	return &HASMT1Message{handle: handle}, nil
}

// DecodeHASMT1Message decodes one recovered Galileo HAS MT1 payload
// statelessly.
func DecodeHASMT1Message(body []byte) (*HASMT1Message, error) {
	handle, err := native.DecodeHASMT1Message(body)
	if err != nil {
		return nil, publicError(err)
	}
	return &HASMT1Message{handle: handle}, nil
}

// DecodeHASMT1MessageWithContext decodes one recovered Galileo HAS MT1 payload
// using an optional prior HASMT1Context. When the payload carries an inline
// mask block, the returned context is non-nil and must be closed by the caller.
func DecodeHASMT1MessageWithContext(body []byte, context *HASMT1Context) (*HASMT1Message, *HASMT1Context, error) {
	var nCtx *native.HASMT1Context
	if context != nil {
		if context.handle == nil {
			return nil, nil, ErrClosed
		}
		nCtx = context.handle
	}
	msgHandle, ctxHandle, err := native.DecodeHASMT1MessageWithContext(body, nCtx)
	if err != nil {
		return nil, nil, publicError(err)
	}
	var yielded *HASMT1Context
	if ctxHandle != nil {
		yielded = &HASMT1Context{handle: ctxHandle}
	}
	return &HASMT1Message{handle: msgHandle}, yielded, nil
}

// Close releases the native HAS MT1 message handle. Repeated calls are safe.
func (m *HASMT1Message) Close() error {
	if m == nil || m.handle == nil {
		return nil
	}
	return publicError(m.handle.Close())
}

// Encode encodes the HAS MT1 message to bytes.
func (m *HASMT1Message) Encode() ([]byte, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	bytes, err := m.handle.Encode()
	return bytes, publicError(err)
}

// EncodeWithContext encodes the HAS MT1 message to bytes using an optional
// prior mask context.
func (m *HASMT1Message) EncodeWithContext(context *HASMT1Context) ([]byte, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var nCtx *native.HASMT1Context
	if context != nil {
		if context.handle == nil {
			return nil, ErrClosed
		}
		nCtx = context.handle
	}
	bytes, err := m.handle.EncodeWithContext(nCtx)
	return bytes, publicError(err)
}

// Header returns the 32-bit header of the HAS MT1 message.
func (m *HASMT1Message) Header() (HASMT1Header, error) {
	if m == nil || m.handle == nil {
		return HASMT1Header{}, ErrClosed
	}
	h, err := m.handle.Header()
	return HASMT1Header(h), publicError(err)
}

// SetMaskReserved sets or initializes the mask block reserved field.
func (m *HASMT1Message) SetMaskReserved(reserved uint8) error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	return publicError(m.handle.SetMaskReserved(reserved))
}

// AddGNSSMask appends one GNSS mask entry to the message mask block.
func (m *HASMT1Message) AddGNSSMask(system GNSSSystem, satellites, signals []uint8, hasCellMask bool, cellMask []bool, navMessage uint8) error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	return publicError(m.handle.AddGNSSMask(uint32(system), satellites, signals, hasCellMask, cellMask, navMessage))
}

// ClearMask removes the mask block from the message.
func (m *HASMT1Message) ClearMask() error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	return publicError(m.handle.ClearMask())
}

// MaskSummary reports mask block presence, reserved bits, and GNSS entry count.
func (m *HASMT1Message) MaskSummary() (hasMask bool, reserved uint8, systemCount int, err error) {
	if m == nil || m.handle == nil {
		return false, 0, 0, ErrClosed
	}
	hm, res, cnt, callErr := m.handle.MaskSummary()
	return hm, res, cnt, publicError(callErr)
}

// MaskSystemMeta returns metadata for GNSS mask entry index.
func (m *HASMT1Message) MaskSystemMeta(index int) (HASGNSSMaskMeta, error) {
	if m == nil || m.handle == nil {
		return HASGNSSMaskMeta{}, ErrClosed
	}
	meta, err := m.handle.MaskSystemMeta(index)
	if err != nil {
		return HASGNSSMaskMeta{}, publicError(err)
	}
	return HASGNSSMaskMeta{
		System:         GNSSSystem(meta.System),
		SatelliteCount: meta.SatelliteCount,
		SignalCount:    meta.SignalCount,
		HasCellMask:    meta.HasCellMask,
		CellMaskCount:  meta.CellMaskCount,
		NavMessage:     meta.NavMessage,
	}, nil
}

// MaskSystemSatellites returns the satellite PRN indices for GNSS mask entry
// index.
func (m *HASMT1Message) MaskSystemSatellites(index int) ([]uint8, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.MaskSystemSatellites(index)
	return rows, publicError(err)
}

// MaskSystemSignals returns the signal indices for GNSS mask entry index.
func (m *HASMT1Message) MaskSystemSignals(index int) ([]uint8, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.MaskSystemSignals(index)
	return rows, publicError(err)
}

// MaskSystemCellMask returns the optional row-major cell mask booleans for GNSS
// mask entry index.
func (m *HASMT1Message) MaskSystemCellMask(index int) ([]bool, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.MaskSystemCellMask(index)
	return rows, publicError(err)
}

// OrbitMeta reports orbit block presence, validity interval index, and record
// count.
func (m *HASMT1Message) OrbitMeta() (hasOrbit bool, validityInterval uint8, recordCount int, err error) {
	if m == nil || m.handle == nil {
		return false, 0, 0, ErrClosed
	}
	ho, vi, cnt, callErr := m.handle.OrbitMeta()
	return ho, vi, cnt, publicError(callErr)
}

// OrbitRecords returns the orbit correction records in the message.
func (m *HASMT1Message) OrbitRecords() ([]HASOrbitCorrection, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.OrbitRecords()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]HASOrbitCorrection, len(rows))
	for i, row := range rows {
		out[i] = HASOrbitCorrection(row)
	}
	return out, nil
}

// SetOrbit sets the orbit correction block on the message.
func (m *HASMT1Message) SetOrbit(validityInterval uint8, records []HASOrbitCorrection) error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	nRecs := make([]native.HASOrbitCorrection, len(records))
	for i, r := range records {
		nRecs[i] = native.HASOrbitCorrection(stated(r))
	}
	return publicError(m.handle.SetOrbit(validityInterval, nRecs))
}

// ClockMeta reports clock full-set (isSubset=false) or subset (isSubset=true)
// block metadata.
func (m *HASMT1Message) ClockMeta(isSubset bool) (hasBlock bool, validityInterval uint8, systemCount, recordCount int, err error) {
	if m == nil || m.handle == nil {
		return false, 0, 0, 0, ErrClosed
	}
	hb, vi, sc, rc, callErr := m.handle.ClockMeta(isSubset)
	return hb, vi, sc, rc, publicError(callErr)
}

// ClockSystems returns the per-constellation clock multipliers from the
// full-set or subset clock block.
func (m *HASMT1Message) ClockSystems(isSubset bool) ([]HASClockSystem, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.ClockSystems(isSubset)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]HASClockSystem, len(rows))
	for i, row := range rows {
		out[i] = HASClockSystem{System: GNSSSystem(row.System), MultiplierIndex: row.MultiplierIndex}
	}
	return out, nil
}

// ClockRecords returns the satellite clock correction records from the full-set
// or subset clock block.
func (m *HASMT1Message) ClockRecords(isSubset bool) ([]HASClockCorrection, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.ClockRecords(isSubset)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]HASClockCorrection, len(rows))
	for i, row := range rows {
		out[i] = HASClockCorrection(row)
	}
	return out, nil
}

// SetClockBlock sets the full-set (isSubset=false) or subset (isSubset=true)
// clock correction block on the message.
func (m *HASMT1Message) SetClockBlock(isSubset bool, validityInterval uint8, systems []HASClockSystem, records []HASClockCorrection) error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	nSys := make([]native.HASClockSystem, len(systems))
	for i, s := range systems {
		nSys[i] = native.HASClockSystem{System: uint32(s.System), MultiplierIndex: s.MultiplierIndex}
	}
	nRecs := make([]native.HASClockCorrection, len(records))
	for i, r := range records {
		nRecs[i] = native.HASClockCorrection(stated(r))
	}
	return publicError(m.handle.SetClockBlock(isSubset, validityInterval, nSys, nRecs))
}

// CodeBiasMeta reports code-bias block presence, validity interval index, and
// record count.
func (m *HASMT1Message) CodeBiasMeta() (hasBlock bool, validityInterval uint8, recordCount int, err error) {
	if m == nil || m.handle == nil {
		return false, 0, 0, ErrClosed
	}
	hb, vi, cnt, callErr := m.handle.CodeBiasMeta()
	return hb, vi, cnt, publicError(callErr)
}

// CodeBiasRecords returns the code-bias records in the message.
func (m *HASMT1Message) CodeBiasRecords() ([]HASCodeBias, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.CodeBiasRecords()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]HASCodeBias, len(rows))
	for i, row := range rows {
		out[i] = HASCodeBias(row)
	}
	return out, nil
}

// SetCodeBias sets the code-bias block on the message.
func (m *HASMT1Message) SetCodeBias(validityInterval uint8, records []HASCodeBias) error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	nRecs := make([]native.HASCodeBias, len(records))
	for i, r := range records {
		nRecs[i] = native.HASCodeBias(stated(r))
	}
	return publicError(m.handle.SetCodeBias(validityInterval, nRecs))
}

// PhaseBiasMeta reports phase-bias block presence, validity interval index, and
// record count.
func (m *HASMT1Message) PhaseBiasMeta() (hasBlock bool, validityInterval uint8, recordCount int, err error) {
	if m == nil || m.handle == nil {
		return false, 0, 0, ErrClosed
	}
	hb, vi, cnt, callErr := m.handle.PhaseBiasMeta()
	return hb, vi, cnt, publicError(callErr)
}

// PhaseBiasRecords returns the phase-bias records in the message.
func (m *HASMT1Message) PhaseBiasRecords() ([]HASPhaseBias, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.PhaseBiasRecords()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]HASPhaseBias, len(rows))
	for i, row := range rows {
		out[i] = HASPhaseBias(row)
	}
	return out, nil
}

// SetPhaseBias sets the phase-bias block on the message.
func (m *HASMT1Message) SetPhaseBias(validityInterval uint8, records []HASPhaseBias) error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	nRecs := make([]native.HASPhaseBias, len(records))
	for i, r := range records {
		nRecs[i] = native.HASPhaseBias(stated(r))
	}
	return publicError(m.handle.SetPhaseBias(validityInterval, nRecs))
}

// PaddingBits returns the trailing padding bits of the message.
func (m *HASMT1Message) PaddingBits() ([]bool, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	bits, err := m.handle.PaddingBits()
	return bits, publicError(err)
}

// SetPaddingBits sets the trailing padding bits of the message.
func (m *HASMT1Message) SetPaddingBits(bits []bool) error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	return publicError(m.handle.SetPaddingBits(bits))
}

// Close releases the native HAS MT1 context handle. Repeated calls are safe.
func (c *HASMT1Context) Close() error {
	if c == nil || c.handle == nil {
		return nil
	}
	return publicError(c.handle.Close())
}

// IDs returns the mask ID and IOD set ID of the validated HAS MT1 context.
func (c *HASMT1Context) IDs() (maskID, iodSetID uint8, err error) {
	if c == nil || c.handle == nil {
		return 0, 0, ErrClosed
	}
	mid, iod, callErr := c.handle.IDs()
	return mid, iod, publicError(callErr)
}

// MaskSummary reports the reserved bits and GNSS entry count of the validated
// HAS MT1 context.
func (c *HASMT1Context) MaskSummary() (reserved uint8, systemCount int, err error) {
	if c == nil || c.handle == nil {
		return 0, 0, ErrClosed
	}
	res, cnt, callErr := c.handle.MaskSummary()
	return res, cnt, publicError(callErr)
}

// MaskSystemMeta returns metadata for GNSS mask entry index of the validated
// HAS MT1 context.
func (c *HASMT1Context) MaskSystemMeta(index int) (HASGNSSMaskMeta, error) {
	if c == nil || c.handle == nil {
		return HASGNSSMaskMeta{}, ErrClosed
	}
	meta, err := c.handle.MaskSystemMeta(index)
	if err != nil {
		return HASGNSSMaskMeta{}, publicError(err)
	}
	return HASGNSSMaskMeta{
		System:         GNSSSystem(meta.System),
		SatelliteCount: meta.SatelliteCount,
		SignalCount:    meta.SignalCount,
		HasCellMask:    meta.HasCellMask,
		CellMaskCount:  meta.CellMaskCount,
		NavMessage:     meta.NavMessage,
	}, nil
}

// MaskSystemSatellites returns the satellite PRN list of GNSS mask entry index
// in the validated HAS MT1 context.
func (c *HASMT1Context) MaskSystemSatellites(index int) ([]uint8, error) {
	if c == nil || c.handle == nil {
		return nil, ErrClosed
	}
	v, err := c.handle.MaskSystemSatellites(index)
	return v, publicError(err)
}

// MaskSystemSignals returns the signal index list of GNSS mask entry index in
// the validated HAS MT1 context.
func (c *HASMT1Context) MaskSystemSignals(index int) ([]uint8, error) {
	if c == nil || c.handle == nil {
		return nil, ErrClosed
	}
	v, err := c.handle.MaskSystemSignals(index)
	return v, publicError(err)
}

// MaskSystemCellMask returns the optional row-major cell mask booleans of GNSS
// mask entry index in the validated HAS MT1 context.
func (c *HASMT1Context) MaskSystemCellMask(index int) ([]bool, error) {
	if c == nil || c.handle == nil {
		return nil, ErrClosed
	}
	v, err := c.handle.MaskSystemCellMask(index)
	return v, publicError(err)
}

// IngestHASMT1 ingests one decoded Galileo HAS MT1 message into the SSR
// correction store at receptionGST.
func (s *SSRCorrectionStore) IngestHASMT1(message *HASMT1Message, receptionGST GNSSWeekTow) error {
	if s == nil || s.handle == nil || message == nil || message.handle == nil {
		return ErrClosed
	}
	nWeek, err := nativeWeek(receptionGST)
	if err != nil {
		return err
	}
	return publicError(s.handle.IngestHASMT1(message.handle, nWeek))
}

// IngestHASMT1WithReport ingests one decoded Galileo HAS MT1 message into the
// SSR correction store at receptionGST and returns the detailed ingestion
// report.
func (s *SSRCorrectionStore) IngestHASMT1WithReport(message *HASMT1Message, receptionGST GNSSWeekTow) (*HASIngestionReport, error) {
	if s == nil || s.handle == nil || message == nil || message.handle == nil {
		return nil, ErrClosed
	}
	nWeek, err := nativeWeek(receptionGST)
	if err != nil {
		return nil, err
	}
	report, err := s.handle.IngestHASMT1WithReport(message.handle, nWeek)
	if err != nil {
		return nil, publicError(err)
	}
	return &HASIngestionReport{handle: report}, nil
}

// Close releases the native HAS ingestion report handle. Repeated calls are
// safe.
func (r *HASIngestionReport) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return publicError(r.handle.Close())
}

// HasRefusals reports whether any HAS bias record was refused by watermark
// checks during ingestion.
func (r *HASIngestionReport) HasRefusals() (bool, error) {
	if r == nil || r.handle == nil {
		return false, ErrClosed
	}
	v, err := r.handle.HasRefusals()
	return v, publicError(err)
}

// CodeRecords returns the code-bias ingestion report rows.
func (r *HASIngestionReport) CodeRecords() ([]HASCodeBiasIngestionRecord, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	rows, err := r.handle.CodeRecords()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]HASCodeBiasIngestionRecord, len(rows))
	for i, row := range rows {
		out[i] = HASCodeBiasIngestionRecord{
			Satellite:          row.Satellite,
			RawSignalID:        row.RawSignalID,
			HasPhysicalSignal:  row.HasPhysicalSignal,
			PhysicalSignalCode: row.PhysicalSignalCode,
			Source:             SSRSource(row.Source),
			ProviderID:         row.ProviderID,
			SolutionID:         row.SolutionID,
			RefEpochJ2000S:     row.RefEpochJ2000S,
			HasNativeBiasM:     row.HasNativeBiasM,
			NativeBiasM:        row.NativeBiasM,
			Reason:             HASIngestionActionReason(row.Reason),
			ResultingStatus:    HASActiveProvenanceStatus(row.ResultingStatus),
		}
	}
	return out, nil
}

// PhaseRecords returns the phase-bias ingestion report rows.
func (r *HASIngestionReport) PhaseRecords() ([]HASPhaseBiasIngestionRecord, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	rows, err := r.handle.PhaseRecords()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]HASPhaseBiasIngestionRecord, len(rows))
	for i, row := range rows {
		out[i] = HASPhaseBiasIngestionRecord{
			Satellite:            row.Satellite,
			RawSignalID:          row.RawSignalID,
			HasPhysicalSignal:    row.HasPhysicalSignal,
			PhysicalSignalCode:   row.PhysicalSignalCode,
			Source:               SSRSource(row.Source),
			ProviderID:           row.ProviderID,
			SolutionID:           row.SolutionID,
			RefEpochJ2000S:       row.RefEpochJ2000S,
			HasNativeCycles:      row.HasNativeCycles,
			NativeCycles:         row.NativeCycles,
			PDI:                  row.PDI,
			HasContinuityToken:   row.HasContinuityToken,
			ContinuityGeneration: row.ContinuityGeneration,
			Reason:               HASIngestionActionReason(row.Reason),
			ResultingStatus:      HASActiveProvenanceStatus(row.ResultingStatus),
		}
	}
	return out, nil
}
