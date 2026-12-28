package native

// RINEXObsEpochDetails is one epoch of an observation file with all of its first line.
type RINEXObsEpochDetails struct {
	HasEpoch               bool
	Epoch                  NativeCalendarEpoch
	Flag                   uint8
	SatelliteCount         int
	HasReceiverClockOffset bool
	ReceiverClockOffsetS   float64
	HasPicoseconds         bool
	Picoseconds            uint32
	DeclaredRecordCount    int
	EventRecords           []string
	CycleSlips             []NativeRinexObsValue
}

// RINEXObsCodeSelection holds codes of one system. Nil codes are all.
type RINEXObsCodeSelection struct {
	System uint32
	Codes  []string
}

// RINEXObsHeaderEdit holds changes of an observation header; nil leaves a field.
type RINEXObsHeaderEdit struct {
	MarkerName, MarkerNumber                      *string
	ClearMarkerNumber                             bool
	MarkerType, Observer, Agency                  *string
	ReceiverType, ReceiverNumber, ReceiverVersion *string
	AntennaType, AntennaNumber                    *string
	AntennaHeightM                                *float64
	AntennaEccentricityENM                        *[2]float64
	ApproxPositionM                               *[3]float64
}

// RINEXObsHeaderChange is one changed field of an observation header.
type RINEXObsHeaderChange struct {
	Field, NewValue string
	HasOldValue     bool
	OldValue        string
	HasWarning      bool
	Warning         string
}

// Versions of a compressed observation file.
const (
	CRINEXVersion1Value uint32 = 1
	CRINEXVersion3Value uint32 = 3
)

// CRINEXEpoch is one epoch or event of a compressed observation file.
type CRINEXEpoch struct {
	Event          bool
	EpochLine      string
	EventLines     []string
	HasClock       bool
	Clock          int64
	HasPicoseconds bool
	Picoseconds    string
	Satellites     []CRINEXSatellite
}

// CRINEXSatellite is one satellite of an epoch.
type CRINEXSatellite struct {
	Satellite string
	Values    []CRINEXValue
	Flags     string
}

// CRINEXValue is one value in thousandths of its unit.
type CRINEXValue struct {
	HasValue bool
	Milli    int64
}

// TecGridSlantOptions are the options of the slant functions of a TEC grid.
type TecGridSlantOptions struct {
	MinElevationRad, EarthRadiusM, ShellHeightM, NaNPiercePointHeightM float64
	MissingNodePolicy                                                  uint32
	ToGeodetic                                                         func([3]float64) ([3]float64, error)
}

// TecGridSlantTEC is the electron content of a ray.
type TecGridSlantTEC struct {
	VTECTECU, STECTECU float64
	Degraded           IonexNodeGap
}

// TecGridSlantDelay is the delay of a code along a ray.
type TecGridSlantDelay struct {
	DelayM   float64
	Degraded IonexNodeGap
}
