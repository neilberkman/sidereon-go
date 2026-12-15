//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"encoding/hex"
	"reflect"
	"testing"
)

func TestSSRPublicPhaseBiasMessagePreservesEveryReturnedField(t *testing.T) {
	wantHeader := RTCMSSRHeader{
		EpochTimeS: 4321, UpdateInterval: 2, MultipleMessage: true, IODSSR: 4,
		ProviderID: 12, SolutionID: 3,
		HasDispersiveBiasConsistency: true, DispersiveBiasConsistency: true,
		HasMWConsistency: true, MWConsistency: false, SatelliteCount: 1,
	}
	wantInfoV2 := RTCMSSRInfoV2{
		MessageNumber: 4076, System: GNSSSystemSBAS, Kind: RTCMSSRPhaseBias,
		Header: wantHeader, HasIGSSSRVersion: true, IGSSSRVersion: 1,
		PhaseBiasCount: 1, PaddingBits: RTCMTrailingBits{false},
	}
	wantGroup := RTCMSSRPhaseBiasGroup{
		Record: RTCMSSRPhaseBiasRecord{SatelliteID: 48, YawAngle: 20, YawRate: -1, SignalCount: 1},
		Signals: []RTCMSSRPhaseBiasSignal{{
			SignalID: 7, IntegerIndicator: 1, WideLaneIntegerIndicator: 0,
			DiscontinuityCounter: 9, Bias: -12,
		}},
	}
	messages, err := BuildRTCMSSRMessageV2(wantInfoV2, nil, nil, nil, nil, []RTCMSSRPhaseBiasGroup{wantGroup})
	if err != nil {
		t.Fatalf("BuildRTCMSSRMessageV2() error = %v", err)
	}
	closeAfterTest(t, messages)

	gotInfoV2, err := messages.SSRInfoV2(0)
	if err != nil || !reflect.DeepEqual(gotInfoV2, wantInfoV2) {
		t.Fatalf("SSRInfoV2() = %#v, %v; want %#v", gotInfoV2, err, wantInfoV2)
	}
	bareBody, err := messages.Encode(0)
	assertSSRPublicTransportFixture(t, bareBody, "d30012fec2fc021c254000c381c0214ff3c9ffff40462b6c")
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	decoded, err := DecodeSSRMessage(bareBody)
	if err != nil {
		t.Fatalf("DecodeSSRMessage() error = %v", err)
	}
	closeAfterTest(t, decoded)
	gotBody, err := decoded.Body()
	if err != nil || !bytes.Equal(gotBody, bareBody) {
		t.Fatalf("Body() = %x, %v; want exact input %x", gotBody, err, bareBody)
	}
	gotEncoded, err := decoded.Encode()
	if err != nil || !bytes.Equal(gotEncoded, bareBody) {
		t.Fatalf("Encode() = %x, %v; want exact input %x", gotEncoded, err, bareBody)
	}
	wantInfo := RTCMSSRInfo{
		MessageNumber: wantInfoV2.MessageNumber, System: wantInfoV2.System, Kind: wantInfoV2.Kind,
		Header: wantHeader, PhaseBiasCount: 1,
	}
	gotInfo, err := decoded.Info()
	if err != nil || !reflect.DeepEqual(gotInfo, wantInfo) {
		t.Fatalf("Info() = %#v, %v; want %#v", gotInfo, err, wantInfo)
	}
	gotGroups, err := decoded.PhaseBiasGroups()
	if err != nil || !reflect.DeepEqual(gotGroups, []RTCMSSRPhaseBiasGroup{wantGroup}) {
		t.Fatalf("PhaseBiasGroups() = %#v, %v; want %#v", gotGroups, err, []RTCMSSRPhaseBiasGroup{wantGroup})
	}
	for _, check := range []struct {
		name string
		get  func() (int, error)
	}{
		{"orbits", func() (int, error) { values, err := decoded.Orbits(); return len(values), err }},
		{"clocks", func() (int, error) { values, err := decoded.Clocks(); return len(values), err }},
		{"code biases", func() (int, error) { values, err := decoded.CodeBiasGroups(); return len(values), err }},
		{"URA", func() (int, error) { values, err := decoded.URA(); return len(values), err }},
	} {
		count, err := check.get()
		if err != nil || count != 0 {
			t.Fatalf("%s() count = %d, %v; want 0", check.name, count, err)
		}
	}
}

