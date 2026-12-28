package native

// EventWindow is the window of a search for events.
type EventWindow struct {
	StartS, EndS, StepS, TimeToleranceS float64
}

// EventCrossing is a crossing of a threshold.
type EventCrossing struct {
	TimeS, Value float64
	Direction    uint32
}

// EventExtremum is a local maximum or minimum.
type EventExtremum struct {
	TimeS, Value float64
	Kind         uint32
}

// EventStateChange is a change of a state.
type EventStateChange struct {
	TimeS                    float64
	PreviousState, NextState bool
}
