package sidereon

import (
	"errors"
	"fmt"
	"math"
	"time"

	"sidereon.dev/go/v4/internal/native"
)

// MaxProductRedirects is the number of redirects a product download follows.
// The redirect after the last of them is refused.
const MaxProductRedirects = native.MaxProductRedirects

// ProductCredentialScope says which Earthdata credential a request may carry.
type ProductCredentialScope uint32

const (
	// ProductCredentialScopeNone allows no credential.
	ProductCredentialScopeNone ProductCredentialScope = 0
	// ProductCredentialScopeEarthdataArchive allows a bearer token to the NASA
	// CDDIS archive, and never a user name and password.
	ProductCredentialScopeEarthdataArchive ProductCredentialScope = 1
	// ProductCredentialScopeEarthdataLogin allows a bearer token to Earthdata
	// Login or, without a token, a user name and password.
	ProductCredentialScopeEarthdataLogin ProductCredentialScope = 2
)

// ProductRequestTarget is one checked address of a product download.
type ProductRequestTarget struct {
	// URL is the https address to request, without a change.
	URL string
	// Host is the host name of URL in lower case.
	Host string
	// Credentials says which credential the request may carry.
	Credentials ProductCredentialScope
	// UpgradedFromHTTP reports that a redirect named the address with http.
	UpgradedFromHTTP bool
}

func publicProductRequestTarget(value native.ProductRequestTarget, err error) (ProductRequestTarget, error) {
	if err != nil {
		return ProductRequestTarget{}, publicError(err)
	}
	return ProductRequestTarget{URL: value.URL, Host: value.Host, Credentials: ProductCredentialScope(value.Credentials), UpgradedFromHTTP: value.UpgradedFromHTTP}, nil
}

// ProductRequestTargetFor checks the first address of a product request. The
// address goes only to the hosts that source allows, over https. A refusal is a
// ProductRequestError, whose text holds no part of the address.
func ProductRequestTargetFor(source DistributionSource, address string) (ProductRequestTarget, error) {
	return publicProductRequestTarget(native.ProductRequestTargetFor(native.DistributionSource(source), address))
}

// ResolveProductRedirect checks the Location of a redirect and returns the
// address to request next. current is the address that answered, location the
// header value, which may be relative, and redirectsFollowed the number of
// redirects followed before this one. For the NASA CDDIS source a redirect to
// http on one of its two hosts becomes the same address over https; every other
// http redirect is refused. A refusal is a ProductRequestError.
func ResolveProductRedirect(source DistributionSource, current, location string, redirectsFollowed int) (ProductRequestTarget, error) {
	if redirectsFollowed < 0 {
		return ProductRequestTarget{}, errors.New("sidereon: the number of redirects must not be negative")
	}
	followed := uint8(min(redirectsFollowed, math.MaxUint8))
	return publicProductRequestTarget(native.ResolveProductRedirect(native.DistributionSource(source), current, location, followed))
}

// ProductSourceOutcome is the result of asking one source for a product.
type ProductSourceOutcome uint32

const (
	// ProductSourceNotPublished says that the source does not have the product yet.
	ProductSourceNotPublished ProductSourceOutcome = 0
	// ProductSourceOfflineMiss says that the cache does not hold the product and network access was not allowed.
	ProductSourceOfflineMiss ProductSourceOutcome = 1
	// ProductSourceRetired says that the source has withdrawn the product or its location for good.
	ProductSourceRetired ProductSourceOutcome = 2
	// ProductSourceNotCarried says that the catalog has no location for the product at this source.
	ProductSourceNotCarried ProductSourceOutcome = 3
	// ProductSourceUnavailable says that the source could not be used now: a
	// timeout, a failed connection, or HTTP status 408, 429 or 5xx.
	ProductSourceUnavailable ProductSourceOutcome = 4
	// ProductSourceRejected says that no other source may cover up the attempt:
	// wrong checksum or content, refused redirect, an HTTP status that no other
	// outcome names, or any other failure that is not one of the archive's
	// availability. It stops the list, but not every walk over candidates; see
	// NextCandidateWalkStep.
	ProductSourceRejected ProductSourceOutcome = 5
	// ProductSourceLoginFailed says that the login at NASA CDDIS failed: HTTP
	// status 401 or 403, missing or unreadable credentials, or a web page from the
	// login host in the place of the product. It stops the list as
	// ProductSourceRejected does, but not a walk over candidates; see
	// NextCandidateWalkStep.
	ProductSourceLoginFailed ProductSourceOutcome = 6
	// ProductSourceCacheFailed says that the caller's own cache cannot be read,
	// locked or written. It says nothing about the source, stops the list and ends
	// every walk.
	ProductSourceCacheFailed ProductSourceOutcome = 7
)

