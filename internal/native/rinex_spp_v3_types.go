package native

// NativeSignalPolicyEntry holds one constellation's ordered RINEX code list.
type NativeSignalPolicyEntry struct {
	System uint32
	Codes  []string
}

// NativeRinexSPPOptionsV3 carries the complete V3 RINEX/RTCM SPP assembly options.
type NativeRinexSPPOptionsV3 struct {
	Base                       NativeRinexSPPOptions
	GalileoIonosphere          uint32
	ReplaceDefaultSignalPolicy bool
	SignalPolicy               []NativeSignalPolicyEntry
	SatellitesEnabled          bool
	Satellites                 []string
}
