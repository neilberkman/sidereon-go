package native

const (
	ModernNavMessageBeiDouCNAV1Value uint32 = 0
	ModernNavMessageBeiDouCNAV2Value uint32 = 1
	ModernNavMessageBeiDouCNAV3Value uint32 = 2
	ModernNavMessageNavICL1Value     uint32 = 3

	BeiDouSatelliteTypeGEOValue  uint8 = 1
	BeiDouSatelliteTypeIGSOValue uint8 = 2
	BeiDouSatelliteTypeMEOValue  uint8 = 3

	ModernNavParametersBeiDouValue uint32 = 0
	ModernNavParametersNavICValue  uint32 = 1

	BeiDouSPPSignalB1CDataValue  uint32 = 4
	BeiDouSPPSignalB1CPilotValue uint32 = 5
	BeiDouSPPSignalB2ADataValue  uint32 = 6
	BeiDouSPPSignalB2APilotValue uint32 = 7
	BeiDouSPPSignalB2BIValue     uint32 = 8

	NavMessagePreferLegacyValue uint32 = 0
	NavMessagePreferModernValue uint32 = 1
)

type NativeNavEpoch struct {
	Year   int32
	Month  uint8
	Day    uint8
	Hour   uint8
	Minute uint8
	Second float64
}

type NativeBeiDouCNAVFields struct {
	HasSatelliteType bool
	SatelliteType    uint8
	HasTopSOW        bool
	TopSOW           float64
	HasSISAI         [4]bool
	SISAI            [4]int8
	HasSISMAI        bool
	SISMAI           int8
	HasIntegrity     bool
	Integrity        uint8
	HasISCB1CDS      bool
	ISCB1CDS         float64
	HasISCB2ADS      bool
	ISCB2ADS         float64
	HasTGDB1CPS      bool
	TGDB1CPS         float64
	HasTGDB2APS      bool
	TGDB2APS         float64
	HasTGDB2BIS      bool
	TGDB2BIS         float64
	HasIODE          bool
	IODE             uint8
	HasIODC          bool
	IODC             uint16
}

type NativeNavICL1Fields struct {
	HasIODEC      bool
	IODEC         uint8
	HasURAI       bool
	URAI          int8
	HasRSF        bool
	RSF           uint8
	HasTGDL1PL5S  bool
	TGDL1PL5S     float64
	HasTGDSL5S    bool
	TGDSL5S       float64
	HasISCSL1PS   bool
	ISCSL1PS      float64
	HasISCL1DL1PS bool
	ISCL1DL1PS    float64
	HasISCL1PSS   bool
	ISCL1PSS      float64
	HasISCL1DSS   bool
	ISCL1DSS      float64
}

type NativeModernBroadcastRecord struct {
	SatelliteID                  string
	Message                      uint32
	ClockEpoch                   NativeNavEpoch
	Toc                          NativeGnssWeekTow
	Toe                          NativeGnssWeekTow
	Elements                     NativeKeplerianElements
	Clock                        NativeClockPolynomial
	HasADotMPerS                 bool
	ADotMPerS                    float64
	HasDeltaNDotRadPerS2         bool
	DeltaNDotRadPerS2            float64
	HasHealth                    bool
	Health                       uint8
	HasStatedTransmissionTimeSOW bool
	StatedTransmissionTimeSOW    float64
	ParametersKind               uint32
	BeiDou                       NativeBeiDouCNAVFields
	NavIC                        NativeNavICL1Fields
}

type NativeModernBroadcastEvaluation struct {
	State         NativeSatelliteState
	VelocityMPerS [3]float64
}
