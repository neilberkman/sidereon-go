//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestOrbitMessageIsReadAndWrittenAsData(t *testing.T) {
	kvn, xml := readPositioningFixture(t, "oem/gps.kvn"), readPositioningFixture(t, "oem/gps.xml")
	message := orbitalResource[*OEM](t)(ParseOEMKVN(kvn))
	data := orbitalResult[OEMData](t)(message.Snapshot())
	if len(data.Segments) != 1 || len(data.Segments[0].States) != 3 || len(data.Segments[0].Covariances) != 1 {
		t.Fatalf("data %+v", data)
	}
	segment := data.Segments[0]
	if segment.Metadata.UseableStartTime == nil || segment.Metadata.Interpolation == nil || *segment.Metadata.Interpolation != "LAGRANGE" ||
		segment.Metadata.InterpolationDegree == nil || *segment.Metadata.InterpolationDegree != 5 ||
		segment.States[0].AccelerationKmPerS2 != nil || *segment.States[2].AccelerationKmPerS2 != [3]float64{0.000001, -0.000002, 0.000003} {
		t.Errorf("segment %+v", segment)
	}
	written := orbitalResource[*OEM](t)(NewOEMFromData(data))
	if got, want := orbitalResult[[]byte](t)(written.ToKVN()), orbitalResult[[]byte](t)(message.ToKVN()); !bytes.Equal(got, want) {
		t.Errorf("message\n%s\nwant\n%s", got, want)
	}
	if fromXML := orbitalResource[*OEM](t)(ParseOEMXML(xml)); len(orbitalResult[OEMData](t)(fromXML.Snapshot()).Segments[0].States) != 3 {
		t.Error("states of the XML message")
	}
	states := orbitalResult[[]OrbitMessageState](t)(message.SegmentStates(0))
	for i, state := range states {
		own := segment.States[i]
		if state.PositionKm != own.PositionKm || state.VelocityKmPerS != own.VelocityKmPerS || state.HasAcceleration != (own.AccelerationKmPerS2 != nil) {
			t.Errorf("state %d: %+v, want %+v", i, state, own)
		}
	}
	covariances := orbitalResult[[]Covariance6](t)(message.SegmentCovariances(0))
	triangle := segment.Covariances[0].LowerTriangle
	if len(covariances) != 1 || covariances[0].Values[1][0] != triangle[1] || covariances[0].Values[0][1] != triangle[1] || covariances[0].Values[5][5] != triangle[20] {
		t.Errorf("covariances %+v, want %v", covariances, triangle)
	}
	requireStatusCode(t, "segment", second(message.SegmentStates(1)), StatusInvalidArgument)
	if second(message.SegmentCovariances(-1)) == nil {
		t.Error("covariances of the segment -1")
	}

	data.Segments[0].States[0].PositionKm[1] = math.NaN()
	requireStatusCode(t, "not finite", second(NewOEMFromData(data)), StatusInvalidArgument)
	data.Segments[0].States[0].PositionKm[1] = 0
	data.Segments[0].Metadata.ObjectName = "\xff"
	requireStatusCode(t, "not UTF-8", second(NewOEMFromData(data)), StatusInvalidArgument)
}

func TestParameterMessageIsReadAndWrittenAsData(t *testing.T) {
	message := orbitalResource[*OPM](t)(ParseOPMKVN(readPositioningFixture(t, "opm/osprey.kvn")))
	data := orbitalResult[OPMData](t)(message.Snapshot())
	if data.State.PositionKm != ([3]float64{6878.137, -120.25, 410.75}) || data.State.VelocityKmPerS != ([3]float64{0.125, 7.612, 1.034}) ||
		data.Keplerian == nil || data.Keplerian.Anomaly.TrueDeg == nil || *data.Keplerian.Anomaly.TrueDeg != 42 || data.Keplerian.Anomaly.MeanDeg != nil ||
		data.Spacecraft == nil || *data.Spacecraft.MassKg != 425 || data.Covariance == nil || len(data.Maneuvers) != 2 {
		t.Errorf("data %+v", data)
	}
	written := orbitalResource[*OPM](t)(NewOPMFromData(data))
	if got, want := orbitalResult[[]byte](t)(written.ToXML()), orbitalResult[[]byte](t)(message.ToXML()); !bytes.Equal(got, want) {
		t.Errorf("message\n%s\nwant\n%s", got, want)
	}
	state := orbitalResult[OrbitMessageState](t)(message.State())
	if state.PositionKm != data.State.PositionKm || state.VelocityKmPerS != data.State.VelocityKmPerS || state.HasAcceleration {
		t.Errorf("state %+v", state)
	}
	covariance := orbitalResult[*Covariance6](t)(message.Covariance())
	if covariance == nil || covariance.Values[2][1] != data.Covariance.LowerTriangle[4] {
		t.Errorf("covariance %+v", covariance)
	}
	data.Covariance = nil
	data.Maneuvers = data.Maneuvers[:0]
	bare := orbitalResource[*OPM](t)(NewOPMFromData(data))
	if covariance := orbitalResult[*Covariance6](t)(bare.Covariance()); covariance != nil {
		t.Errorf("covariance %+v of a message without one", covariance)
	}
	if again := orbitalResult[OPMData](t)(bare.Snapshot()); !reflect.DeepEqual(again, data) {
		t.Errorf("data %+v, want %+v", again, data)
	}
	mean := 41.0
	data.Keplerian.Anomaly.MeanDeg = &mean
	requireStatusCode(t, "both anomalies", second(NewOPMFromData(data)), StatusInvalidArgument)
}

func TestConjunctionMessageIsReadAndWrittenAsData(t *testing.T) {
	message := orbitalResource[*CDM](t)(ParseCDMKVN(cdmKVNFixtureData))
	data := orbitalResult[CDMData](t)(message.Snapshot())
	written := orbitalResource[*CDM](t)(NewCDMFromData(data))
	if got, want := orbitalResult[[]byte](t)(written.ToKVN()), orbitalResult[[]byte](t)(message.ToKVN()); !bytes.Equal(got, want) {
		t.Errorf("message\n%s\nwant\n%s", got, want)
	}
	first := orbitalResult[CDMObject](t)(message.Object(1))
	if data.Object1.State != ([2][3]float64{first.PositionKm, first.VelocityKmPerS}) || data.Object1.CovarianceRTN != first.CovarianceRTN {
		t.Errorf("object %+v, want %+v", data.Object1, first)
	}
	name := "OWN OBJECT"
	data.Object1.ObjectName = &name
	changed := orbitalResource[*CDM](t)(NewCDMFromData(data))
	if text := string(orbitalResult[[]byte](t)(changed.ToKVN())); !strings.Contains(text, name) {
		t.Errorf("no changed name in\n%s", text)
	}
	relative := orbitalResult[CDMRelativeState](t)(message.RelativeState())
	want := CDMRelativeState{MissDistanceM: *data.MissDistanceM, RelativeSpeedMPerS: *data.RelativeSpeedMPerS}
	for axis := range 3 {
		want.PositionRTNM[axis], want.VelocityRTNMPerS[axis] = *data.RelativePositionRTNM[axis], *data.RelativeVelocityRTNMPerS[axis]
	}
	if relative != want {
		t.Errorf("relative state %+v", relative)
	}
	for label, call := range map[string]func() error{
		"CDM": func() error { return second((*CDM)(nil).Snapshot()) },
		"OEM": func() error { return second((&OEM{}).Snapshot()) },
		"OPM": func() error { return second((*OPM)(nil).State()) },
	} {
		if err := call(); err != ErrClosed {
			t.Errorf("no %s: %v", label, err)
		}
	}
}
