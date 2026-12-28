package sidereon

import (
	"runtime"

	"sidereon.dev/go/v4/internal/native"
)

// Body-fixed frame constants of the engine's astro::body_frames module.
const (
	// IAUBodyCount is the number of natural bodies with an IAU WGCCRE 2015 rotational model (61).
	IAUBodyCount = native.IAUBodyCountValue
	// NAIFMoonID is the NAIF integer body identifier of the Moon (301).
	NAIFMoonID int32 = native.NAIFMoonIDValue
	// MoonMeanRadiusKm is the IAU 2015 and pck00011.tpc mean lunar radius in kilometres (1737.4).
	MoonMeanRadiusKm = native.MoonMeanRadiusKmValue
	// MoonPADE421FrameID is the NAIF binary PCK frame ID of MOON_PA_DE421 (31006).
	MoonPADE421FrameID int32 = native.MoonPADE421FrameIDValue
	// MoonMEDE421FrameID is the NAIF fixed-offset frame ID of MOON_ME_DE421 (31007).
	MoonMEDE421FrameID int32 = native.MoonMEDE421FrameIDValue
	// MoonPADE440FrameID is the NAIF binary PCK frame ID of MOON_PA_DE440 (31008).
	MoonPADE440FrameID int32 = native.MoonPADE440FrameIDValue
	// MoonMEDE440ME421FrameID is the NAIF fixed-offset frame ID of MOON_ME_DE440_ME421 (31009).
	MoonMEDE440ME421FrameID int32 = native.MoonMEDE440ME421FrameIDValue
)

// IAUBody selects a natural body with an IAU WGCCRE 2015 rotational model from pck00011.tpc.
type IAUBody uint32

const (
	// IAUBodySun selects Sun (NAIF 10).
	IAUBodySun IAUBody = 0
	// IAUBodyMercury selects Mercury (NAIF 199).
	IAUBodyMercury IAUBody = 1
	// IAUBodyVenus selects Venus (NAIF 299).
	IAUBodyVenus IAUBody = 2
	// IAUBodyMoon selects Moon (NAIF 301).
	IAUBodyMoon IAUBody = 3
	// IAUBodyEarth selects Earth (NAIF 399; low-accuracy IAU 2009 model).
	IAUBodyEarth IAUBody = 4
	// IAUBodyPhobos selects Phobos (NAIF 401).
	IAUBodyPhobos IAUBody = 5
	// IAUBodyDeimos selects Deimos (NAIF 402).
	IAUBodyDeimos IAUBody = 6
	// IAUBodyMars selects Mars (NAIF 499).
	IAUBodyMars IAUBody = 7
	// IAUBodyIo selects Io (NAIF 501).
	IAUBodyIo IAUBody = 8
	// IAUBodyEuropa selects Europa (NAIF 502).
	IAUBodyEuropa IAUBody = 9
	// IAUBodyGanymede selects Ganymede (NAIF 503).
	IAUBodyGanymede IAUBody = 10
	// IAUBodyCallisto selects Callisto (NAIF 504).
	IAUBodyCallisto IAUBody = 11
	// IAUBodyAmalthea selects Amalthea (NAIF 505).
	IAUBodyAmalthea IAUBody = 12
	// IAUBodyThebe selects Thebe (NAIF 514).
	IAUBodyThebe IAUBody = 13
	// IAUBodyAdrastea selects Adrastea (NAIF 515).
	IAUBodyAdrastea IAUBody = 14
	// IAUBodyMetis selects Metis (NAIF 516).
	IAUBodyMetis IAUBody = 15
	// IAUBodyJupiter selects Jupiter (NAIF 599).
	IAUBodyJupiter IAUBody = 16
	// IAUBodyMimas selects Mimas (NAIF 601).
	IAUBodyMimas IAUBody = 17
	// IAUBodyEnceladus selects Enceladus (NAIF 602).
	IAUBodyEnceladus IAUBody = 18
	// IAUBodyTethys selects Tethys (NAIF 603).
	IAUBodyTethys IAUBody = 19
	// IAUBodyDione selects Dione (NAIF 604).
	IAUBodyDione IAUBody = 20
	// IAUBodyRhea selects Rhea (NAIF 605).
	IAUBodyRhea IAUBody = 21
	// IAUBodyTitan selects Titan (NAIF 606).
	IAUBodyTitan IAUBody = 22
	// IAUBodyIapetus selects Iapetus (NAIF 608).
	IAUBodyIapetus IAUBody = 23
	// IAUBodyPhoebe selects Phoebe (NAIF 609).
	IAUBodyPhoebe IAUBody = 24
	// IAUBodyJanus selects Janus (NAIF 610).
	IAUBodyJanus IAUBody = 25
	// IAUBodyEpimetheus selects Epimetheus (NAIF 611).
	IAUBodyEpimetheus IAUBody = 26
	// IAUBodyHelene selects Helene (NAIF 612).
	IAUBodyHelene IAUBody = 27
	// IAUBodyTelesto selects Telesto (NAIF 613).
	IAUBodyTelesto IAUBody = 28
	// IAUBodyCalypso selects Calypso (NAIF 614).
	IAUBodyCalypso IAUBody = 29
	// IAUBodyAtlas selects Atlas (NAIF 615).
	IAUBodyAtlas IAUBody = 30
	// IAUBodyPrometheus selects Prometheus (NAIF 616).
	IAUBodyPrometheus IAUBody = 31
	// IAUBodyPandora selects Pandora (NAIF 617).
	IAUBodyPandora IAUBody = 32
	// IAUBodyPan selects Pan (NAIF 618).
	IAUBodyPan IAUBody = 33
	// IAUBodySaturn selects Saturn (NAIF 699).
	IAUBodySaturn IAUBody = 34
	// IAUBodyAriel selects Ariel (NAIF 701).
	IAUBodyAriel IAUBody = 35
	// IAUBodyUmbriel selects Umbriel (NAIF 702).
	IAUBodyUmbriel IAUBody = 36
	// IAUBodyTitania selects Titania (NAIF 703).
	IAUBodyTitania IAUBody = 37
	// IAUBodyOberon selects Oberon (NAIF 704).
	IAUBodyOberon IAUBody = 38
	// IAUBodyMiranda selects Miranda (NAIF 705).
	IAUBodyMiranda IAUBody = 39
	// IAUBodyCordelia selects Cordelia (NAIF 706).
	IAUBodyCordelia IAUBody = 40
	// IAUBodyOphelia selects Ophelia (NAIF 707).
	IAUBodyOphelia IAUBody = 41
	// IAUBodyBianca selects Bianca (NAIF 708).
	IAUBodyBianca IAUBody = 42
	// IAUBodyCressida selects Cressida (NAIF 709).
	IAUBodyCressida IAUBody = 43
	// IAUBodyDesdemona selects Desdemona (NAIF 710).
	IAUBodyDesdemona IAUBody = 44
	// IAUBodyJuliet selects Juliet (NAIF 711).
	IAUBodyJuliet IAUBody = 45
	// IAUBodyPortia selects Portia (NAIF 712).
	IAUBodyPortia IAUBody = 46
	// IAUBodyRosalind selects Rosalind (NAIF 713).
	IAUBodyRosalind IAUBody = 47
	// IAUBodyBelinda selects Belinda (NAIF 714).
	IAUBodyBelinda IAUBody = 48
	// IAUBodyPuck selects Puck (NAIF 715).
	IAUBodyPuck IAUBody = 49
	// IAUBodyUranus selects Uranus (NAIF 799).
	IAUBodyUranus IAUBody = 50
	// IAUBodyTriton selects Triton (NAIF 801).
	IAUBodyTriton IAUBody = 51
	// IAUBodyNaiad selects Naiad (NAIF 803).
	IAUBodyNaiad IAUBody = 52
	// IAUBodyThalassa selects Thalassa (NAIF 804).
	IAUBodyThalassa IAUBody = 53
	// IAUBodyDespina selects Despina (NAIF 805).
	IAUBodyDespina IAUBody = 54
	// IAUBodyGalatea selects Galatea (NAIF 806).
	IAUBodyGalatea IAUBody = 55
	// IAUBodyLarissa selects Larissa (NAIF 807).
	IAUBodyLarissa IAUBody = 56
	// IAUBodyProteus selects Proteus (NAIF 808).
	IAUBodyProteus IAUBody = 57
	// IAUBodyNeptune selects Neptune (NAIF 899).
	IAUBodyNeptune IAUBody = 58
	// IAUBodyCharon selects Charon (NAIF 901).
	IAUBodyCharon IAUBody = 59
	// IAUBodyPluto selects Pluto (NAIF 999).
	IAUBodyPluto IAUBody = 60
)

// BodyFixedFrameKind discriminates the variants of BodyFixedFrame.
type BodyFixedFrameKind uint32

const (
	// BodyFixedFrameIAU is an IAU WGCCRE 2015 body-fixed frame (IAU_<BODY>).
	BodyFixedFrameIAU BodyFixedFrameKind = BodyFixedFrameKind(native.BodyFixedFrameKindIAUValue)
	// BodyFixedFrameMoonPA is the lunar Principal-Axis frame of a JPL DE series.
	BodyFixedFrameMoonPA BodyFixedFrameKind = BodyFixedFrameKind(native.BodyFixedFrameKindMoonPAValue)
	// BodyFixedFrameMoonME is the lunar Mean-Earth/Polar-Axis frame of a JPL DE series.
	BodyFixedFrameMoonME BodyFixedFrameKind = BodyFixedFrameKind(native.BodyFixedFrameKindMoonMEValue)
	// BodyFixedFramePCK is a NAIF binary PCK body-fixed frame identified by its frame and body IDs.
	BodyFixedFramePCK BodyFixedFrameKind = BodyFixedFrameKind(native.BodyFixedFrameKindPCKFrameValue)
)

// MoonFrameSeries selects the JPL ephemeris series that defines a lunar Principal-Axis and Mean-Earth frame pair.
type MoonFrameSeries uint32

