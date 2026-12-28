//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"math"
	"reflect"
	"testing"
)

func glonassBiasFrame(t *testing.T, station uint16) []byte {
	t.Helper()
	messages := orbitalResource[*RTCMMessages](t)(BuildRTCMGLONASSCodePhaseBiases(RTCMGLONASSCodePhaseBiases{ReferenceStationID: station, Aligned: true, HasL1CA: true, L1CA: -250, HasL2CA: true, L2CA: 75}))
	return orbitalResult[[]byte](t)(messages.Frame(0))
}

func TestRTCMStreamInPieces(t *testing.T) {
	stream := []byte{0x11, 0x22}
	for station := uint16(1); station <= 3; station++ {
		stream = append(stream, glonassBiasFrame(t, station)...)
	}
	// The last frame fails its checksum.
	stream[len(stream)-1] ^= 1
	if _, err := NewRTCMStreamAssembler(2); err == nil {
		t.Error("an unknown policy is accepted")
	}
	assembler := orbitalResource[*RTCMStreamAssembler](t)(NewRTCMStreamAssembler(RTCMPolicyStrict))
	var stations []uint16
	take := func(messages *RTCMMessages, refused int, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		closeAfterTest(t, messages)
		for i := range orbitalResult[int](t)(messages.Count()) {
			stations = append(stations, orbitalResult[RTCMGLONASSCodePhaseBiases](t)(messages.GLONASSCodePhaseBiases(i)).ReferenceStationID)
		}
	}
	for at := 0; at < len(stream); at += 7 {
		take(assembler.Push(stream[at:min(at+7, len(stream))]))
		if kept := orbitalResult[int](t)(assembler.RetainedLength()); at == 0 && kept != 5 {
			t.Errorf("%d bytes kept after the first piece, want 5", kept)
		}
	}
	take(assembler.Push(nil))
	take(assembler.Finish())
	if !reflect.DeepEqual(stations, []uint16{1, 2}) {
		t.Errorf("stations = %v", stations)
	}
	if kept := orbitalResult[int](t)(assembler.RetainedLength()); kept != 0 {
		t.Errorf("%d bytes kept after the end", kept)
	}
	diagnostics := orbitalResource[*RTCMStreamDiagnostics](t)(assembler.Diagnostics())
	if failures := orbitalResult[int](t)(diagnostics.CRCFailures()); failures == 0 {
		t.Error("the wrong checksum is not counted")
	}
	if skipped := orbitalResult[int](t)(diagnostics.ResyncBytes()); skipped < 2 {
		t.Errorf("%d bytes passed over", skipped)
	}
	if err := assembler.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := assembler.Push(stream); err != ErrClosed {
		t.Errorf("a push after Close: %v", err)
	}
	if err := assembler.Close(); err != nil {
		t.Errorf("a second Close: %v", err)
	}
	if _, err := (*RTCMStreamAssembler)(nil).Diagnostics(); err != ErrClosed {
		t.Errorf("diagnostics of nil: %v", err)
	}
}

func TestReservedBitsOfAnRTCMFrame(t *testing.T) {
	frame := glonassBiasFrame(t, 7)
	body := frame[3 : len(frame)-3]
	if got := orbitalResult[[]byte](t)(EncodeRTCMFrameWithReserved(body, 0)); !bytes.Equal(got, frame) {
		t.Errorf("a frame without reserved bits = %x", got)
	}
	marked := orbitalResult[[]byte](t)(EncodeRTCMFrameWithReserved(body, 41))
	if marked[1]>>2 != 41 {
		t.Errorf("the frame starts with %x", marked[:3])
	}
	frames := orbitalResource[*RTCMFrames](t)(ScanRTCMFrames(marked))
	if got := orbitalResult[uint8](t)(frames.Reserved(0)); got != 41 {
		t.Errorf("reserved bits = %d", got)
	}
	if _, err := frames.Reserved(1); err == nil {
		t.Error("a frame that is not there has reserved bits")
	}
	if _, err := EncodeRTCMFrameWithReserved(body, 64); err == nil {
		t.Error("seven reserved bits are accepted")
	}
}

