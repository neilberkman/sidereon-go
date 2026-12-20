package native

// IonexSlantRequest is one whole-UTC-second IONEX query.
type IonexSlantRequest struct {
	LatDeg, LonDeg, AzimuthDeg, ElevationDeg float64
	EpochJ2000S                              int64
	FrequencyHz                              float64
	ReceiverHeightM                          *float64
}

// IonexSlantRow holds one whole-UTC-second IONEX slant-delay batch result.
type IonexSlantRow struct {
	IsOK        bool
	Status      uint32
	Evaluation  IonexSlantDelayEvaluation
	Error       IonexSlantError
	Message     string
	MappingCode string
}

// IonexSlantResultList owns detached whole-UTC-second IONEX slant-delay results.
type IonexSlantResultList struct {
	Rows []IonexSlantRow
}