const (
	// MoonFrameSeriesDE421 selects MOON_PA_DE421 and MOON_ME_DE421.
	MoonFrameSeriesDE421 MoonFrameSeries = MoonFrameSeries(native.MoonFrameSeriesDE421Value)
	// MoonFrameSeriesDE440 selects MOON_PA_DE440 and MOON_ME_DE440_ME421.
	MoonFrameSeriesDE440 MoonFrameSeries = MoonFrameSeries(native.MoonFrameSeriesDE440Value)
)

// DAFByteOrder identifies the byte order of the numeric words of a NAIF DAF kernel.
type DAFByteOrder uint32

const (
	// DAFByteOrderLittleEndian is little-endian IEEE 754 (LTL-IEEE).
	DAFByteOrderLittleEndian DAFByteOrder = DAFByteOrder(native.DAFByteOrderLittleEndianValue)
	// DAFByteOrderBigEndian is big-endian IEEE 754 (BIG-IEEE).
	DAFByteOrderBigEndian DAFByteOrder = DAFByteOrder(native.DAFByteOrderBigEndianValue)
)

// PositiveLongitudeSense is the direction in which planetographic longitude increases.
type PositiveLongitudeSense uint32

const (
	// PositiveLongitudeSenseEast means longitude increases eastward.
	PositiveLongitudeSenseEast PositiveLongitudeSense = PositiveLongitudeSense(native.PositiveLongitudeSenseEastValue)
	// PositiveLongitudeSenseWest means longitude increases westward.
	PositiveLongitudeSenseWest PositiveLongitudeSense = PositiveLongitudeSense(native.PositiveLongitudeSenseWestValue)
)

// SubPointMethod defines how the sub-observer point is placed on a reference ellipsoid.
type SubPointMethod uint32

const (
	// SubPointNearPoint selects the closest point on the ellipsoid (NEAR POINT/ELLIPSOID).
	SubPointNearPoint SubPointMethod = SubPointMethod(native.SubPointMethodNearPointValue)
	// SubPointIntercept selects the intersection of the observer-to-center ray with the ellipsoid (INTERCEPT/ELLIPSOID).
	SubPointIntercept SubPointMethod = SubPointMethod(native.SubPointMethodInterceptValue)
)

// BodyFixedFrame tags a non-Earth body-fixed reference frame. Build one with
// IAUBodyFixedFrame, MoonPABodyFixedFrame, MoonMEBodyFixedFrame, or
// PCKBodyFixedFrame; the engine refuses a frame whose unused selectors are not zero.
type BodyFixedFrame struct {
	// Kind selects the frame variant.
	Kind BodyFixedFrameKind
	// IAUBody selects the body when Kind is BodyFixedFrameIAU and is zero otherwise.
	IAUBody IAUBody
	// MoonSeries selects the lunar series when Kind is BodyFixedFrameMoonPA or BodyFixedFrameMoonME and is zero otherwise.
	MoonSeries MoonFrameSeries
	// PCKFrameID is the NAIF binary PCK frame ID for BodyFixedFramePCK; lunar constructors fill the lunar NAIF frame ID.
	PCKFrameID int32
	// BodyID is the NAIF center body ID, always filled by the constructors and checked against the implied body.
	BodyID int32
}

// BodyFixedPositionKm is a Cartesian position in kilometres that carries its body-fixed frame.
type BodyFixedPositionKm struct {
	// Frame is the body-fixed frame in which PositionKm is expressed.
	Frame BodyFixedFrame
	// PositionKm is the Cartesian [x, y, z] position in kilometres.
	PositionKm [3]float64
}

// BodyFixedStateKm is a Cartesian position and rotating-frame velocity that carries its body-fixed frame.
type BodyFixedStateKm struct {
	// Frame is the body-fixed frame in which the state is expressed.
	Frame BodyFixedFrame
	// PositionKm is the Cartesian [x, y, z] position in kilometres.
	PositionKm [3]float64
	// VelocityKmS is the rotating-frame [vx, vy, vz] velocity in kilometres per second.
	VelocityKmS [3]float64
}

// BodyInertialPositionKm is an ICRF/J2000 position in kilometres centered on the body CenterBodyID.
type BodyInertialPositionKm struct {
	// CenterBodyID is the NAIF ID of the body at the coordinate origin.
	CenterBodyID int32
	// PositionKm is the ICRF/J2000 [x, y, z] position relative to CenterBodyID in kilometres.
	PositionKm [3]float64
}

// BodyInertialStateKm is an ICRF/J2000 state centered on the body CenterBodyID.
type BodyInertialStateKm struct {
	// CenterBodyID is the NAIF ID of the body at the coordinate origin.
	CenterBodyID int32
	// PositionKm is the ICRF/J2000 [x, y, z] position relative to CenterBodyID in kilometres.
	PositionKm [3]float64
	// VelocityKmS is the ICRF/J2000 [vx, vy, vz] velocity relative to CenterBodyID in kilometres per second.
	VelocityKmS [3]float64
}

// BodyOrientationInfo is a value copy of a BodyOrientation.
type BodyOrientationInfo struct {
	// Frame is the body-fixed frame defined by the orientation.
	Frame BodyFixedFrame
	// ETTDBS is the evaluation epoch in TDB seconds past J2000.
	ETTDBS float64
	// RotationICRFToFixed is the row-major 3x3 rotation that maps ICRF/J2000 vectors into Frame.
	RotationICRFToFixed [3][3]float64
	// RotationRateICRFToFixed is the row-major time derivative of RotationICRFToFixed in inverse seconds.
	RotationRateICRFToFixed [3][3]float64
}

// IAUBodyInfo is the static pck00011.tpc metadata of an IAU body.
type IAUBodyInfo struct {
	// Body is the body selector.
	Body IAUBody
	// NAIFID is the NAIF integer body identifier.
	NAIFID int32
	// Name is the body name, for example "Mars".
	Name string
	// IAUFrameName is the SPICE body-fixed frame name, for example "IAU_MARS".
	IAUFrameName string
	// RadiiKm holds the reference triaxial semi-axes [a, b, c] in kilometres.
	RadiiKm [3]float64
	// IsRetrograde reports a retrograde rotation (dW/dt < 0).
	IsRetrograde bool
	// PositiveLongitudeSense is the standard IAU planetographic longitude sense of the body.
	PositiveLongitudeSense PositiveLongitudeSense
	// Frame is the IAU_<BODY> frame tag.
	Frame BodyFixedFrame
}

// IAUOrientationAngles holds the pole right ascension, declination, prime meridian, and their rates at a TDB epoch.
type IAUOrientationAngles struct {
	// Body is the evaluated body.
	Body IAUBody
	// ETTDBS is the evaluation epoch in TDB seconds past J2000.
	ETTDBS float64
	// PoleRARad is the north pole right ascension alpha0 in radians.
	PoleRARad float64
	// PoleDecRad is the north pole declination delta0 in radians.
	PoleDecRad float64
	// PrimeMeridianRad is the prime meridian angle W in radians, reduced onto (-2*pi, 2*pi).
	PrimeMeridianRad float64
	// PoleRARateRadS is the time derivative of alpha0 in radians per second.
	PoleRARateRadS float64
	// PoleDecRateRadS is the time derivative of delta0 in radians per second.
	PoleDecRateRadS float64
	// PrimeMeridianRateRadS is the time derivative of W in radians per second.
	PrimeMeridianRateRadS float64
	// PoleRA0To2PiRad is the pole right ascension wrapped onto [0, 2*pi) radians.
	PoleRA0To2PiRad float64
	// PrimeMeridian0To2PiRad is the prime meridian angle wrapped onto [0, 2*pi) radians.
	PrimeMeridian0To2PiRad float64
}

// DAFFileRecord is the metadata of the first record of a DAF file, a binary PCK or an SPK.
type DAFFileRecord struct {
	// IDWord is the DAF identification word, for example "DAF/PCK".
	IDWord string
	// FileType is the DAF array type, for example "PCK".
	FileType string
	// DoubleComponents is the number of double-precision summary components (ND).
	DoubleComponents int32
	// IntegerComponents is the number of integer summary components (NI).
	IntegerComponents int32
	// InternalName is the DAF internal file name.
	InternalName string
	// ForwardRecord is the one-based record number of the first summary record.
	ForwardRecord int32
	// BackwardRecord is the one-based record number of the final summary record.
	BackwardRecord int32
	// FreeAddress is the first free DAF address.
	FreeAddress int32
	// ByteOrder is the byte order of the numeric words.
	ByteOrder DAFByteOrder
	// BinaryFormat is the binary-format label, "LTL-IEEE" or "BIG-IEEE".
	BinaryFormat string
}

// PCKSegmentDescriptor describes one binary PCK segment of the DAF summary records.
type PCKSegmentDescriptor struct {
	// Name is the segment name from the paired DAF name record.
	Name string
	// StartET is the coverage start in TDB seconds past J2000.
	StartET float64
	// StopET is the coverage stop in TDB seconds past J2000.
	StopET float64
	// FrameID is the NAIF binary PCK frame or class ID.
	FrameID int32
	// BaseFrameID is the NAIF inertial base frame ID.
	BaseFrameID int32
	// DataType is the PCK segment data type (2, 3, or 20).
	DataType int32
	// StartAddress is the one-based DAF address of the first segment word.
	StartAddress int32
	// EndAddress is the one-based DAF address of the final segment word.
	EndAddress int32
}

// PCKTransform is a binary PCK frame rotation and rate relative to a NAIF inertial frame (1 through 21).
type PCKTransform struct {
	// FrameID is the evaluated NAIF binary PCK frame or class ID.
	FrameID int32
	// BaseFrameID is the NAIF inertial frame ID the rotation starts from.
	BaseFrameID int32
	// ETTDBS is the evaluation epoch in TDB seconds past J2000.
	ETTDBS float64
	// Rotation is the row-major 3x3 rotation from BaseFrameID into FrameID.
	Rotation [3][3]float64
	// RotationRate is the row-major time derivative of Rotation in inverse seconds.
	RotationRate [3][3]float64
	// StateTransform6x6 is the row-major SPICE state transformation [[R, 0], [dR/dt, R]].
	StateTransform6x6 [6][6]float64
	// AngularVelocityBaseRadS is the angular velocity of FrameID relative to BaseFrameID, expressed in BaseFrameID, in radians per second.
	AngularVelocityBaseRadS [3]float64
}

