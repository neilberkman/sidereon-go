package native

const MaxLambdaSearchIterationsValue uint64 = 10_000_000

type LambdaSearchOptions struct {
	IterationLimit uint64
}

type RelposOptionsV2 struct {
	Base                   RelposOptions
	HydrostaticTroposphere bool
}
