package native

const (
	TimeRoundingNearestValue uint32 = 0
	TimeRoundingFloorValue   uint32 = 1

	LeapSecondRefuseValue          uint32 = 0
	LeapSecondFollowingSecondValue uint32 = 1
)

// CalendarDateTime holds the calendar fields of an instant in its scale.
type CalendarDateTime struct {
	Scale  uint32
	Year   int32
	Month  uint8
	Day    uint8
	Hour   uint8
	Minute uint8
	Second float64
}