// MoonFrameSeriesInfo holds the frame IDs, Euler angles, and frame tags of a lunar series.
type MoonFrameSeriesInfo struct {
	// Series is the lunar series.
	Series MoonFrameSeries
	// PAFrameID is the NAIF binary PCK frame ID of the Principal-Axis frame.
	PAFrameID int32
	// MEFrameID is the NAIF frame ID of the Mean-Earth/Polar-Axis frame.
	MEFrameID int32
	// METoPAEulerArcsec holds the Euler angles [z, y, x] in arcseconds that define ME to PA.
	METoPAEulerArcsec [3]float64
	// PAFrame is the Principal-Axis frame tag.
	PAFrame BodyFixedFrame
	// MEFrame is the Mean-Earth/Polar-Axis frame tag.
	MEFrame BodyFixedFrame
}

// BodyEllipsoid is a reference triaxial ellipsoid of a body in kilometres. Build
// one with BodyEllipsoidSphere, BodyEllipsoidOblate, BodyEllipsoidTriaxial,
// BodyEllipsoidFromFlattening, or BodyEllipsoidFromIAUBody.
type BodyEllipsoid struct {
	// AKm is the semi-axis along body-fixed +X (prime meridian) in kilometres.
	AKm float64
	// BKm is the semi-axis along body-fixed +Y (90 degrees east of the prime meridian) in kilometres.
	BKm float64
	// CKm is the semi-axis along body-fixed +Z (north pole of rotation) in kilometres.
	CKm float64
}

// PlanetocentricPosition holds planetocentric (latitudinal) coordinates in a body-fixed frame.
type PlanetocentricPosition struct {
	// LongitudeEastRad is the positive-east longitude in radians.
	LongitudeEastRad float64
	// LatitudeRad is the planetocentric latitude in radians on [-pi/2, pi/2].
	LatitudeRad float64
	// RadiusKm is the distance from the body center in kilometres (>= 0).
	RadiusKm float64
}

// PlanetographicPosition holds planetographic coordinates on a spherical, biaxial, or triaxial body.
type PlanetographicPosition struct {
	// LongitudeRad is the planetographic longitude in radians, increasing in LongitudeSense.
	LongitudeRad float64
	// LatitudeRad is the angle of the outward normal from the equator in radians.
	LatitudeRad float64
	// AltitudeKm is the signed altitude above the reference ellipsoid along the outward normal in kilometres.
	AltitudeKm float64
	// LongitudeSense is the direction in which LongitudeRad increases.
	LongitudeSense PositiveLongitudeSense
}

// SubPointResult is the sub-observer point on a reference ellipsoid.
type SubPointResult struct {
	// SurfacePoint is the sub-observer point on the ellipsoid surface, in the observer's body-fixed frame.
	SurfacePoint BodyFixedPositionKm
	// ObserverToSurfaceKm is the vector from the observer to SurfacePoint in kilometres.
	ObserverToSurfaceKm [3]float64
	// RangeKm is the distance from the observer to SurfacePoint in kilometres.
	RangeKm float64
	// AltitudeKm is the signed observer height above the ellipsoid in kilometres, negative inside.
	AltitudeKm float64
	// SurfaceNormal is the outward unit normal at SurfacePoint in the body-fixed frame.
	SurfaceNormal [3]float64
}

// IlluminationAngles holds the phase, incidence, and emission angles at a surface point.
type IlluminationAngles struct {
	// PhaseRad is the phase angle in radians on [0, pi].
	PhaseRad float64
	// IncidenceRad is the incidence (solar zenith) angle in radians on [0, pi].
	IncidenceRad float64
	// EmissionRad is the emission angle in radians on [0, pi].
	EmissionRad float64
	// PhaseDeg is the phase angle in degrees on [0, 180].
	PhaseDeg float64
	// IncidenceDeg is the incidence angle in degrees on [0, 180].
	IncidenceDeg float64
	// EmissionDeg is the emission angle in degrees on [0, 180].
	EmissionDeg float64
	// IlluminatorElevationDeg is the illuminator elevation above the local tangent plane (90 - IncidenceDeg).
	IlluminatorElevationDeg float64
}

// LocalENUBasis is the orthonormal East-North-Up basis at a surface site, expressed in the site's body-fixed frame.
type LocalENUBasis struct {
	// East is the unit local East vector.
	East [3]float64
	// North is the unit local North vector.
	North [3]float64
	// Up is the unit local Up vector (outward ellipsoid normal).
	Up [3]float64
}

// BodySurfaceLookAngle is a topocentric look angle from a surface observer on a body.
type BodySurfaceLookAngle struct {
	// AzimuthDeg is the azimuth in degrees clockwise from local north on [0, 360).
	AzimuthDeg float64
	// ElevationDeg is the elevation in degrees above the local horizon on [-90, 90].
	ElevationDeg float64
	// RangeKm is the slant range from the observer to the target in kilometres.
	RangeKm float64
	// AzimuthRad is the azimuth in radians clockwise from local north on [0, 2*pi).
	AzimuthRad float64
	// ElevationRad is the elevation in radians above the local horizon on [-pi/2, pi/2].
	ElevationRad float64
	// TopocentricENUKm is the observer-to-target vector in local [east, north, up] coordinates in kilometres.
	TopocentricENUKm [3]float64
}

// BodySurfaceObserver is an observer on or above a body, tagged with its body-fixed frame and reference ellipsoid.
type BodySurfaceObserver struct {
	// Frame is the body-fixed frame of the site coordinates.
	Frame BodyFixedFrame
	// Ellipsoid is the reference ellipsoid that defines local Up and North.
	Ellipsoid BodyEllipsoid
	// PositionKm is the observer's Cartesian [x, y, z] position in Frame in kilometres.
	PositionKm [3]float64
}

// BodyObserveOptions selects the corrections of the ObserveFromBodySurface calls.
type BodyObserveOptions struct {
	// LightTime solves the retarded-time (light-time) equation for the target position.
	LightTime bool
	// HasLightTime reports that LightTime is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasLightTime bool
	// Deflection applies solar gravitational light deflection.
	Deflection bool
	// HasDeflection reports that Deflection is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasDeflection bool
	// Aberration applies special-relativistic stellar aberration.
	Aberration bool
	// HasAberration reports that Aberration is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasAberration bool
}

// BodySurfaceObservation is the result of an ObserveFromBodySurface call.
type BodySurfaceObservation struct {
	// LookAngle is the apparent, astrometric, or geometric look angle and range, by the options.
	LookAngle BodySurfaceLookAngle
	// LightTimeS is the one-way light time in seconds, 0 when light time is off.
	LightTimeS float64
	// AstrometricICRFKm is the retarded or geometric observer-to-target vector in ICRF/J2000 before deflection and aberration, in kilometres.
	AstrometricICRFKm [3]float64
	// ApparentICRFKm is the observer-to-target vector in ICRF/J2000 after deflection and aberration, in kilometres.
	ApparentICRFKm [3]float64
	// ApparentBodyFixedKm is ApparentICRFKm expressed in the observer's body-fixed frame, in kilometres.
	ApparentBodyFixedKm [3]float64
}

// BodySurfaceDirectStates supplies the SSB-centered ICRF/J2000 states of ObserveFromBodySurfaceDirect.
type BodySurfaceDirectStates struct {
	// ObserverBodyPositionKm is the position of the observer's host body relative to the solar-system barycenter in kilometres.
	ObserverBodyPositionKm [3]float64
	// ObserverBodyVelocityKmS is the velocity of the observer's host body relative to the solar-system barycenter in kilometres per second.
	ObserverBodyVelocityKmS [3]float64
	// TargetPositionKm is the target position relative to the solar-system barycenter in kilometres.
	TargetPositionKm [3]float64
	// TargetVelocityKmS is the target velocity relative to the solar-system barycenter in kilometres per second.
	TargetVelocityKmS [3]float64
	// HasSunPosition reports whether SunPositionKm is supplied; without it the engine applies no solar deflection.
	HasSunPosition bool
	// SunPositionKm is the Sun position relative to the solar-system barycenter in kilometres;
	// HasSunPosition states it when it is zero.
	SunPositionKm [3]float64
}

// Conversions between the public and native representations.

func nativeBodyFixedFrame(v BodyFixedFrame) native.BodyFixedFrame {
	return native.BodyFixedFrame{Kind: uint32(v.Kind), IAUBody: uint32(v.IAUBody), MoonSeries: uint32(v.MoonSeries), PCKFrameID: v.PCKFrameID, BodyID: v.BodyID}
}

func publicBodyFixedFrame(v native.BodyFixedFrame) BodyFixedFrame {
	return BodyFixedFrame{Kind: BodyFixedFrameKind(v.Kind), IAUBody: IAUBody(v.IAUBody), MoonSeries: MoonFrameSeries(v.MoonSeries), PCKFrameID: v.PCKFrameID, BodyID: v.BodyID}
}

func nativeBodyFixedPosition(v BodyFixedPositionKm) native.BodyFixedPositionKm {
	return native.BodyFixedPositionKm{Frame: nativeBodyFixedFrame(v.Frame), PositionKm: v.PositionKm}
}

func publicBodyFixedPosition(v native.BodyFixedPositionKm) BodyFixedPositionKm {
	return BodyFixedPositionKm{Frame: publicBodyFixedFrame(v.Frame), PositionKm: v.PositionKm}
}

func nativeBodyFixedState(v BodyFixedStateKm) native.BodyFixedStateKm {
	return native.BodyFixedStateKm{Frame: nativeBodyFixedFrame(v.Frame), PositionKm: v.PositionKm, VelocityKmS: v.VelocityKmS}
}

func publicBodyFixedState(v native.BodyFixedStateKm) BodyFixedStateKm {
	return BodyFixedStateKm{Frame: publicBodyFixedFrame(v.Frame), PositionKm: v.PositionKm, VelocityKmS: v.VelocityKmS}
}