// ProductSourceAction says how a download with a list of sources goes on.
type ProductSourceAction uint32

const (
	// ProductSourceContinue asks the next source of the list.
	ProductSourceContinue ProductSourceAction = 0
	// ProductSourceStop ends the download with the error of this source.
	ProductSourceStop ProductSourceAction = 1
)

// Action decides whether a download asks its next source after this outcome.
// Only ProductSourceRejected, ProductSourceLoginFailed and
// ProductSourceCacheFailed stop the list. This is the rule for one exact product;
// NextCandidateWalkStep has the one for a walk over several candidates, in which
// the first two do not always end the walk.
func (outcome ProductSourceOutcome) Action() (ProductSourceAction, error) {
	action, err := native.CatalogSourceAction(uint32(outcome))
	if err != nil {
		return ProductSourceStop, publicError(err)
	}
	return ProductSourceAction(action), nil
}

// ProductSourceSummaryKind classifies a download that ended without a product.
type ProductSourceSummaryKind uint32

const (
	// ProductSourceSummaryNone says that no source was asked.
	ProductSourceSummaryNone ProductSourceSummaryKind = 0
	// ProductSourceSummaryAbsent says that the product is not there and no source failed.
	ProductSourceSummaryAbsent ProductSourceSummaryKind = 1
	// ProductSourceSummaryFailed says that the download failed with the error of one attempt.
	ProductSourceSummaryFailed ProductSourceSummaryKind = 2
)

// ProductSourceSummary summarizes the attempts of a download without a product.
type ProductSourceSummary struct {
	// Kind says whether the product is absent or an attempt failed.
	Kind ProductSourceSummaryKind
	// Attempt is the index of the attempt that decided.
	Attempt int
}

// SummarizeProductSources summarizes the outcomes of a download that ended
// without a product, one per source in the order they were asked.
func SummarizeProductSources(outcomes []ProductSourceOutcome) (ProductSourceSummary, error) {
	values := make([]uint32, len(outcomes))
	for i, outcome := range outcomes {
		values[i] = uint32(outcome)
	}
	summary, err := native.SummarizeCatalogSources(values)
	if err != nil {
		return ProductSourceSummary{}, publicError(err)
	}
	return ProductSourceSummary{Kind: ProductSourceSummaryKind(summary.Kind), Attempt: summary.Attempt}, nil
}

// CandidateAttempt is one attempt of a walk over candidates.
type CandidateAttempt struct {
	// Candidate is the zero-based position of the candidate, newest first.
	Candidate int
	// Source is the zero-based position of the source in the list of the caller.
	Source int
	// Delivered says that the source gave the product. Outcome is not read then.
	Delivered bool
	// Outcome says how the attempt ended without the product.
	Outcome ProductSourceOutcome
}

// CandidateWalkStepKind says what a walk over candidates does next.
type CandidateWalkStepKind uint32

const (
	// CandidateWalkAsk asks a source for a candidate.
	CandidateWalkAsk CandidateWalkStepKind = 0
	// CandidateWalkStopped ends the walk with the attempt that is the result: a
	// rejected one or a failure of the cache that ends it at once, else the first
	// failure, else the first attempt for a candidate that no source carries.
	CandidateWalkStopped CandidateWalkStepKind = 1
	// CandidateWalkExhausted says that there is no further candidate. In a walk
	// without a delivery no product was found.
	CandidateWalkExhausted CandidateWalkStepKind = 2
)

// CandidateWalkStep is the next step of a walk over candidates.
type CandidateWalkStep struct {
	// Kind says which step this is.
	Kind CandidateWalkStepKind
	// Candidate and Source are the zero-based positions to ask, for CandidateWalkAsk.
	Candidate int
	Source    int
	// HasAttempt says that Attempt names an attempt. It is always set for
	// CandidateWalkStopped. For CandidateWalkExhausted it is not set if no source
	// failed: without a delivery the product is then absent.
	HasAttempt bool
	// Attempt is the zero-based position of the attempt that is the result.
	Attempt int
}

