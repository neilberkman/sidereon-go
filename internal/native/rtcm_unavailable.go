//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativeRTCMGPSEphemeris struct {
	SatelliteID              uint8
	WeekNumber               uint16
	SVAccuracy, CodeOnL2     uint8
	IDOT                     int32
	IODE                     uint8
	TOC                      uint16
	AF2                      int16
	AF1, AF0                 int32
	IODC                     uint16
	CRS, DeltaN              int32
	M0                       int64
	CUC                      int32
	Eccentricity             uint64
	CUS                      int32
	SqrtA                    uint64
	TOE                      uint16
	CIC                      int32
	Omega0                   int64
	CIS                      int32
	I0                       int64
	CRC                      int32
	Omega                    int64
	OmegaDot                 int32
	TGD                      int16
	SVHealth                 uint8
	L2PDataFlag, FitInterval bool
}

type NativeRTCMQZSSEphemeris struct {
	SatelliteID    uint8
	TOC            uint16
	AF2            int16
	AF1, AF0       int32
	IODE           uint8
	CRS, DeltaN    int32
	M0             int64
	CUC            int32
	Eccentricity   uint64
	CUS            int32
	SqrtA          uint64
	TOE            uint16
	CIC            int32
	Omega0         int64
	CIS            int32
	I0             int64
	CRC            int32
	Omega          int64
	OmegaDot, IDOT int32
	CodesOnL2      uint8
	WeekNumber     uint16
	URA, SVHealth  uint8
	TGD            int16
	IODC           uint16
	FitInterval    bool
}

type NativeRTCMBeidouEphemeris struct {
	SatelliteID  uint8
	WeekNumber   uint16
	SVURAI       uint8
	IDOT         int32
	AODE         uint8
	TOC          uint32
	AF2          int16
	AF1, AF0     int32
	AODC         uint8
	CRS, DeltaN  int32
	M0           int64
	CUC          int32
	Eccentricity uint64
	CUS          int32
	SqrtA        uint64
	TOE          uint32
	CIC          int32
	Omega0       int64
	CIS          int32
	I0           int64
	CRC          int32
	Omega        int64
	OmegaDot     int32
	TGD1, TGD2   int16
	SVHealth     bool
}

type NativeRTCMGalileoFNavEphemeris struct {
	SatelliteID        uint8
	WeekNumber, IodNav uint16
	SISA               uint8
	IDOT               int32
	TOC                uint16
	AF2                int16
	AF1                int32
	AF0                int64
	CRS, DeltaN        int32
	M0                 int64
	CUC                int32
	Eccentricity       uint64
	CUS                int32
	SqrtA              uint64
	TOE                uint16
	CIC                int32
	Omega0             int64
	CIS                int32
	I0                 int64
	CRC                int32
	Omega              int64
	OmegaDot           int32
	BGDE5AE1           int16
	E5ASignalHealth    uint8
	E5ADataValidity    bool
	Reserved           uint8
}

type NativeRTCMGalileoINavEphemeris struct {
	SatelliteID        uint8
	WeekNumber, IodNav uint16
	SISAIndex          uint8
	IDOT               int32
	TOC                uint16
	AF2                int16
	AF1                int32
	AF0                int64
	CRS, DeltaN        int32
	M0                 int64
	CUC                int32
	Eccentricity       uint64
	CUS                int32
	SqrtA              uint64
	TOE                uint16
	CIC                int32
	Omega0             int64
	CIS                int32
	I0                 int64
	CRC                int32
	Omega              int64
	OmegaDot           int32
	BGDE5AE1, BGDE5BE1 int16
	E5BSignalHealth    uint8
	E5BDataValidity    bool
	E1BSignalHealth    uint8
	E1BDataValidity    bool
	Reserved           uint8
}

type NativeRTCMGLONASSEphemeris struct {
	SatelliteID, FrequencyChannel            uint8
	AlmanacHealth, AlmanacHealthAvailability bool
	P1                                       uint8
	TK                                       uint16
	BNMSB, P2                                bool
	TB                                       uint8
	XNDot, XN                                int32
	XNDotDot                                 int8
	YNDot, YN                                int32
	YNDotDot                                 int8
	ZNDot, ZN                                int32
	ZNDotDot                                 int8
	P3                                       bool
	GammaN                                   int16
	MP                                       uint8
	MLNThird                                 bool
	TauN                                     int32
	DeltaTauN                                int8
	EN                                       uint8
	MP4                                      bool
	MFT                                      uint8
	MNT                                      uint16
	MM                                       uint8
	AdditionalDataAvailable                  bool
	NA                                       uint16
	TauC                                     int64
	MN4                                      uint8
	MTauGPS                                  int32
	MLNFifth                                 bool
	Reserved                                 uint8
}