func nativeBodySurfaceObserver(v BodySurfaceObserver) native.BodySurfaceObserver {
	return native.BodySurfaceObserver{Frame: nativeBodyFixedFrame(v.Frame), Ellipsoid: native.BodyEllipsoid(v.Ellipsoid), PositionKm: v.PositionKm}
}

func publicBodySurfaceObserver(v native.BodySurfaceObserver) BodySurfaceObserver {
	return BodySurfaceObserver{Frame: publicBodyFixedFrame(v.Frame), Ellipsoid: BodyEllipsoid(v.Ellipsoid), PositionKm: v.PositionKm}
}

func nativePlanetographic(v PlanetographicPosition) native.PlanetographicPosition {
	return native.PlanetographicPosition{LongitudeRad: v.LongitudeRad, LatitudeRad: v.LatitudeRad, AltitudeKm: v.AltitudeKm, LongitudeSense: uint32(v.LongitudeSense)}
}

func publicPlanetographic(v native.PlanetographicPosition) PlanetographicPosition {
	return PlanetographicPosition{LongitudeRad: v.LongitudeRad, LatitudeRad: v.LatitudeRad, AltitudeKm: v.AltitudeKm, LongitudeSense: PositiveLongitudeSense(v.LongitudeSense)}
}

func publicPCKTransform(v native.PCKTransform) PCKTransform {
	return PCKTransform(v)
}

func publicBodySurfaceObservation(v native.BodySurfaceObservation) BodySurfaceObservation {
	return BodySurfaceObservation{LookAngle: BodySurfaceLookAngle(v.LookAngle), LightTimeS: v.LightTimeS, AstrometricICRFKm: v.AstrometricICRFKm, ApparentICRFKm: v.ApparentICRFKm, ApparentBodyFixedKm: v.ApparentBodyFixedKm}
}

func nativeObserveOptions(options *BodyObserveOptions) *native.BodyObserveOptions {
	options = bodyObserveOptionsDefaults.completePointer(options)
	if options == nil {
		return nil
	}
	value := native.BodyObserveOptions{LightTime: options.LightTime, Deflection: options.Deflection, Aberration: options.Aberration}
	return &value
}

// Frames.

// IAUBodyFixedFrame returns the IAU_<BODY> frame tag of body.
func IAUBodyFixedFrame(body IAUBody) (BodyFixedFrame, error) {
	v, err := native.BodyFixedFrameIAU(uint32(body))
	if err != nil {
		return BodyFixedFrame{}, publicError(err)
	}
	return publicBodyFixedFrame(v), nil
}

// MoonPABodyFixedFrame returns the lunar Principal-Axis frame tag of series.
func MoonPABodyFixedFrame(series MoonFrameSeries) (BodyFixedFrame, error) {
	v, err := native.BodyFixedFrameMoonPA(uint32(series))
	if err != nil {
		return BodyFixedFrame{}, publicError(err)
	}
	return publicBodyFixedFrame(v), nil
}

// MoonMEBodyFixedFrame returns the lunar Mean-Earth/Polar-Axis frame tag of series.
func MoonMEBodyFixedFrame(series MoonFrameSeries) (BodyFixedFrame, error) {
	v, err := native.BodyFixedFrameMoonME(uint32(series))
	if err != nil {
		return BodyFixedFrame{}, publicError(err)
	}
	return publicBodyFixedFrame(v), nil
}

// PCKBodyFixedFrame returns the frame tag of NAIF binary PCK frame frameID centered on body bodyID.
func PCKBodyFixedFrame(frameID, bodyID int32) (BodyFixedFrame, error) {
	v, err := native.BodyFixedFramePCK(frameID, bodyID)
	if err != nil {
		return BodyFixedFrame{}, publicError(err)
	}
	return publicBodyFixedFrame(v), nil
}

// CenterBodyID returns the NAIF center body ID of the frame after the engine validates the tag.
func (f BodyFixedFrame) CenterBodyID() (int32, error) {
	v, err := native.BodyFixedFrameCenterBodyID(nativeBodyFixedFrame(f))
	return v, publicError(err)
}

// NewBodyFixedPositionKm validates and tags a body-fixed position in kilometres.
func NewBodyFixedPositionKm(frame BodyFixedFrame, positionKm [3]float64) (BodyFixedPositionKm, error) {
	v, err := native.NewBodyFixedPositionKm(nativeBodyFixedFrame(frame), positionKm)
	if err != nil {
		return BodyFixedPositionKm{}, publicError(err)
	}
	return publicBodyFixedPosition(v), nil
}

// NewBodyFixedStateKm validates and tags a body-fixed state in kilometres and kilometres per second.
func NewBodyFixedStateKm(frame BodyFixedFrame, positionKm, velocityKmS [3]float64) (BodyFixedStateKm, error) {
	v, err := native.NewBodyFixedStateKm(nativeBodyFixedFrame(frame), positionKm, velocityKmS)
	if err != nil {
		return BodyFixedStateKm{}, publicError(err)
	}
	return publicBodyFixedState(v), nil
}

// NewBodyInertialPositionKm validates a body-centered ICRF/J2000 position in kilometres.
func NewBodyInertialPositionKm(centerBodyID int32, positionKm [3]float64) (BodyInertialPositionKm, error) {
	v, err := native.NewBodyInertialPositionKm(centerBodyID, positionKm)
	if err != nil {
		return BodyInertialPositionKm{}, publicError(err)
	}
	return BodyInertialPositionKm(v), nil
}

// NewBodyInertialStateKm validates a body-centered ICRF/J2000 state in kilometres and kilometres per second.
func NewBodyInertialStateKm(centerBodyID int32, positionKm, velocityKmS [3]float64) (BodyInertialStateKm, error) {
	v, err := native.NewBodyInertialStateKm(centerBodyID, positionKm, velocityKmS)
	if err != nil {
		return BodyInertialStateKm{}, publicError(err)
	}
	return BodyInertialStateKm(v), nil
}

// IAU bodies.

// IAUBodies returns every IAUBody in ascending NAIF ID order.
func IAUBodies() ([]IAUBody, error) {
	v, err := native.IAUBodyAll()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]IAUBody, len(v))
	for i, body := range v {
		out[i] = IAUBody(body)
	}
	return out, nil
}

// IAUBodyFromNAIFID returns the IAUBody of a NAIF body ID. An ID without an IAU
// model returns a BodyFrameError of kind "unknown_body".
func IAUBodyFromNAIFID(naifID int32) (IAUBody, error) {
	v, err := native.IAUBodyFromNAIFID(naifID)
	if err != nil {
		return 0, publicError(err)
	}
	return IAUBody(v), nil
}

// Info returns the static pck00011.tpc metadata of the body.
func (b IAUBody) Info() (IAUBodyInfo, error) {
	v, err := native.IAUBodyInfoOf(uint32(b))
	if err != nil {
		return IAUBodyInfo{}, publicError(err)
	}
	return IAUBodyInfo{Body: IAUBody(v.Body), NAIFID: v.NAIFID, Name: v.Name, IAUFrameName: v.IAUFrameName, RadiiKm: v.RadiiKm, IsRetrograde: v.IsRetrograde, PositiveLongitudeSense: PositiveLongitudeSense(v.PositiveLongitudeSense), Frame: publicBodyFixedFrame(v.Frame)}, nil
}

// IAUOrientationAnglesAt evaluates the IAU WGCCRE 2015 pole angles, prime
// meridian, and rates of body at etTDBS, TDB seconds past J2000.
func IAUOrientationAnglesAt(body IAUBody, etTDBS float64) (IAUOrientationAngles, error) {
	v, err := native.IAUOrientationAnglesAt(uint32(body), etTDBS)
	if err != nil {
		return IAUOrientationAngles{}, publicError(err)
	}
	return IAUOrientationAngles{Body: IAUBody(v.Body), ETTDBS: v.ETTDBS, PoleRARad: v.PoleRARad, PoleDecRad: v.PoleDecRad, PrimeMeridianRad: v.PrimeMeridianRad, PoleRARateRadS: v.PoleRARateRadS, PoleDecRateRadS: v.PoleDecRateRadS, PrimeMeridianRateRadS: v.PrimeMeridianRateRadS, PoleRA0To2PiRad: v.PoleRA0To2PiRad, PrimeMeridian0To2PiRad: v.PrimeMeridian0To2PiRad}, nil
}

// PositiveLongitudeSenseForIAUBody returns the standard IAU planetographic longitude sense of body.
func PositiveLongitudeSenseForIAUBody(body IAUBody) (PositiveLongitudeSense, error) {
	v, err := native.PositiveLongitudeSenseForIAUBody(uint32(body))
	if err != nil {
		return 0, publicError(err)
	}
	return PositiveLongitudeSense(v), nil
}

// Sign returns +1 for PositiveLongitudeSenseEast and -1 for PositiveLongitudeSenseWest.
func (s PositiveLongitudeSense) Sign() (float64, error) {
	v, err := native.PositiveLongitudeSenseSign(uint32(s))
	return v, publicError(err)
}

// Orientation.

// BodyOrientation owns an ICRF-to-body-fixed rotation and its rate at a TDB epoch.
// Its methods refuse positions and states tagged with another frame or center.
type BodyOrientation struct {
	_      noCopy
	handle *native.BodyOrientation
}

func wrapBodyOrientation(handle *native.BodyOrientation, err error) (*BodyOrientation, error) {
	if err != nil {
		return nil, publicError(err)
	}
	return &BodyOrientation{handle: handle}, nil
}

// IAUOrientation evaluates the ICRF-to-IAU_<BODY> orientation and rate of body at etTDBS, TDB seconds past J2000.
func IAUOrientation(body IAUBody, etTDBS float64) (*BodyOrientation, error) {
	return wrapBodyOrientation(native.IAUOrientation(uint32(body), etTDBS))
}

// IAUOrientationByNAIFID evaluates the IAU orientation and rate of the body with NAIF ID naifBodyID at etTDBS.
func IAUOrientationByNAIFID(naifBodyID int32, etTDBS float64) (*BodyOrientation, error) {
	return wrapBodyOrientation(native.IAUOrientationByNAIFID(naifBodyID, etTDBS))
}

