package native

type TCACatalogEntry struct {
	Name    string
	Line1   string
	Line2   string
	OpsMode uint32
}

type TCACatalogScreeningOptions struct {
	Finder             TCAFinderOptions
	MaxGridMemoryBytes uint64
	Parallel           bool
}

type TCACatalogHit struct {
	PrimaryIndex   uint64
	SecondaryIndex uint64
	Candidate      TCACandidate
}

type TCACatalogStageCounts struct {
	PairsTotal             uint64
	DiscardedRadial        uint64
	DiscardedOrbitGeometry uint64
	DiscardedTimeWindow    uint64
	DiscardedGrid          uint64
	SearchedPairs          uint64
	UnboundedSatellites    uint64
	TimeTiles              uint64
}
