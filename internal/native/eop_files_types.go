package native

import "fmt"

const (
	EOPFileFormatFinals2000AValue       uint32 = 0
	EOPFileFormatFinalsIAU1980Value     uint32 = 1
	EOPFileFormatEOP20C04Value          uint32 = 2
	EOPFileFormatEOP14C04Value          uint32 = 3
	EOPFileFormatLeapSecondsListValue   uint32 = 4
	EOPFileFormatIERSLeapSecondDatValue uint32 = 5
	EOPFileFormatTAIUTCDatValue         uint32 = 6

	EOPFileErrorNoneValue              uint32 = 0
	EOPFileErrorNotUTF8Value           uint32 = 1
	EOPFileErrorEmptyValue             uint32 = 2
	EOPFileErrorMalformedLineValue     uint32 = 3
	EOPFileErrorNonFiniteValue         uint32 = 4
	EOPFileErrorMissingChecksumValue   uint32 = 5
	EOPFileErrorChecksumMismatchValue  uint32 = 6
	EOPFileErrorNonMonotonicEpochValue uint32 = 7
	EOPFileErrorConversionValue        uint32 = 8
	EOPFileErrorUnknownValue           uint32 = 255
)

// EOPFileError retains the typed EOP/leap-second file error kind and 1-based line number.
type EOPFileError struct {
	Kind    uint32
	Line    uint64
	Message string
}

func (e *EOPFileError) Error() string {
	if e == nil {
		return "sidereon: EOP file error"
	}
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("sidereon: EOP file error (kind %d, line %d)", e.Kind, e.Line)
}

type EOPConversionOptions struct {
	PreferBulletinB          bool
	IncludePredictions       bool
	UsePoleRates             bool
	SkipMissingLOD           bool
	SkipMissingCelestialPole bool
}