// Close releases the orientation and is idempotent.
func (o *BodyOrientation) Close() error {
	if o == nil || o.handle == nil {
		return nil
	}
	return publicError(o.handle.Close())
}

// Info returns the frame, epoch, rotation, and rotation rate of the orientation.
func (o *BodyOrientation) Info() (BodyOrientationInfo, error) {
	if o == nil || o.handle == nil {
		return BodyOrientationInfo{}, ErrClosed
	}
	v, err := o.handle.Info()
	runtime.KeepAlive(o)
	if err != nil {
		return BodyOrientationInfo{}, publicError(err)
	}
	return BodyOrientationInfo{Frame: publicBodyFixedFrame(v.Frame), ETTDBS: v.ETTDBS, RotationICRFToFixed: v.RotationICRFToFixed, RotationRateICRFToFixed: v.RotationRateICRFToFixed}, nil
}

// StateTransform6x6 returns the row-major SPICE state transformation [[R, 0], [dR/dt, R]].
func (o *BodyOrientation) StateTransform6x6() ([6][6]float64, error) {
	if o == nil || o.handle == nil {
		return [6][6]float64{}, ErrClosed
	}
	v, err := o.handle.StateTransform6x6()
	runtime.KeepAlive(o)
	return v, publicError(err)
}

// AngularVelocityICRFRadS returns the angular velocity of the body frame relative to ICRF, expressed in ICRF, in radians per second.
func (o *BodyOrientation) AngularVelocityICRFRadS() ([3]float64, error) {
	if o == nil || o.handle == nil {
		return [3]float64{}, ErrClosed
	}
	v, err := o.handle.AngularVelocityICRFRadS()
	runtime.KeepAlive(o)
	return v, publicError(err)
}

// AngularVelocityFixedRadS returns the angular velocity of the body frame relative to ICRF, expressed in the body frame, in radians per second.
func (o *BodyOrientation) AngularVelocityFixedRadS() ([3]float64, error) {
	if o == nil || o.handle == nil {
		return [3]float64{}, ErrClosed
	}
	v, err := o.handle.AngularVelocityFixedRadS()
	runtime.KeepAlive(o)
	return v, publicError(err)
}

// BodyFixedToICRFPosition rotates a position in the orientation's frame into
// body-centered ICRF/J2000. A position in another frame returns a BodyFrameError of kind "frame_mismatch".
func (o *BodyOrientation) BodyFixedToICRFPosition(position BodyFixedPositionKm) (BodyInertialPositionKm, error) {
	if o == nil || o.handle == nil {
		return BodyInertialPositionKm{}, ErrClosed
	}
	v, err := o.handle.BodyFixedToICRFPosition(nativeBodyFixedPosition(position))
	runtime.KeepAlive(o)
	if err != nil {
		return BodyInertialPositionKm{}, publicError(err)
	}
	return BodyInertialPositionKm(v), nil
}

// BodyFixedToICRFState transforms a state in the orientation's frame into
// body-centered ICRF/J2000. A state in another frame returns a BodyFrameError of kind "frame_mismatch".
func (o *BodyOrientation) BodyFixedToICRFState(state BodyFixedStateKm) (BodyInertialStateKm, error) {
	if o == nil || o.handle == nil {
		return BodyInertialStateKm{}, ErrClosed
	}
	v, err := o.handle.BodyFixedToICRFState(nativeBodyFixedState(state))
	runtime.KeepAlive(o)
	if err != nil {
		return BodyInertialStateKm{}, publicError(err)
	}
	return BodyInertialStateKm(v), nil
}

// ICRFToBodyFixedPosition rotates a body-centered ICRF/J2000 position into the
// orientation's frame. A position centered on another body returns a BodyFrameError of kind "center_mismatch".
func (o *BodyOrientation) ICRFToBodyFixedPosition(position BodyInertialPositionKm) (BodyFixedPositionKm, error) {
	if o == nil || o.handle == nil {
		return BodyFixedPositionKm{}, ErrClosed
	}
	v, err := o.handle.ICRFToBodyFixedPosition(native.BodyInertialPositionKm(position))
	runtime.KeepAlive(o)
	if err != nil {
		return BodyFixedPositionKm{}, publicError(err)
	}
	return publicBodyFixedPosition(v), nil
}

// ICRFToBodyFixedState transforms a body-centered ICRF/J2000 state into the
// orientation's frame. A state centered on another body returns a BodyFrameError of kind "center_mismatch".
func (o *BodyOrientation) ICRFToBodyFixedState(state BodyInertialStateKm) (BodyFixedStateKm, error) {
	if o == nil || o.handle == nil {
		return BodyFixedStateKm{}, ErrClosed
	}
	v, err := o.handle.ICRFToBodyFixedState(native.BodyInertialStateKm(state))
	runtime.KeepAlive(o)
	if err != nil {
		return BodyFixedStateKm{}, publicError(err)
	}
	return publicBodyFixedState(v), nil
}

// Binary PCK kernels.

// BinaryPCK owns a parsed NAIF binary PCK kernel (DAF/PCK, segment types 2, 3, and 20, either byte order).
type BinaryPCK struct {
	_      noCopy
	handle *native.BinaryPCK
}

// ParseBinaryPCK parses a NAIF binary PCK kernel from bytes. Malformed kernels return a PCKError.
func ParseBinaryPCK(data []byte) (*BinaryPCK, error) {
	handle, err := native.BinaryPCKFromBytes(data)
	if err != nil {
		return nil, publicError(err)
	}
	return &BinaryPCK{handle: handle}, nil
}

// LoadBinaryPCK reads and parses a NAIF binary PCK kernel from a file path.
func LoadBinaryPCK(path string) (*BinaryPCK, error) {
	handle, err := native.BinaryPCKLoad(path)
	if err != nil {
		return nil, publicError(err)
	}
	return &BinaryPCK{handle: handle}, nil
}

// Close releases the kernel and is idempotent.
func (k *BinaryPCK) Close() error {
	if k == nil || k.handle == nil {
		return nil
	}
	return publicError(k.handle.Close())
}

// FileRecord returns the metadata of the kernel's DAF file record.
func (k *BinaryPCK) FileRecord() (DAFFileRecord, error) {
	if k == nil || k.handle == nil {
		return DAFFileRecord{}, ErrClosed
	}
	v, err := k.handle.FileRecord()
	runtime.KeepAlive(k)
	if err != nil {
		return DAFFileRecord{}, publicError(err)
	}
	return publicDAFFileRecord(v), nil
}

func publicDAFFileRecord(v native.DAFFileRecord) DAFFileRecord {
	return DAFFileRecord{IDWord: v.IDWord, FileType: v.FileType, DoubleComponents: v.DoubleComponents, IntegerComponents: v.IntegerComponents, InternalName: v.InternalName, ForwardRecord: v.ForwardRecord, BackwardRecord: v.BackwardRecord, FreeAddress: v.FreeAddress, ByteOrder: DAFByteOrder(v.ByteOrder), BinaryFormat: v.BinaryFormat}
}

// Segments returns the kernel's segment descriptors in DAF summary order.
func (k *BinaryPCK) Segments() ([]PCKSegmentDescriptor, error) {
	if k == nil || k.handle == nil {
		return nil, ErrClosed
	}
	v, err := k.handle.Segments()
	runtime.KeepAlive(k)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]PCKSegmentDescriptor, len(v))
	for i, row := range v {
		out[i] = PCKSegmentDescriptor(row)
	}
	return out, nil
}

// RawTransform evaluates the highest-priority segment of frameID covering etTDBS in its own base frame (CSPICE PCKMAT).
func (k *BinaryPCK) RawTransform(frameID int32, etTDBS float64) (PCKTransform, error) {
	if k == nil || k.handle == nil {
		return PCKTransform{}, ErrClosed
	}
	v, err := k.handle.RawTransform(frameID, etTDBS)
	runtime.KeepAlive(k)
	return publicPCKTransform(v), publicError(err)
}

// TransformFromInertialFrame evaluates the rotation and rate from NAIF inertial frame inertialFrameID (1 through 21) to frameID at etTDBS.
func (k *BinaryPCK) TransformFromInertialFrame(frameID, inertialFrameID int32, etTDBS float64) (PCKTransform, error) {
	if k == nil || k.handle == nil {
		return PCKTransform{}, ErrClosed
	}
	v, err := k.handle.TransformFromInertialFrame(frameID, inertialFrameID, etTDBS)
	runtime.KeepAlive(k)
	return publicPCKTransform(v), publicError(err)
}

// Orientation evaluates the ICRF-to-frameID orientation of the body centerBodyID at etTDBS.
func (k *BinaryPCK) Orientation(frameID, centerBodyID int32, etTDBS float64) (*BodyOrientation, error) {
	if k == nil || k.handle == nil {
		return nil, ErrClosed
	}
	handle, err := k.handle.Orientation(frameID, centerBodyID, etTDBS)
	runtime.KeepAlive(k)
	return wrapBodyOrientation(handle, err)
}

// BinaryPCKKernels is an ordered pool of binary PCK kernels queried with NAIF
// PCKSFS precedence: a kernel added later overrides earlier ones.
type BinaryPCKKernels struct {
	_      noCopy
	handle *native.BinaryPCKKernels
}

// NewBinaryPCKKernels returns an empty kernel pool.
func NewBinaryPCKKernels() (*BinaryPCKKernels, error) {
	handle, err := native.NewBinaryPCKKernels()
	if err != nil {
		return nil, publicError(err)
	}
	return &BinaryPCKKernels{handle: handle}, nil
}

// Close releases the pool and is idempotent. Kernels added with Push stay owned by their caller.
func (k *BinaryPCKKernels) Close() error {
	if k == nil || k.handle == nil {
		return nil
	}
	return publicError(k.handle.Close())
}

// Len returns the number of kernels in the pool.
func (k *BinaryPCKKernels) Len() (int, error) {
	if k == nil || k.handle == nil {
		return 0, ErrClosed
	}
	v, err := k.handle.Len()
	runtime.KeepAlive(k)
	return v, publicError(err)
}