// NextCandidateWalkStep returns the next step of a walk over candidates, such as
// the issues of an ultra-rapid center from the newest to the oldest. candidates
// and sources are the numbers of both.
//
// The caller repeats two actions: get the step, and for CandidateWalkAsk ask that
// source and add the outcome to attempts. A walk ends with the first product: the
// caller has it, stops by itself and does not call this function again. Without a
// product it ends with another step. An attempt that the walk did not ask for is
// refused.
//
// The rule:
//
//   - The sources are asked for a candidate in their order. If an archive answers
//     that it does not have the candidate and no source gives it, the walk goes on
//     to the next candidate, also if another source failed. An older product is
//     then returned, and the failure stands in the attempts.
//   - A source that failed with its login or was unavailable (timeout, no
//     connection, HTTP status 408, 429 or 5xx) is not asked again in the walk of
//     this center. The walk of another center asks it again. For the later
//     candidates the source counts as failed.
//   - If no archive answers that it does not have the candidate, the walk ends.
//     This includes the failure of an only source and a candidate that no source
//     carries. Without network access the walk goes on if the cache lacks the
//     candidate and no source failed.
//   - A rejected attempt is a wrong checksum or content, a refused redirect, a
//     final refusal of an FTP server, or any other HTTP status except 410. No
//     further source is asked for that candidate. If an earlier source answered
//     that it does not have the candidate, the walk goes on to the next one and
//     asks this source again there. Without network access it also does if the
//     cache lacks the candidate for an earlier source and none before failed.
//     Otherwise the walk ends at once, with this failure as its result.
//   - A cache that cannot be read or written always ends the walk at once and is
//     its result.
//   - Otherwise, if no candidate gives a product, the result is the first failure.
//     The product is absent only if no source failed.
//
// A download of one exact product does not walk, see ProductSourceOutcome.Action.
//
// Only the search for a common issue calls it again after a product. There a
// CommonIssuePlan names one issue after the other, and candidates grows with each.
// The attempts of the earlier issues of the center stay in the list, and an issue
// that a source gave ends with a Delivered attempt. With such an attempt
// CandidateWalkExhausted says nothing about a missing product, only that the plan
// has to name the next issue.
func NextCandidateWalkStep(candidates, sources int, attempts []CandidateAttempt) (CandidateWalkStep, error) {
	values := make([]native.CandidateAttempt, len(attempts))
	for i, attempt := range attempts {
		values[i] = native.CandidateAttempt{Candidate: attempt.Candidate, Source: attempt.Source, Delivered: attempt.Delivered, Outcome: uint32(attempt.Outcome)}
	}
	step, err := native.NextCandidateWalkStep(candidates, sources, values)
	if err != nil {
		return CandidateWalkStep{}, publicError(err)
	}
	return CandidateWalkStep{Kind: CandidateWalkStepKind(step.Kind), Candidate: step.Candidate, Source: step.Source, HasAttempt: step.HasAttempt, Attempt: step.Attempt}, nil
}

// CenterFailurePolicy says what a download from several analysis centers does
// when one of them fails.
type CenterFailurePolicy uint32

const (
	// CenterFailureStop ends the whole download with the first failure.
	CenterFailureStop CenterFailurePolicy = 0
	// CenterFailureRecord records the failed center with its reason and goes on with the others.
	CenterFailureRecord CenterFailurePolicy = 1
)

// DefaultCenterFailurePolicy returns the engine's default policy.
func DefaultCenterFailurePolicy() (CenterFailurePolicy, error) {
	policy, err := native.CenterFailurePolicyDefault()
	return CenterFailurePolicy(policy), publicError(err)
}

// CenterAbsenceReason says why an analysis center contributed nothing.
type CenterAbsenceReason uint32

