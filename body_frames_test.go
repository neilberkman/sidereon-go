//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"sidereon.dev/go/v4/internal/native"
)

// The expected values come from the engine itself: scripts/orbital-fixtures
// (dynamics.py --body-frames) evaluates the same inputs with sidereon-core.
const bodyFrameET = 755_000_000.5

type jsonTree = map[string]any

func loadEngineFixture(t *testing.T, name string) jsonTree {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "orbital", "4.7", name))
	if err != nil {
		t.Fatal(err)
	}
	var out jsonTree
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func jsonAt(t *testing.T, value any, path ...any) any {
	t.Helper()
	for _, step := range path {
		switch key := step.(type) {
		case string:
			object, ok := value.(map[string]any)
			if !ok {
				t.Fatalf("path %v: %T is not an object", path, value)
			}
			value = object[key]
		case int:
			array, ok := value.([]any)
			if !ok || key >= len(array) {
				t.Fatalf("path %v: %T has no element %d", path, value, key)
			}
			value = array[key]
		}
	}
	return value
}

func jsonBits(t *testing.T, value any) uint64 {
	t.Helper()
	text, ok := value.(string)
	if !ok {
		t.Fatalf("%v is not a bit string", value)
	}
	bits, err := strconv.ParseUint(text, 16, 64)
	if err != nil {
		t.Fatal(err)
	}
	return bits
}

func jsonFloat(t *testing.T, value any) float64 {
	t.Helper()
	return math.Float64frombits(jsonBits(t, value))
}

func jsonInt(t *testing.T, value any) int64 {
	t.Helper()
	number, ok := value.(float64)
	if !ok {
		t.Fatalf("%v is not a number", value)
	}
	return int64(number)
}

func jsonVec3(t *testing.T, value any) [3]float64 {
	t.Helper()
	items := value.([]any)
	if len(items) != 3 {
		t.Fatalf("vector has %d elements", len(items))
	}
	return [3]float64{jsonFloat(t, items[0]), jsonFloat(t, items[1]), jsonFloat(t, items[2])}
}

func requireBits(t *testing.T, label string, got []float64, want any) {
	t.Helper()
	items, ok := want.([]any)
	if !ok || len(items) != len(got) {
		t.Fatalf("%s: %d values, want %v", label, len(got), want)
	}
	for i, value := range got {
		if math.Float64bits(value) != jsonBits(t, items[i]) {
			t.Fatalf("%s[%d] = %.17g (%016x), want %v", label, i, value, math.Float64bits(value), items[i])
		}
	}
}

func requireBit(t *testing.T, label string, got float64, want any) {
	t.Helper()
	if math.Float64bits(got) != jsonBits(t, want) {
		t.Fatalf("%s = %.17g (%016x), want %v", label, got, math.Float64bits(got), want)
	}
}

func flat3(m [3][3]float64) []float64 {
	return []float64{m[0][0], m[0][1], m[0][2], m[1][0], m[1][1], m[1][2], m[2][0], m[2][1], m[2][2]}
}

func flat6(m [6][6]float64) []float64 {
	out := make([]float64, 0, 36)
	for _, row := range m {
		out = append(out, row[:]...)
	}
	return out
}

// engineKindFromDebug converts the engine's Debug variant name to the
// snake_case kind of the C error envelope.
func engineKindFromDebug(debug string) string {
	name := debug
	if i := strings.IndexAny(name, " ({"); i >= 0 {
		name = name[:i]
	}
	var out strings.Builder
	for i, r := range name {
		if unicode.IsUpper(r) {
			if i > 0 {
				out.WriteByte('_')
			}
			r = unicode.ToLower(r)
		}
		out.WriteRune(r)
	}
	return out.String()
}

func requireEngineError(t *testing.T, label string, err error, family EngineErrorFamily, kind string) StatusError {
	t.Helper()
	var status *StatusError
	if !errors.As(err, &status) || status.Engine == nil {
		t.Fatalf("%s: error %T %v carries no engine error", label, err, err)
	}
	if status.Engine.Family != family || status.Engine.Kind != kind {
		t.Fatalf("%s: engine error %s/%s, want %s/%s (%v)", label, status.Engine.FamilyName, status.Engine.Kind, family.Name(), kind, err)
	}
	return *status
}

func requireFrameJSON(t *testing.T, label string, got BodyFixedFrame, want any) {
	t.Helper()
	w := want.(map[string]any)
	if int64(got.Kind) != jsonInt(t, w["kind"]) || int64(got.BodyID) != jsonInt(t, w["body_id"]) {
		t.Fatalf("%s: frame %+v, want %v", label, got, want)
	}
	switch got.Kind {
	case BodyFixedFrameIAU:
		if int64(got.IAUBody) != jsonInt(t, w["iau_body"]) {
			t.Fatalf("%s: frame %+v, want %v", label, got, want)
		}
	case BodyFixedFrameMoonPA, BodyFixedFrameMoonME:
		if int64(got.MoonSeries) != jsonInt(t, w["moon_series"]) {
			t.Fatalf("%s: frame %+v, want %v", label, got, want)
		}
	case BodyFixedFramePCK:
		if int64(got.PCKFrameID) != jsonInt(t, w["pck_frame_id"]) {
			t.Fatalf("%s: frame %+v, want %v", label, got, want)
		}
	}
}

func requireOrientationJSON(t *testing.T, label string, o *BodyOrientation, want any) {
	t.Helper()
	info, err := o.Info()
	if err != nil {
		t.Fatalf("%s: %v", label, err)
	}
	requireFrameJSON(t, label+".frame", info.Frame, jsonAt(t, want, "frame"))
	requireBit(t, label+".et", info.ETTDBS, jsonAt(t, want, "et"))
	requireBits(t, label+".rotation", flat3(info.RotationICRFToFixed), jsonAt(t, want, "rotation"))
	requireBits(t, label+".rate", flat3(info.RotationRateICRFToFixed), jsonAt(t, want, "rate"))
	xform, err := o.StateTransform6x6()
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, label+".xform", flat6(xform), jsonAt(t, want, "xform"))
	icrf, err := o.AngularVelocityICRFRadS()
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, label+".av_icrf", icrf[:], jsonAt(t, want, "av_icrf"))
	fixed, err := o.AngularVelocityFixedRadS()
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, label+".av_fixed", fixed[:], jsonAt(t, want, "av_fixed"))
}

func requireTransformJSON(t *testing.T, label string, got PCKTransform, want any) {
	t.Helper()
	if int64(got.FrameID) != jsonInt(t, jsonAt(t, want, "frame_id")) || int64(got.BaseFrameID) != jsonInt(t, jsonAt(t, want, "base_frame_id")) {
		t.Fatalf("%s: frames %d/%d, want %v", label, got.FrameID, got.BaseFrameID, want)
	}
	requireBit(t, label+".et", got.ETTDBS, jsonAt(t, want, "et"))
	requireBits(t, label+".rotation", flat3(got.Rotation), jsonAt(t, want, "rotation"))
	requireBits(t, label+".rate", flat3(got.RotationRate), jsonAt(t, want, "rate"))
	requireBits(t, label+".xform", flat6(got.StateTransform6x6), jsonAt(t, want, "xform"))
	requireBits(t, label+".av_base", got.AngularVelocityBaseRadS[:], jsonAt(t, want, "av_base"))
}

func requirePositionJSON(t *testing.T, label string, got BodyFixedPositionKm, want any) {
	t.Helper()
	requireFrameJSON(t, label+".frame", got.Frame, jsonAt(t, want, "frame"))
	requireBits(t, label+".position", got.PositionKm[:], jsonAt(t, want, "position"))
}