// Push appends a copy of pck with the highest precedence; the caller keeps ownership of pck.
func (k *BinaryPCKKernels) Push(pck *BinaryPCK) error {
	if k == nil || k.handle == nil || pck == nil || pck.handle == nil {
		return ErrClosed
	}
	err := k.handle.Push(pck.handle)
	runtime.KeepAlive(k)
	runtime.KeepAlive(pck)
	return publicError(err)
}

// PushBytes parses a binary PCK kernel from bytes and appends it with the highest precedence.
func (k *BinaryPCKKernels) PushBytes(data []byte) error {
	if k == nil || k.handle == nil {
		return ErrClosed
	}
	err := k.handle.PushBytes(data)
	runtime.KeepAlive(k)
	return publicError(err)
}

// Load reads a binary PCK kernel from a file path and appends it with the highest precedence.
func (k *BinaryPCKKernels) Load(path string) error {
	if k == nil || k.handle == nil {
		return ErrClosed
	}
	err := k.handle.Load(path)
	runtime.KeepAlive(k)
	return publicError(err)
}

// RawTransform evaluates the highest-priority segment of frameID covering etTDBS across the pool, in its own base frame.
func (k *BinaryPCKKernels) RawTransform(frameID int32, etTDBS float64) (PCKTransform, error) {
	if k == nil || k.handle == nil {
		return PCKTransform{}, ErrClosed
	}
	v, err := k.handle.RawTransform(frameID, etTDBS)
	runtime.KeepAlive(k)
	return publicPCKTransform(v), publicError(err)
}

// TransformFromInertialFrame evaluates the rotation and rate from NAIF inertial frame inertialFrameID to frameID at etTDBS across the pool.
func (k *BinaryPCKKernels) TransformFromInertialFrame(frameID, inertialFrameID int32, etTDBS float64) (PCKTransform, error) {
	if k == nil || k.handle == nil {
		return PCKTransform{}, ErrClosed
	}
	v, err := k.handle.TransformFromInertialFrame(frameID, inertialFrameID, etTDBS)
	runtime.KeepAlive(k)
	return publicPCKTransform(v), publicError(err)
}

// Orientation evaluates the ICRF-to-frameID orientation of the body centerBodyID at etTDBS across the pool.
func (k *BinaryPCKKernels) Orientation(frameID, centerBodyID int32, etTDBS float64) (*BodyOrientation, error) {
	if k == nil || k.handle == nil {
		return nil, ErrClosed
	}
	handle, err := k.handle.Orientation(frameID, centerBodyID, etTDBS)
	runtime.KeepAlive(k)
	return wrapBodyOrientation(handle, err)
}

// Lunar frames.

// Info returns the frame IDs, Euler angles, and frame tags of the lunar series.
func (s MoonFrameSeries) Info() (MoonFrameSeriesInfo, error) {
	v, err := native.MoonFrameSeriesInfoOf(uint32(s))
	if err != nil {
		return MoonFrameSeriesInfo{}, publicError(err)
	}
	return MoonFrameSeriesInfo{Series: MoonFrameSeries(v.Series), PAFrameID: v.PAFrameID, MEFrameID: v.MEFrameID, METoPAEulerArcsec: v.METoPAEulerArcsec, PAFrame: publicBodyFixedFrame(v.PAFrame), MEFrame: publicBodyFixedFrame(v.MEFrame)}, nil
}

// MoonPAToMEMatrix returns the row-major constant rotation from lunar Principal-Axis to Mean-Earth coordinates.
func MoonPAToMEMatrix(series MoonFrameSeries) ([3][3]float64, error) {
	v, err := native.MoonPAToMEMatrix(uint32(series))
	return v, publicError(err)
}

// MoonMEToPAMatrix returns the row-major constant rotation from lunar Mean-Earth to Principal-Axis coordinates.
func MoonMEToPAMatrix(series MoonFrameSeries) ([3][3]float64, error) {
	v, err := native.MoonMEToPAMatrix(uint32(series))
	return v, publicError(err)
}

// MoonPAToMEPosition rotates a lunar Principal-Axis position into the matching
// Mean-Earth frame. A position in another frame returns a BodyFrameError of kind "frame_mismatch".
func MoonPAToMEPosition(position BodyFixedPositionKm) (BodyFixedPositionKm, error) {
	v, err := native.MoonPAToMEPosition(nativeBodyFixedPosition(position))
	if err != nil {
		return BodyFixedPositionKm{}, publicError(err)
	}
	return publicBodyFixedPosition(v), nil
}

// MoonMEToPAPosition rotates a lunar Mean-Earth position into the matching
// Principal-Axis frame. A position in another frame returns a BodyFrameError of kind "frame_mismatch".
func MoonMEToPAPosition(position BodyFixedPositionKm) (BodyFixedPositionKm, error) {
	v, err := native.MoonMEToPAPosition(nativeBodyFixedPosition(position))
	if err != nil {
		return BodyFixedPositionKm{}, publicError(err)
	}
	return publicBodyFixedPosition(v), nil
}

// MoonPAToMEState rotates a lunar Principal-Axis state into the matching Mean-Earth frame.
func MoonPAToMEState(state BodyFixedStateKm) (BodyFixedStateKm, error) {
	v, err := native.MoonPAToMEState(nativeBodyFixedState(state))
	if err != nil {
		return BodyFixedStateKm{}, publicError(err)
	}
	return publicBodyFixedState(v), nil
}

// MoonMEToPAState rotates a lunar Mean-Earth state into the matching Principal-Axis frame.
func MoonMEToPAState(state BodyFixedStateKm) (BodyFixedStateKm, error) {
	v, err := native.MoonMEToPAState(nativeBodyFixedState(state))
	if err != nil {
		return BodyFixedStateKm{}, publicError(err)
	}
	return publicBodyFixedState(v), nil
}

// MoonPAToMEOrientation composes an ICRF-to-Principal-Axis orientation with the
// fixed PA-to-ME rotation. Another frame returns a BodyFrameError of kind "frame_mismatch".
func MoonPAToMEOrientation(orientation *BodyOrientation) (*BodyOrientation, error) {
	if orientation == nil || orientation.handle == nil {
		return nil, ErrClosed
	}
	handle, err := native.MoonPAToMEOrientation(orientation.handle)
	runtime.KeepAlive(orientation)
	return wrapBodyOrientation(handle, err)
}

// MoonMEToPAOrientation composes an ICRF-to-Mean-Earth orientation with the
// fixed ME-to-PA rotation. Another frame returns a BodyFrameError of kind "frame_mismatch".
func MoonMEToPAOrientation(orientation *BodyOrientation) (*BodyOrientation, error) {
	if orientation == nil || orientation.handle == nil {
		return nil, ErrClosed
	}
	handle, err := native.MoonMEToPAOrientation(orientation.handle)
	runtime.KeepAlive(orientation)
	return wrapBodyOrientation(handle, err)
}

// MoonPAOrientationFromPCK evaluates the ICRF-to-lunar Principal-Axis orientation of series from pck at etTDBS.
func MoonPAOrientationFromPCK(pck *BinaryPCK, series MoonFrameSeries, etTDBS float64) (*BodyOrientation, error) {
	if pck == nil || pck.handle == nil {
		return nil, ErrClosed
	}
	handle, err := pck.handle.MoonPAOrientation(uint32(series), etTDBS)
	runtime.KeepAlive(pck)
	return wrapBodyOrientation(handle, err)
}

// MoonMEOrientationFromPCK evaluates the ICRF-to-lunar Mean-Earth orientation of series from pck at etTDBS.
func MoonMEOrientationFromPCK(pck *BinaryPCK, series MoonFrameSeries, etTDBS float64) (*BodyOrientation, error) {
	if pck == nil || pck.handle == nil {
		return nil, ErrClosed
	}
	handle, err := pck.handle.MoonMEOrientation(uint32(series), etTDBS)
	runtime.KeepAlive(pck)
	return wrapBodyOrientation(handle, err)
}

// MoonPAOrientationFromKernels evaluates the ICRF-to-lunar Principal-Axis orientation of series across kernels at etTDBS.
func MoonPAOrientationFromKernels(kernels *BinaryPCKKernels, series MoonFrameSeries, etTDBS float64) (*BodyOrientation, error) {
	if kernels == nil || kernels.handle == nil {
		return nil, ErrClosed
	}
	handle, err := kernels.handle.MoonPAOrientation(uint32(series), etTDBS)
	runtime.KeepAlive(kernels)
	return wrapBodyOrientation(handle, err)
}

// MoonMEOrientationFromKernels evaluates the ICRF-to-lunar Mean-Earth orientation of series across kernels at etTDBS.
func MoonMEOrientationFromKernels(kernels *BinaryPCKKernels, series MoonFrameSeries, etTDBS float64) (*BodyOrientation, error) {
	if kernels == nil || kernels.handle == nil {
		return nil, ErrClosed
	}
	handle, err := kernels.handle.MoonMEOrientation(uint32(series), etTDBS)
	runtime.KeepAlive(kernels)
	return wrapBodyOrientation(handle, err)
}

// Ellipsoids.

func publicBodyEllipsoidResult(v native.BodyEllipsoid, err error) (BodyEllipsoid, error) {
	if err != nil {
		return BodyEllipsoid{}, publicError(err)
	}
	return BodyEllipsoid(v), nil
}

// BodyEllipsoidSphere returns a validated sphere of radius radiusKm.
func BodyEllipsoidSphere(radiusKm float64) (BodyEllipsoid, error) {
	return publicBodyEllipsoidResult(native.BodyEllipsoidSphere(radiusKm))
}

// BodyEllipsoidOblate returns a validated biaxial ellipsoid with a = b = equatorialKm and c = polarKm.
func BodyEllipsoidOblate(equatorialKm, polarKm float64) (BodyEllipsoid, error) {
	return publicBodyEllipsoidResult(native.BodyEllipsoidOblate(equatorialKm, polarKm))
}

// BodyEllipsoidTriaxial returns a validated triaxial ellipsoid with positive finite semi-axes.
func BodyEllipsoidTriaxial(aKm, bKm, cKm float64) (BodyEllipsoid, error) {
	return publicBodyEllipsoidResult(native.BodyEllipsoidTriaxial(aKm, bKm, cKm))
}

