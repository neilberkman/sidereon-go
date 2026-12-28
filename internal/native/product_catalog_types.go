package native

// CatalogTime is a UTC time of whole seconds that the product catalog takes.
type CatalogTime struct {
	Year                             int
	Month, Day, Hour, Minute, Second uint8
}

// CatalogDate is a UTC day that the product catalog takes.
type CatalogDate struct {
	Year       int
	Month, Day uint8
}

// ExactCacheCommit mirrors SidereonExactCacheCommit.
type ExactCacheCommit struct {
	EntryID              string
	DistributionSource   uint32
	IdentitySHA256       string
	ProductSHA256        string
	ProductByteLength    uint64
	ArchiveSHA256        string
	ArchiveByteLength    uint64
	ProvenanceSHA256     string
	ProvenanceByteLength uint64
}