func requireStateJSON(t *testing.T, label string, got BodyFixedStateKm, want any) {
	t.Helper()
	requireFrameJSON(t, label+".frame", got.Frame, jsonAt(t, want, "frame"))
	requireBits(t, label+".position", got.PositionKm[:], jsonAt(t, want, "position"))
	requireBits(t, label+".velocity", got.VelocityKmS[:], jsonAt(t, want, "velocity"))
}

func mustFrame(t *testing.T) func(BodyFixedFrame, error) BodyFixedFrame {
	t.Helper()
	return func(frame BodyFixedFrame, err error) BodyFixedFrame {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return frame
	}
}

func mustPosition(t *testing.T, frame BodyFixedFrame, position [3]float64) BodyFixedPositionKm {
	t.Helper()
	out, err := NewBodyFixedPositionKm(frame, position)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func readBodyFrameKernel(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "body_frames", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestBodyFrameConstantsMatchHeader(t *testing.T) {
	if !native.BodyFrameConstantsMatchHeader() {
		t.Fatal("body-frame constants disagree with the vendored C header")
	}
	if IAUBodyCount != 61 || NAIFMoonID != 301 || MoonMeanRadiusKm != 1737.4 ||
		MoonPADE421FrameID != 31006 || MoonMEDE421FrameID != 31007 || MoonPADE440FrameID != 31008 || MoonMEDE440ME421FrameID != 31009 {
		t.Fatal("unexpected body-frame constant")
	}
}

func TestIAUBodyOrientationsBitExact(t *testing.T) {
	golden := loadEngineFixture(t, "body_frames.json")
	bodies, err := IAUBodies()
	if err != nil {
		t.Fatal(err)
	}
	naif := jsonAt(t, golden, "iau_all_naif").([]any)
	if len(bodies) != len(naif) || len(bodies) != IAUBodyCount {
		t.Fatalf("IAUBodies() has %d bodies, want %d", len(bodies), len(naif))
	}
	for i, body := range bodies {
		if IAUBody(i) != body {
			t.Fatalf("IAUBodies()[%d] = %d", i, body)
		}
		want := jsonAt(t, golden, "iau", "bodies", i)
		info, err := body.Info()
		if err != nil {
			t.Fatal(err)
		}
		if int64(info.NAIFID) != jsonInt(t, naif[i]) || info.Name != jsonAt(t, want, "name") || info.IAUFrameName != jsonAt(t, want, "frame_name") ||
			info.IsRetrograde != jsonAt(t, want, "retrograde") || int64(info.PositiveLongitudeSense) != jsonInt(t, jsonAt(t, want, "sense")) || info.Body != body {
			t.Fatalf("%d.Info() = %+v, want %v", body, info, want)
		}
		requireBits(t, info.Name+".radii", info.RadiiKm[:], jsonAt(t, want, "radii"))
		requireFrameJSON(t, info.Name+".frame", info.Frame, map[string]any{"kind": 0.0, "iau_body": float64(i), "body_id": naif[i]})
		fromID, err := IAUBodyFromNAIFID(info.NAIFID)
		if err != nil || fromID != body {
			t.Fatalf("IAUBodyFromNAIFID(%d) = %d, %v", info.NAIFID, fromID, err)
		}
		sense, err := PositiveLongitudeSenseForIAUBody(body)
		if err != nil || int64(sense) != jsonInt(t, jsonAt(t, want, "sense")) {
			t.Fatalf("PositiveLongitudeSenseForIAUBody(%s) = %d, %v", info.Name, sense, err)
		}
		ellipsoid, err := BodyEllipsoidFromIAUBody(body)
		if err != nil {
			t.Fatal(err)
		}
		requireBits(t, info.Name+".ellipsoid", []float64{ellipsoid.AKm, ellipsoid.BKm, ellipsoid.CKm}, jsonAt(t, want, "ellipsoid"))
		angles, err := IAUOrientationAnglesAt(body, bodyFrameET)
		if err != nil {
			t.Fatal(err)
		}
		if angles.Body != body || angles.ETTDBS != bodyFrameET {
			t.Fatalf("%s angles = %+v", info.Name, angles)
		}
		requireBits(t, info.Name+".angles", []float64{angles.PoleRARad, angles.PoleDecRad, angles.PrimeMeridianRad, angles.PoleRARateRadS, angles.PoleDecRateRadS, angles.PrimeMeridianRateRadS, angles.PoleRA0To2PiRad, angles.PrimeMeridian0To2PiRad}, jsonAt(t, want, "angles"))
		o, err := IAUOrientation(body, bodyFrameET)
		if err != nil {
			t.Fatal(err)
		}
		oi, err := o.Info()
		if err != nil {
			t.Fatal(err)
		}
		requireBits(t, info.Name+".rotation", flat3(oi.RotationICRFToFixed), jsonAt(t, want, "rotation"))
		requireBits(t, info.Name+".rate", flat3(oi.RotationRateICRFToFixed), jsonAt(t, want, "rate"))
		_ = o.Close()
	}
	for i, detail := range jsonAt(t, golden, "iau", "detail").([]any) {
		body, err := IAUBodyFromNAIFID(int32(jsonInt(t, jsonAt(t, detail, "naif_id"))))
		if err != nil {
			t.Fatal(err)
		}
		o, err := IAUOrientation(body, jsonFloat(t, jsonAt(t, detail, "et")))
		if err != nil {
			t.Fatal(err)
		}
		requireOrientationJSON(t, "detail"+strconv.Itoa(i), o, jsonAt(t, detail, "orientation"))
		_ = o.Close()
	}
	byID, err := IAUOrientationByNAIFID(499, bodyFrameET)
	if err != nil {
		t.Fatal(err)
	}
	requireOrientationJSON(t, "by_naif_499", byID, jsonAt(t, golden, "iau", "by_naif_499"))
	_ = byID.Close()

	// Error paths keep the engine family, kind, and fields.
	_, err = IAUOrientationByNAIFID(12345, bodyFrameET)
	status := requireEngineError(t, "unknown NAIF", err, EngineErrorFamilyBodyFrame, engineKindFromDebug(jsonAt(t, golden, "iau", "unknown_naif_12345").(string)))
	if status.Engine.TypedFields["naif_id"].Number != "12345" {
		t.Fatalf("unknown_body fields = %s", status.Engine.Fields)
	}
	var bodyFrameErr *BodyFrameError
	if !errors.As(err, &bodyFrameErr) {
		t.Fatalf("unknown NAIF error %T is not a BodyFrameError", err)
	}
	if _, err := IAUBodyFromNAIFID(12345); err == nil {
		t.Fatal("IAUBodyFromNAIFID accepted an unknown body")
	} else {
		requireEngineError(t, "IAUBodyFromNAIFID", err, EngineErrorFamilyBodyFrame, "unknown_body")
	}
	_, err = IAUOrientationAnglesAt(IAUBodyMars, math.NaN())
	status = requireEngineError(t, "NaN epoch", err, EngineErrorFamilyBodyFrame, engineKindFromDebug(jsonAt(t, golden, "iau", "nan_epoch").(string)))
	if status.Engine.TypedFields["field"].String != "et_tdb_s" {
		t.Fatalf("NaN epoch fields = %s", status.Engine.Fields)
	}
	if _, err := IAUOrientation(IAUBody(61), bodyFrameET); err == nil {
		t.Fatal("IAUOrientation accepted body 61")
	}
	if _, err := (IAUBody(99)).Info(); err == nil {
		t.Fatal("Info accepted body 99")
	}
}

func TestBodyOrientationTransformsAndFrameTags(t *testing.T) {
	golden := loadEngineFixture(t, "body_frames.json")
	mars, err := IAUOrientation(IAUBodyMars, bodyFrameET)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = mars.Close() }()
	marsFrame := mustFrame(t)(IAUBodyFixedFrame(IAUBodyMars))
	earthFrame := mustFrame(t)(IAUBodyFixedFrame(IAUBodyEarth))
	fixed := mustPosition(t, marsFrame, [3]float64{3396.19, -12.5, 1.25e3})
	fixedState, err := NewBodyFixedStateKm(marsFrame, [3]float64{3396.19, -12.5, 1.25e3}, [3]float64{0.0125, -0.24, 0.003})
	if err != nil {
		t.Fatal(err)
	}
	inertial, err := NewBodyInertialPositionKm(499, [3]float64{-1200.5, 2500.25, 3000.0})
	if err != nil {
		t.Fatal(err)
	}
	inertialState, err := NewBodyInertialStateKm(499, [3]float64{-1200.5, 2500.25, 3000.0}, [3]float64{0.5, -0.25, 0.125})
	if err != nil {
		t.Fatal(err)
	}
	want := jsonAt(t, golden, "transforms")
	toICRF, err := mars.BodyFixedToICRFPosition(fixed)
	if err != nil {
		t.Fatal(err)
	}
	if int64(toICRF.CenterBodyID) != jsonInt(t, jsonAt(t, want, "body_fixed_to_icrf", "center")) {
		t.Fatalf("center = %d", toICRF.CenterBodyID)
	}
	requireBits(t, "body_fixed_to_icrf", toICRF.PositionKm[:], jsonAt(t, want, "body_fixed_to_icrf", "position"))
	toICRFState, err := mars.BodyFixedToICRFState(fixedState)
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, "body_fixed_to_icrf_state.position", toICRFState.PositionKm[:], jsonAt(t, want, "body_fixed_to_icrf_state", "position"))
	requireBits(t, "body_fixed_to_icrf_state.velocity", toICRFState.VelocityKmS[:], jsonAt(t, want, "body_fixed_to_icrf_state", "velocity"))
	toFixed, err := mars.ICRFToBodyFixedPosition(inertial)
	if err != nil {
		t.Fatal(err)
	}
	requirePositionJSON(t, "icrf_to_body_fixed", toFixed, jsonAt(t, want, "icrf_to_body_fixed"))
	toFixedState, err := mars.ICRFToBodyFixedState(inertialState)
	if err != nil {
		t.Fatal(err)
	}
	requireStateJSON(t, "icrf_to_body_fixed_state", toFixedState, jsonAt(t, want, "icrf_to_body_fixed_state"))

	// A position keeps its frame: mixing Earth and Mars frames is a typed error.
	wrongFrame := mustPosition(t, earthFrame, [3]float64{1, 2, 3})
	_, err = mars.BodyFixedToICRFPosition(wrongFrame)
	status := requireEngineError(t, "frame mismatch", err, EngineErrorFamilyBodyFrame, engineKindFromDebug(jsonAt(t, want, "frame_mismatch").(string)))
	var fields struct {
		Expected map[string]any `json:"expected"`
		Actual   map[string]any `json:"actual"`
	}
	if err := status.Engine.UnmarshalFields(&fields); err != nil || fields.Expected == nil || fields.Actual == nil {
		t.Fatalf("frame mismatch fields = %s (%v)", status.Engine.Fields, err)
	}
	wrongStateFrame := fixedState
	wrongStateFrame.Frame = earthFrame
	if _, err := mars.BodyFixedToICRFState(wrongStateFrame); err == nil {
		t.Fatal("BodyFixedToICRFState accepted an Earth-frame state")
	} else {
		requireEngineError(t, "state frame mismatch", err, EngineErrorFamilyBodyFrame, "frame_mismatch")
	}
	wrongCenter, err := NewBodyInertialPositionKm(399, [3]float64{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	_, err = mars.ICRFToBodyFixedPosition(wrongCenter)
	status = requireEngineError(t, "center mismatch", err, EngineErrorFamilyBodyFrame, engineKindFromDebug(jsonAt(t, want, "center_mismatch").(string)))
	if status.Engine.TypedFields["expected"].Number != "499" || status.Engine.TypedFields["actual"].Number != "399" {
		t.Fatalf("center mismatch fields = %s", status.Engine.Fields)
	}
	_, err = NewBodyFixedPositionKm(marsFrame, [3]float64{math.NaN(), 0, 0})
	requireEngineError(t, "non-finite position", err, EngineErrorFamilyBodyFrame, engineKindFromDebug(jsonAt(t, want, "nonfinite_position").(string)))

	// Frame tags: unused selectors are refused, and the center is checked.
	if frame, err := PCKBodyFixedFrame(31008, 301); err != nil || frame.Kind != BodyFixedFramePCK || frame.PCKFrameID != 31008 || frame.BodyID != 301 {
		t.Fatalf("PCKBodyFixedFrame = %+v, %v", frame, err)
	}
	if id, err := marsFrame.CenterBodyID(); err != nil || id != 499 {
		t.Fatalf("CenterBodyID = %d, %v", id, err)
	}
	bad := marsFrame
	bad.MoonSeries = MoonFrameSeriesDE440
	if _, err := bad.CenterBodyID(); err == nil {
		t.Fatal("CenterBodyID accepted an IAU frame with a lunar series")
	}
	bad = marsFrame
	bad.BodyID = 399
	if _, err := NewBodyFixedPositionKm(bad, [3]float64{1, 2, 3}); err == nil {
		t.Fatal("NewBodyFixedPositionKm accepted a Mars frame centered on Earth")
	}
	if _, err := IAUBodyFixedFrame(IAUBody(77)); err == nil {
		t.Fatal("IAUBodyFixedFrame accepted body 77")
	}
	if _, err := MoonPABodyFixedFrame(MoonFrameSeries(5)); err == nil {
		t.Fatal("MoonPABodyFixedFrame accepted series 5")
	}

	// Closed and nil handles return ErrClosed instead of stopping the process.
	if err := mars.Close(); err != nil {
		t.Fatal(err)
	}
	if err := mars.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := mars.Info(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed Info error = %v", err)
	}
	var nilOrientation *BodyOrientation
	if _, err := nilOrientation.BodyFixedToICRFPosition(fixed); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil orientation error = %v", err)
	}
	if _, err := MoonPAToMEOrientation(nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil MoonPAToMEOrientation error = %v", err)
	}
}

func TestBinaryPCKKernelsBitExact(t *testing.T) {
	golden := loadEngineFixture(t, "body_frames.json")
	for i, want := range jsonAt(t, golden, "pck", "kernels").([]any) {
		name := jsonAt(t, want, "file").(string)
		var pck *BinaryPCK
		var err error
		if i%2 == 0 {
			pck, err = ParseBinaryPCK(readBodyFrameKernel(t, name))
		} else {
			pck, err = LoadBinaryPCK(filepath.Join("testdata", "body_frames", name))
		}
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		record, err := pck.FileRecord()
		if err != nil {
			t.Fatal(err)
		}
		r := jsonAt(t, want, "record")
		if record.IDWord != jsonAt(t, r, "id_word") || record.FileType != jsonAt(t, r, "file_type") ||
			int64(record.DoubleComponents) != jsonInt(t, jsonAt(t, r, "nd")) || int64(record.IntegerComponents) != jsonInt(t, jsonAt(t, r, "ni")) ||
			record.InternalName != jsonAt(t, r, "internal_name") || int64(record.ForwardRecord) != jsonInt(t, jsonAt(t, r, "forward")) ||
			int64(record.BackwardRecord) != jsonInt(t, jsonAt(t, r, "backward")) || int64(record.FreeAddress) != jsonInt(t, jsonAt(t, r, "free")) ||
			record.BinaryFormat != jsonAt(t, r, "binary_format") || record.ByteOrder != DAFByteOrderLittleEndian {
			t.Fatalf("%s: FileRecord = %+v, want %v", name, record, r)
		}
		segments, err := pck.Segments()
		if err != nil {
			t.Fatal(err)
		}
		wantSegments := jsonAt(t, want, "segments").([]any)
		if len(segments) != len(wantSegments) {
			t.Fatalf("%s: %d segments, want %d", name, len(segments), len(wantSegments))
		}
		for j, s := range segments {
			w := wantSegments[j]
			if s.Name != jsonAt(t, w, "name") || int64(s.FrameID) != jsonInt(t, jsonAt(t, w, "frame_id")) || int64(s.BaseFrameID) != jsonInt(t, jsonAt(t, w, "base_frame_id")) ||
				int64(s.DataType) != jsonInt(t, jsonAt(t, w, "data_type")) || int64(s.StartAddress) != jsonInt(t, jsonAt(t, w, "start_address")) || int64(s.EndAddress) != jsonInt(t, jsonAt(t, w, "end_address")) {
				t.Fatalf("%s segment %d = %+v, want %v", name, j, s, w)
			}
			requireBit(t, name+".start", s.StartET, jsonAt(t, w, "start"))
			requireBit(t, name+".stop", s.StopET, jsonAt(t, w, "stop"))
		}
		et := jsonFloat(t, jsonAt(t, want, "et"))
		frameID := segments[0].FrameID
		raw, err := pck.RawTransform(frameID, et)
		if err != nil {
			t.Fatal(err)
		}
		requireTransformJSON(t, name+".raw", raw, jsonAt(t, want, "raw"))
		fromJ2000, err := pck.TransformFromInertialFrame(frameID, 1, et)
		if err != nil {
			t.Fatal(err)
		}
		requireTransformJSON(t, name+".from_j2000", fromJ2000, jsonAt(t, want, "from_j2000"))
		fromEcliptic, err := pck.TransformFromInertialFrame(frameID, 17, et)
		if err != nil {
			t.Fatal(err)
		}
		requireTransformJSON(t, name+".from_eclipj2000", fromEcliptic, jsonAt(t, want, "from_eclipj2000"))
		o, err := pck.Orientation(frameID, int32(jsonInt(t, jsonAt(t, want, "center"))), et)
		if err != nil {
			t.Fatal(err)
		}
		requireOrientationJSON(t, name+".orientation", o, jsonAt(t, want, "orientation"))
		_ = o.Close()

		_, err = pck.RawTransform(99_999, et)
		status := requireEngineError(t, name+" unknown frame", err, EngineErrorFamilyPCK, engineKindFromDebug(jsonAt(t, want, "unknown_frame").(string)))
		if status.Engine.TypedFields["frame_id"].Number != "99999" {
			t.Fatalf("unknown frame fields = %s", status.Engine.Fields)
		}
		var pckErr *PCKError
		if !errors.As(err, &pckErr) {
			t.Fatalf("unknown frame error %T is not a PCKError", err)
		}
		_, err = pck.RawTransform(frameID, segments[0].StopET+4.0e9)
		requireEngineError(t, name+" coverage", err, EngineErrorFamilyPCK, engineKindFromDebug(jsonAt(t, want, "coverage_gap").(string)))
		_, err = pck.TransformFromInertialFrame(frameID, 100_001, et)
		requireEngineError(t, name+" non-inertial", err, EngineErrorFamilyPCK, engineKindFromDebug(jsonAt(t, want, "non_inertial").(string)))
		if err := pck.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := pck.Segments(); !errors.Is(err, ErrClosed) {
			t.Fatalf("closed Segments error = %v", err)
		}
	}

	pool, err := NewBinaryPCKKernels()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = pool.Close() }()
	if err := pool.PushBytes(readBodyFrameKernel(t, "moon_pa_de421_excerpt.bpc")); err != nil {
		t.Fatal(err)
	}
	de440, err := ParseBinaryPCK(readBodyFrameKernel(t, "moon_pa_de440_excerpt.bpc"))
	if err != nil {
		t.Fatal(err)
	}
	if err := pool.Push(de440); err != nil {
		t.Fatal(err)
	}
	_ = de440.Close()
	if err := pool.Load(filepath.Join("testdata", "body_frames", "earth_itrf93_excerpt.bpc")); err != nil {
		t.Fatal(err)
	}
	want := jsonAt(t, golden, "pck", "pool")
	if n, err := pool.Len(); err != nil || int64(n) != jsonInt(t, jsonAt(t, want, "len")) {
		t.Fatalf("pool Len = %d, %v", n, err)
	}
	for _, c := range []struct {
		key   string
		frame int32
	}{{"raw_31008", 31008}, {"raw_31006", 31006}} {
		v, err := pool.RawTransform(c.frame, bodyFrameET)
		if err != nil {
			t.Fatal(err)
		}
		requireTransformJSON(t, "pool."+c.key, v, jsonAt(t, want, c.key))
	}
	fromJ2000, err := pool.TransformFromInertialFrame(3000, 1, bodyFrameET)
	if err != nil {
		t.Fatal(err)
	}
	requireTransformJSON(t, "pool.from_j2000_3000", fromJ2000, jsonAt(t, want, "from_j2000_3000"))
	earth, err := pool.Orientation(3000, 399, bodyFrameET)
	if err != nil {
		t.Fatal(err)
	}
	requireOrientationJSON(t, "pool.orientation_3000", earth, jsonAt(t, want, "orientation_3000"))
	_ = earth.Close()
	_, err = pool.RawTransform(99_999, bodyFrameET)
	requireEngineError(t, "pool unknown frame", err, EngineErrorFamilyPCK, engineKindFromDebug(jsonAt(t, want, "unknown_frame").(string)))
	if err := pool.Push(de440); !errors.Is(err, ErrClosed) {
		t.Fatalf("Push of a closed kernel = %v", err)
	}
	if err := pool.PushBytes([]byte("DAF/SPK garbage")); err == nil {
		t.Fatal("PushBytes accepted garbage")
	}
	if n, err := pool.Len(); err != nil || n != 3 {
		t.Fatalf("pool Len after refused pushes = %d, %v", n, err)
	}

	_, err = ParseBinaryPCK([]byte("DAF/SPK garbage"))
	status := requireEngineError(t, "garbage", err, EngineErrorFamilyPCK, engineKindFromDebug(jsonAt(t, golden, "pck", "garbage").(string)))
	if status.Engine.TypedFields["needed"].Number != "1024" || status.Engine.TypedFields["actual"].Number != "15" {
		t.Fatalf("garbage fields = %s", status.Engine.Fields)
	}
	_, err = ParseBinaryPCK(nil)
	requireEngineError(t, "empty", err, EngineErrorFamilyPCK, engineKindFromDebug(jsonAt(t, golden, "pck", "empty").(string)))
	if _, err := LoadBinaryPCK(filepath.Join("testdata", "body_frames", "missing.bpc")); err == nil {
		t.Fatal("LoadBinaryPCK accepted a missing file")
	} else {
		requireEngineError(t, "missing file", err, EngineErrorFamilyPCK, "io")
	}
	if _, err := LoadBinaryPCK("bad\x00path"); err == nil {
		t.Fatal("LoadBinaryPCK accepted an embedded NUL")
	}
}

