package native

// SBASDeparture is a departure from the SBAS format.
type SBASDeparture struct {
	Kind                                              uint32
	Line                                              int
	Preamble, DeclaredMessageType, CarriedMessageType uint8
}

// SBASLogOptions states how an SBAS log is read.
type SBASLogOptions struct {
	Policy           uint32
	HasReferenceWeek bool
	ReferenceWeek    uint32
}

// SBASSkippedLine is a line of a log that holds no record.
type SBASSkippedLine struct {
	Line int
	Kind uint32
}

// SBASRefusedLine is a record line of a log that was not read.
type SBASRefusedLine struct {
	Line               int
	Kind, Week         uint32
	HasWrittenChecksum bool
	WrittenChecksum    uint32
	ComputedChecksum   uint32
}

// SBASStoreOptions states how a correction store is used.
type SBASStoreOptions struct {
	AllowPartial    bool
	HasMaxStaleness bool
	MaxStalenessS   float64
}

// SBASUnavailableIGP is a grid point that cannot be used.
type SBASUnavailableIGP struct {
	LatDeg, LonDeg float64
	VerticalDelay  uint16
	GIVEI          uint8
	Reason         uint32
}
