package sidereon

import "sidereon.dev/go/v4/internal/native"

// RTCMStreamAssembler decodes an RTCM stream that arrives in pieces. It keeps the start
// of a frame until the rest of it arrives. Close releases it.
type RTCMStreamAssembler struct {
	_      noCopy
	handle *native.RtcmStreamAssembler
}

// NewRTCMStreamAssembler starts decoding a stream. RTCMPolicyStrict refuses a frame that
// departs from the format, and RTCMPolicyLenient reads it and records the departure.
func NewRTCMStreamAssembler(policy RTCMPolicy) (*RTCMStreamAssembler, error) {
	handle, err := native.NewRtcmStreamAssembler(uint32(policy))
	if err != nil {
		return nil, publicError(err)
	}
	return &RTCMStreamAssembler{handle: handle}, nil
}

// Close releases the decoder with the bytes it keeps; repeated calls are safe.
func (a *RTCMStreamAssembler) Close() error {
	if a == nil {
		return nil
	}
	return publicError(a.handle.Close())
}

func publicRTCMPiece(messages *native.RtcmMessages, refused int, err error) (*RTCMMessages, int, error) {
	if err != nil {
		return nil, 0, publicError(err)
	}
	return &RTCMMessages{handle: messages}, refused, nil
}

// Push adds the next bytes of the stream and decodes every frame that they complete. The
// messages, none when no frame was completed, are the caller's to close. refused is the
// number of complete frames that were refused; they are the last ones of the skipped
// frames of Diagnostics and do not fail the call.
func (a *RTCMStreamAssembler) Push(data []byte) (messages *RTCMMessages, refused int, err error) {
	if a == nil {
		return nil, 0, ErrClosed
	}
	return publicRTCMPiece(a.handle.Push(data))
}

// Finish ends the stream: it decodes the frames among the bytes that were kept and counts
// the others as passed over. The results are those of Push. The decoder then keeps no
// bytes, and Diagnostics stays.
func (a *RTCMStreamAssembler) Finish() (messages *RTCMMessages, refused int, err error) {
	if a == nil {
		return nil, 0, ErrClosed
	}
	return publicRTCMPiece(a.handle.Finish())
}

// RetainedLength returns the number of bytes kept for the next piece.
func (a *RTCMStreamAssembler) RetainedLength() (int, error) {
	if a == nil {
		return 0, ErrClosed
	}
	length, err := a.handle.RetainedLength()
	return length, publicError(err)
}

// Diagnostics returns what was passed over in all bytes so far. Its offsets count from
// the first byte of the stream. It is the caller's to close.
func (a *RTCMStreamAssembler) Diagnostics() (*RTCMStreamDiagnostics, error) {
	if a == nil {
		return nil, ErrClosed
	}
	handle, err := a.handle.Diagnostics()
	if err != nil {
		return nil, publicError(err)
	}
	return &RTCMStreamDiagnostics{handle: handle}, nil
}

// EncodeRTCMFrameWithReserved is EncodeRTCMFrame with the six reserved bits between the
// preamble and the length, such as those that RTCMFrames.Reserved returns. A value above
// 63 is refused.
func EncodeRTCMFrameWithReserved(body []byte, reserved uint8) ([]byte, error) {
	frame, err := native.EncodeRTCMFrameWithReserved(body, reserved)
	return frame, publicError(err)
}

// Reserved returns the six reserved bits of the frame at index. The format sends them as
// zero.
func (f *RTCMFrames) Reserved(index int) (uint8, error) {
	if f == nil {
		return 0, ErrClosed
	}
	reserved, err := f.handle.Reserved(index)
	return reserved, publicError(err)
}

// BroadcastRecord returns the broadcast record of a GPS, BeiDou, QZSS, Galileo or NavIC
// ephemeris message. GPS, QZSS and NavIC messages carry ten bits of the week: fullWeek is
// the whole GPS week and has to agree with them. Galileo and BeiDou messages carry the
// week of their own scale; fullWeek is nil for them, and a stated one is refused. A
// GLONASS message has a record of its own kind, see GLONASSBroadcastRecord.
func (m *RTCMMessages) BroadcastRecord(index int, fullWeek *uint32) (BroadcastRecord, error) {
	if m == nil {
		return BroadcastRecord{}, ErrClosed
	}
	record, err := m.handle.BroadcastRecord(index, fullWeek)
	if err != nil {
		return BroadcastRecord{}, publicError(err)
	}
	return broadcastRecordFromNative(record), nil
}

// RTCMGLONASSCodePhaseBiasesM holds the biases of a 1230 message in metres. A signal that
// the message does not carry, or marks as invalid, is not stated.
type RTCMGLONASSCodePhaseBiasesM struct {
	// HasL1CAM says that L1CAM, the bias of L1 C/A, is stated.
	HasL1CAM bool
	L1CAM    float64
	// HasL1PM says that L1PM, the bias of L1 P, is stated.
	HasL1PM bool
	L1PM    float64
	// HasL2CAM says that L2CAM, the bias of L2 C/A, is stated.
	HasL2CAM bool
	L2CAM    float64
	// HasL2PM says that L2PM, the bias of L2 P, is stated.
	HasL2PM bool
	L2PM    float64
}

// BiasesM returns the biases of the four signals in metres.
func (value RTCMGLONASSCodePhaseBiases) BiasesM() (RTCMGLONASSCodePhaseBiasesM, error) {
	out, err := native.RTCMGLONASSBiasesM(nativeRTCMGLONASSCodePhaseBiases(value))
	return RTCMGLONASSCodePhaseBiasesM(out), publicError(err)
}

// RTCMSSRVTECEvaluation is the ionosphere of one VTEC message along a line of sight.
type RTCMSSRVTECEvaluation struct {
	// STECTECU is the slant TEC of all layers in TECU.
	STECTECU float64
	// PseudorangeDelayM is the delay of a pseudorange in metres.
	PseudorangeDelayM float64
	// PhaseRangeAdvanceM is the advance of a carrier phase in metres, negative or -0.0.
	PhaseRangeAdvanceM float64
	// Layers holds what each layer adds.
	Layers []SSRVTECLayerEvaluation
}

// EvaluateSSRVTEC evaluates the VTEC message at index between a receiver and a satellite
// at its transmission, Earth-fixed positions in metres. gpsSecondsOfDay is the SSR epoch
// of the message modulo one day. SSRCorrectionStore.EvaluateVTEC takes the time from the
// epoch of a query and checks the age; this method evaluates the message as it is.
func (m *RTCMMessages) EvaluateSSRVTEC(index int, receiverECEFM, satelliteTransmitECEFM [3]float64, gpsSecondsOfDay, frequencyHz float64) (RTCMSSRVTECEvaluation, error) {
	if m == nil {
		return RTCMSSRVTECEvaluation{}, ErrClosed
	}
	value, err := m.handle.EvaluateSSRVTEC(index, receiverECEFM, satelliteTransmitECEFM, gpsSecondsOfDay, frequencyHz)
	if err != nil {
		return RTCMSSRVTECEvaluation{}, publicError(err)
	}
	out := RTCMSSRVTECEvaluation{STECTECU: value.STECTECU, PseudorangeDelayM: value.PseudorangeDelayM, PhaseRangeAdvanceM: value.PhaseRangeAdvanceM, Layers: make([]SSRVTECLayerEvaluation, len(value.Layers))}
	for i, layer := range value.Layers {
		out.Layers[i] = SSRVTECLayerEvaluation(layer)
	}
	return out, nil
}