const (
	// CenterAbsenceNoCandidate says that the catalog names no candidate for the center and date.
	CenterAbsenceNoCandidate CenterAbsenceReason = 0
	// CenterAbsenceCatalogUnavailable says that the center has no cataloged file name for the date.
	CenterAbsenceCatalogUnavailable CenterAbsenceReason = 1
	// CenterAbsenceOfflineCacheMiss says that the cache does not hold the product and network access was not allowed.
	CenterAbsenceOfflineCacheMiss CenterAbsenceReason = 2
	// CenterAbsenceProductNotPublished says that the archive does not have the product.
	CenterAbsenceProductNotPublished CenterAbsenceReason = 3
	// CenterAbsenceChecksumMismatch says that the bytes do not have the expected checksum.
	CenterAbsenceChecksumMismatch CenterAbsenceReason = 4
	// CenterAbsenceHTTPStatus says that the archive answered with an HTTP error
	// status that no other reason names.
	CenterAbsenceHTTPStatus CenterAbsenceReason = 5
	// CenterAbsenceUnclassified is any other failure.
	CenterAbsenceUnclassified CenterAbsenceReason = 6
	// CenterAbsenceAuthenticationRequired says that the archive asked for a login and no credentials were stated.
	CenterAbsenceAuthenticationRequired CenterAbsenceReason = 7
	// CenterAbsenceAuthenticationFailed says that the login was refused or its credentials could not be read.
	CenterAbsenceAuthenticationFailed CenterAbsenceReason = 8
	// CenterAbsenceAuthorizationDenied says that the archive answered with HTTP status 403.
	CenterAbsenceAuthorizationDenied CenterAbsenceReason = 9
	// CenterAbsenceRetiredEndpoint says that the archive has withdrawn the product or its location.
	CenterAbsenceRetiredEndpoint CenterAbsenceReason = 10
	// CenterAbsenceRedirectPolicyFailure says that a redirect of the archive was refused.
	CenterAbsenceRedirectPolicyFailure CenterAbsenceReason = 11
	// CenterAbsenceMalformedURL says that the address of the product cannot be requested.
	CenterAbsenceMalformedURL CenterAbsenceReason = 12
	// CenterAbsenceTransport says that there was no usable answer: a timeout, a
	// failed connection or a refusal of an FTP server.
	CenterAbsenceTransport CenterAbsenceReason = 13
	// CenterAbsenceHTTPClient says that the HTTP client of the caller failed or gave no valid answer.
	CenterAbsenceHTTPClient CenterAbsenceReason = 14
	// CenterAbsenceInvalidContentType says that the content type is that of a web page and not of a product.
	CenterAbsenceInvalidContentType CenterAbsenceReason = 15
	// CenterAbsenceErrorDocument says that the body is an error page and not a product.
	CenterAbsenceErrorDocument CenterAbsenceReason = 16
	// CenterAbsenceContentLengthMismatch says that the body does not have the length that the header states.
	CenterAbsenceContentLengthMismatch CenterAbsenceReason = 17
	// CenterAbsenceDownloadSizeExceeded says that the archive or the product is larger than the limit of the caller.
	CenterAbsenceDownloadSizeExceeded CenterAbsenceReason = 18
	// CenterAbsenceDecompression says that the archive cannot be decompressed.
	CenterAbsenceDecompression CenterAbsenceReason = 19
	// CenterAbsenceProductValidation says that the content is not the requested product.
	CenterAbsenceProductValidation CenterAbsenceReason = 20
	// CenterAbsenceUnsupportedDistribution says that the catalog has no location for the product at the listed sources.
	CenterAbsenceUnsupportedDistribution CenterAbsenceReason = 21
)

// Code returns the engine's stable text code of the reason. A reason that is also
// an AcquisitionFailureKind has the code of that kind.
func (reason CenterAbsenceReason) Code() (string, error) {
	code, err := native.CenterAbsenceReasonCode(uint32(reason))
	return code, publicError(err)
}

// CenterAbsenceReasonFromCode reads a reason from its code. It also reads
// "unclassified", the code of CenterAbsenceUnclassified up to version 4.9.0. The
// second result is false for a text that is no code.
func CenterAbsenceReasonFromCode(code string) (CenterAbsenceReason, bool, error) {
	reason, present, err := native.CenterAbsenceReasonFromCode(code)
	return CenterAbsenceReason(reason), present, publicError(err)
}

// CenterAbsenceReasonFromFailure returns the reason for a center whose product
// could not be fetched. The second result is false for a failure of the caller's
// own host (AcquisitionFailureKind.IsOwnHost), which is never recorded as the
// absence of a center.
func CenterAbsenceReasonFromFailure(kind AcquisitionFailureKind) (CenterAbsenceReason, bool, error) {
	reason, present, err := native.CenterAbsenceReasonFromFailure(uint32(kind))
	return CenterAbsenceReason(reason), present, publicError(err)
}

// IsFailure reports whether the reason is a failure and not an absent product.
func (reason CenterAbsenceReason) IsFailure() (bool, error) {
	failure, err := native.CenterAbsenceReasonIsFailure(uint32(reason))
	return failure, publicError(err)
}

// CommonIssueRequirement says how many centers must have a common issue.
type CommonIssueRequirement uint32

