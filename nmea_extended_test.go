//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"
)

func TestNMEAExtendedFixture(t *testing.T) {
	// GNS with 4-constellation mode indicator + exact rewrite match against engine.
	gnsLine := []byte("$GNGNS,122310.2,3722.425671,N,12258.856215,W,DANN,14,0.9,1005.543,6.5,,,V*0B")
	gns, err := ParseNMEAMessage(gnsLine, &NMEAParseOptions{AllowProprietary: true, RequireChecksum: true})
	if err != nil {
		t.Fatal(err)
	}
	if gns.Body.Kind != "gns" || gns.Body.GNS == nil || gns.Body.GNS.ModeIndicator != "DANN" {
		t.Fatalf("unexpected GNS parse: %+v", gns.Body)
	}
	if !gns.ChecksumPresent || gns.ChecksumByte == nil || *gns.ChecksumByte != 0x0B {
		t.Fatalf("unexpected GNS checksum: present=%v byte=%v", gns.ChecksumPresent, gns.ChecksumByte)
	}
	rewrittenGNS, err := RewriteNMEAMessage(gnsLine, nil)
	if err != nil {
		t.Fatal(err)
	}
	const wantGNS = "$GNGNS,122310.2,3722.425671,N,12258.856215,W,DANN,14,0.9,1005.543,6.5,,,V*0B\r\n"
	if rewrittenGNS != wantGNS {
		t.Fatalf("rewritten GNS = %q, want %q", rewrittenGNS, wantGNS)
	}

	// HDT, THS, ROT parsed and rewritten exactly matching engine strings.
	hdtLine := []byte("$HEHDT,274.07,T*19")
	hdt, err := ParseNMEAMessage(hdtLine, nil)
	if err != nil || hdt.Body.Kind != "hdt" || hdt.Body.HDT == nil || hdt.Body.HDT.HeadingTrueDeg == nil || hdt.Body.HDT.HeadingTrueDeg.String() != "274.07" {
		t.Fatalf("unexpected HDT parse: %+v err=%v", hdt.Body, err)
	}
	if rw, err := RewriteNMEAMessage(hdtLine, nil); err != nil || rw != "$HEHDT,274.07,T*19\r\n" {
		t.Fatalf("HDT rewrite = (%q, %v), want %q", rw, err, "$HEHDT,274.07,T*19\r\n")
	}

	thsLine := []byte("$GNTHS,123.4,A*2D")
	ths, err := ParseNMEAMessage(thsLine, nil)
	if err != nil || ths.Body.Kind != "ths" || ths.Body.THS == nil || ths.Body.THS.Mode == nil {
		t.Fatalf("unexpected THS parse: %+v err=%v", ths.Body, err)
	}
	if rw, err := RewriteNMEAMessage(thsLine, nil); err != nil || rw != "$GNTHS,123.4,A*2D\r\n" {
		t.Fatalf("THS rewrite = (%q, %v), want %q", rw, err, "$GNTHS,123.4,A*2D\r\n")
	}

	rotLine := []byte("$TIROT,35.6,A*0B")
	rot, err := ParseNMEAMessage(rotLine, nil)
	if err != nil || rot.Body.Kind != "rot" || rot.Body.ROT == nil || rot.Body.ROT.RateOfTurnDegMin == nil {
		t.Fatalf("unexpected ROT parse: %+v err=%v", rot.Body, err)
	}
	if rw, err := RewriteNMEAMessage(rotLine, nil); err != nil || rw != "$TIROT,35.6,A*0B\r\n" {
		t.Fatalf("ROT rewrite = (%q, %v), want %q", rw, err, "$TIROT,35.6,A*0B\r\n")
	}

	// Proprietary $PUBX sentence accepted when AllowProprietary=true, rewritten identically,
	// and rejected with EngineErrorFamilyNMEA when AllowProprietary=false.
	pubxLine := []byte("$PUBX,00,081350.00,4717.113210,N,00833.915187,E,546.589,G3,2.1,2.0,0.007,77.52,0.007,,0.92,1.19,0.77,9,0,0*5F")
	pubx, err := ParseNMEAMessage(pubxLine, &NMEAParseOptions{AllowProprietary: true, RequireChecksum: true})
	if err != nil || pubx.Body.Kind != "proprietary" || pubx.Body.Proprietary == nil || pubx.Body.Proprietary.Address != "PUBX" {
		t.Fatalf("unexpected PUBX parse: %+v err=%v", pubx.Body, err)
	}
	const wantPUBX = "$PUBX,00,081350.00,4717.113210,N,00833.915187,E,546.589,G3,2.1,2.0,0.007,77.52,0.007,,0.92,1.19,0.77,9,0,0*5F\r\n"
	if rw, err := RewriteNMEAMessage(pubxLine, &NMEAParseOptions{AllowProprietary: true, RequireChecksum: true}); err != nil || rw != wantPUBX {
		t.Fatalf("PUBX rewrite = (%q, %v), want %q", rw, err, wantPUBX)
	}
	assertNMEAError := func(label string, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s: expected error", label)
		}
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Engine == nil || statusErr.Engine.Family != EngineErrorFamilyNMEA || statusErr.Engine.Kind == "" {
			t.Fatalf("%s: expected EngineErrorFamilyNMEA, got %v (status=%+v)", label, err, statusErr)
		}
	}
	_, err = ParseNMEAMessage(pubxLine, &NMEAParseOptions{HasAllowProprietary: true, RequireChecksum: true})
	assertNMEAError("proprietary rejected", err)

	// Checksum enforcement: missing checksum accepted when RequireChecksum=false, rejected with EngineErrorFamilyNMEA when true.
	noCsum := []byte("$HEHDT,274.07,T")
	_, err = ParseNMEAMessage(noCsum, &NMEAParseOptions{AllowProprietary: true, RequireChecksum: true})
	assertNMEAError("missing checksum rejected", err)
	if msg, err := ParseNMEAMessage(noCsum, &NMEAParseOptions{AllowProprietary: true, RequireChecksum: false}); err != nil || msg.ChecksumPresent {
		t.Fatalf("unexpected lenient no-checksum parse: %+v %v", msg, err)
	}
	_, err = RewriteNMEAMessage([]byte("not an nmea sentence"), nil)
	assertNMEAError("malformed rewrite", err)

	// WriteNMEAVTG and WriteNMEAGST exact string comparison against the engine + re-parse verification.
	f64 := func(v float64) *float64 { return &v }
	strPtr := func(v string) *string { return &v }
	vtgOut, err := WriteNMEAVTG(NMEAVTGWriteOptions{
		Talker:            "GN",
		CourseTrueDeg:     f64(54.7),
		CourseMagneticDeg: f64(34.4),
		SpeedKn:           f64(5.5),
		SpeedKMH:          f64(10.2),
		FAAMode:           'A',
	})
	if err != nil {
		t.Fatal(err)
	}
	const wantVTGFull = "$GNVTG,54.7,T,34.4,M,5.5,N,10.2,K,A*0B\r\n"
	if vtgOut != wantVTGFull {
		t.Fatalf("VTG full = %q, want %q", vtgOut, wantVTGFull)
	}
	parsedVTG, err := ParseNMEAMessage([]byte(vtgOut), &NMEAParseOptions{AllowProprietary: true, RequireChecksum: true})
	if err != nil || parsedVTG.Body.Kind != "vtg" || parsedVTG.Body.VTG == nil {
		t.Fatalf("re-parsed VTG failed: %+v %v", parsedVTG.Body, err)
	}

	gstOut, err := WriteNMEAGST(NMEAGSTWriteOptions{
		Talker:            "GP",
		Time:              strPtr("172814.0"),
		RMSRangeResidualM: f64(0.006),
		SemiMajorErrorM:   f64(0.023),
		SemiMinorErrorM:   f64(0.020),
		OrientationDeg:    f64(273.6),
		LatitudeSigmaM:    f64(0.023),
		LongitudeSigmaM:   f64(0.020),
		AltitudeSigmaM:    f64(0.031),
	})
	if err != nil {
		t.Fatal(err)
	}
	const wantGSTFull = "$GPGST,172814.0,0.006,0.023,0.02,273.6,0.023,0.02,0.031*6A\r\n"
	if gstOut != wantGSTFull {
		t.Fatalf("GST full = %q, want %q", gstOut, wantGSTFull)
	}
	parsedGST, err := ParseNMEAMessage([]byte(gstOut), &NMEAParseOptions{AllowProprietary: true, RequireChecksum: true})
	if err != nil || parsedGST.Body.Kind != "gst" || parsedGST.Body.GST == nil {
		t.Fatalf("re-parsed GST failed: %+v %v", parsedGST.Body, err)
	}

	// Blank fields match engine output exactly.
	if blankVTG, err := WriteNMEAVTG(NMEAVTGWriteOptions{Talker: "GP"}); err != nil || blankVTG != "$GPVTG,,T,,M,,N,,K*4E\r\n" {
		t.Fatalf("blank VTG = (%q, %v), want %q", blankVTG, err, "$GPVTG,,T,,M,,N,,K*4E\r\n")
	}
	if blankGST, err := WriteNMEAGST(NMEAGSTWriteOptions{Talker: "GP"}); err != nil || blankGST != "$GPGST,,,,,,,,*57\r\n" {
		t.Fatalf("blank GST = (%q, %v), want %q", blankGST, err, "$GPGST,,,,,,,,*57\r\n")
	}

	// Non-finite floats report EngineErrorFamilyNMEA; invalid talker and time report StatusInvalidArgument.
	_, err = WriteNMEAVTG(NMEAVTGWriteOptions{Talker: "GN", CourseTrueDeg: f64(math.NaN())})
	assertNMEAError("non-finite VTG", err)
	_, err = WriteNMEAGST(NMEAGSTWriteOptions{Talker: "GP", RMSRangeResidualM: f64(math.Inf(1))})
	assertNMEAError("non-finite GST", err)

	if _, err := WriteNMEAVTG(NMEAVTGWriteOptions{Talker: "INVALID"}); err == nil {
		t.Fatal("expected invalid VTG talker error")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("invalid talker err = %v, want StatusInvalidArgument", err)
		}
	}
	if _, err := WriteNMEAGST(NMEAGSTWriteOptions{Talker: "GP", Time: strPtr("badtime")}); err == nil {
		t.Fatal("expected invalid GST time error")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("invalid GST time err = %v, want StatusInvalidArgument", err)
		}
	}
}
