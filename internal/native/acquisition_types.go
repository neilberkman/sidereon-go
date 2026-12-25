package native

// MaxProductRedirects is SIDEREON_MAX_PRODUCT_REDIRECTS.
const MaxProductRedirects = 8

type ProductRequestTarget struct {
	URL, Host        string
	Credentials      uint32
	UpgradedFromHTTP bool
}

type ProductSourceSummary struct {
	Kind    uint32
	Attempt int
}

type CandidateAttempt struct {
	Candidate, Source int
	Delivered         bool
	Outcome           uint32
}

type CandidateWalkStep struct {
	Kind              uint32
	Candidate, Source int
	HasAttempt        bool
	Attempt           int
}

type UltraIssue struct {
	Year       int32
	Month, Day uint8
	Issue      string
}

type CommonIssueStep struct {
	Kind           uint32
	Center         string
	Issue          UltraIssue
	AvailableCount int
}

type CommonIssueTarget struct {
	Year                             int32
	Month, Day, Hour, Minute, Second uint8
}

type ExactCachePruneOptions struct {
	HasMaxAge        bool
	MaxAgeMS         uint64
	HasMaxTotalBytes bool
	MaxTotalBytes    uint64
	PathGraceMS      uint64
	DryRun           bool
}

type ExactCachePruneItem struct {
	RelativePath, Source, Detail string
	HasDetail                    bool
	Bytes                        uint64
	HasCommittedAt               bool
	CommittedAtUnixSeconds       int64
	CommittedAtNanoseconds       uint32
	Reason, Action               uint32
}

type ExactCachePruneUntouched struct{ RelativePath, Detail string }

type ExactCachePruneReport struct {
	DryRun                                                    bool
	EntriesSeen, BytesBefore, BytesAfter                      uint64
	BytesRetired, BytesRemoved, BytesOverLimit, BytesUncommit uint64
	Items                                                     []ExactCachePruneItem
	Untouched                                                 []ExactCachePruneUntouched
}
