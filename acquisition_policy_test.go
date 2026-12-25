//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

type redirectExpectation struct {
	URL              string   `json:"url"`
	Host             string   `json:"host"`
	Credentials      any      `json:"credentials"`
	UpgradedFromHTTP bool     `json:"upgraded_from_http"`
	Refusal          string   `json:"refusal"`
	URLs             []string `json:"urls"`
}

type redirectCase struct {
	Name              string              `json:"name"`
	Source            string              `json:"source"`
	URL               string              `json:"url"`
	Current           string              `json:"current"`
	Location          string              `json:"location"`
	Locations         []string            `json:"locations"`
	RedirectsFollowed int                 `json:"redirects_followed"`
	Expect            redirectExpectation `json:"expect"`
}

var redirectScopes = map[any]ProductCredentialScope{
	"none": ProductCredentialScopeNone, "earthdata_archive": ProductCredentialScopeEarthdataArchive, "earthdata_login": ProductCredentialScopeEarthdataLogin,
}

func redirectSource(t *testing.T, name string) DistributionSource {
	t.Helper()
	sources := map[string]DistributionSource{
		"direct": DistributionSourceDirect, "nasa_cddis": DistributionSourceNASACDDIS,
		"local_file": DistributionSourceLocalFile, "in_memory": DistributionSourceInMemory,
	}
	source, ok := sources[name]
	if !ok {
		t.Fatalf("unknown source %q", name)
	}
	return source
}

func checkRedirectRefusal(t *testing.T, err error, refusal, address string) {
	t.Helper()
	var refused *ProductRequestError
	if !errors.As(err, &refused) || refused.Kind != refusal {
		t.Fatalf("error = %v, want the refusal %s", err, refusal)
	}
	if len(address) > 3 && strings.Contains(err.Error(), address) {
		t.Fatalf("the error text holds the address: %v", err)
	}
}

func checkRedirectTarget(t *testing.T, target ProductRequestTarget, err error, want redirectExpectation) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if target != (ProductRequestTarget{URL: want.URL, Host: want.Host, Credentials: redirectScopes[want.Credentials], UpgradedFromHTTP: want.UpgradedFromHTTP}) {
		t.Fatalf("target = %+v, want %+v", target, want)
	}
}