func TestMoonFramesBitExact(t *testing.T) {
	golden := loadEngineFixture(t, "body_frames.json")
	de440, err := ParseBinaryPCK(readBodyFrameKernel(t, "moon_pa_de440_excerpt.bpc"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = de440.Close() }()
	de421, err := ParseBinaryPCK(readBodyFrameKernel(t, "moon_pa_de421_excerpt.bpc"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = de421.Close() }()
	pool, err := NewBinaryPCKKernels()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = pool.Close() }()
	if err := pool.Push(de421); err != nil {
		t.Fatal(err)
	}
	if err := pool.Push(de440); err != nil {
		t.Fatal(err)
	}
	for i, series := range []MoonFrameSeries{MoonFrameSeriesDE421, MoonFrameSeriesDE440} {
		want := jsonAt(t, golden, "moon", "series", i)
		pck := []*BinaryPCK{de421, de440}[i]
		info, err := series.Info()
		if err != nil {
			t.Fatal(err)
		}
		if info.Series != series || info.PAFrame.Kind != BodyFixedFrameMoonPA || info.MEFrame.Kind != BodyFixedFrameMoonME ||
			info.PAFrame.PCKFrameID != info.PAFrameID || info.MEFrame.PCKFrameID != info.MEFrameID || info.PAFrame.BodyID != NAIFMoonID {
			t.Fatalf("%d.Info() = %+v", series, info)
		}
		paFrame := mustFrame(t)(MoonPABodyFixedFrame(series))
		meFrame := mustFrame(t)(MoonMEBodyFixedFrame(series))
		if paFrame != info.PAFrame || meFrame != info.MEFrame {
			t.Fatalf("frame tags %+v %+v differ from Info %+v", paFrame, meFrame, info)
		}
		paToME, err := MoonPAToMEMatrix(series)
		if err != nil {
			t.Fatal(err)
		}
		requireBits(t, "pa_to_me_matrix", flat3(paToME), jsonAt(t, want, "pa_to_me_matrix"))
		meToPA, err := MoonMEToPAMatrix(series)
		if err != nil {
			t.Fatal(err)
		}
		requireBits(t, "me_to_pa_matrix", flat3(meToPA), jsonAt(t, want, "me_to_pa_matrix"))
		paPosition := mustPosition(t, paFrame, [3]float64{1737.4, -250.5, 600.25})
		mePosition := mustPosition(t, meFrame, [3]float64{-900.0, 1400.5, -350.75})
		got, err := MoonPAToMEPosition(paPosition)
		if err != nil {
			t.Fatal(err)
		}
		requirePositionJSON(t, "pa_to_me_position", got, jsonAt(t, want, "pa_to_me_position"))
		got, err = MoonMEToPAPosition(mePosition)
		if err != nil {
			t.Fatal(err)
		}
		requirePositionJSON(t, "me_to_pa_position", got, jsonAt(t, want, "me_to_pa_position"))
		paState, _ := NewBodyFixedStateKm(paFrame, [3]float64{1737.4, -250.5, 600.25}, [3]float64{0.001, -0.002, 0.0005})
		meState, _ := NewBodyFixedStateKm(meFrame, [3]float64{-900.0, 1400.5, -350.75}, [3]float64{-0.003, 0.0001, 0.002})
		gotState, err := MoonPAToMEState(paState)
		if err != nil {
			t.Fatal(err)
		}
		requireStateJSON(t, "pa_to_me_state", gotState, jsonAt(t, want, "pa_to_me_state"))
		gotState, err = MoonMEToPAState(meState)
		if err != nil {
			t.Fatal(err)
		}
		requireStateJSON(t, "me_to_pa_state", gotState, jsonAt(t, want, "me_to_pa_state"))

		pa, err := MoonPAOrientationFromPCK(pck, series, bodyFrameET)
		if err != nil {
			t.Fatal(err)
		}
		requireOrientationJSON(t, "pa_orientation", pa, jsonAt(t, want, "pa_orientation"))
		me, err := MoonMEOrientationFromPCK(pck, series, bodyFrameET)
		if err != nil {
			t.Fatal(err)
		}
		requireOrientationJSON(t, "me_orientation", me, jsonAt(t, want, "me_orientation"))
		composed, err := MoonPAToMEOrientation(pa)
		if err != nil {
			t.Fatal(err)
		}
		requireOrientationJSON(t, "pa_to_me_orientation", composed, jsonAt(t, want, "pa_to_me_orientation"))
		_ = composed.Close()
		composed, err = MoonMEToPAOrientation(me)
		if err != nil {
			t.Fatal(err)
		}
		requireOrientationJSON(t, "me_to_pa_orientation", composed, jsonAt(t, want, "me_to_pa_orientation"))
		_ = composed.Close()
		fromPool, err := MoonPAOrientationFromKernels(pool, series, bodyFrameET)
		if err != nil {
			t.Fatal(err)
		}
		requireOrientationJSON(t, "pa_from_kernels", fromPool, jsonAt(t, want, "pa_from_kernels"))
		_ = fromPool.Close()
		fromPool, err = MoonMEOrientationFromKernels(pool, series, bodyFrameET)
		if err != nil {
			t.Fatal(err)
		}
		requireOrientationJSON(t, "me_from_kernels", fromPool, jsonAt(t, want, "me_from_kernels"))
		_ = fromPool.Close()

		_, err = MoonPAToMEPosition(mePosition)
		requireEngineError(t, "pa_to_me wrong frame", err, EngineErrorFamilyBodyFrame, engineKindFromDebug(jsonAt(t, want, "pa_to_me_wrong_frame").(string)))
		_, err = MoonPAToMEOrientation(me)
		requireEngineError(t, "pa_to_me orientation wrong frame", err, EngineErrorFamilyBodyFrame, engineKindFromDebug(jsonAt(t, want, "pa_to_me_orientation_wrong_frame").(string)))
		_ = pa.Close()
		_ = me.Close()
	}
	if _, err := MoonPAToMEMatrix(MoonFrameSeries(9)); err == nil {
		t.Fatal("MoonPAToMEMatrix accepted series 9")
	}
	if _, err := MoonPAOrientationFromPCK(nil, MoonFrameSeriesDE440, bodyFrameET); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil kernel error = %v", err)
	}
	if _, err := MoonMEOrientationFromKernels(nil, MoonFrameSeriesDE440, bodyFrameET); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil pool error = %v", err)
	}
}