const (
	// CommonIssueAll asks for every center with issues that has not failed.
	CommonIssueAll CommonIssueRequirement = 0
	// CommonIssueAtLeast asks for a stated number of centers with issues.
	CommonIssueAtLeast CommonIssueRequirement = 1
)

// CenterIssueOutcome is the result of asking one center for one issue. With
// NextCandidateWalkStep over the sources of the center, CandidateWalkExhausted is
// CenterIssueAbsent, also if a source failed, and CandidateWalkStopped is
// CenterIssueFailed.
type CenterIssueOutcome uint32

const (
	// CenterIssueAvailable says that the center has the issue.
	CenterIssueAvailable CenterIssueOutcome = 0
	// CenterIssueAbsent says that the center does not have the issue.
	CenterIssueAbsent CenterIssueOutcome = 1
	// CenterIssueFailed says that asking failed. The center leaves the plan for every issue.
	CenterIssueFailed CenterIssueOutcome = 2
)

// CommonIssueStepKind says what a CommonIssuePlan asks for next.
type CommonIssueStepKind uint32

const (
	// CommonIssueStepProbe asks the caller to look for an issue at one center and to record the outcome.
	CommonIssueStepProbe CommonIssueStepKind = 0
	// CommonIssueStepSelected says that an issue meets the requirement.
	CommonIssueStepSelected CommonIssueStepKind = 1
	// CommonIssueStepExhausted says that no issue can meet the requirement.
	CommonIssueStepExhausted CommonIssueStepKind = 2
)

// UltraIssue is one issue of a center whose catalog entry lists issues: the
// ultra-rapid centers and the near-real-time center wum_nrt.
type UltraIssue struct {
	// Date is the UTC day of the issue.
	Date time.Time
	// Issue is the time of the issue as HHMM.
	Issue string
}

// CommonIssueStep is the next step of a CommonIssuePlan.
type CommonIssueStep struct {
	// Kind says which step this is.
	Kind CommonIssueStepKind
	// Center is the center to ask, for CommonIssueStepProbe.
	Center string
	// Issue is the issue to ask for, or the selected issue.
	Issue UltraIssue
	// AvailableCount is the number of centers known to have Issue.
	AvailableCount int
}

// CommonIssuePlan searches the newest issue that several analysis centers have.
// Every center whose catalog entry lists issues takes part: the ultra-rapid
// centers igs_ult, cod_ult, esa_ult and gfz_ult, and the near-real-time center
// wum_nrt with its hourly issues.
// It asks nothing itself: the caller looks for the issue of each
// CommonIssueStepProbe and records the outcome. Candidates are the cataloged
// issues of the target day and the day before, newest first. Two centers with
// the same issue may still have different sample intervals. Methods may be called
// from several goroutines. Close releases the plan.
type CommonIssuePlan struct {
	native *native.CommonIssuePlan
}

// NewCommonIssuePlan plans the search for a target time. atLeast is read for
// CommonIssueAtLeast only. Centers without separate issues are not part of the
// plan. The catalog has only issue 0000 of cod_ult, so CommonIssueAll with that
// center can select only an issue 0000. A refused plan is a CommonIssueError.
func NewCommonIssuePlan(centers []string, target time.Time, requirement CommonIssueRequirement, atLeast int) (*CommonIssuePlan, error) {
	target = target.UTC()
	year, month, day := target.Date()
	if year < math.MinInt32 || year > math.MaxInt32 {
		return nil, fmt.Errorf("sidereon: target year %d does not fit in int32", year)
	}
	plan, err := native.NewCommonIssuePlan(centers, native.CommonIssueTarget{
		Year: int32(year), Month: uint8(month), Day: uint8(day),
		Hour: uint8(target.Hour()), Minute: uint8(target.Minute()), Second: uint8(target.Second()),
	}, uint32(requirement), atLeast)
	if err != nil {
		return nil, publicError(err)
	}
	return &CommonIssuePlan{native: plan}, nil
}

func (plan *CommonIssuePlan) handle() *native.CommonIssuePlan {
	if plan == nil {
		return nil
	}
	return plan.native
}

// Close releases the plan. It is idempotent.
func (plan *CommonIssuePlan) Close() error { return publicError(plan.handle().Close()) }