func TestSSRPublicOrbitCorrectionPreservesEveryField(t *testing.T) {
	const week = uint32(2400)
	const tow = 100000.0
	wantInfo := RTCMSSRInfoV2{
		MessageNumber: 1057, System: GNSSSystemGPS, Kind: RTCMSSROrbit,
		Header: RTCMSSRHeader{
			EpochTimeS: uint32(tow), UpdateInterval: 1, IODSSR: 4,
			ProviderID: 12, SolutionID: 3, HasSatelliteReferenceDatum: true,
			SatelliteReferenceDatum: true, SatelliteCount: 1,
		},
		OrbitCount: 1,
	}
	wantRecord := RTCMSSROrbitRecord{
		SatelliteID: 1, IODE: 17, DeltaRadial: -3, DeltaAlong: 4, DeltaCross: -5,
		DotDeltaRadial: 6, DotDeltaAlong: -7, DotDeltaCross: 8,
	}
	messages, err := BuildRTCMSSRMessageV2(wantInfo, []RTCMSSROrbitRecord{wantRecord}, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("BuildRTCMSSRMessageV2() error = %v", err)
	}
	closeAfterTest(t, messages)
	store, err := NewSSRCorrectionStore(SSRReferencePointCenterOfMass)
	if err != nil {
		t.Fatalf("NewSSRCorrectionStore() error = %v", err)
	}
	closeAfterTest(t, store)
	fixtureBody, err := messages.Encode(0)
	if err != nil {
		t.Fatalf("Encode(0) error = %v", err)
	}
	assertSSRPublicTransportFixture(t, fixtureBody, "d3001a421186a01500030c10447ffffd00004ffffb000037fff9000100f41ef3")
	epoch := GNSSWeekTow{System: GPST, Week: week, TOWSeconds: tow}
	if err := store.Ingest(messages, epoch); err != nil {
		t.Fatalf("Ingest() error = %v", err)
	}
	got, present, err := store.Orbit("G01")
	want := SSROrbitCorrection{
		Source: SSRSourceRTCM, ProviderID: 12, SolutionID: 3,
		NavMessage: SSRNavigationRTCM, Basis: SSROrbitBasisVelocityAligned,
		IODE: 17, IODSSR: 4,
		CRSRegional: true, ReferencePoint: SSRReferencePointCenterOfMass,
		RadialM:                -float64(wantRecord.DeltaRadial) * 1e-4,
		AlongM:                 -float64(wantRecord.DeltaAlong) * 4e-4,
		CrossM:                 -float64(wantRecord.DeltaCross) * 4e-4,
		RadialRateMPerS:        -float64(wantRecord.DotDeltaRadial) * 1e-6,
		AlongRateMPerS:         -float64(wantRecord.DotDeltaAlong) * 4e-6,
		CrossRateMPerS:         -float64(wantRecord.DotDeltaCross) * 4e-6,
		RefEpochJ2000S:         float64(week)*604800 + tow - 630763200 + 1,
		TransmittedEpochJ2000S: float64(week)*604800 + tow - 630763200,
		UpdateIntervalS:        2,
	}
	if err != nil || !present || !reflect.DeepEqual(got, want) {
		t.Fatalf("Orbit(G01) = %#v, present=%t, err=%v; want %#v, present=true", got, present, err, want)
	}
}

func TestSSRPublicOrbitIODCRCFromSBASFrame(t *testing.T) {
	frame, decodeErr := hex.DecodeString("d3001d4e4abcde3e448d1010eaaca8643fe7e38181cfd2307fecb802697f6d70414ff7")
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	store, err := NewSSRCorrectionStoreFromRTCM(frame, GNSSWeekTow{System: GPST, Week: 2400, TOWSeconds: 100000})
	if err != nil {
		t.Fatalf("NewSSRCorrectionStoreFromRTCM() error = %v", err)
	}
	closeAfterTest(t, store)
	got, present, err := store.Orbit("S22")
	record := RTCMSSROrbitRecord{DeltaRadial: -12345, DeltaAlong: 12345, DeltaCross: -23456, DotDeltaRadial: -1234, DotDeltaAlong: 1234, DotDeltaCross: -2345}
	want := SSROrbitCorrection{
		Source: SSRSourceRTCM, ProviderID: 0x1234, SolutionID: 4,
		NavMessage: SSRNavigationRTCM, IODE: 0x155, HasIODCRC: true, IODCRC: 0x654321,
		IODSSR: 9, Basis: SSROrbitBasisVelocityAligned, CRSRegional: true,
		ReferencePoint: SSRReferencePointAntennaPhaseCenter,
		RadialM:        -float64(record.DeltaRadial) * 1e-4, AlongM: -float64(record.DeltaAlong) * 4e-4, CrossM: -float64(record.DeltaCross) * 4e-4,
		RadialRateMPerS: -float64(record.DotDeltaRadial) * 1e-6, AlongRateMPerS: -float64(record.DotDeltaAlong) * 4e-6, CrossRateMPerS: -float64(record.DotDeltaCross) * 4e-6,
		RefEpochJ2000S: 820855715, TransmittedEpochJ2000S: 820855710,
		UpdateIntervalS: 10,
	}
	if err != nil || !present || !reflect.DeepEqual(got, want) {
		t.Fatalf("Orbit(S22) = %#v, present=%t, err=%v; want %#v", got, present, err, want)
	}
}

