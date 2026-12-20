package native

const (
	AlmanacTimeScaleTTValue  uint32 = 0
	AlmanacTimeScaleTDBValue uint32 = 1
)

type AlmanacJDWindow struct {
	Start                JulianDate
	End                  JulianDate
	Scale                uint32
	StepSeconds          float64
	TimeToleranceSeconds float64
}

type SeasonEventJD struct {
	Time JulianDate
	Kind uint32
}

type MoonPhaseEventJD struct {
	Time JulianDate
	Kind uint32
}

type EclipseEventJD struct {
	TimeMaximum     JulianDate
	Kind            uint32
	Magnitude       float64
	MoonLatitudeDeg float64
	Gamma           float64
	Uncertain       bool
}
