package native

// PppPhaseContinuity is the arc on which an ambiguity was estimated.
type PppPhaseContinuity struct {
	AmbiguityID, Signal string
	Token               *SsrPhaseContinuityToken
}

// PppSsrBiasOptions states which biases of an SSR stream a solve takes.
type PppSsrBiasOptions struct {
	ApplyCodeBiases, ApplyPhaseBiases bool
	Continuity                        []PppPhaseContinuity
}

// PppStatedBias holds the ionosphere-free biases of one observation.
type PppStatedBias struct {
	EpochIndex               int
	SatelliteID, AmbiguityID string
	HasCodeBiasM             bool
	CodeBiasM                float64
	HasPhaseBiasM            bool
	PhaseBiasM               float64
}

// PppSsrBiasRecord is a record that an applied bias was formed from.
type PppSsrBiasRecord struct {
	Signal         PppSsrSignalKey
	Solution       PppSsrSolutionID
	IODSSR         uint8
	RefEpochJ2000S float64
}

// PppSsrBias holds the biases of one observation in a correction lookup.
type PppSsrBias struct {
	PppStatedBias
	CodeRecords, PhaseRecords []PppSsrBiasRecord
}

// PppSsrBiasSummary holds the counts of a report on SSR biases.
type PppSsrBiasSummary struct {
	Status                                                                 uint32
	CodeAppliedCount, CodeFailedCount, PhaseAppliedCount, PhaseFailedCount int
	PhaseDiscontinuityCount, ObservationCount                              int
}

// PppSsrBiasObservation is what a report says about one observation.
type PppSsrBiasObservation struct {
	EpochIndex               int
	SatelliteID, AmbiguityID string
	Application              PppSsrApplication
}
