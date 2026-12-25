//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type (
	CommonIssuePlan  struct{}
	ExactCacheFlight struct{}
)

func ProductRequestTargetFor(DistributionSource, string) (ProductRequestTarget, error) {
	return ProductRequestTarget{}, unavailable()
}

func ResolveProductRedirect(DistributionSource, string, string, uint8) (ProductRequestTarget, error) {
	return ProductRequestTarget{}, unavailable()
}

func CatalogSourceAction(uint32) (uint32, error) { return 0, unavailable() }

func SummarizeCatalogSources([]uint32) (ProductSourceSummary, error) {
	return ProductSourceSummary{}, unavailable()
}

func CenterFailurePolicyDefault() (uint32, error) { return 0, unavailable() }

func CenterAbsenceReasonCode(uint32) (string, error) { return "", unavailable() }

func CenterAbsenceReasonIsFailure(uint32) (bool, error) { return false, unavailable() }

func AcquisitionFailureKindCode(uint32) (string, error) { return "", unavailable() }

func AcquisitionFailureKindFromCode(string) (uint32, bool, error) { return 0, false, unavailable() }

func AcquisitionFailureKindFromStatus(uint16, bool) (uint32, bool, error) {
	return 0, false, unavailable()
}

func AcquisitionFailureKindIsOwnHost(uint32) (bool, error) { return false, unavailable() }

func AcquisitionFailureOutcome(uint32, DistributionSource, uint16, uint32, string) (uint32, error) {
	return 0, unavailable()
}

func TransportFailureKindCode(uint32, int64) (string, error) { return "", unavailable() }

func TransportFailureKindFromCode(string) (uint32, int64, bool, error) {
	return 0, 0, false, unavailable()
}

func NextCandidateWalkStep(int, int, []CandidateAttempt) (CandidateWalkStep, error) {
	return CandidateWalkStep{}, unavailable()
}

func CenterAbsenceReasonFromCode(string) (uint32, bool, error) { return 0, false, unavailable() }

func CenterAbsenceReasonFromFailure(uint32) (uint32, bool, error) { return 0, false, unavailable() }

func NewCommonIssuePlan([]string, CommonIssueTarget, uint32, int) (*CommonIssuePlan, error) {
	return nil, unavailable()
}

func (*CommonIssuePlan) Close() error { return nil }

func (*CommonIssuePlan) Step() (CommonIssueStep, error) { return CommonIssueStep{}, unavailable() }

func (*CommonIssuePlan) AvailableCenters() ([]string, error) { return nil, unavailable() }

func (*CommonIssuePlan) Record(string, UltraIssue, uint32) error { return unavailable() }

func ProductCacheLayoutRoot() (string, error) { return "", unavailable() }

func ProductCacheRelativePath(ProductIdentity, DistributionSource) (string, error) {
	return "", unavailable()
}

func ProductIdentityWithoutFormatVersion(ProductIdentity) (ProductIdentity, error) {
	return ProductIdentity{}, unavailable()
}

func ProductIdentityIsSatisfiedBy(ProductIdentity, ProductIdentity) (bool, error) {
	return false, unavailable()
}

func ProductIdentityIsServedByCached(ProductIdentity, DistributionSource, DistributionSource, ProductIdentity) (bool, error) {
	return false, unavailable()
}

func ProductCacheLookupAlternatives(ProductIdentity) ([]ProductIdentity, error) {
	return nil, unavailable()
}

func ExactCachePruneOptionsInit() (ExactCachePruneOptions, error) {
	return ExactCachePruneOptions{}, unavailable()
}

func PruneExactCache(string, ExactCachePruneOptions) (ExactCachePruneReport, error) {
	return ExactCachePruneReport{}, unavailable()
}

func ExactCacheFlightBegin(string, ProductIdentity, DistributionSource, *ExactCacheSingleFlightOptions, string, bool) (*ExactCacheFlight, error) {
	return nil, unavailable()
}

func (*ExactCacheFlight) Close() error { return nil }

func (*ExactCacheFlight) Poll() (*ExactCacheEntry, *ExactCacheOwner, uint64, error) {
	return nil, nil, 0, unavailable()
}
