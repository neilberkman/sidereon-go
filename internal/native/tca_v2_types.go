package native

// TCAPCOptionsV2 mirrors SidereonTcaPcOptionsV2 with independent per-side
// default-covariance flags.
type TCAPCOptionsV2 struct {
	HardBodyRadiusKm              float64
	Method                        uint32
	UseDefaultPrimaryCovariance   bool
	PrimaryCovarianceKm2          [3][3]float64
	UseDefaultSecondaryCovariance bool
	SecondaryCovarianceKm2        [3][3]float64
}