// BodyEllipsoidFromFlattening returns a validated biaxial ellipsoid from its
// equatorial radius and flattening (< 1), as SPICELIB GEOREC and RECGEO define it.
func BodyEllipsoidFromFlattening(equatorialKm, flattening float64) (BodyEllipsoid, error) {
	return publicBodyEllipsoidResult(native.BodyEllipsoidFromFlattening(equatorialKm, flattening))
}

// BodyEllipsoidFromIAUBody returns the pck00011.tpc reference ellipsoid of body.
func BodyEllipsoidFromIAUBody(body IAUBody) (BodyEllipsoid, error) {
	return publicBodyEllipsoidResult(native.BodyEllipsoidFromIAUBody(uint32(body)))
}

// Flattening returns the polar flattening (a - c) / a.
func (e BodyEllipsoid) Flattening() (float64, error) {
	v, err := native.BodyEllipsoidFlattening(native.BodyEllipsoid(e))
	return v, publicError(err)
}

// IsBiaxial reports whether a equals b.
func (e BodyEllipsoid) IsBiaxial() (bool, error) {
	v, err := native.BodyEllipsoidIsBiaxial(native.BodyEllipsoid(e))
	return v, publicError(err)
}

// NearestPoint returns the point of the ellipsoid nearest pointKm and the signed
// altitude of pointKm in kilometres (SPICELIB NEARPT).
func (e BodyEllipsoid) NearestPoint(pointKm [3]float64) (nearestKm [3]float64, altitudeKm float64, err error) {
	nearestKm, altitudeKm, err = native.BodyEllipsoidNearestPoint(native.BodyEllipsoid(e), pointKm)
	return nearestKm, altitudeKm, publicError(err)
}

// SurfaceIntercept returns the first intersection of the ray from originKm along
// directionKm with the ellipsoid (SPICELIB SURFPT); hit is false when the ray misses.
func (e BodyEllipsoid) SurfaceIntercept(originKm, directionKm [3]float64) (pointKm [3]float64, hit bool, err error) {
	pointKm, hit, err = native.BodyEllipsoidSurfaceIntercept(native.BodyEllipsoid(e), originKm, directionKm)
	return pointKm, hit, publicError(err)
}

// SurfaceNormal returns the outward unit normal at surfacePointKm (SPICELIB SURFNM).
func (e BodyEllipsoid) SurfaceNormal(surfacePointKm [3]float64) ([3]float64, error) {
	v, err := native.BodyEllipsoidSurfaceNormal(native.BodyEllipsoid(e), surfacePointKm)
	return v, publicError(err)
}

// SurfacePointAtDirection projects a non-zero body-fixed vector radially onto the ellipsoid (SPICELIB EDPNT).
func (e BodyEllipsoid) SurfacePointAtDirection(directionKm [3]float64) ([3]float64, error) {
	v, err := native.BodyEllipsoidSurfacePointAtDirection(native.BodyEllipsoid(e), directionKm)
	return v, publicError(err)
}

// Planetocentric and planetographic coordinates.

// PlanetocentricFromRadians validates planetocentric coordinates in radians and kilometres.
func PlanetocentricFromRadians(longitudeEastRad, latitudeRad, radiusKm float64) (PlanetocentricPosition, error) {
	v, err := native.PlanetocentricFromRadians(longitudeEastRad, latitudeRad, radiusKm)
	if err != nil {
		return PlanetocentricPosition{}, publicError(err)
	}
	return PlanetocentricPosition(v), nil
}

// PlanetocentricFromDegrees validates planetocentric coordinates in degrees and kilometres.
func PlanetocentricFromDegrees(longitudeEastDeg, latitudeDeg, radiusKm float64) (PlanetocentricPosition, error) {
	v, err := native.PlanetocentricFromDegrees(longitudeEastDeg, latitudeDeg, radiusKm)
	if err != nil {
		return PlanetocentricPosition{}, publicError(err)
	}
	return PlanetocentricPosition(v), nil
}

// Degrees returns the positive-east longitude and the latitude in degrees.
func (p PlanetocentricPosition) Degrees() (longitudeEastDeg, latitudeDeg float64, err error) {
	longitudeEastDeg, latitudeDeg, err = native.PlanetocentricDegrees(native.PlanetocentricPosition(p))
	return longitudeEastDeg, latitudeDeg, publicError(err)
}

// PlanetocentricToBodyFixed converts planetocentric coordinates to a position tagged with frame (SPICELIB LATREC).
func PlanetocentricToBodyFixed(frame BodyFixedFrame, coords PlanetocentricPosition) (BodyFixedPositionKm, error) {
	v, err := native.PlanetocentricToBodyFixed(nativeBodyFixedFrame(frame), native.PlanetocentricPosition(coords))
	if err != nil {
		return BodyFixedPositionKm{}, publicError(err)
	}
	return publicBodyFixedPosition(v), nil
}

// BodyFixedToPlanetocentric converts a tagged body-fixed position to planetocentric coordinates (SPICELIB RECLAT).
func BodyFixedToPlanetocentric(position BodyFixedPositionKm) (PlanetocentricPosition, error) {
	v, err := native.BodyFixedToPlanetocentric(nativeBodyFixedPosition(position))
	if err != nil {
		return PlanetocentricPosition{}, publicError(err)
	}
	return PlanetocentricPosition(v), nil
}

// PlanetocentricSurfaceToBodyFixed returns the surface point of ellipsoid at a
// planetocentric longitude and latitude, tagged with frame (SPICELIB SRFREC).
func PlanetocentricSurfaceToBodyFixed(frame BodyFixedFrame, ellipsoid BodyEllipsoid, longitudeEastRad, latitudeRad float64) (BodyFixedPositionKm, error) {
	v, err := native.PlanetocentricSurfaceToBodyFixed(nativeBodyFixedFrame(frame), native.BodyEllipsoid(ellipsoid), longitudeEastRad, latitudeRad)
	if err != nil {
		return BodyFixedPositionKm{}, publicError(err)
	}
	return publicBodyFixedPosition(v), nil
}

// PlanetographicFromRadians validates planetographic coordinates in radians and kilometres with their longitude sense.
func PlanetographicFromRadians(longitudeRad, latitudeRad, altitudeKm float64, sense PositiveLongitudeSense) (PlanetographicPosition, error) {
	v, err := native.PlanetographicFromRadians(longitudeRad, latitudeRad, altitudeKm, uint32(sense))
	if err != nil {
		return PlanetographicPosition{}, publicError(err)
	}
	return publicPlanetographic(v), nil
}

// PlanetographicFromDegrees validates planetographic coordinates in degrees and kilometres with their longitude sense.
func PlanetographicFromDegrees(longitudeDeg, latitudeDeg, altitudeKm float64, sense PositiveLongitudeSense) (PlanetographicPosition, error) {
	v, err := native.PlanetographicFromDegrees(longitudeDeg, latitudeDeg, altitudeKm, uint32(sense))
	if err != nil {
		return PlanetographicPosition{}, publicError(err)
	}
	return publicPlanetographic(v), nil
}

// Degrees returns the planetographic longitude and latitude in degrees.
func (p PlanetographicPosition) Degrees() (longitudeDeg, latitudeDeg float64, err error) {
	longitudeDeg, latitudeDeg, err = native.PlanetographicDegrees(nativePlanetographic(p))
	return longitudeDeg, latitudeDeg, publicError(err)
}

// PlanetographicToBodyFixed converts planetographic coordinates on ellipsoid to a
// position tagged with frame (SPICELIB PGRREC on biaxial bodies, the exact Gauss map on triaxial bodies).
func PlanetographicToBodyFixed(frame BodyFixedFrame, ellipsoid BodyEllipsoid, coords PlanetographicPosition) (BodyFixedPositionKm, error) {
	v, err := native.PlanetographicToBodyFixed(nativeBodyFixedFrame(frame), native.BodyEllipsoid(ellipsoid), nativePlanetographic(coords))
	if err != nil {
		return BodyFixedPositionKm{}, publicError(err)
	}
	return publicBodyFixedPosition(v), nil
}

// BodyFixedToPlanetographic converts a tagged body-fixed position to planetographic coordinates on ellipsoid with sense (SPICELIB RECPGR).
func BodyFixedToPlanetographic(position BodyFixedPositionKm, ellipsoid BodyEllipsoid, sense PositiveLongitudeSense) (PlanetographicPosition, error) {
	v, err := native.BodyFixedToPlanetographic(nativeBodyFixedPosition(position), native.BodyEllipsoid(ellipsoid), uint32(sense))
	if err != nil {
		return PlanetographicPosition{}, publicError(err)
	}
	return publicPlanetographic(v), nil
}

// Surface geometry.

// SubObserverPointOnBody returns the geometric sub-observer point of an observer on ellipsoid (SPICELIB SUBPNT with NONE).
func SubObserverPointOnBody(ellipsoid BodyEllipsoid, observer BodyFixedPositionKm, method SubPointMethod) (SubPointResult, error) {
	v, err := native.SubObserverPointOnBody(native.BodyEllipsoid(ellipsoid), nativeBodyFixedPosition(observer), uint32(method))
	if err != nil {
		return SubPointResult{}, publicError(err)
	}
	return SubPointResult{SurfacePoint: publicBodyFixedPosition(v.SurfacePoint), ObserverToSurfaceKm: v.ObserverToSurfaceKm, RangeKm: v.RangeKm, AltitudeKm: v.AltitudeKm, SurfaceNormal: v.SurfaceNormal}, nil
}

// SurfaceIlluminationAngles returns the geometric phase, incidence, and emission
// angles at surfacePoint (SPICELIB ILUMIN with NONE). All three positions must
// carry the same frame; otherwise a BodyFrameError of kind "frame_mismatch" returns.
func SurfaceIlluminationAngles(ellipsoid BodyEllipsoid, surfacePoint, observer, illuminator BodyFixedPositionKm) (IlluminationAngles, error) {
	v, err := native.SurfaceIlluminationAngles(native.BodyEllipsoid(ellipsoid), nativeBodyFixedPosition(surfacePoint), nativeBodyFixedPosition(observer), nativeBodyFixedPosition(illuminator))
	if err != nil {
		return IlluminationAngles{}, publicError(err)
	}
	return IlluminationAngles(v), nil
}

