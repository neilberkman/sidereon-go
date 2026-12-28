package native

// AraimFaultHypothesis is a fault mode before a protection level is formed.
type AraimFaultHypothesis struct {
	ExcludedSatellites       []string
	HasExcludedConstellation bool
	ExcludedConstellation    uint32
	Prior                    float64
}