func TestSSRPublicIGSSSR4076OrbitAndClockStore(t *testing.T) {
	const week uint32 = 2400
	const tow = 100000.0
	info := RTCMSSRInfoV2{
		MessageNumber: 4076, System: GNSSSystemGPS, Kind: RTCMSSRCombinedOrbitClock,
		Header: RTCMSSRHeader{
			EpochTimeS: uint32(tow), UpdateInterval: 0, IODSSR: 6,
			ProviderID: 0x123, SolutionID: 7, HasSatelliteReferenceDatum: true,
			SatelliteReferenceDatum: false, SatelliteCount: 1,
		},
		HasIGSSSRVersion: true, IGSSSRVersion: 1, OrbitCount: 1, ClockCount: 1,
	}
	orbitRecord := RTCMSSROrbitRecord{
		SatelliteID: 1, IODE: 17, DeltaRadial: -3, DeltaAlong: 4, DeltaCross: -5,
		DotDeltaRadial: 6, DotDeltaAlong: -7, DotDeltaCross: 8,
	}
	clockRecord := RTCMSSRClockRecord{SatelliteID: 1, C0: -10, C1: 20, C2: -30}
	messages, err := BuildRTCMSSRMessageV2(info, []RTCMSSROrbitRecord{orbitRecord},
		[]RTCMSSRClockRecord{clockRecord}, nil, nil, nil)
	if err != nil {
		t.Fatalf("BuildRTCMSSRMessageV2(4076) error = %v", err)
	}
	closeAfterTest(t, messages)
	body, err := messages.Encode(0)
	if err != nil {
		t.Fatalf("Encode(4076) error = %v", err)
	}
	frame, err := EncodeRTCMFrame(body)
	if err != nil {
		t.Fatalf("EncodeRTCMFrame(4076) error = %v", err)
	}
	assertSSRPublicTransportFixture(t, body, "d30024fec22e30d40060123702088fffffa00009ffff600006ffff200023ffff60000a7ffffe20482165")
	highRateInfo := info
	highRateInfo.Kind = RTCMSSRHighRateClock
	highRateInfo.OrbitCount = 0
	highRateInfo.ClockCount = 1
	highRateInfo.Header.HasSatelliteReferenceDatum = false
	highRateInfo.Header.SatelliteReferenceDatum = false
	highRateRecord := RTCMSSRClockRecord{SatelliteID: 1, C0: 77}
	highRateMessages, err := BuildRTCMSSRMessageV2(highRateInfo, nil,
		[]RTCMSSRClockRecord{highRateRecord}, nil, nil, nil)
	if err != nil {
		t.Fatalf("BuildRTCMSSRMessageV2(4076 high-rate) error = %v", err)
	}
	closeAfterTest(t, highRateMessages)
	highRateBody, err := highRateMessages.Encode(0)
	if err != nil {
		t.Fatalf("Encode(4076 high-rate) error = %v", err)
	}
	highRateFrame, err := EncodeRTCMFrame(highRateBody)
	if err != nil {
		t.Fatalf("EncodeRTCMFrame(4076 high-rate) error = %v", err)
	}
	assertSSRPublicTransportFixture(t, highRateBody, "d3000efec23030d4006012370410001340495867")
	frame = append(frame, highRateFrame...)
	store, err := NewSSRCorrectionStoreFromRTCM(frame, GNSSWeekTow{System: GPST, Week: week, TOWSeconds: tow})
	if err != nil {
		t.Fatalf("NewSSRCorrectionStoreFromRTCM(4076) error = %v", err)
	}
	closeAfterTest(t, store)
	gotOrbit, orbitPresent, orbitErr := store.Orbit("G01")
	gotClock, clockPresent, clockErr := store.Clock("G01")
	wantOrbit := SSROrbitCorrection{
		Source: SSRSourceIGSSSR, ProviderID: 0x123, SolutionID: 7,
		NavMessage: SSRNavigationIGS, IODE: 17, IODSSR: 6,
		Basis: SSROrbitBasisVelocityAligned, ReferencePoint: SSRReferencePointAntennaPhaseCenter,
		RadialM:         -float64(orbitRecord.DeltaRadial) * 1e-4,
		AlongM:          -float64(orbitRecord.DeltaAlong) * 4e-4,
		CrossM:          -float64(orbitRecord.DeltaCross) * 4e-4,
		RadialRateMPerS: -float64(orbitRecord.DotDeltaRadial) * 1e-6,
		AlongRateMPerS:  -float64(orbitRecord.DotDeltaAlong) * 4e-6,
		CrossRateMPerS:  -float64(orbitRecord.DotDeltaCross) * 4e-6,
		RefEpochJ2000S:  820856800, TransmittedEpochJ2000S: 820856800, UpdateIntervalS: 1,
	}
	wantClock := SSRClockCorrection{
		Source: SSRSourceIGSSSR, ProviderID: 0x123, SolutionID: 7, IODSSR: 6,
		NavMessage: SSRNavigationIGS, TransmittedEpochJ2000S: 820856800,
		C0M:            float64(clockRecord.C0) * 1e-4,
		C1MPerS:        float64(clockRecord.C1) * 1e-6,
		C2MPerS2:       float64(clockRecord.C2) * 2e-8,
		RefEpochJ2000S: 820856800, UpdateIntervalS: 1,
		HasHighRate: true, HighRateC0M: float64(highRateRecord.C0) * 1e-4,
		HighRateRefEpochJ2000S: 820856800, HighRateTransmittedEpochJ2000S: 820856800,
		HighRateUpdateIntervalS: 1,
	}
	if orbitErr != nil || !orbitPresent || !reflect.DeepEqual(gotOrbit, wantOrbit) ||
		clockErr != nil || !clockPresent || !reflect.DeepEqual(gotClock, wantClock) {
		t.Fatalf("4076 store orbit=%#v present=%t err=%v want=%#v clock=%#v present=%t err=%v want=%#v",
			gotOrbit, orbitPresent, orbitErr, wantOrbit, gotClock, clockPresent, clockErr, wantClock)
	}
}

