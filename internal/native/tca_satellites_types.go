package native

// TCAWindow is the start and the end of a search as split Julian dates.
type TCAWindow struct{ StartWhole, StartFraction, EndWhole, EndFraction float64 }

// TCACatalogSatellite is a named satellite of a catalog.
type TCACatalogSatellite struct {
	Name      string
	Satellite *Sgp4Satellite
}

// CatalogStateVector is an object of a state vector catalog.
type CatalogStateVector struct {
	PositionKm       [3]float64
	VelocityKmPerS   [3]float64
	CovarianceKm2    [3][3]float64
	HardBodyRadiusKm float64
}

// CatalogPair is a pair of a state vector catalog.
type CatalogPair struct {
	FirstIndex, SecondIndex int
	MissKm                  float64
}

// CatalogScreeningOptions are the options of a state vector screening.
type CatalogScreeningOptions struct {
	MissThresholdKm float64
	PCThreshold     float64
	Method          uint32
}

// CatalogScreeningRow is a pair with its collision probability, or the reason why there is none.
type CatalogScreeningRow struct {
	Pair           CatalogPair
	HasProbability bool
	Probability    CollisionPC
	Error          []byte
}
