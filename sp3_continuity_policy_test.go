//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestSP3FullContinuityPolicyRoutes(t *testing.T) {
	policy, err := DefaultSP3ContinuityPolicy(SP3OrbitClassMEOGNSS)
	if err != nil {
		t.Fatal(err)
	}
	if policy.SpeedBoundKind != SP3SpeedBoundOrbitClass || policy.OrbitClass != SP3OrbitClassMEOGNSS || !policy.ResidualToleranceEnabled || policy.HasResidualToleranceM || policy.ResidualToleranceM != 0 || policy.GapThresholdFactor != 1.5 {
		t.Fatalf("native continuity defaults = %+v", policy)
	}
	data, err := os.ReadFile("testdata/trimmed.sp3")
	if err != nil {
		t.Fatal(err)
	}
	sp3, err := LoadSP3(data)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, sp3)
	report, err := sp3.ContinuityReportJSON(policy)
	if err != nil {
		t.Fatal(err)
	}
	var reportValue map[string]json.RawMessage
	if err := json.Unmarshal(report, &reportValue); err != nil {
		t.Fatalf("continuity report is invalid JSON: %v", err)
	}
	for _, field := range []string{"attested", "defects", "pairs_checked", "residuals_checked", "residuals_skipped", "untested"} {
		if _, ok := reportValue[field]; !ok {
			t.Errorf("continuity report is missing %q: %s", field, report)
		}
	}
	verdict, err := sp3.ContinuityVerdictJSONWithPolicy(policy, 646260200, 646260400)
	if err != nil {
		t.Fatal(err)
	}
	var verdictValue map[string]json.RawMessage
	if err := json.Unmarshal(verdict, &verdictValue); err != nil {
		t.Fatalf("continuity verdict is invalid JSON: %v", err)
	}
	for _, field := range []string{"decision", "accepted", "influencing_defects", "all_defects", "influencing_untested"} {
		if _, ok := verdictValue[field]; !ok {
			t.Errorf("continuity verdict is missing %q: %s", field, verdict)
		}
	}
	epochs, err := sp3.Epochs()
	if err != nil || len(epochs) < 2 {
		t.Fatalf("continuity epochs = %v, err=%v", epochs, err)
	}
	strict := policy
	strict.SpeedBoundKind = SP3SpeedBoundExplicit
	strict.ExplicitMaxSpeedMPS = 0
	strict.ResidualToleranceEnabled = false
	strictReport, err := sp3.ContinuityReportJSON(strict)
	if err != nil {
		t.Fatal(err)
	}
	var strictValue struct {
		Attested bool `json:"attested"`
		Defects  []struct {
			Kind string `json:"kind"`
		} `json:"defects"`
	}
	if err := json.Unmarshal(strictReport, &strictValue); err != nil {
		t.Fatal(err)
	}
	if strictValue.Attested || len(strictValue.Defects) == 0 || strictValue.Defects[0].Kind != "speed_bound" {
		t.Fatalf("zero-speed policy report = %s", strictReport)
	}
	noSpeed := policy
	noSpeed.SpeedBoundKind = SP3SpeedBoundNone
	noSpeed.ResidualToleranceEnabled = false
	noSpeedReport, err := sp3.ContinuityReportJSON(noSpeed)
	if err != nil {
		t.Fatal(err)
	}
	var noSpeedValue struct {
		Attested         bool `json:"attested"`
		PairsChecked     int  `json:"pairs_checked"`
		ResidualsChecked int  `json:"residuals_checked"`
		Defects          []struct {
			Kind string `json:"kind"`
		} `json:"defects"`
	}
	if err := json.Unmarshal(noSpeedReport, &noSpeedValue); err != nil {
		t.Fatal(err)
	}
	if !noSpeedValue.Attested || noSpeedValue.PairsChecked != 0 || noSpeedValue.ResidualsChecked != 0 || len(noSpeedValue.Defects) != 0 {
		t.Fatalf("disabled continuity checks report = %s", noSpeedReport)
	}
	strictVerdict, err := sp3.ContinuityVerdictJSONWithPolicy(strict, epochs[0], epochs[len(epochs)-1])
	if err != nil {
		t.Fatal(err)
	}
	var strictDecision struct {
		Decision string `json:"decision"`
		Accepted bool   `json:"accepted"`
	}
	if err := json.Unmarshal(strictVerdict, &strictDecision); err != nil {
		t.Fatal(err)
	}
	if strictDecision.Accepted || strictDecision.Decision != "refuse" {
		t.Fatalf("strict continuity verdict = %s", strictVerdict)
	}
	relaxed := strict
	relaxed.ExplicitMaxSpeedMPS = 100000
	relaxedReport, err := sp3.ContinuityReportJSON(relaxed)
	if err != nil {
		t.Fatal(err)
	}
	var relaxedValue struct {
		Attested bool `json:"attested"`
		Defects  []struct {
			Kind string `json:"kind"`
		} `json:"defects"`
	}
	if err := json.Unmarshal(relaxedReport, &relaxedValue); err != nil {
		t.Fatal(err)
	}
	if !relaxedValue.Attested || len(relaxedValue.Defects) != 0 {
		t.Fatalf("relaxed speed policy report = %s", relaxedReport)
	}
	policy.SpeedBoundKind = SP3SpeedBoundExplicit
	policy.ExplicitMaxSpeedMPS = -1
	if _, err := sp3.ContinuityReportJSON(policy); err == nil {
		t.Fatal("negative explicit speed bound unexpectedly succeeded")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument || statusErr.SP3 == nil || statusErr.SP3.Field != SP3ErrorFieldSpeedBound || statusErr.SP3.Reason != SP3ErrorReasonNegative || !statusErr.SP3.HasValue || statusErr.SP3.Value != -1 {
			t.Fatalf("negative bound error = %#v (%v), want typed speed-bound negative value", statusErr, err)
		}
	}
	reportSnapshot := append([]byte(nil), report...)
	verdictSnapshot := append([]byte(nil), verdict...)
	if err := sp3.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSP3([]byte("not an SP3 product")); err == nil {
		t.Fatal("invalid native parse unexpectedly succeeded")
	}
	if !bytes.Equal(report, reportSnapshot) || !bytes.Equal(verdict, verdictSnapshot) {
		t.Fatal("detached continuity JSON changed after close and a failing native call")
	}
}