func TestBodySurfaceGeometryBitExact(t *testing.T) {
	golden := loadEngineFixture(t, "body_frames.json")
	want := jsonAt(t, golden, "surface")
	sphere, err := BodyEllipsoidSphere(1737.4)
	if err != nil {
		t.Fatal(err)
	}
	oblate, err := BodyEllipsoidOblate(3396.19, 3376.2)
	if err != nil {
		t.Fatal(err)
	}
	triaxial, err := BodyEllipsoidTriaxial(13.0, 11.4, 9.1)
	if err != nil {
		t.Fatal(err)
	}
	flattened, err := BodyEllipsoidFromFlattening(6378.137, 1.0/298.257223563)
	if err != nil {
		t.Fatal(err)
	}
	for i, e := range []BodyEllipsoid{sphere, oblate, triaxial, flattened} {
		w := jsonAt(t, want, "ellipsoids", i)
		label := "ellipsoid" + strconv.Itoa(i)
		requireBits(t, label+".axes", []float64{e.AKm, e.BKm, e.CKm}, jsonAt(t, w, "axes"))
		f, err := e.Flattening()
		if err != nil {
			t.Fatal(err)
		}
		requireBit(t, label+".flattening", f, jsonAt(t, w, "flattening"))
		if biaxial, err := e.IsBiaxial(); err != nil || biaxial != jsonAt(t, w, "is_biaxial") {
			t.Fatalf("%s IsBiaxial = %v, %v", label, biaxial, err)
		}
		nearest, altitude, err := e.NearestPoint([3]float64{e.AKm * 1.5, -e.BKm * 0.25, e.CKm * 0.75})
		if err != nil {
			t.Fatal(err)
		}
		requireBits(t, label+".nearest_outside", nearest[:], jsonAt(t, w, "nearest_outside"))
		requireBit(t, label+".altitude_outside", altitude, jsonAt(t, w, "altitude_outside"))
		nearest, altitude, err = e.NearestPoint([3]float64{e.AKm * 0.25, e.BKm * 0.125, -e.CKm * 0.5})
		if err != nil {
			t.Fatal(err)
		}
		requireBits(t, label+".nearest_inside", nearest[:], jsonAt(t, w, "nearest_inside"))
		requireBit(t, label+".altitude_inside", altitude, jsonAt(t, w, "altitude_inside"))
		hit, ok, err := e.SurfaceIntercept([3]float64{e.AKm * 3.0, 0.5, 0.25}, [3]float64{-1.0, 0.0125, 0.001})
		if err != nil || !ok {
			t.Fatalf("%s intercept = %v, %v", label, ok, err)
		}
		requireBits(t, label+".intercept", hit[:], jsonAt(t, w, "intercept"))
		miss, ok, err := e.SurfaceIntercept([3]float64{e.AKm * 3.0, 0, 0}, [3]float64{1, 0, 0})
		if err != nil || ok || miss != ([3]float64{}) || jsonAt(t, w, "miss") != true {
			t.Fatalf("%s miss = %v, %v, %v", label, miss, ok, err)
		}
		surface, err := e.SurfacePointAtDirection([3]float64{1.0, -2.0, 0.5})
		if err != nil {
			t.Fatal(err)
		}
		requireBits(t, label+".surface_point", surface[:], jsonAt(t, w, "surface_point"))
		normal, err := e.SurfaceNormal(surface)
		if err != nil {
			t.Fatal(err)
		}
		requireBits(t, label+".normal", normal[:], jsonAt(t, w, "normal"))
	}
	_, err = BodyEllipsoidSphere(-1.0)
	status := requireEngineError(t, "negative sphere", err, EngineErrorFamilyBodyFrame, engineKindFromDebug(jsonAt(t, want, "sphere_negative").(string)))
	if status.Engine.TypedFields["field"].String != "radius_km" {
		t.Fatalf("negative sphere fields = %s", status.Engine.Fields)
	}
	_, err = BodyEllipsoidFromFlattening(6378.137, 1.0)
	requireEngineError(t, "flattening one", err, EngineErrorFamilyBodyFrame, engineKindFromDebug(jsonAt(t, want, "flattening_one").(string)))
	_, err = sphere.SurfacePointAtDirection([3]float64{})
	requireEngineError(t, "zero direction", err, EngineErrorFamilyBodyFrame, engineKindFromDebug(jsonAt(t, want, "direction_zero").(string)))
	if _, err := (BodyEllipsoid{AKm: math.Inf(1), BKm: 1, CKm: 1}).Flattening(); err == nil {
		t.Fatal("Flattening accepted an infinite axis")
	}

	mars := mustFrame(t)(IAUBodyFixedFrame(IAUBodyMars))
	phobos := mustFrame(t)(IAUBodyFixedFrame(IAUBodyPhobos))
	marsEll, _ := BodyEllipsoidFromIAUBody(IAUBodyMars)
	phobosEll, _ := BodyEllipsoidFromIAUBody(IAUBodyPhobos)
	pcRad, err := PlanetocentricFromRadians(-2.25, 0.4375, 3400.5)
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, "planetocentric_radians", []float64{pcRad.LongitudeEastRad, pcRad.LatitudeRad, pcRad.RadiusKm}, jsonAt(t, want, "planetocentric_radians"))
	pcDeg, err := PlanetocentricFromDegrees(137.4, -4.5895, 3390.0)
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, "planetocentric_degrees_in", []float64{pcDeg.LongitudeEastRad, pcDeg.LatitudeRad, pcDeg.RadiusKm}, jsonAt(t, want, "planetocentric_degrees_in"))
	lonDeg, latDeg, err := pcRad.Degrees()
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, "planetocentric_degrees_out", []float64{lonDeg, latDeg}, jsonAt(t, want, "planetocentric_degrees_out"))
	pcFixed, err := PlanetocentricToBodyFixed(mars, pcRad)
	if err != nil {
		t.Fatal(err)
	}
	requirePositionJSON(t, "planetocentric_to_fixed", pcFixed, jsonAt(t, want, "planetocentric_to_fixed"))
	surfacePoint, err := PlanetocentricSurfaceToBodyFixed(mars, marsEll, 0.5, 0.25)
	if err != nil {
		t.Fatal(err)
	}
	requirePositionJSON(t, "planetocentric_surface", surfacePoint, jsonAt(t, want, "planetocentric_surface"))
	_, err = PlanetocentricFromRadians(0.0, 2.0, 1.0)
	requireEngineError(t, "bad latitude", err, EngineErrorFamilyBodyFrame, engineKindFromDebug(jsonAt(t, want, "planetocentric_bad_latitude").(string)))

	pgWest, err := PlanetographicFromDegrees(184.702, -14.64, 1.25, PositiveLongitudeSenseWest)
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, "planetographic_west_in", []float64{pgWest.LongitudeRad, pgWest.LatitudeRad, pgWest.AltitudeKm}, jsonAt(t, want, "planetographic_west_in"))
	pgEast, err := PlanetographicFromRadians(0.75, 0.625, -0.5, PositiveLongitudeSenseEast)
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, "planetographic_east_in", []float64{pgEast.LongitudeRad, pgEast.LatitudeRad, pgEast.AltitudeKm}, jsonAt(t, want, "planetographic_east_in"))
	lonDeg, latDeg, err = pgWest.Degrees()
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, "planetographic_west_degrees", []float64{lonDeg, latDeg}, jsonAt(t, want, "planetographic_west_degrees"))
	pgWestFixed, err := PlanetographicToBodyFixed(mars, marsEll, pgWest)
	if err != nil {
		t.Fatal(err)
	}
	requirePositionJSON(t, "planetographic_west_fixed", pgWestFixed, jsonAt(t, want, "planetographic_west_fixed"))
	pgEastFixed, err := PlanetographicToBodyFixed(mars, marsEll, pgEast)
	if err != nil {
		t.Fatal(err)
	}
	requirePositionJSON(t, "planetographic_east_fixed", pgEastFixed, jsonAt(t, want, "planetographic_east_fixed"))
	pcBack, err := BodyFixedToPlanetocentric(pgWestFixed)
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, "fixed_to_planetocentric", []float64{pcBack.LongitudeEastRad, pcBack.LatitudeRad, pcBack.RadiusKm}, jsonAt(t, want, "fixed_to_planetocentric"))
	for _, c := range []struct {
		key   string
		sense PositiveLongitudeSense
	}{{"fixed_to_planetographic_west", PositiveLongitudeSenseWest}, {"fixed_to_planetographic_east", PositiveLongitudeSenseEast}} {
		pg, err := BodyFixedToPlanetographic(pcFixed, marsEll, c.sense)
		if err != nil {
			t.Fatal(err)
		}
		w := jsonAt(t, want, c.key).([]any)
		requireBits(t, c.key, []float64{pg.LongitudeRad, pg.LatitudeRad, pg.AltitudeKm}, w[:3])
		if int64(pg.LongitudeSense) != jsonInt(t, w[3]) {
			t.Fatalf("%s sense = %d", c.key, pg.LongitudeSense)
		}
	}
	for sense, sign := range map[PositiveLongitudeSense]float64{PositiveLongitudeSenseEast: 1, PositiveLongitudeSenseWest: -1} {
		if got, err := sense.Sign(); err != nil || got != sign {
			t.Fatalf("%d.Sign() = %v, %v", sense, got, err)
		}
	}
	if _, err := PositiveLongitudeSense(2).Sign(); err == nil {
		t.Fatal("Sign accepted sense 2")
	}
	if _, err := PlanetographicFromDegrees(0, 0, 0, PositiveLongitudeSense(2)); err == nil {
		t.Fatal("PlanetographicFromDegrees accepted sense 2")
	}
	pgTri, err := PlanetographicFromDegrees(33.0, 21.5, 0.75, PositiveLongitudeSenseWest)
	if err != nil {
		t.Fatal(err)
	}
	triFixed, err := PlanetographicToBodyFixed(phobos, phobosEll, pgTri)
	if err != nil {
		t.Fatal(err)
	}
	requirePositionJSON(t, "triaxial_fixed", triFixed, jsonAt(t, want, "triaxial_fixed"))
	triBack, err := BodyFixedToPlanetographic(triFixed, phobosEll, PositiveLongitudeSenseWest)
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, "triaxial_back", []float64{triBack.LongitudeRad, triBack.LatitudeRad, triBack.AltitudeKm}, jsonAt(t, want, "triaxial_back"))

	observerFar := mustPosition(t, mars, [3]float64{9000.0, -4000.0, 2500.0})
	for _, c := range []struct {
		key      string
		ell      BodyEllipsoid
		observer BodyFixedPositionKm
		method   SubPointMethod
	}{
		{"sub_near", marsEll, observerFar, SubPointNearPoint},
		{"sub_intercept", phobosEll, mustPosition(t, phobos, [3]float64{40.0, -15.0, 22.0}), SubPointIntercept},
	} {
		v, err := SubObserverPointOnBody(c.ell, c.observer, c.method)
		if err != nil {
			t.Fatal(err)
		}
		w := jsonAt(t, want, c.key)
		requirePositionJSON(t, c.key+".point", v.SurfacePoint, jsonAt(t, w, "point"))
		requireBits(t, c.key+".to_surface", v.ObserverToSurfaceKm[:], jsonAt(t, w, "to_surface"))
		requireBit(t, c.key+".range", v.RangeKm, jsonAt(t, w, "range"))
		requireBit(t, c.key+".altitude", v.AltitudeKm, jsonAt(t, w, "altitude"))
		requireBits(t, c.key+".normal", v.SurfaceNormal[:], jsonAt(t, w, "normal"))
	}
	if _, err := SubObserverPointOnBody(marsEll, observerFar, SubPointMethod(7)); err == nil {
		t.Fatal("SubObserverPointOnBody accepted method 7")
	}
	sunFar := mustPosition(t, mars, [3]float64{2.0e8, 5.0e7, -1.0e7})
	illum, err := SurfaceIlluminationAngles(marsEll, surfacePoint, observerFar, sunFar)
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, "illumination", []float64{illum.PhaseRad, illum.IncidenceRad, illum.EmissionRad, illum.PhaseDeg, illum.IncidenceDeg, illum.EmissionDeg, illum.IlluminatorElevationDeg}, jsonAt(t, want, "illumination"))
	earthFrame := mustPosition(t, mustFrame(t)(IAUBodyFixedFrame(IAUBodyEarth)), [3]float64{1, 2, 3})
	_, err = SurfaceIlluminationAngles(marsEll, surfacePoint, earthFrame, sunFar)
	requireEngineError(t, "illumination mismatch", err, EngineErrorFamilyBodyFrame, engineKindFromDebug(jsonAt(t, want, "illumination_mismatch").(string)))

	site, err := BodySurfaceObserverFromPlanetographic(mars, marsEll, pgWest)
	if err != nil {
		t.Fatal(err)
	}
	sitePC, err := BodySurfaceObserverFromPlanetocentric(mars, marsEll, pcDeg)
	if err != nil {
		t.Fatal(err)
	}
	siteFixed, err := BodySurfaceObserverFromBodyFixed(pcFixed, marsEll)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		key string
		o   BodySurfaceObserver
	}{{"site_planetographic", site}, {"site_planetocentric", sitePC}, {"site_fixed", siteFixed}} {
		w := jsonAt(t, want, c.key)
		requireFrameJSON(t, c.key, c.o.Frame, jsonAt(t, w, "frame"))
		requireBits(t, c.key+".ellipsoid", []float64{c.o.Ellipsoid.AKm, c.o.Ellipsoid.BKm, c.o.Ellipsoid.CKm}, jsonAt(t, w, "ellipsoid"))
		requireBits(t, c.key+".position", c.o.PositionKm[:], jsonAt(t, w, "position"))
		p, err := c.o.Position()
		if err != nil || p.Frame != c.o.Frame || p.PositionKm != c.o.PositionKm {
			t.Fatalf("%s Position = %+v, %v", c.key, p, err)
		}
	}
	normal, err := site.SurfaceNormal()
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, "site_normal", normal[:], jsonAt(t, want, "site_normal"))
	enu, err := site.LocalENUBasis()
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, "site_enu.east", enu.East[:], jsonAt(t, want, "site_enu", 0))
	requireBits(t, "site_enu.north", enu.North[:], jsonAt(t, want, "site_enu", 1))
	requireBits(t, "site_enu.up", enu.Up[:], jsonAt(t, want, "site_enu", 2))
	look, err := site.LookAngleFromBodyFixed(mustPosition(t, mars, [3]float64{6000.0, 1500.0, -900.0}))
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, "site_look", []float64{look.AzimuthDeg, look.ElevationDeg, look.RangeKm, look.AzimuthRad, look.ElevationRad}, jsonAt(t, want, "site_look", "look"))
	requireBits(t, "site_look.enu", look.TopocentricENUKm[:], jsonAt(t, want, "site_look", "enu"))
	_, err = site.LookAngleFromBodyFixed(earthFrame)
	requireEngineError(t, "look mismatch", err, EngineErrorFamilyBodyFrame, engineKindFromDebug(jsonAt(t, want, "site_look_mismatch").(string)))
}