// Step returns the next step for the outcomes recorded so far and changes nothing.
func (plan *CommonIssuePlan) Step() (CommonIssueStep, error) {
	step, err := plan.handle().Step()
	if err != nil {
		return CommonIssueStep{}, publicError(err)
	}
	result := CommonIssueStep{Kind: CommonIssueStepKind(step.Kind), Center: step.Center, AvailableCount: step.AvailableCount}
	if step.Issue.Issue != "" {
		result.Issue = UltraIssue{
			Date:  time.Date(int(step.Issue.Year), time.Month(step.Issue.Month), int(step.Issue.Day), 0, 0, 0, 0, time.UTC),
			Issue: step.Issue.Issue,
		}
	}
	return result, nil
}

// AvailableCenters returns the centers recorded with the issue of the current step.
func (plan *CommonIssuePlan) AvailableCenters() ([]string, error) {
	centers, err := plan.handle().AvailableCenters()
	return centers, publicError(err)
}

// Record records the outcome of the current CommonIssueStepProbe. Any other
// center or issue is refused with a CommonIssueError and changes nothing.
func (plan *CommonIssuePlan) Record(center string, issue UltraIssue, outcome CenterIssueOutcome) error {
	year, month, day := issue.Date.UTC().Date()
	if year < math.MinInt32 || year > math.MaxInt32 {
		return fmt.Errorf("sidereon: issue year %d does not fit in int32", year)
	}
	return publicError(plan.handle().Record(center, native.UltraIssue{Year: int32(year), Month: uint8(month), Day: uint8(day), Issue: issue.Issue}, uint32(outcome)))
}

// ProductCacheLayoutRoot returns the folder below a cache root that holds the
// exact product cache, with forward slashes.
func ProductCacheLayoutRoot() (string, error) {
	root, err := native.ProductCacheLayoutRoot()
	return root, publicError(err)
}

// ProductCacheRelativePath returns the stable path of a product below a cache
// root, with forward slashes: the path to give OpenExactCacheSingleFlight. The
// committed files are not at this path but below the .sidereon-cache-v3 folder
// beside it; read them through the cache functions.
func ProductCacheRelativePath(identity ProductIdentity, source DistributionSource) (string, error) {
	value, err := nativeProductIdentity(identity)
	if err != nil {
		return "", err
	}
	path, err := native.ProductCacheRelativePath(value, native.DistributionSource(source))
	return path, publicError(err)
}

// WithoutFormatVersion returns the identity with an open format version, as the
// catalog gives it before a download.
func (identity ProductIdentity) WithoutFormatVersion() (ProductIdentity, error) {
	value, err := nativeProductIdentity(identity)
	if err != nil {
		return ProductIdentity{}, err
	}
	result, err := native.ProductIdentityWithoutFormatVersion(value)
	if err != nil {
		return ProductIdentity{}, publicError(err)
	}
	return publicIdentity(result), nil
}

// IsSatisfiedBy reports whether available is the product that identity asks for.
// Without a format version identity accepts any; a stated version must match. All
// other fields must be equal.
func (identity ProductIdentity) IsSatisfiedBy(available ProductIdentity) (bool, error) {
	requested, err := nativeProductIdentity(identity)
	if err != nil {
		return false, err
	}
	value, err := nativeProductIdentity(available)
	if err != nil {
		return false, err
	}
	satisfied, err := native.ProductIdentityIsSatisfiedBy(requested, value)
	return satisfied, publicError(err)
}

// IsServedByCached reports whether a cached entry may serve identity from source.
// entrySource and entryResolved are the source and the resolved identity in the
// provenance of the entry.
func (identity ProductIdentity) IsServedByCached(source, entrySource DistributionSource, entryResolved ProductIdentity) (bool, error) {
	requested, err := nativeProductIdentity(identity)
	if err != nil {
		return false, err
	}
	resolved, err := nativeProductIdentity(entryResolved)
	if err != nil {
		return false, err
	}
	served, err := native.ProductIdentityIsServedByCached(requested, native.DistributionSource(source), native.DistributionSource(entrySource), resolved)
	return served, publicError(err)
}

// CacheLookupAlternatives returns the other identities whose cached entry may
// hold the product, in the order to read them. The format version is part of the
// cache key, so a product cached with its version is not found by a request
// without one. Take the first complete entry that IsServedByCached accepts.
func (identity ProductIdentity) CacheLookupAlternatives() ([]ProductIdentity, error) {
	value, err := nativeProductIdentity(identity)
	if err != nil {
		return nil, err
	}
	alternatives, err := native.ProductCacheLookupAlternatives(value)
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]ProductIdentity, len(alternatives))
	for i, alternative := range alternatives {
		result[i] = publicIdentity(alternative)
	}
	return result, nil
}
