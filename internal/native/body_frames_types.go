package native

const (
	IAUBodyCountValue                  = 61
	BodyNameCBytesValue                = 32
	PCKNameCBytesValue                 = 64
	PCKWordCBytesValue                 = 16
	NAIFMoonIDValue              int32 = 301
	MoonPADE421FrameIDValue      int32 = 31006
	MoonMEDE421FrameIDValue      int32 = 31007
	MoonPADE440FrameIDValue      int32 = 31008
	MoonMEDE440ME421FrameIDValue int32 = 31009
	MoonMeanRadiusKmValue              = 1737.4

	BodyFixedFrameKindIAUValue      uint32 = 0
	BodyFixedFrameKindMoonPAValue   uint32 = 1
	BodyFixedFrameKindMoonMEValue   uint32 = 2
	BodyFixedFrameKindPCKFrameValue uint32 = 3

	MoonFrameSeriesDE421Value uint32 = 0
	MoonFrameSeriesDE440Value uint32 = 1

	DAFByteOrderLittleEndianValue uint32 = 0
	DAFByteOrderBigEndianValue    uint32 = 1

	PositiveLongitudeSenseEastValue uint32 = 0
	PositiveLongitudeSenseWestValue uint32 = 1

	SubPointMethodNearPointValue uint32 = 0
	SubPointMethodInterceptValue uint32 = 1
)

type BodyFixedFrame struct {
	Kind       uint32
	IAUBody    uint32
	MoonSeries uint32
	PCKFrameID int32
	BodyID     int32
}

type BodyFixedPositionKm struct {
	Frame      BodyFixedFrame
	PositionKm [3]float64
}

type BodyFixedStateKm struct {
	Frame       BodyFixedFrame
	PositionKm  [3]float64
	VelocityKmS [3]float64
}

type BodyInertialPositionKm struct {
	CenterBodyID int32
	PositionKm   [3]float64
}

type BodyInertialStateKm struct {
	CenterBodyID int32
	PositionKm   [3]float64
	VelocityKmS  [3]float64
}

type BodyOrientationInfo struct {
	Frame                   BodyFixedFrame
	ETTDBS                  float64
	RotationICRFToFixed     [3][3]float64
	RotationRateICRFToFixed [3][3]float64
}

type IAUBodyInfo struct {
	Body                   uint32
	NAIFID                 int32
	Name                   string
	IAUFrameName           string
	RadiiKm                [3]float64
	IsRetrograde           bool
	PositiveLongitudeSense uint32
	Frame                  BodyFixedFrame
}

type IAUOrientationAngles struct {
	Body                   uint32
	ETTDBS                 float64
	PoleRARad              float64
	PoleDecRad             float64
	PrimeMeridianRad       float64
	PoleRARateRadS         float64
	PoleDecRateRadS        float64
	PrimeMeridianRateRadS  float64
	PoleRA0To2PiRad        float64
	PrimeMeridian0To2PiRad float64
}

type DAFFileRecord struct {
	IDWord            string
	FileType          string
	DoubleComponents  int32
	IntegerComponents int32
	InternalName      string
	ForwardRecord     int32
	BackwardRecord    int32
	FreeAddress       int32
	ByteOrder         uint32
	BinaryFormat      string
}

type PCKSegmentDescriptor struct {
	Name         string
	StartET      float64
	StopET       float64
	FrameID      int32
	BaseFrameID  int32
	DataType     int32
	StartAddress int32
	EndAddress   int32
}

type PCKTransform struct {
	FrameID                 int32
	BaseFrameID             int32
	ETTDBS                  float64
	Rotation                [3][3]float64
	RotationRate            [3][3]float64
	StateTransform6x6       [6][6]float64
	AngularVelocityBaseRadS [3]float64
}

type MoonFrameSeriesInfo struct {
	Series            uint32
	PAFrameID         int32
	MEFrameID         int32
	METoPAEulerArcsec [3]float64
	PAFrame           BodyFixedFrame
	MEFrame           BodyFixedFrame
}

type BodyEllipsoid struct {
	AKm float64
	BKm float64
	CKm float64
}

type PlanetocentricPosition struct {
	LongitudeEastRad float64
	LatitudeRad      float64
	RadiusKm         float64
}

type PlanetographicPosition struct {
	LongitudeRad   float64
	LatitudeRad    float64
	AltitudeKm     float64
	LongitudeSense uint32
}

type SubPointResult struct {
	SurfacePoint        BodyFixedPositionKm
	ObserverToSurfaceKm [3]float64
	RangeKm             float64
	AltitudeKm          float64
	SurfaceNormal       [3]float64
}

type IlluminationAngles struct {
	PhaseRad                float64
	IncidenceRad            float64
	EmissionRad             float64
	PhaseDeg                float64
	IncidenceDeg            float64
	EmissionDeg             float64
	IlluminatorElevationDeg float64
}

type LocalENUBasis struct {
	East  [3]float64
	North [3]float64
	Up    [3]float64
}

type BodySurfaceLookAngle struct {
	AzimuthDeg       float64
	ElevationDeg     float64
	RangeKm          float64
	AzimuthRad       float64
	ElevationRad     float64
	TopocentricENUKm [3]float64
}

type BodySurfaceObserver struct {
	Frame      BodyFixedFrame
	Ellipsoid  BodyEllipsoid
	PositionKm [3]float64
}

type BodyObserveOptions struct {
	LightTime  bool
	Deflection bool
	Aberration bool
}

type BodySurfaceObservation struct {
	LookAngle           BodySurfaceLookAngle
	LightTimeS          float64
	AstrometricICRFKm   [3]float64
	ApparentICRFKm      [3]float64
	ApparentBodyFixedKm [3]float64
}