func TestObserveFromBodySurfaceBitExact(t *testing.T) {
	golden := loadEngineFixture(t, "body_frames.json")
	want := jsonAt(t, golden, "observe")
	spk, err := LoadSPK(readBodyFrameKernel(t, "moon_mars_de440s_excerpt.bsp"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = spk.Close() }()
	pck, err := ParseBinaryPCK(readBodyFrameKernel(t, "moon_pa_de440_excerpt.bpc"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = pck.Close() }()
	me, err := MoonMEOrientationFromPCK(pck, MoonFrameSeriesDE440, bodyFrameET)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = me.Close() }()
	moonFrame := mustFrame(t)(MoonMEBodyFixedFrame(MoonFrameSeriesDE440))
	moonEll, _ := BodyEllipsoidFromIAUBody(IAUBodyMoon)
	tranquility, err := PlanetocentricFromDegrees(23.47314, 0.67416, 1735.4)
	if err != nil {
		t.Fatal(err)
	}
	observer, err := BodySurfaceObserverFromPlanetocentric(moonFrame, moonEll, tranquility)
	if err != nil {
		t.Fatal(err)
	}
	requireFrameJSON(t, "observer", observer.Frame, jsonAt(t, want, "observer", "frame"))
	requireBits(t, "observer.position", observer.PositionKm[:], jsonAt(t, want, "observer", "position"))
	defaults, _ := DefaultBodyObserveOptions()
	geometric, _ := GeometricBodyObserveOptions()
	astrometric, _ := AstrometricBodyObserveOptions()
	stated := BodyObserveOptions{HasLightTime: true, HasDeflection: true, HasAberration: true}
	all, lightTime := stated, stated
	all.LightTime, all.Deflection, all.Aberration = true, true, true
	lightTime.LightTime = true
	if defaults != all || geometric != stated || astrometric != lightTime {
		t.Fatalf("option presets = %+v %+v %+v", defaults, geometric, astrometric)
	}
	options := map[string]*BodyObserveOptions{
		"default":         &defaults,
		"geometric":       &geometric,
		"astrometric":     &astrometric,
		"aberration_only": {HasLightTime: true, HasDeflection: true, Aberration: true},
	}
	requireObservation := func(label string, got BodySurfaceObservation, w any) {
		t.Helper()
		l := got.LookAngle
		requireBits(t, label+".look", []float64{l.AzimuthDeg, l.ElevationDeg, l.RangeKm, l.AzimuthRad, l.ElevationRad}, jsonAt(t, w, "look"))
		requireBits(t, label+".enu", l.TopocentricENUKm[:], jsonAt(t, w, "enu"))
		requireBit(t, label+".light_time", got.LightTimeS, jsonAt(t, w, "light_time"))
		requireBits(t, label+".astrometric", got.AstrometricICRFKm[:], jsonAt(t, w, "astrometric"))
		requireBits(t, label+".apparent", got.ApparentICRFKm[:], jsonAt(t, w, "apparent"))
		requireBits(t, label+".apparent_fixed", got.ApparentBodyFixedKm[:], jsonAt(t, w, "apparent_fixed"))
	}
	for _, c := range jsonAt(t, want, "spk").([]any) {
		target := int32(jsonInt(t, jsonAt(t, c, "target")))
		name := jsonAt(t, c, "options").(string)
		opt := options[name]
		label := name + "/" + strconv.Itoa(int(target))
		single, err := ObserveFromBodySurfaceSPK(observer, me, spk, target, opt)
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		requireObservation(label, single, jsonAt(t, c, "observation"))
		stacked, err := ObserveFromBodySurfaceSPKKernels(observer, me, []*SPK{spk, spk}, target, opt)
		if err != nil || stacked != single {
			t.Fatalf("%s kernels = %+v, %v", label, stacked, err)
		}
		if name == "default" {
			nilOptions, err := ObserveFromBodySurfaceSPK(observer, me, spk, target, nil)
			if err != nil || nilOptions != single {
				t.Fatalf("%s nil options = %+v, %v", label, nilOptions, err)
			}
		}
	}
	moonSSB, err := spk.StateInFrame(301, 0, bodyFrameET, 1)
	if err != nil {
		t.Fatal(err)
	}
	sunSSB, err := spk.StateInFrame(10, 0, bodyFrameET, 1)
	if err != nil {
		t.Fatal(err)
	}
	marsSSB, err := spk.StateInFrame(4, 0, bodyFrameET, 1)
	if err != nil {
		t.Fatal(err)
	}
	bary, err := ObserveFromBodySurfaceBarycentricState(observer, me, spk, marsSSB.PositionKm, marsSSB.VelocityKmPerS, nil)
	if err != nil {
		t.Fatal(err)
	}
	requireObservation("barycentric_mars", bary, jsonAt(t, want, "barycentric_mars"))
	states := BodySurfaceDirectStates{
		ObserverBodyPositionKm: moonSSB.PositionKm, ObserverBodyVelocityKmS: moonSSB.VelocityKmPerS,
		TargetPositionKm: marsSSB.PositionKm, TargetVelocityKmS: marsSSB.VelocityKmPerS,
		HasSunPosition: true, SunPositionKm: sunSSB.PositionKm,
	}
	direct, err := ObserveFromBodySurfaceDirect(observer, me, states, &defaults)
	if err != nil {
		t.Fatal(err)
	}
	requireObservation("direct_mars_with_sun", direct, jsonAt(t, want, "direct_mars_with_sun"))
	states.HasSunPosition = false
	direct, err = ObserveFromBodySurfaceDirect(observer, me, states, &BodyObserveOptions{LightTime: true, HasDeflection: true, Aberration: true})
	if err != nil {
		t.Fatal(err)
	}
	requireObservation("direct_mars_without_sun", direct, jsonAt(t, want, "direct_mars_without_sun"))

	// The observer speed limit arrives as a typed error with both speeds.
	fast := states
	fast.ObserverBodyVelocityKmS = [3]float64{2.0e5, 0, 0}
	_, err = ObserveFromBodySurfaceDirect(observer, me, fast, nil)
	status := requireEngineError(t, "speed limit", err, EngineErrorFamilyBodyObserve, "observer_speed_exceeds_limit")
	var observeErr *BodyObserveError
	if !errors.As(err, &observeErr) {
		t.Fatalf("speed limit error %T is not a BodyObserveError", err)
	}
	speed, limit, ok := observeErr.SpeedLimit()
	if !ok {
		t.Fatalf("SpeedLimit() failed on %s", status.Engine.Fields)
	}
	requireBit(t, "speed", speed, jsonAt(t, want, "speed_limit", "speed"))
	requireBit(t, "limit", limit, jsonAt(t, want, "speed_limit", "limit"))
	if status.Code != StatusInvalidArgument {
		t.Fatalf("speed limit status = %d", status.Code)
	}

	marsObserver, err := BodySurfaceObserverFromPlanetographic(mustFrame(t)(IAUBodyFixedFrame(IAUBodyMars)), BodyEllipsoid{AKm: 3396.19, BKm: 3396.19, CKm: 3376.2}, PlanetographicPosition{LongitudeRad: 3.2, LatitudeRad: -0.25, LongitudeSense: PositiveLongitudeSenseWest})
	if err != nil {
		t.Fatal(err)
	}
	_, err = ObserveFromBodySurfaceSPK(marsObserver, me, spk, 399, nil)
	status = requireEngineError(t, "observer frame mismatch", err, EngineErrorFamilyBodyObserve, engineKindFromDebug(jsonAt(t, want, "frame_mismatch").(string)))
	if status.Engine.TypedFields["cause"].Kind != EngineJSONObject {
		t.Fatalf("frame mismatch cause = %s", status.Engine.Fields)
	}
	_, err = ObserveFromBodySurfaceSPK(observer, me, spk, 599, nil)
	requireEngineError(t, "unknown target", err, EngineErrorFamilyBodyObserve, engineKindFromDebug(jsonAt(t, want, "unknown_target").(string)))
	if _, err := ObserveFromBodySurfaceSPKKernels(observer, me, nil, 399, nil); err == nil {
		t.Fatal("ObserveFromBodySurfaceSPKKernels accepted an empty kernel list")
	}
	if _, err := ObserveFromBodySurfaceSPKKernels(observer, me, []*SPK{spk, nil}, 399, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil kernel error = %v", err)
	}
	if _, err := ObserveFromBodySurfaceSPK(observer, nil, spk, 399, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil orientation error = %v", err)
	}
	closed, _ := LoadSPK(readBodyFrameKernel(t, "moon_mars_de440s_excerpt.bsp"))
	_ = closed.Close()
	if _, err := ObserveFromBodySurfaceBarycentricState(observer, me, closed, marsSSB.PositionKm, marsSSB.VelocityKmPerS, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SPK error = %v", err)
	}
}
