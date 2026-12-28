package native

// SystemIonosphere is the ionosphere model of one system in a position solution.
type SystemIonosphere struct{ System, Model uint32 }

// AlmanacSearchDefaults are the default steps and tolerance of the almanac searches.
type AlmanacSearchDefaults struct{ StepSeconds, TransitStepSeconds, TimeToleranceSeconds float64 }