func TestProductRequestAddresses(t *testing.T) {
	data, err := os.ReadFile("testdata/acquisition/product_redirect_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		MaxRedirects  int            `json:"max_redirects"`
		FirstRequests []redirectCase `json:"first_requests"`
		Redirects     []redirectCase `json:"redirects"`
		Flows         []redirectCase `json:"flows"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if cases.MaxRedirects != MaxProductRedirects || len(cases.FirstRequests) == 0 || len(cases.Redirects) == 0 || len(cases.Flows) == 0 {
		t.Fatalf("incomplete table: %d redirects, %d, %d and %d cases", cases.MaxRedirects, len(cases.FirstRequests), len(cases.Redirects), len(cases.Flows))
	}
	for _, tc := range cases.FirstRequests {
		t.Run("first/"+tc.Name, func(t *testing.T) {
			target, err := ProductRequestTargetFor(redirectSource(t, tc.Source), tc.URL)
			if tc.Expect.Refusal != "" {
				checkRedirectRefusal(t, err, tc.Expect.Refusal, tc.URL)
				return
			}
			checkRedirectTarget(t, target, err, tc.Expect)
		})
	}
	for _, tc := range cases.Redirects {
		t.Run("redirect/"+tc.Name, func(t *testing.T) {
			target, err := ResolveProductRedirect(redirectSource(t, tc.Source), tc.Current, tc.Location, tc.RedirectsFollowed)
			if tc.Expect.Refusal != "" {
				checkRedirectRefusal(t, err, tc.Expect.Refusal, tc.Location)
				return
			}
			checkRedirectTarget(t, target, err, tc.Expect)
		})
	}
	for _, tc := range cases.Flows {
		t.Run("flow/"+tc.Name, func(t *testing.T) {
			source := redirectSource(t, tc.Source)
			target, err := ProductRequestTargetFor(source, tc.URL)
			if err != nil {
				t.Fatal(err)
			}
			urls, scopes := []string{target.URL}, []ProductCredentialScope{target.Credentials}
			for i, location := range tc.Locations {
				target, err = ResolveProductRedirect(source, target.URL, location, i)
				if err != nil {
					if i != len(tc.Locations)-1 {
						t.Fatalf("location %d: %v", i, err)
					}
					break
				}
				urls, scopes = append(urls, target.URL), append(scopes, target.Credentials)
			}
			for i, want := range tc.Expect.Credentials.([]any) {
				if scopes[i] != redirectScopes[want] {
					t.Fatalf("request %d may carry %d, want %v", i, scopes[i], want)
				}
			}
			if !slices.Equal(urls, tc.Expect.URLs) {
				t.Fatalf("requested %q, want %q", urls, tc.Expect.URLs)
			}
			if tc.Expect.Refusal != "" {
				checkRedirectRefusal(t, err, tc.Expect.Refusal, "")
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
	if _, err := ResolveProductRedirect(DistributionSourceNASACDDIS, "https://cddis.nasa.gov/a", "/b", -1); err == nil {
		t.Fatal("a negative number of redirects was accepted")
	}
	if _, err := ResolveProductRedirect(DistributionSourceNASACDDIS, "https://cddis.nasa.gov/a", "/b", 256); err == nil {
		t.Fatal("256 redirects were accepted")
	}
}

func TestProductSourceDecisions(t *testing.T) {
	for outcome := ProductSourceNotPublished; outcome <= ProductSourceLoginFailed; outcome++ {
		action, err := outcome.Action()
		want := ProductSourceContinue
		if outcome == ProductSourceRejected || outcome == ProductSourceLoginFailed {
			want = ProductSourceStop
		}
		if err != nil || action != want {
			t.Errorf("outcome %d gives %d, %v, want %d", outcome, action, err, want)
		}
	}
	if action, err := ProductSourceOutcome(77).Action(); err == nil || action != ProductSourceStop {
		t.Errorf("unknown outcome gives %d, %v", action, err)
	}
	for _, tc := range []struct {
		outcomes []ProductSourceOutcome
		want     ProductSourceSummary
	}{
		{nil, ProductSourceSummary{}},
		{[]ProductSourceOutcome{ProductSourceNotPublished, ProductSourceNotCarried}, ProductSourceSummary{Kind: ProductSourceSummaryAbsent}},
		{[]ProductSourceOutcome{ProductSourceNotPublished, ProductSourceUnavailable}, ProductSourceSummary{Kind: ProductSourceSummaryFailed, Attempt: 1}},
		{[]ProductSourceOutcome{ProductSourceUnavailable, ProductSourceNotPublished, ProductSourceRejected}, ProductSourceSummary{Kind: ProductSourceSummaryFailed, Attempt: 2}},
	} {
		got, err := SummarizeProductSources(tc.outcomes)
		if err != nil || got.Kind != tc.want.Kind || got.Kind == ProductSourceSummaryFailed && got != tc.want {
			t.Errorf("%v gives %+v, %v, want %+v", tc.outcomes, got, err, tc.want)
		}
	}

	if policy, err := DefaultCenterFailurePolicy(); err != nil || policy != CenterFailureStop {
		t.Errorf("default policy = %d, %v", policy, err)
	}
	codes := map[string]bool{}
	for reason := CenterAbsenceNoCandidate; reason <= CenterAbsenceUnsupportedDistribution; reason++ {
		code, err := reason.Code()
		if err != nil || code == "" || codes[code] {
			t.Errorf("reason %d has the code %q, %v", reason, code, err)
		}
		codes[code] = true
		if read, present, err := CenterAbsenceReasonFromCode(code); err != nil || !present || read != reason {
			t.Errorf("%s is read as %d, %t, %v", code, read, present, err)
		}
	}
	// The code of version 4.9.0 and before.
	if read, present, err := CenterAbsenceReasonFromCode("unclassified"); err != nil || !present || read != CenterAbsenceUnclassified {
		t.Errorf("unclassified is read as %d, %t, %v", read, present, err)
	}
	for reason, want := range map[CenterAbsenceReason]bool{CenterAbsenceProductNotPublished: false, CenterAbsenceChecksumMismatch: true, CenterAbsenceHTTPStatus: true} {
		if failure, err := reason.IsFailure(); err != nil || failure != want {
			t.Errorf("reason %d is a failure: %t, %v, want %t", reason, failure, err, want)
		}
	}
	if _, err := CenterAbsenceReason(77).Code(); err == nil {
		t.Error("an unknown reason has a code")
	}
}

func TestCommonIssuePlan(t *testing.T) {
	target := time.Date(2026, 8, 4, 13, 0, 0, 0, time.FixedZone("ahead", 2*3600))
	centers := []string{"esa_ult", "gfz_ult"}
	// Runs the plan. gfz_ult has the issues of the target day up to newest; failing names a center that cannot be asked.
	run := func(t *testing.T, requirement CommonIssueRequirement, atLeast int, newest, failing string) (CommonIssueStep, []string) {
		t.Helper()
		plan, err := NewCommonIssuePlan(centers, target, requirement, atLeast)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cleanupTestResource(t, plan.Close) })
		for range 200 {
			step, err := plan.Step()
			if err != nil {
				t.Fatal(err)
			}
			if step.Kind != CommonIssueStepProbe {
				available, err := plan.AvailableCenters()
				if err != nil {
					t.Fatal(err)
				}
				return step, available
			}
			outcome := CenterIssueAvailable
			switch {
			case step.Center == failing:
				outcome = CenterIssueFailed
			case step.Center == "gfz_ult" && step.Issue.Date.Day() == 4 && step.Issue.Issue > newest:
				outcome = CenterIssueAbsent
			}
			if err := plan.Record(step.Center, step.Issue, outcome); err != nil {
				t.Fatal(err)
			}
		}
		t.Fatal("the plan does not end")
		return CommonIssueStep{}, nil
	}
	all, available := run(t, CommonIssueAll, 0, "2100", "")
	if all.Kind != CommonIssueStepSelected || all.AvailableCount != 2 || len(available) != 2 || !all.Issue.Date.Equal(time.Date(2026, 8, 4, 0, 0, 0, 0, time.UTC)) || all.Issue.Issue > "1100" {
		t.Fatalf("selected %+v from %v", all, available)
	}
	late, available := run(t, CommonIssueAll, 0, "0300", "")
	if late.Kind != CommonIssueStepSelected || len(available) != 2 || late.Issue == all.Issue {
		t.Fatalf("with a late center: %+v from %v", late, available)
	}
	one, available := run(t, CommonIssueAtLeast, 1, "0300", "")
	if one.Kind != CommonIssueStepSelected || one.Issue != all.Issue || !slices.Equal(available, []string{"esa_ult"}) {
		t.Fatalf("with one center required: %+v from %v", one, available)
	}
	if failed, available := run(t, CommonIssueAll, 0, "2100", "gfz_ult"); failed.Kind != CommonIssueStepSelected || !slices.Equal(available, []string{"esa_ult"}) {
		t.Fatalf("with a failed center: %+v from %v", failed, available)
	}
	if failed, _ := run(t, CommonIssueAtLeast, 2, "2100", "gfz_ult"); failed.Kind != CommonIssueStepExhausted {
		t.Fatalf("with too few centers: %+v", failed)
	}

	// wum_nrt takes part with its hourly issues: 1100 is its alone, 0600 the newest in common with igs_ult.
	for issue, group := range map[string][]string{"1100": {"wum_nrt"}, "0600": {"wum_nrt", "igs_ult"}} {
		centers = group
		if step, available := run(t, CommonIssueAll, 0, "2100", ""); step.Kind != CommonIssueStepSelected || step.Issue.Issue != issue || !slices.Equal(available, group) {
			t.Fatalf("with %v: %+v from %v", group, step, available)
		}
	}
	centers = []string{"esa_ult", "gfz_ult"}

	plan := orbitalResource[*CommonIssuePlan](t)(NewCommonIssuePlan(centers, target, CommonIssueAll, 0))
	before := orbitalResult[CommonIssueStep](t)(plan.Step())
	var refused *CommonIssueError
	if err := plan.Record("esa_ult", UltraIssue{Date: target.AddDate(0, 0, -9), Issue: "0000"}, CenterIssueAvailable); !errors.As(err, &refused) {
		t.Fatalf("an outcome that was not asked for = %v", err)
	}
	if after := orbitalResult[CommonIssueStep](t)(plan.Step()); after != before {
		t.Fatalf("the refused outcome changed the step from %+v to %+v", before, after)
	}
	if _, err := NewCommonIssuePlan([]string{"igs"}, target, CommonIssueAll, 0); err == nil {
		t.Fatal("a plan without a center that has issues was accepted")
	}
	if _, err := NewCommonIssuePlan([]string{"esa\x00ult"}, target, CommonIssueAll, 0); err == nil {
		t.Fatal("a center code with a NUL was accepted")
	}
	if _, err := NewCommonIssuePlan(centers, target, CommonIssueAtLeast, -1); err == nil {
		t.Fatal("a negative number of centers was accepted")
	}
	if err := plan.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Step(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed plan = %v", err)
	}
	if _, err := (*CommonIssuePlan)(nil).Step(); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil plan = %v", err)
	}
}

func openVersionProducts(t *testing.T) map[string][3]ProductIdentity {
	t.Helper()
	result := map[string][3]ProductIdentity{}
	for name, value := range map[string]struct {
		request  CatalogRequest
		versions [2]string
	}{
		"IONEX": {CatalogRequest{Center: "cod_prd1", Family: ProductFamilyIONEX, Date: time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)}, [2]string{"IONEX-1.0", "IONEX-1.1"}},
		"SP3":   {CatalogRequest{Center: "esa_ult", Family: ProductFamilySP3, Date: time.Date(2026, 10, 30, 0, 0, 0, 0, time.UTC), Issue: "1800"}, [2]string{"SP3-c", "SP3-d"}},
	} {
		open, err := ResolveProductIdentity(value.request)
		if err != nil {
			t.Fatal(err)
		}
		if open.HasFormatVersion {
			t.Fatalf("the catalog states the version %q", open.FormatVersion)
		}
		first, second := open, open
		first.HasFormatVersion, first.FormatVersion = true, value.versions[0]
		second.HasFormatVersion, second.FormatVersion = true, value.versions[1]
		result[name] = [3]ProductIdentity{open, first, second}
	}
	return result
}

func TestProductSetsWithAnOpenFormatVersion(t *testing.T) {
	for name, product := range openVersionProducts(t) {
		open, c, d := product[0], product[1], product[2]
		for _, tc := range []struct {
			number              int
			expected, available []ProductIdentity
			ok                  bool
		}{
			{1, []ProductIdentity{open}, []ProductIdentity{c}, true},
			{4, []ProductIdentity{c}, []ProductIdentity{d}, false},
			{5, []ProductIdentity{c}, []ProductIdentity{open}, false},
			{7, []ProductIdentity{open}, []ProductIdentity{c, d}, false},
			{11, []ProductIdentity{open, c}, []ProductIdentity{c}, false},
			{13, []ProductIdentity{open, c}, []ProductIdentity{c, d}, true},
		} {
			for range 2 {
				err := ValidateExactProductSet(tc.expected, tc.available)
				if (err == nil) != tc.ok {
					t.Errorf("%s case %d: %v", name, tc.number, err)
				}
				if tc.number == 7 && err != nil && !strings.Contains(err.Error(), "any format version") {
					t.Errorf("%s case 7 does not name the open version: %v", name, err)
				}
				slices.Reverse(tc.expected)
				slices.Reverse(tc.available)
			}
		}
	}
}

func TestProductIdentitiesInTheCache(t *testing.T) {
	root, err := ProductCacheLayoutRoot()
	if err != nil || root != "products/v1" {
		t.Fatalf("layout root = %q, %v", root, err)
	}
	for name, product := range openVersionProducts(t) {
		open, first, second := product[0], product[1], product[2]
		path := orbitalResult[string](t)(ProductCacheRelativePath(open, DistributionSourceDirect))
		key := orbitalResult[[]byte](t)(CatalogIdentityCacheKey(open))
		if !strings.HasPrefix(path, root+"/direct/") || !strings.Contains(path, string(key)) || !strings.HasSuffix(path, open.OfficialFilename) {
			t.Errorf("%s: path %q for the key %s", name, path, key)
		}
		if other := orbitalResult[string](t)(ProductCacheRelativePath(open, DistributionSourceNASACDDIS)); other == path {
			t.Errorf("%s: both sources have the path %q", name, path)
		}
		if got := orbitalResult[ProductIdentity](t)(first.WithoutFormatVersion()); got != open {
			t.Errorf("%s: without the version %+v, want %+v", name, got, open)
		}
		for _, tc := range []struct {
			requested, available ProductIdentity
			want                 bool
		}{{open, first, true}, {first, first, true}, {first, second, false}, {first, open, false}} {
			if got, err := tc.requested.IsSatisfiedBy(tc.available); err != nil || got != tc.want {
				t.Errorf("%s: %q satisfied by %q: %t, %v", name, tc.requested.FormatVersion, tc.available.FormatVersion, got, err)
			}
			if got, err := tc.requested.IsServedByCached(DistributionSourceDirect, DistributionSourceDirect, tc.available); err != nil || got != tc.want {
				t.Errorf("%s: %q served by %q: %t, %v", name, tc.requested.FormatVersion, tc.available.FormatVersion, got, err)
			}
			if got, err := tc.requested.IsServedByCached(DistributionSourceDirect, DistributionSourceNASACDDIS, tc.available); err != nil || got {
				t.Errorf("%s: served by another source: %t, %v", name, got, err)
			}
		}
		if got := orbitalResult[[]ProductIdentity](t)(first.CacheLookupAlternatives()); len(got) != 1 || got[0] != open {
			t.Errorf("%s: alternatives of a stated version: %+v", name, got)
		}
		alternatives := orbitalResult[[]ProductIdentity](t)(open.CacheLookupAlternatives())
		if !slices.Contains(alternatives, first) || !slices.Contains(alternatives, second) {
			t.Errorf("%s: alternatives of an open version: %+v", name, alternatives)
		}

		// Entries can be published on macOS and Linux only.
		if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
			continue
		}

		// A product cached with its version is found by the open request, and an open one again by itself.
		cacheRoot := t.TempDir()
		stated := filepath.Join(cacheRoot, filepath.FromSlash(orbitalResult[string](t)(ProductCacheRelativePath(second, DistributionSourceDirect))))
		publishExactCacheEntry(t, stated, second, "stored with its version")
		found := 0
		for _, alternative := range alternatives {
			relative := orbitalResult[string](t)(ProductCacheRelativePath(alternative, DistributionSourceDirect))
			files, err := ReadExactProductCache(filepath.Join(cacheRoot, filepath.FromSlash(relative)), alternative, DistributionSourceDirect)
			if err != nil {
				t.Fatal(err)
			}
			if files != nil {
				found++
			}
		}
		if found != 1 {
			t.Errorf("%s: %d alternatives are in the cache, want 1", name, found)
		}
		openPath := filepath.Join(cacheRoot, filepath.FromSlash(path))
		publishExactCacheEntry(t, openPath, open, "stored without its version")
		if files, err := ReadExactProductCache(openPath, open, DistributionSourceDirect); err != nil || files == nil {
			t.Errorf("%s: the open request does not find its entry: %v", name, err)
		}
	}
}

func publishExactCacheEntry(t *testing.T, path string, identity ProductIdentity, product string) CacheFiles {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	cache, err := OpenExactProductCache(path, identity, DistributionSourceDirect, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanupTestResource(t, cache.Close)
	files, err := cache.Publish([]byte(product), []byte("archive"), []byte(`{"source":"test"}`))
	if err != nil {
		t.Fatal(err)
	}
	return files
}