func TestRTCMEphemerisMessagesAsRecords(t *testing.T) {
	week := uint32(2425)
	build := orbitalResource[*RTCMMessages]
	for _, c := range []struct {
		name, satellite string
		messages        *RTCMMessages
		partWeek        bool
		week            uint32
	}{
		{"GPS", "G05", build(t)(BuildRTCMGPSEphemeris(RTCMGPSEphemeris{SatelliteID: 5, WeekNumber: 2425 % 1024, SqrtA: 2_702_000_000, TOE: 450})), true, 2425},
		{"QZSS", "J02", build(t)(BuildRTCMQZSSEphemeris(RTCMQZSSEphemeris{SatelliteID: 2, WeekNumber: 2425 % 1024, SqrtA: 3_400_000_000})), true, 2425},
		{"NavIC", "I03", build(t)(BuildRTCMNavICEphemeris(RTCMNavICEphemeris{SatelliteID: 3, WeekNumber: 2425 % 1024, SqrtA: 3_400_000_000})), true, 2425},
		{"BeiDou", "C11", build(t)(BuildRTCMBeiDouEphemeris(RTCMBeiDouEphemeris{SatelliteID: 11, WeekNumber: 1069, SqrtA: 2_760_000_000})), false, 1069},
		{"Galileo F/NAV", "E12", build(t)(BuildRTCMGalileoFNavEphemeris(RTCMGalileoFNavEphemeris{SatelliteID: 12, WeekNumber: 1401, SqrtA: 2_852_000_000})), false, 2425},
		{"Galileo I/NAV", "E13", build(t)(BuildRTCMGalileoINavEphemeris(RTCMGalileoINavEphemeris{SatelliteID: 13, WeekNumber: 1401, SqrtA: 2_852_000_000})), false, 2425},
	} {
		stated, other := &week, (*uint32)(nil)
		if !c.partWeek {
			stated, other = other, stated
		}
		record, err := c.messages.BroadcastRecord(0, stated)
		if err != nil || record.SatelliteID != c.satellite || record.Toe.Week != c.week || record.Elements.SqrtA < 5000 || record.Elements.SqrtA > 6500 {
			t.Errorf("%s = %+v, %v", c.name, record, err)
		}
		if c.name == "GPS" && record.Toe.TOWSeconds != 450*16 {
			t.Errorf("GPS time of ephemeris = %+v", record.Toe)
		}
		// The week is stated exactly where the message has only a part of it.
		if _, err := c.messages.BroadcastRecord(0, other); err == nil {
			t.Errorf("%s: the week can be stated or left out", c.name)
		} else {
			requireInvalidArgumentNaming(t, c.name, err, "full_week")
		}
		wrong := week + 1
		if _, err := c.messages.BroadcastRecord(0, &wrong); err == nil {
			t.Errorf("%s takes another week", c.name)
		}
		if _, err := c.messages.BroadcastRecord(1, stated); err == nil {
			t.Errorf("%s: a message that is not there is a record", c.name)
		}
	}
	biases := build(t)(DecodeRTCM(glonassBiasFrame(t, 1)))
	if _, err := biases.BroadcastRecord(0, nil); err == nil {
		t.Error("a bias message is a broadcast record")
	}
}

func TestRTCMGLONASSBiasesInMetres(t *testing.T) {
	got := orbitalResult[RTCMGLONASSCodePhaseBiasesM](t)(RTCMGLONASSCodePhaseBiases{HasL1CA: true, L1CA: -250, L2CA: 75, HasL2P: true, L2P: math.MinInt16}.BiasesM())
	// One step is 0.02 m, and the lowest value marks an invalid bias. A nonzero value is
	// stated without its switch.
	if !got.HasL1CAM || got.L1CAM != -5 || !got.HasL2CAM || got.L2CAM != 1.5 || got.HasL1PM || got.L1PM != 0 || got.HasL2PM {
		t.Errorf("biases = %+v", got)
	}
}

func TestIonosphereOfAnRTCMMessage(t *testing.T) {
	layer := func(height uint8, first int16) RTCMTecLayer {
		return RTCMTecLayer{Height: height, Degree: 2, Order: 1, Cosine: []int16{first, 120, -60, 40, 30}, Sine: []int16{25, -15}}
	}
	messages := orbitalResource[*RTCMMessages](t)(BuildRTCMSSRVTEC(RTCMSSRVTECInfo{MessageNumber: 1264, EpochTimeS: 50400, UpdateInterval: 2, IODSSR: 1, ProviderID: 256, SolutionID: 1, Layers: []RTCMTecLayer{layer(45, 6000), layer(70, 900)}}))
	receiver, satellite := [3]float64{4075580, 931853, 4801568}, [3]float64{15600000, 7540000, 20140000}
	got := orbitalResult[RTCMSSRVTECEvaluation](t)(messages.EvaluateSSRVTEC(0, receiver, satellite, 50400, biasF1Hz))
	if len(got.Layers) != 2 || got.STECTECU <= 0 || math.Abs(got.Layers[0].STECTECU+got.Layers[1].STECTECU-got.STECTECU) > 1e-12*got.STECTECU {
		t.Fatalf("evaluation = %+v", got)
	}
	if want := 40.3e16 * got.STECTECU / (biasF1Hz * biasF1Hz); math.Abs(got.PseudorangeDelayM-want) > 1e-3*want || got.PhaseRangeAdvanceM != -got.PseudorangeDelayM {
		t.Errorf("delay = %g m and advance = %g m, want about %g m", got.PseudorangeDelayM, got.PhaseRangeAdvanceM, want)
	}
	if _, err := messages.EvaluateSSRVTEC(0, receiver, satellite, 50400, 0); err == nil {
		t.Error("a frequency of zero is accepted")
	}
	if _, err := messages.EvaluateSSRVTEC(1, receiver, satellite, 50400, biasF1Hz); err == nil {
		t.Error("a message that is not there is evaluated")
	}
}
