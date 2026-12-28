package native

// SSRBiasQueryResult is a code or phase bias at one time.
type SSRBiasQueryResult struct {
	Status                    uint32
	HasBiasM                  bool
	BiasM                     float64
	HasBiasCycles             bool
	BiasCycles                float64
	Signal                    PppSsrSignalKey
	HasSourceSignal           bool
	SourceSignal              PppSsrSignalKey
	HasSolution               bool
	Solution                  PppSsrSolutionID
	HasIODSSR                 bool
	IODSSR                    uint8
	HasRefEpoch               bool
	RefEpochJ2000S            float64
	HasLifetime               bool
	LifetimeIsValidity        bool
	LifetimeS                 float64
	Reason                    uint32
	ReasonRefEpochJ2000S      float64
	ReasonExpiryEpochJ2000S   float64
	ReasonValidityIntervalS   float64
	HasDiscontinuityIndicator bool
	IndicatorIsHAS            bool
	DiscontinuityIndicator    uint8
	HasDiscontinuity          bool
	Discontinuity             uint32
	PreviousIndicator         uint8
	CurrentIndicator          uint8
	PreviousSolution          PppSsrSolutionID
	CurrentSolution           PppSsrSolutionID
}

// SSRPhaseContinuityInfo is what the arc of a phase bias states.
type SSRPhaseContinuityInfo struct {
	SatelliteID    string
	Signal         PppSsrSignalKey
	Solution       PppSsrSolutionID
	ArcStartJ2000S float64
	RawIndicator   uint8
	Generation     uint32
}

// SSRSourceOptions holds more options of an SSR-corrected source.
type SSRSourceOptions struct {
	RegionalProviders []uint16
	SatelliteAntennas *ANTEX
	SatelliteAttitude uint32
	PermissiveUT1     bool
	UT1Departure      *uint32
}