// everyThirdEpochDisplaced returns a 300 s product as a 900 s one, with every
// position moved by 0.2 m along X.
func everyThirdEpochDisplaced(t *testing.T, data []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	epoch := -1
	for line := range strings.Lines(string(data)) {
		if strings.HasPrefix(line, "* ") {
			epoch++
		}
		if epoch%3 > 0 && !strings.HasPrefix(line, "EOF") {
			continue
		}
		if epoch < 0 && strings.HasPrefix(line, "## ") {
			line = strings.Replace(line, "  300.00000000", "  900.00000000", 1)
		}
		if strings.HasPrefix(line, "P") {
			x, err := strconv.ParseFloat(strings.TrimSpace(line[4:18]), 64)
			if err != nil {
				t.Fatal(err)
			}
			line = line[:4] + fmt.Sprintf("%14.6f", x+0.0002) + line[18:]
		}
		out.WriteString(line)
	}
	return out.Bytes()
}

func TestSP3VerdictHoldsTheReportOfItsCheck(t *testing.T) {
	fields := func(data []byte) map[string]any {
		t.Helper()
		var value map[string]any
		if err := json.Unmarshal(data, &value); err != nil {
			t.Fatalf("continuity JSON: %v", err)
		}
		return value
	}
	same := func(name string, got, want any) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v, want %v", name, got, want)
		}
	}
	fineData := readPositioningFixture(t, "rtk/GBM0MGXRAP_20201770000_01D_05M_ORB_120epoch.sp3")
	fine := orbitalResource[*SP3](t)(LoadSP3(fineData))
	coarse := orbitalResource[*SP3](t)(LoadSP3(everyThirdEpochDisplaced(t, fineData)))
	policy := orbitalResult[SP3ContinuityPolicy](t)(DefaultSP3ContinuityPolicy(SP3OrbitClassMEOGNSS))
	stated := policy
	stated.OrbitTolerance = &SP3OrbitResidualTolerance{BaseM: 0.5}
	flat := policy
	flat.HasResidualToleranceM, flat.ResidualToleranceM = true, 0.2
	found := func(policy SP3ContinuityPolicy) int {
		t.Helper()
		options := orbitalResult[SP3MergeOptions](t)(NewSP3MergeOptions())
		options.Combine, options.MinAgree, options.VerifyContinuity = SP3MergeCombinePrecedence, 1, &policy
		product, report, err := MergeSP3([]*SP3{coarse, fine}, &options)
		if err != nil {
			t.Fatal(err)
		}
		closeAfterTest(t, product)
		closeAfterTest(t, report)
		epochs := orbitalResult[[]float64](t)(product.Epochs())
		from, through := epochs[0], epochs[len(epochs)-1]

		alone := fields(orbitalResult[[]byte](t)(product.ContinuityReportJSON(policy)))
		verdict := fields(orbitalResult[[]byte](t)(product.ContinuityVerdictJSONWithPolicy(policy, from, through)))
		same("report of a verdict", verdict["report"], alone)
		same("defects of a verdict", verdict["all_defects"], alone["defects"])

		checked := fields(orbitalResult[[]byte](t)(report.ContinuityJSON()))
		verdict = fields(orbitalResult[[]byte](t)(report.ContinuityVerdictJSON(product, from, through)))
		same("report of a merge verdict", verdict["report"], checked)
		list := func(data []byte) (value []any) {
			if err := json.Unmarshal(data, &value); err != nil {
				t.Fatalf("list of a merge: %v", err)
			}
			return value
		}
		same("changes of source that influence the window", list(orbitalResult[[]byte](t)(report.SplicesInfluencingJSON(from, through))), verdict["influencing_splices"])
		same("violations that influence the window", list(orbitalResult[[]byte](t)(report.ViolationsInfluencingJSON(from, through))), checked["violations"])
		if _, err := report.SplicesInfluencingJSON(through, from); err == nil {
			t.Error("a window that ends before it starts is accepted")
		}
		if _, err := report.ViolationsInfluencingJSON(through, from); err == nil {
			t.Error("violations in a window that ends before it starts are given")
		}
		for name, value := range alone {
			same("check inside the merge, "+name, checked[name], value)
		}
		return len(alone["defects"].([]any))
	}
	if usual := found(policy); usual == 0 {
		t.Error("the default tolerance finds no difference between the sources")
	}
	if wide := found(stated); wide != 0 {
		t.Errorf("0.5 m leaves %d findings", wide)
	}
	if found(flat) == 0 {
		t.Error("0.2 m for each sample finds no difference between the sources")
	}

	verdict := fields(orbitalResult[[]byte](t)(fine.ContinuityVerdictJSON(0, 0.2, 646272000, 646273000)))
	same("report of the plain verdict", verdict["report"], fields(orbitalResult[[]byte](t)(fine.ContinuityReportJSON(flat))))

	refused := orbitalResult[SP3MergeOptions](t)(NewSP3MergeOptions())
	refused.Combine, refused.MinAgree = SP3MergeCombinePrecedence, 1
	refused.VerifyContinuity = &SP3ContinuityPolicy{OrbitTolerance: &SP3OrbitResidualTolerance{BaseM: -1}}
	if _, _, err := MergeSP3([]*SP3{coarse, fine}, &refused); err == nil || !strings.Contains(err.Error(), "base_m") {
		t.Errorf("a merge with a negative tolerance: %v, want an error that names base_m", err)
	}
}
