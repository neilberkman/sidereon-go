//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"strings"
	"testing"
)

func TestNMEAExtendedFixture(t *testing.T) {
	// GNS with 4-constellation mode indicator.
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
	if !strings.HasPrefix(rewrittenGNS, "$GNGNS,") || !strings.Contains(rewrittenGNS, ",DANN,") {
		t.Fatalf("unexpected rewritten GNS: %q", rewrittenGNS)
	}

	// HDT, THS, ROT.
	hdtLine := []byte("$HEHDT,274.07,T*19")
	hdt, err := ParseNMEAMessage(hdtLine, nil)
	if err != nil || hdt.Body.Kind != "hdt" || hdt.Body.HDT == nil || hdt.Body.HDT.HeadingTrueDeg == nil || hdt.Body.HDT.HeadingTrueDeg.String() != "274.07" {
		t.Fatalf("unexpected HDT parse: %+v err=%v", hdt.Body, err)
	}
	if rw, err := RewriteNMEAMessage(hdtLine, nil); err != nil || !strings.HasPrefix(rw, "$HEHDT,274.07,T*") {
		t.Fatalf("unexpected HDT rewrite: %q %v", rw, err)
	}

	thsLine := []byte("$GNTHS,123.4,A*2D")
	ths, err := ParseNMEAMessage(thsLine, nil)
	if err != nil || ths.Body.Kind != "ths" || ths.Body.THS == nil || ths.Body.THS.Mode == nil {
		t.Fatalf("unexpected THS parse: %+v err=%v", ths.Body, err)
	}

	rotLine := []byte("$TIROT,35.6,A*0B")
	rot, err := ParseNMEAMessage(rotLine, nil)
	if err != nil || rot.Body.Kind != "rot" || rot.Body.ROT == nil || rot.Body.ROT.RateOfTurnDegMin == nil {
		t.Fatalf("unexpected ROT parse: %+v err=%v", rot.Body, err)
	}

	// Proprietary $PUBX sentence accepted when AllowProprietary=true and rejected when false.
	pubxLine := []byte("$PUBX,00,081350.00,4717.113210,N,00833.915187,E,546.589,G3,2.1,2.0,0.007,77.52,0.007,,0.92,1.19,0.77,9,0,0*5F")
	pubx, err := ParseNMEAMessage(pubxLine, &NMEAParseOptions{AllowProprietary: true, RequireChecksum: true})
	if err != nil || pubx.Body.Kind != "proprietary" || pubx.Body.Proprietary == nil || pubx.Body.Proprietary.Address != "PUBX" {
		t.Fatalf("unexpected PUBX parse: %+v err=%v", pubx.Body, err)
	}
	if _, err := ParseNMEAMessage(pubxLine, &NMEAParseOptions{AllowProprietary: false, RequireChecksum: true}); err == nil {
		t.Fatal("expected proprietary rejection when AllowProprietary=false")
	}

	// Checksum enforcement: missing checksum accepted when RequireChecksum=false, rejected when true.
	noCsum := []byte("$HEHDT,274.07,T")
	if _, err := ParseNMEAMessage(noCsum, &NMEAParseOptions{AllowProprietary: true, RequireChecksum: true}); err == nil {
		t.Fatal("expected missing checksum rejection when RequireChecksum=true")
	}
	if msg, err := ParseNMEAMessage(noCsum, &NMEAParseOptions{AllowProprietary: true, RequireChecksum: false}); err != nil || msg.ChecksumPresent {
		t.Fatalf("unexpected lenient no-checksum parse: %+v %v", msg, err)
	}

	// WriteNMEAVTG and WriteNMEAGST + re-parse verification.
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
	if !strings.HasPrefix(vtgOut, "$GNVTG,") {
		t.Fatalf("unexpected VTG output: %q", vtgOut)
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
	if !strings.HasPrefix(gstOut, "$GPGST,172814.0,") {
		t.Fatalf("unexpected GST output: %q", gstOut)
	}
	parsedGST, err := ParseNMEAMessage([]byte(gstOut), &NMEAParseOptions{AllowProprietary: true, RequireChecksum: true})
	if err != nil || parsedGST.Body.Kind != "gst" || parsedGST.Body.GST == nil {
		t.Fatalf("re-parsed GST failed: %+v %v", parsedGST.Body, err)
	}

	// Blank fields and invalid talker checks.
	if blankVTG, err := WriteNMEAVTG(NMEAVTGWriteOptions{Talker: "GP"}); err != nil || !strings.HasPrefix(blankVTG, "$GPVTG,") {
		t.Fatalf("blank VTG failed: %q %v", blankVTG, err)
	}
	if _, err := WriteNMEAVTG(NMEAVTGWriteOptions{Talker: "INVALID"}); err == nil {
		t.Fatal("expected invalid VTG talker error")
	}
	if _, err := WriteNMEAGST(NMEAGSTWriteOptions{Talker: "GP", Time: strPtr("badtime")}); err == nil {
		t.Fatal("expected invalid GST time error")
	}
}
