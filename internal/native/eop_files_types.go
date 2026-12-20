package native

const (
	EOPFileFormatFinals2000AValue       uint32 = 0
	EOPFileFormatFinalsIAU1980Value     uint32 = 1
	EOPFileFormatEOP20C04Value          uint32 = 2
	EOPFileFormatEOP14C04Value          uint32 = 3
	EOPFileFormatLeapSecondsListValue   uint32 = 4
	EOPFileFormatIERSLeapSecondDatValue uint32 = 5
	EOPFileFormatTAIUTCDatValue         uint32 = 6
)

type EOPConversionOptions struct {
	PreferBulletinB          bool
	IncludePredictions       bool
	UsePoleRates             bool
	SkipMissingLOD           bool
	SkipMissingCelestialPole bool
}