func DecodeRTCMFrame([]byte) ([]byte, int, error) {
	return nil, 0, unavailable()
}
func BuildRTCMAntennaDescriptor(uint16, uint16, uint8, string, *string, *string, *string, *string) (*RtcmMessages, error) {
	return nil, unavailable()
}
func BuildRTCMMSM(NativeRTCMMSMInfo, []NativeRTCMMSMSatellite, []NativeRTCMMSMSignal) (*RtcmMessages, error) {
	return nil, unavailable()
}
func BuildRTCMStation(NativeRTCMStationCoordinates) (*RtcmMessages, error) {
	return nil, unavailable()
}
func BuildRTCMGPSEphemeris(NativeRTCMGPSEphemeris) (*RtcmMessages, error) {
	return nil, unavailable()
}
func BuildRTCMQZSSEphemeris(NativeRTCMQZSSEphemeris) (*RtcmMessages, error) {
	return nil, unavailable()
}
func BuildRTCMBeiDouEphemeris(NativeRTCMBeidouEphemeris) (*RtcmMessages, error) {
	return nil, unavailable()
}
func BuildRTCMGalileoFNavEphemeris(NativeRTCMGalileoFNavEphemeris) (*RtcmMessages, error) {
	return nil, unavailable()
}
func BuildRTCMGalileoINavEphemeris(NativeRTCMGalileoINavEphemeris) (*RtcmMessages, error) {
	return nil, unavailable()
}
func BuildRTCMGLONASSEphemeris(NativeRTCMGLONASSEphemeris) (*RtcmMessages, error) {
	return nil, unavailable()
}
func (*RtcmMessages) BeidouEphemeris(int) (NativeRTCMBeidouEphemeris, error) {
	return NativeRTCMBeidouEphemeris{}, unavailable()
}
func (*RtcmMessages) GLONASSEphemeris(int) (NativeRTCMGLONASSEphemeris, error) {
	return NativeRTCMGLONASSEphemeris{}, unavailable()
}
func (*RtcmMessages) GPSEphemeris(int) (NativeRTCMGPSEphemeris, error) {
	return NativeRTCMGPSEphemeris{}, unavailable()
}
func (*RtcmMessages) GalileoFNavEphemeris(int) (NativeRTCMGalileoFNavEphemeris, error) {
	return NativeRTCMGalileoFNavEphemeris{}, unavailable()
}
func (*RtcmMessages) GalileoINavEphemeris(int) (NativeRTCMGalileoINavEphemeris, error) {
	return NativeRTCMGalileoINavEphemeris{}, unavailable()
}
func (*RtcmMessages) QZSSEphemeris(int) (NativeRTCMQZSSEphemeris, error) {
	return NativeRTCMQZSSEphemeris{}, unavailable()
}
func (*RtcmMessages) SSRClockRecords(int) ([]NativeSsrClockRecord, error) {
	return nil, unavailable()
}
func (*RtcmMessages) SSRCodeBiasRecords(int) ([]NativeSsrCodeBiasRecord, error) {
	return nil, unavailable()
}
func (*RtcmMessages) SSRCodeBiasSignals(int, int) ([]NativeSsrCodeBiasSignal, error) {
	return nil, unavailable()
}
func (*RtcmMessages) SSRInfo(int) (NativeSsrInfo, error) {
	return NativeSsrInfo{}, unavailable()
}
func (*RtcmMessages) SSROrbitRecords(int) ([]NativeSsrOrbitRecord, error) {
	return nil, unavailable()
}
func (*RtcmMessages) SSRPhaseBiasRecords(int) ([]NativeSsrPhaseBiasRecord, error) {
	return nil, unavailable()
}
func (*RtcmMessages) SSRPhaseBiasSignals(int, int) ([]NativeSsrPhaseBiasSignal, error) {
	return nil, unavailable()
}
func (*RtcmMessages) SSRURARecords(int) ([]NativeSsrUraRecord, error) {
	return nil, unavailable()
}