// Surface observers.

func publicBodySurfaceObserverResult(v native.BodySurfaceObserver, err error) (BodySurfaceObserver, error) {
	if err != nil {
		return BodySurfaceObserver{}, publicError(err)
	}
	return publicBodySurfaceObserver(v), nil
}

// BodySurfaceObserverFromBodyFixed builds a surface observer from a tagged body-fixed position and a reference ellipsoid.
func BodySurfaceObserverFromBodyFixed(position BodyFixedPositionKm, ellipsoid BodyEllipsoid) (BodySurfaceObserver, error) {
	return publicBodySurfaceObserverResult(native.BodySurfaceObserverFromBodyFixed(nativeBodyFixedPosition(position), native.BodyEllipsoid(ellipsoid)))
}

// BodySurfaceObserverFromPlanetocentric builds a surface observer from planetocentric coordinates in frame.
func BodySurfaceObserverFromPlanetocentric(frame BodyFixedFrame, ellipsoid BodyEllipsoid, coords PlanetocentricPosition) (BodySurfaceObserver, error) {
	return publicBodySurfaceObserverResult(native.BodySurfaceObserverFromPlanetocentric(nativeBodyFixedFrame(frame), native.BodyEllipsoid(ellipsoid), native.PlanetocentricPosition(coords)))
}

// BodySurfaceObserverFromPlanetographic builds a surface observer from planetographic coordinates on ellipsoid in frame.
func BodySurfaceObserverFromPlanetographic(frame BodyFixedFrame, ellipsoid BodyEllipsoid, coords PlanetographicPosition) (BodySurfaceObserver, error) {
	return publicBodySurfaceObserverResult(native.BodySurfaceObserverFromPlanetographic(nativeBodyFixedFrame(frame), native.BodyEllipsoid(ellipsoid), nativePlanetographic(coords)))
}

// Position returns the observer's tagged body-fixed position.
func (o BodySurfaceObserver) Position() (BodyFixedPositionKm, error) {
	v, err := native.BodySurfaceObserverPosition(nativeBodySurfaceObserver(o))
	if err != nil {
		return BodyFixedPositionKm{}, publicError(err)
	}
	return publicBodyFixedPosition(v), nil
}

// SurfaceNormal returns the outward unit surface normal at the observer's sub-observer point.
func (o BodySurfaceObserver) SurfaceNormal() ([3]float64, error) {
	v, err := native.BodySurfaceObserverSurfaceNormal(nativeBodySurfaceObserver(o))
	return v, publicError(err)
}

// LocalENUBasis returns the East-North-Up basis at the observer's site in its body-fixed frame.
func (o BodySurfaceObserver) LocalENUBasis() (LocalENUBasis, error) {
	v, err := native.BodySurfaceObserverLocalENUBasis(nativeBodySurfaceObserver(o))
	if err != nil {
		return LocalENUBasis{}, publicError(err)
	}
	return LocalENUBasis(v), nil
}

// LookAngleFromBodyFixed returns the geometric azimuth, elevation, and range to a
// target in the observer's frame. A target in another frame returns a BodyFrameError of kind "frame_mismatch".
func (o BodySurfaceObserver) LookAngleFromBodyFixed(target BodyFixedPositionKm) (BodySurfaceLookAngle, error) {
	v, err := native.BodySurfaceObserverLookAngle(nativeBodySurfaceObserver(o), nativeBodyFixedPosition(target))
	if err != nil {
		return BodySurfaceLookAngle{}, publicError(err)
	}
	return BodySurfaceLookAngle(v), nil
}

// Observations.

func publicBodyObserveOptions(value native.BodyObserveOptions) BodyObserveOptions {
	return BodyObserveOptions{LightTime: value.LightTime, HasLightTime: true, Deflection: value.Deflection, HasDeflection: true, Aberration: value.Aberration, HasAberration: true}
}

// DefaultBodyObserveOptions returns the engine default options: light time, solar deflection, and stellar aberration.
func DefaultBodyObserveOptions() (BodyObserveOptions, error) {
	v, err := native.BodyObserveOptionsDefault()
	return publicBodyObserveOptions(v), publicError(err)
}

// GeometricBodyObserveOptions returns options with every correction off.
func GeometricBodyObserveOptions() (BodyObserveOptions, error) {
	v, err := native.BodyObserveOptionsGeometric()
	return publicBodyObserveOptions(v), publicError(err)
}

// AstrometricBodyObserveOptions returns options with light time on and deflection and aberration off.
func AstrometricBodyObserveOptions() (BodyObserveOptions, error) {
	v, err := native.BodyObserveOptionsAstrometric()
	return publicBodyObserveOptions(v), publicError(err)
}

func publicBodySurfaceObservationResult(v native.BodySurfaceObservation, err error) (BodySurfaceObservation, error) {
	if err != nil {
		return BodySurfaceObservation{}, publicError(err)
	}
	return publicBodySurfaceObservation(v), nil
}

// ObserveFromBodySurfaceSPK observes the body targetNAIFID of spk from a surface
// observer at the orientation's epoch. A nil options uses DefaultBodyObserveOptions.
// A composed observer speed at or above c/2 returns a BodyObserveError of kind
// "observer_speed_exceeds_limit"; its SpeedLimit method returns the speed and limit.
func ObserveFromBodySurfaceSPK(observer BodySurfaceObserver, orientation *BodyOrientation, spk *SPK, targetNAIFID int32, options *BodyObserveOptions) (BodySurfaceObservation, error) {
	if orientation == nil || orientation.handle == nil || spk == nil || spk.handle == nil {
		return BodySurfaceObservation{}, ErrClosed
	}
	v, err := native.ObserveFromBodySurfaceSPK(nativeBodySurfaceObserver(observer), orientation.handle, spk.handle, targetNAIFID, nativeObserveOptions(options))
	runtime.KeepAlive(orientation)
	runtime.KeepAlive(spk)
	return publicBodySurfaceObservationResult(v, err)
}

// ObserveFromBodySurfaceSPKKernels observes the body targetNAIFID across an
// ordered kernel stack in which later kernels take precedence (NAIF SPKSFS).
// A nil options uses DefaultBodyObserveOptions.
func ObserveFromBodySurfaceSPKKernels(observer BodySurfaceObserver, orientation *BodyOrientation, kernels []*SPK, targetNAIFID int32, options *BodyObserveOptions) (BodySurfaceObservation, error) {
	if orientation == nil || orientation.handle == nil {
		return BodySurfaceObservation{}, ErrClosed
	}
	if err := refuseClosed("kernels", kernels); err != nil {
		return BodySurfaceObservation{}, err
	}
	handles := make([]*native.SPK, len(kernels))
	for i, kernel := range kernels {
		handles[i] = kernel.handle
	}
	v, err := native.ObserveFromBodySurfaceSPKKernels(nativeBodySurfaceObserver(observer), orientation.handle, handles, targetNAIFID, nativeObserveOptions(options))
	runtime.KeepAlive(orientation)
	runtime.KeepAlive(kernels)
	return publicBodySurfaceObservationResult(v, err)
}

// ObserveFromBodySurfaceBarycentricState observes a target given by its
// SSB-centered ICRF/J2000 state at the orientation's epoch, extrapolated at
// constant velocity over the light time; spk supplies the host body and the Sun.
// A nil options uses DefaultBodyObserveOptions.
func ObserveFromBodySurfaceBarycentricState(observer BodySurfaceObserver, orientation *BodyOrientation, spk *SPK, targetPositionKm, targetVelocityKmS [3]float64, options *BodyObserveOptions) (BodySurfaceObservation, error) {
	if orientation == nil || orientation.handle == nil || spk == nil || spk.handle == nil {
		return BodySurfaceObservation{}, ErrClosed
	}
	v, err := native.ObserveFromBodySurfaceBarycentricState(nativeBodySurfaceObserver(observer), orientation.handle, spk.handle, targetPositionKm, targetVelocityKmS, nativeObserveOptions(options))
	runtime.KeepAlive(orientation)
	runtime.KeepAlive(spk)
	return publicBodySurfaceObservationResult(v, err)
}

// ObserveFromBodySurfaceDirect observes a target from caller-supplied
// SSB-centered ICRF/J2000 states of the host body, the target, and optionally
// the Sun, without a kernel. A nil options uses DefaultBodyObserveOptions.
func ObserveFromBodySurfaceDirect(observer BodySurfaceObserver, orientation *BodyOrientation, states BodySurfaceDirectStates, options *BodyObserveOptions) (BodySurfaceObservation, error) {
	states = stated(states)
	if orientation == nil || orientation.handle == nil {
		return BodySurfaceObservation{}, ErrClosed
	}
	var sun *[3]float64
	if states.HasSunPosition {
		value := states.SunPositionKm
		sun = &value
	}
	v, err := native.ObserveFromBodySurfaceDirect(nativeBodySurfaceObserver(observer), orientation.handle, states.ObserverBodyPositionKm, states.ObserverBodyVelocityKmS, states.TargetPositionKm, states.TargetVelocityKmS, sun, nativeObserveOptions(options))
	runtime.KeepAlive(orientation)
	return publicBodySurfaceObservationResult(v, err)
}

// SpeedLimit returns the composed observer speed and the limit in kilometres per
// second when the error is of kind "observer_speed_exceeds_limit".
func (err *BodyObserveError) SpeedLimit() (speedKmS, limitKmS float64, ok bool) {
	if err == nil || err.EngineError == nil || err.Kind != "observer_speed_exceeds_limit" {
		return 0, 0, false
	}
	var fields struct {
		Speed EngineFloat `json:"speed_km_s"`
		Limit EngineFloat `json:"limit_km_s"`
	}
	if err.UnmarshalFields(&fields) != nil {
		return 0, 0, false
	}
	speed, speedErr := fields.Speed.Float64()
	limit, limitErr := fields.Limit.Float64()
	if speedErr != nil || limitErr != nil {
		return 0, 0, false
	}
	return speed, limit, true
}