func TestSSRPublicEmptyStoreReturnsDeterministicOrbitAndClock(t *testing.T) {
	store, err := NewSSRCorrectionStore(SSRReferencePointCenterOfMass)
	if err != nil {
		t.Fatalf("NewSSRCorrectionStore() error = %v", err)
	}
	closeAfterTest(t, store)
	orbit, orbitPresent, orbitErr := store.Orbit("G01")
	wantOrbit := SSROrbitCorrection{ReferencePoint: SSRReferencePointCenterOfMass}
	if orbitErr != nil || orbitPresent || !reflect.DeepEqual(orbit, wantOrbit) {
		t.Fatalf("Orbit(G01) = %#v, present=%t, err=%v; want %#v, present=false",
			orbit, orbitPresent, orbitErr, wantOrbit)
	}
	clock, clockPresent, clockErr := store.Clock("G01")
	if clockErr != nil || clockPresent || !reflect.DeepEqual(clock, SSRClockCorrection{}) {
		t.Fatalf("Clock(G01) = %#v, present=%t, err=%v; want zero value, present=false",
			clock, clockPresent, clockErr)
	}
}

func TestSSRPublicVTECMessagePreservesEveryField(t *testing.T) {
	want := RTCMSSRVTECInfo{
		MessageNumber: 4076, HasIGSSSRVersion: true, IGSSSRVersion: 1,
		EpochTimeS: 100000, UpdateInterval: 3, MultipleMessage: true,
		IODSSR: 4, ProviderID: 7, SolutionID: 2, QualityIndicator: 123,
		Layers: []RTCMTecLayer{{Height: 45, Degree: 2, Order: 1,
			Cosine: []int16{100, 200, -300, 600, -700}, Sine: []int16{400, -500}}},
		TrailingBits: RTCMTrailingBits{},
	}
	messages, err := BuildRTCMSSRVTEC(want)
	if err != nil {
		t.Fatalf("BuildRTCMSSRVTEC() error = %v", err)
	}
	closeAfterTest(t, messages)
	fixtureBody, err := messages.Encode(0)
	if err != nil {
		t.Fatalf("Encode(0) error = %v", err)
	}
	assertSSRPublicTransportFixture(t, fixtureBody, "d3001bfec39230d4074000723d85a2000c80191fda804b1fa880321fc180d1d44d")
	got, err := messages.SSRVTEC(0)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("SSRVTEC() = %#v, %v; want %#v", got, err, want)
	}
}

func assertSSRPublicTransportFixture(t *testing.T, body []byte, wantFrameHex string) {
	t.Helper()
	wantFrame, err := hex.DecodeString(wantFrameHex)
	if err != nil {
		t.Fatalf("DecodeString(fixture) error = %v", err)
	}
	frame, err := EncodeRTCMFrame(body)
	if err != nil || !bytes.Equal(frame, wantFrame) {
		t.Fatalf("EncodeRTCMFrame() = %x, %v; want %x", frame, err, wantFrame)
	}
	gotBody, consumed, err := DecodeRTCMFrame(frame)
	if err != nil || consumed != len(frame) || !bytes.Equal(gotBody, body) {
		t.Fatalf("DecodeRTCMFrame() = body %x, consumed %d, err %v; want body %x and consumed %d", gotBody, consumed, err, body, len(frame))
	}
}
