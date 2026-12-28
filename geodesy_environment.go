package sidereon

import (
	"errors"
	"os"
	"unsafe"

	"sidereon.dev/go/v4/internal/native"
)

// GeoidPointDeg is a geoid query point expressed in degrees.
type GeoidPointDeg struct {
	// LatitudeDeg contains degrees.
	LatitudeDeg float64
	// LongitudeDeg contains degrees.
	LongitudeDeg float64
}

// GeoidPointRad is a geoid query point expressed in radians.
type GeoidPointRad struct {
	// LatitudeRad contains radians.
	LatitudeRad float64
	// LongitudeRad contains radians.
	LongitudeRad float64
}

// PROJVGridshiftArithmetic selects the floating-point evaluation recipe used
// by PROJ-compatible vertical-grid interpolation.
type PROJVGridshiftArithmetic uint32

const (
	// PROJVGridshiftArithmeticSeparateMultiplyAdd selects separate multiply/add arithmetic.
	PROJVGridshiftArithmeticSeparateMultiplyAdd PROJVGridshiftArithmetic = PROJVGridshiftArithmetic(native.ProjVgridshiftArithmeticSeparateMultiplyAddValue)
	// PROJVGridshiftArithmeticFusedMultiplyAdd selects fused multiply-add arithmetic.
	PROJVGridshiftArithmeticFusedMultiplyAdd PROJVGridshiftArithmetic = PROJVGridshiftArithmetic(native.ProjVgridshiftArithmeticFusedMultiplyAddValue)
)

// PROJVGridshiftErrorKind identifies a PROJ vertical-grid error.
type PROJVGridshiftErrorKind uint32

const (
	// PROJVGridshiftErrorNone indicates that the operation produced no error.
	PROJVGridshiftErrorNone PROJVGridshiftErrorKind = PROJVGridshiftErrorKind(native.ProjVgridshiftErrorNoneValue)
	// PROJVGridshiftErrorNonFiniteCoordinate reports that a coordinate was not finite.
	PROJVGridshiftErrorNonFiniteCoordinate PROJVGridshiftErrorKind = PROJVGridshiftErrorKind(native.ProjVgridshiftErrorNonFiniteCoordinateValue)
	// PROJVGridshiftErrorCoordinateOutsideGrid reports that a coordinate lies outside the grid.
	PROJVGridshiftErrorCoordinateOutsideGrid PROJVGridshiftErrorKind = PROJVGridshiftErrorKind(native.ProjVgridshiftErrorCoordinateOutsideGridValue)
)

// PROJVGridshiftCoordinate identifies the latitude or longitude component involved in a grid-shift error.
type PROJVGridshiftCoordinate uint32

const (
	// PROJVGridshiftCoordinateNone selects no coordinate component.
	PROJVGridshiftCoordinateNone PROJVGridshiftCoordinate = PROJVGridshiftCoordinate(native.ProjVgridshiftCoordinateNoneValue)
	// PROJVGridshiftCoordinateLatitude selects latitude coordinate.
	PROJVGridshiftCoordinateLatitude PROJVGridshiftCoordinate = PROJVGridshiftCoordinate(native.ProjVgridshiftCoordinateLatitudeValue)
	// PROJVGridshiftCoordinateLongitude selects longitude coordinate.
	PROJVGridshiftCoordinateLongitude PROJVGridshiftCoordinate = PROJVGridshiftCoordinate(native.ProjVgridshiftCoordinateLongitudeValue)
)

// PROJVGridshiftError contains the C engine's typed interpolation diagnostic.
type PROJVGridshiftError struct {
	Kind       PROJVGridshiftErrorKind
	Coordinate PROJVGridshiftCoordinate
}

// EGM2008GridSpacing selects the global EGM2008 raster spacing.
type EGM2008GridSpacing uint32

const (
	// EGM2008OneMinute selects one-arc-minute EGM2008 grid spacing.
	EGM2008OneMinute EGM2008GridSpacing = EGM2008GridSpacing(native.Egm2008GridSpacingOneMinuteValue)
	// EGM2008TwoPointFiveMinute selects 2.5-arc-minute EGM2008 grid spacing.
	EGM2008TwoPointFiveMinute EGM2008GridSpacing = EGM2008GridSpacing(native.Egm2008GridSpacingTwoPointFiveMinuteValue)
)

// EGM2008RasterWindow describes a degree-coordinate crop in an EGM2008
// raster. Counts are the number of latitude and longitude postings.
// EGM2008RasterWindow identifies the EGM2008 raster window and arc-minute spacing.
type EGM2008RasterWindow struct {
	Spacing EGM2008GridSpacing
	// LatMinDeg is the minimum latitude in degrees.
	LatMinDeg float64
	// LonMinDeg is the minimum longitude in degrees.
	LonMinDeg float64
	// NLat is the latitude-grid sample count.
	NLat int
	// NLon is the longitude-grid sample count.
	NLon int
}

func checkedEnvironmentAllocation(count int, elementSize uintptr) error {
	if count < 0 || elementSize == 0 {
		return errors.New("sidereon: invalid environment allocation size")
	}
	maxInt := uint64(^uint(0) >> 1)
	if uint64(elementSize) > maxInt || uint64(count) > maxInt/uint64(elementSize) {
		return errors.New("sidereon: environment allocation size overflows")
	}
	return nil
}

func validDTEDInterpolation(value DTEDInterpolation) bool {
	return value == DTEDNearestPosting || value == DTEDBilinear
}

func validVerticalDatum(value VerticalDatum) bool {
	return value == EGM96MSLOrthometric
}

func validTerrainGeoidModel(value TerrainGeoidModel) bool {
	return value == EGM96OneDegree || value == EGM96FifteenMinute
}

func validObservabilityTier(value ObservabilityTier) bool {
	return value == ObservabilityRankDeficient || value == ObservabilityZeroRedundancy || value == ObservabilityWeak || value == ObservabilityNominal
}

func validTropoTimeScale(value TimeScale) bool {
	return value >= UTC && value <= TCB
}

func validGeofenceUncertaintyKind(value GeofenceUncertaintyKind) bool {
	return value == GeofenceENUCovarianceM2 || value == GeofenceECEFCovarianceM2 || value == GeofenceCEPRadiusM
}

func validGeofenceProbabilityMethod(value GeofenceProbabilityMethod) bool {
	return value == GeofenceBoundaryNormal || value == GeofencePlanarQuadrature
}

func validProjArithmetic(value PROJVGridshiftArithmetic) bool {
	return value == PROJVGridshiftArithmeticSeparateMultiplyAdd || value == PROJVGridshiftArithmeticFusedMultiplyAdd
}

func validEGM2008Spacing(value EGM2008GridSpacing) bool {
	return value == EGM2008OneMinute || value == EGM2008TwoPointFiveMinute
}

// GeoidGrid owns a native C geoid-grid handle. Read methods may run
// concurrently. Close waits for active C calls, clears the resource, and is
// idempotent. The handle must not be copied after first use.
// GeoidGrid owns a native geoid grid used to interpolate undulation values.
type GeoidGrid struct {
	_      noCopy
	native *native.GeoidGrid
}

// GeoidGridFromText parses a geoid grid from bytes using the C parser.
func GeoidGridFromText(data []byte) (*GeoidGrid, error) {
	value, err := native.GeoidGridFromText(data)
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errors.New("sidereon: native geoid grid constructor returned no handle")
	}
	return &GeoidGrid{native: value}, nil
}

// GeoidGridFromPROJEGM96GTX parses a PROJ EGM96 GTX grid from bytes.
func GeoidGridFromPROJEGM96GTX(data []byte) (*GeoidGrid, error) {
	value, err := native.GeoidGridFromPROJEGM96GTX(data)
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errors.New("sidereon: native geoid grid constructor returned no handle")
	}
	return &GeoidGrid{native: value}, nil
}

// GeoidGridFromEGM96DAC parses EGM96 DAC bytes.
func GeoidGridFromEGM96DAC(data []byte) (*GeoidGrid, error) {
	value, err := native.GeoidGridFromEGM96DAC(data)
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errors.New("sidereon: native geoid grid constructor returned no handle")
	}
	return &GeoidGrid{native: value}, nil
}

// GeoidGridFromEGM2008Raster parses a global EGM2008 raster at the supplied
// spacing.
// GeoidGridFromEGM2008Raster builds a geoid grid from EGM2008 raster values.
func GeoidGridFromEGM2008Raster(data []byte, spacing EGM2008GridSpacing) (*GeoidGrid, error) {
	if !validEGM2008Spacing(spacing) {
		return nil, errors.New("sidereon: invalid EGM2008 grid spacing")
	}
	value, err := native.GeoidGridFromEGM2008Raster(data, uint32(spacing))
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errors.New("sidereon: native geoid grid constructor returned no handle")
	}
	return &GeoidGrid{native: value}, nil
}

// GeoidGridFromEGM2008RasterWindow parses an EGM2008 raster crop.
func GeoidGridFromEGM2008RasterWindow(data []byte, window EGM2008RasterWindow) (*GeoidGrid, error) {
	if !validEGM2008Spacing(window.Spacing) {
		return nil, errors.New("sidereon: invalid EGM2008 grid spacing")
	}
	value, err := native.GeoidGridFromEGM2008RasterWindow(data, native.Egm2008RasterWindow{
		Spacing: uint32(window.Spacing), LatMinDeg: window.LatMinDeg, LonMinDeg: window.LonMinDeg,
		NLat: window.NLat, NLon: window.NLon,
	})
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errors.New("sidereon: native geoid grid constructor returned no handle")
	}
	return &GeoidGrid{native: value}, nil
}

// NewGeoidGrid constructs a grid from copied values. values are ordered by
// the native C row-major grid contract and are not retained by Go.
// NewGeoidGrid creates a native geoid grid from the supplied raster window.
func NewGeoidGrid(latMinDeg, lonMinDeg, dLatDeg, dLonDeg float64, nLat, nLon int, values []float64) (*GeoidGrid, error) {
	value, err := native.NewGeoidGrid(latMinDeg, lonMinDeg, dLatDeg, dLonDeg, nLat, nLon, values)
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errors.New("sidereon: native geoid grid constructor returned no handle")
	}
	return &GeoidGrid{native: value}, nil
}

// Close waits for active C calls, clears the native grid, and is idempotent.
func (g *GeoidGrid) Close() error {
	if g == nil || g.native == nil {
		return nil
	}
	return publicError(g.native.Close())
}

// UndulationDeg returns the geoid undulation at a degree-coordinate point.
func (g *GeoidGrid) UndulationDeg(latitudeDeg, longitudeDeg float64) (float64, error) {
	if g == nil || g.native == nil {
		return 0, ErrClosed
	}
	value, err := g.native.UndulationDeg(latitudeDeg, longitudeDeg)
	return value, publicError(err)
}

// UndulationRad returns the geoid undulation at a radian-coordinate point.
func (g *GeoidGrid) UndulationRad(latitudeRad, longitudeRad float64) (float64, error) {
	if g == nil || g.native == nil {
		return 0, ErrClosed
	}
	value, err := g.native.UndulationRad(latitudeRad, longitudeRad)
	return value, publicError(err)
}

// UndulationPROJRad returns the PROJ-compatible interpolation result and
// typed arithmetic/coordinate diagnostic.
// UndulationPROJRad returns geoid undulation in metres at radian coordinates.
func (g *GeoidGrid) UndulationPROJRad(latitudeRad, longitudeRad float64, arithmetic PROJVGridshiftArithmetic) (float64, PROJVGridshiftError, error) {
	if g == nil || g.native == nil {
		return 0, PROJVGridshiftError{}, ErrClosed
	}
	if !validProjArithmetic(arithmetic) {
		return 0, PROJVGridshiftError{}, errors.New("sidereon: invalid PROJ vertical-grid arithmetic")
	}
	value, detail, err := g.native.UndulationPROJRad(latitudeRad, longitudeRad, uint32(arithmetic))
	return value, PROJVGridshiftError{Kind: PROJVGridshiftErrorKind(detail.Kind), Coordinate: PROJVGridshiftCoordinate(detail.Coordinate)}, publicError(err)
}

// UndulationsDeg returns geoid undulations in metres for degree-coordinate inputs.
func (g *GeoidGrid) UndulationsDeg(points []GeoidPointDeg) ([]float64, error) {
	return g.undulations(points, false)
}

// UndulationsRad returns geoid undulations in metres for radian-coordinate inputs.
func (g *GeoidGrid) UndulationsRad(points []GeoidPointRad) ([]float64, error) {
	return g.undulations(points, true)
}

func (g *GeoidGrid) undulations(points any, radians bool) ([]float64, error) {
	if g == nil || g.native == nil {
		return nil, ErrClosed
	}
	var nativePoints []native.GeoidPoint
	if radians {
		values := points.([]GeoidPointRad)
		if err := checkedEnvironmentAllocation(len(values), unsafe.Sizeof(native.GeoidPoint{})); err != nil {
			return nil, err
		}
		nativePoints = make([]native.GeoidPoint, len(values))
		for i, point := range values {
			nativePoints[i] = native.GeoidPoint{Latitude: point.LatitudeRad, Longitude: point.LongitudeRad}
		}
	} else {
		values := points.([]GeoidPointDeg)
		if err := checkedEnvironmentAllocation(len(values), unsafe.Sizeof(native.GeoidPoint{})); err != nil {
			return nil, err
		}
		nativePoints = make([]native.GeoidPoint, len(values))
		for i, point := range values {
			nativePoints[i] = native.GeoidPoint{Latitude: point.LatitudeDeg, Longitude: point.LongitudeDeg}
		}
	}
	var value []float64
	var err error
	if radians {
		value, err = g.native.UndulationsRad(nativePoints)
	} else {
		value, err = g.native.UndulationsDeg(nativePoints)
	}
	return value, publicError(err)
}

// OrthometricHeightRad converts an ellipsoidal height to orthometric height.
func (g *GeoidGrid) OrthometricHeightRad(ellipsoidalHeightM, latitudeRad, longitudeRad float64) (float64, error) {
	if g == nil || g.native == nil {
		return 0, ErrClosed
	}
	value, err := g.native.OrthometricHeightRad(ellipsoidalHeightM, latitudeRad, longitudeRad)
	return value, publicError(err)
}

// EllipsoidalHeightRad converts an orthometric height to ellipsoidal height.
func (g *GeoidGrid) EllipsoidalHeightRad(orthometricHeightM, latitudeRad, longitudeRad float64) (float64, error) {
	if g == nil || g.native == nil {
		return 0, ErrClosed
	}
	value, err := g.native.EllipsoidalHeightRad(orthometricHeightM, latitudeRad, longitudeRad)
	return value, publicError(err)
}

// EGM96FifteenMinuteGeoid owns a loaded WW15MGH.DAC C handle. Read access may
// run concurrently. Close waits for active C calls, clears the resource, and
// is idempotent. The handle must not be copied after first use.
// EGM96FifteenMinuteGeoid owns the built-in 15-minute EGM96 geoid model.
type EGM96FifteenMinuteGeoid struct {
	_      noCopy
	native *native.EGM96FifteenMinuteGeoid
}

// EGM96FifteenMinuteGeoidFromBytes loads WW15MGH.DAC bytes.
func EGM96FifteenMinuteGeoidFromBytes(data []byte) (*EGM96FifteenMinuteGeoid, error) {
	value, err := native.EGM96FifteenMinuteGeoidFromBytes(data)
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errors.New("sidereon: native EGM96 geoid constructor returned no handle")
	}
	return &EGM96FifteenMinuteGeoid{native: value}, nil
}

// EGM96FifteenMinuteGeoidFromPath loads WW15MGH.DAC from path using Go file
// I/O and the canonical byte constructor.
// EGM96FifteenMinuteGeoidFromPath opens the supplied EGM96 15-minute geoid file.
func EGM96FifteenMinuteGeoidFromPath(path string) (*EGM96FifteenMinuteGeoid, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	value, err := EGM96FifteenMinuteGeoidFromBytes(data)
	if err != nil {
		return nil, err
	}
	return value, nil
}

// Close releases the native fifteen-minute geoid and is idempotent.
func (g *EGM96FifteenMinuteGeoid) Close() error {
	if g == nil || g.native == nil {
		return nil
	}
	return publicError(g.native.Close())
}

// GeoidUndulation returns the geoid undulation in metres from the embedded EGM96
// one-degree grid.
func GeoidUndulation(latitudeRad, longitudeRad float64) (float64, error) {
	value, err := native.GeoidUndulation(latitudeRad, longitudeRad)
	return value, publicError(err)
}

// OrthometricHeight converts ellipsoidal height using the embedded geoid.
func OrthometricHeight(ellipsoidalHeightM, latitudeRad, longitudeRad float64) (float64, error) {
	value, err := native.OrthometricHeight(ellipsoidalHeightM, latitudeRad, longitudeRad)
	return value, publicError(err)
}

// EllipsoidalHeight converts orthometric height using the embedded geoid.
func EllipsoidalHeight(orthometricHeightM, latitudeRad, longitudeRad float64) (float64, error) {
	value, err := native.EllipsoidalHeight(orthometricHeightM, latitudeRad, longitudeRad)
	return value, publicError(err)
}

// EGM96Undulation returns the embedded EGM96 undulation in metres.
func EGM96Undulation(latitudeRad, longitudeRad float64) (float64, error) {
	value, err := native.EGM96Undulation(latitudeRad, longitudeRad)
	return value, publicError(err)
}

// EGM96OrthometricHeight converts ellipsoidal height using EGM96.
func EGM96OrthometricHeight(ellipsoidalHeightM, latitudeRad, longitudeRad float64) (float64, error) {
	value, err := native.EGM96OrthometricHeight(ellipsoidalHeightM, latitudeRad, longitudeRad)
	return value, publicError(err)
}

// EGM96EllipsoidalHeight converts orthometric height using EGM96.
func EGM96EllipsoidalHeight(orthometricHeightM, latitudeRad, longitudeRad float64) (float64, error) {
	value, err := native.EGM96EllipsoidalHeight(orthometricHeightM, latitudeRad, longitudeRad)
	return value, publicError(err)
}

func geoidUndulationsRad(points []GeoidPointRad, undulations func([]native.GeoidPoint) ([]float64, error)) ([]float64, error) {
	if err := checkedEnvironmentAllocation(len(points), unsafe.Sizeof(native.GeoidPoint{})); err != nil {
		return nil, err
	}
	nativePoints := make([]native.GeoidPoint, len(points))
	for i, point := range points {
		nativePoints[i] = native.GeoidPoint{Latitude: point.LatitudeRad, Longitude: point.LongitudeRad}
	}
	value, err := undulations(nativePoints)
	return value, publicError(err)
}

func geoidUndulationsDeg(points []GeoidPointDeg, undulations func([]native.GeoidPoint) ([]float64, error)) ([]float64, error) {
	if err := checkedEnvironmentAllocation(len(points), unsafe.Sizeof(native.GeoidPoint{})); err != nil {
		return nil, err
	}
	nativePoints := make([]native.GeoidPoint, len(points))
	for i, point := range points {
		nativePoints[i] = native.GeoidPoint{Latitude: point.LatitudeDeg, Longitude: point.LongitudeDeg}
	}
	value, err := undulations(nativePoints)
	return value, publicError(err)
}

// GeoidUndulationsRad returns geoid undulations in metres from the embedded
// EGM96 one-degree grid for radian coordinates, in input order.
func GeoidUndulationsRad(points []GeoidPointRad) ([]float64, error) {
	return geoidUndulationsRad(points, native.GeoidUndulationsRad)
}

// GeoidUndulationsDeg is GeoidUndulationsRad for degree coordinates.
func GeoidUndulationsDeg(points []GeoidPointDeg) ([]float64, error) {
	return geoidUndulationsDeg(points, native.GeoidUndulationsDeg)
}

// CoarseGeoidUndulation returns the geoid undulation in metres from a coarse
// built-in 30-degree grid, whose errors reach tens of metres. Use it to test
// code that takes a geoid, and GeoidUndulation for heights.
func CoarseGeoidUndulation(latitudeRad, longitudeRad float64) (float64, error) {
	value, err := native.CoarseGeoidUndulation(latitudeRad, longitudeRad)
	return value, publicError(err)
}

// CoarseGeoidUndulationsRad is CoarseGeoidUndulation for many radian points.
func CoarseGeoidUndulationsRad(points []GeoidPointRad) ([]float64, error) {
	return geoidUndulationsRad(points, native.CoarseGeoidUndulationsRad)
}

// CoarseGeoidUndulationsDeg is CoarseGeoidUndulation for many degree points.
func CoarseGeoidUndulationsDeg(points []GeoidPointDeg) ([]float64, error) {
	return geoidUndulationsDeg(points, native.CoarseGeoidUndulationsDeg)
}

// EGM96UndulationsRad returns embedded EGM96 undulations for radian points.
func EGM96UndulationsRad(points []GeoidPointRad) ([]float64, error) {
	return geoidUndulationsRad(points, native.EGM96UndulationsRad)
}

// EGM96UndulationsDeg returns embedded EGM96 undulations for degree points.
func EGM96UndulationsDeg(points []GeoidPointDeg) ([]float64, error) {
	return geoidUndulationsDeg(points, native.EGM96UndulationsDeg)
}

// DTEDInterpolation selects the terrain interpolation mode. The zero value is
// the engine's default.
type DTEDInterpolation uint32

const (
	// DTEDBilinear selects bilinear interpolation.
	DTEDBilinear DTEDInterpolation = iota
	// DTEDNearestPosting selects the nearest stored posting.
	DTEDNearestPosting
)

// DTEDLookupOptions controls DTED height interpolation.
type DTEDLookupOptions struct {
	Interpolation DTEDInterpolation
}

// DTEDHeightResult contains one batch result. Status preserves the native
// per-point status even when another point in the batch succeeds.
// DTEDHeightResult contains one DTED terrain height and its native status.
type DTEDHeightResult struct {
	Status StatusCode
	// HasHeightM reports whether HeightM contains a valid result.
	HasHeightM bool
	// HeightM contains metres.
	HeightM float64
	// Error preserves the complete per-point terrain lookup failure.
	Error TerrainLookupError
}

// LonLatDeg is a longitude-first DTED query point in degrees.
type LonLatDeg struct {
	// LongitudeDeg contains degrees.
	LongitudeDeg float64
	// LatitudeDeg contains degrees.
	LatitudeDeg float64
}

// DTEDTerrain owns a mutable native C tile cache. Read calls may run
// concurrently; internally mutating cache calls and Close are serialized.
// Close clears the resource and is idempotent. The handle must not be copied
// after first use.
// DTEDTerrain owns a native DTED terrain store.
type DTEDTerrain struct {
	_      noCopy
	native *native.DtedTerrain
}

// DTEDInterpolationLabel returns the native interpolation label.
func DTEDInterpolationLabel(interpolation DTEDInterpolation) (string, error) {
	if !validDTEDInterpolation(interpolation) {
		return "", errors.New("sidereon: invalid DTED interpolation")
	}
	value, err := native.DtedInterpolationLabel(nativeDTEDInterpolation(interpolation))
	return string(value), publicError(err)
}

// DefaultDTEDLookupOptions returns the native default DTED options.
func DefaultDTEDLookupOptions() (DTEDLookupOptions, error) {
	value, err := native.DefaultDTEDLookupOptions()
	return DTEDLookupOptions{Interpolation: publicDTEDInterpolation(value.Interpolation)}, publicError(err)
}

// NewDTEDTerrain opens a DTED cache rooted at root.
func NewDTEDTerrain(root string) (*DTEDTerrain, error) {
	value, err := native.DtedTerrainNew(root)
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errors.New("sidereon: native DTED terrain constructor returned no handle")
	}
	return &DTEDTerrain{native: value}, nil
}

// Close releases the DTED cache and is idempotent.
func (t *DTEDTerrain) Close() error {
	if t == nil || t.native == nil {
		return nil
	}
	return publicError(t.native.Close())
}

// HeightM returns an orthometric DTED height in metres.
func (t *DTEDTerrain) HeightM(longitudeDeg, latitudeDeg float64) (float64, error) {
	if t == nil || t.native == nil {
		return 0, ErrClosed
	}
	value, err := t.native.HeightM(longitudeDeg, latitudeDeg)
	return value, publicError(err)
}

// HeightMWithOptions returns an orthometric DTED height using options.
func (t *DTEDTerrain) HeightMWithOptions(longitudeDeg, latitudeDeg float64, options DTEDLookupOptions) (float64, error) {
	if t == nil || t.native == nil {
		return 0, ErrClosed
	}
	value, err := t.native.HeightMWithOptions(longitudeDeg, latitudeDeg, native.DtedLookupOptions{Interpolation: nativeDTEDInterpolation(options.Interpolation)})
	return value, publicError(err)
}

// HeightBatch returns one copied result for every input point.
func (t *DTEDTerrain) HeightBatch(points []LonLatDeg, options DTEDLookupOptions) ([]DTEDHeightResult, error) {
	if t == nil || t.native == nil {
		return nil, ErrClosed
	}
	if !validDTEDInterpolation(options.Interpolation) {
		return nil, errors.New("sidereon: invalid DTED interpolation")
	}
	if err := checkedEnvironmentAllocation(len(points), unsafe.Sizeof(native.LonLatDeg{})); err != nil {
		return nil, err
	}
	nativePoints := make([]native.LonLatDeg, len(points))
	for i, point := range points {
		nativePoints[i] = native.LonLatDeg{LongitudeDeg: point.LongitudeDeg, LatitudeDeg: point.LatitudeDeg}
	}
	value, err := t.native.HeightBatch(nativePoints, native.DtedLookupOptions{Interpolation: nativeDTEDInterpolation(options.Interpolation)})
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]DTEDHeightResult, len(value))
	for i, item := range value {
		result[i] = DTEDHeightResult{Status: StatusCode(item.Status), HasHeightM: item.HasHeightM, HeightM: item.HeightM, Error: item.Error}
	}
	return result, nil
}

// DTEDTile owns one loaded DTED C tile. Read calls may run concurrently. Close
// waits for active C calls, clears the resource, and is idempotent. The handle
// must not be copied after first use.
// DTEDTile contains one decoded DTED tile and its geospatial extent.
type DTEDTile struct {
	_      noCopy
	native *native.DtedTile
}

// LoadDTEDTile loads a DTED tile from path.
func LoadDTEDTile(path string) (*DTEDTile, error) {
	value, err := native.DtedTileLoad(path)
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errors.New("sidereon: native DTED tile constructor returned no handle")
	}
	return &DTEDTile{native: value}, nil
}

// Close releases the tile and is idempotent.
func (t *DTEDTile) Close() error {
	if t == nil || t.native == nil {
		return nil
	}
	return publicError(t.native.Close())
}

// Elevation returns the nearest stored orthometric posting in metres.
func (t *DTEDTile) Elevation(longitudeDeg, latitudeDeg float64) (int16, error) {
	if t == nil || t.native == nil {
		return 0, ErrClosed
	}
	value, err := t.native.Elevation(longitudeDeg, latitudeDeg)
	return value, publicError(err)
}

// HorizontalDatum returns the datum stated by the tile's DSI record. A blank
// DSI field is reported as Unstated and is considered WGS84-compatible.
func (t *DTEDTile) HorizontalDatum() (HorizontalDatum, error) {
	if t == nil || t.native == nil {
		return HorizontalDatum{}, ErrClosed
	}
	value, err := t.native.HorizontalDatum()
	return HorizontalDatum(value), publicError(err)
}

// TerrainTileID identifies an integer-degree DTED tile.
type TerrainTileID struct {
	LatIndex int32
	LonIndex int32
}

// DTEDTileListEntry maps a tile identifier to a source path.
type DTEDTileListEntry struct {
	// TileID is the DTED or terrain tile identifier.
	TileID TerrainTileID
	// Path is the terrain-store filesystem path.
	Path string
}

// DTEDTileListToMMapStore converts DTED sources to copied memory-mappable
// terrain-store bytes.
// DTEDTileListToMMapStore builds a memory-mapped terrain store from DTED tiles.
func DTEDTileListToMMapStore(entries []DTEDTileListEntry) ([]byte, error) {
	if err := checkedEnvironmentAllocation(len(entries), unsafe.Sizeof(native.DtedTileListEntry{})); err != nil {
		return nil, err
	}
	nativeEntries := make([]native.DtedTileListEntry, len(entries))
	for i, entry := range entries {
		nativeEntries[i] = native.DtedTileListEntry{TileID: native.TerrainTileID{LatIndex: entry.TileID.LatIndex, LonIndex: entry.TileID.LonIndex}, Path: entry.Path}
	}
	value, err := native.DtedTileListToMmapStore(nativeEntries)
	return value, publicError(err)
}

// WriteDTEDTileListToMMapStore writes a converted DTED tile list to path.
func WriteDTEDTileListToMMapStore(entries []DTEDTileListEntry, path string) error {
	data, err := DTEDTileListToMMapStore(entries)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o666)
}

// DTEDTreeToMMapStore converts a DTED directory tree to copied store bytes.
func DTEDTreeToMMapStore(root string) ([]byte, error) {
	value, err := native.DtedTreeToMmapStore(root)
	return value, publicError(err)
}

// WriteDTEDTreeToMMapStore writes a converted DTED tree to path.
func WriteDTEDTreeToMMapStore(root, path string) error {
	data, err := DTEDTreeToMMapStore(root)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o666)
}

// MMapTerrainHeightResult contains one memory-mappable terrain batch result.
// Status preserves the per-point native status; OrthometricHeightM is valid
// only when HasOrthometricHeightM is true.
// MMapTerrainHeightResult contains one memory-mapped terrain height and status.
type MMapTerrainHeightResult struct {
	Status StatusCode
	// HasOrthometricHeightM reports whether OrthometricHeightM contains a valid result.
	HasOrthometricHeightM bool
	// OrthometricHeightM contains metres.
	OrthometricHeightM float64
	// Error preserves the complete per-point terrain lookup failure.
	Error TerrainLookupError
}

// TerrainStoreTileIndex describes one copied memory-mappable terrain tile.
type TerrainStoreTileIndex struct {
	LatIndex int32
	LonIndex int32
	// MinLongitudeDeg contains degrees.
	MinLongitudeDeg float64
	// MinLatitudeDeg contains degrees.
	MinLatitudeDeg float64
	// MaxLongitudeDeg contains degrees.
	MaxLongitudeDeg float64
	// MaxLatitudeDeg contains degrees.
	MaxLatitudeDeg float64
	LonCount       uint32
	LatCount       uint32
	DataOffset     uint64
	DataLen        uint64
	Checksum64     uint64
	VerticalDatum  VerticalDatum
}

// DigestProvenance identifies whether a terrain-store checksum was verified or
// supplied by the caller as an attestation.
// DigestProvenance records the digest and provenance of a terrain data source.
type DigestProvenance uint32

const (
	// DigestVerified means the native reader verified the store payload.
	DigestVerified DigestProvenance = DigestProvenance(native.DigestProvenanceVerifiedValue)
	// DigestAttested means the checksum was supplied by the caller and has not
	// yet been verified.
	DigestAttested DigestProvenance = DigestProvenance(native.DigestProvenanceAttestedValue)
)

// MMapTerrain owns a memory-mappable terrain-store C handle. Read calls may
// run concurrently; internally mutating terrain-cache calls and Close are
// serialized. Close clears the resource and is idempotent. The value must not
// be copied after first use.
// MMapTerrain owns a native memory-mapped terrain store.
type MMapTerrain struct {
	_      noCopy
	native *native.MmapTerrain
}

func mmapTerrain(value *native.MmapTerrain, err error) (*MMapTerrain, error) {
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errors.New("sidereon: native memory-mappable terrain constructor returned no handle")
	}
	return &MMapTerrain{native: value}, nil
}

// MMapTerrainFromBytes parses and copies a terrain-store byte span.
func MMapTerrainFromBytes(data []byte) (*MMapTerrain, error) {
	return mmapTerrain(native.MmapTerrainFromBytes(data))
}

// MMapTerrainFromPath opens a terrain-store file.
func MMapTerrainFromPath(path string) (*MMapTerrain, error) {
	return mmapTerrain(native.MmapTerrainFromPath(path))
}

// MMapTerrainFromPathAttested opens a terrain-store file with a caller-supplied
// full-store checksum claim.
// MMapTerrainFromPathAttested opens and verifies an attested memory-mapped terrain store.
func MMapTerrainFromPathAttested(path string, checksum64 uint64) (*MMapTerrain, error) {
	return mmapTerrain(native.MmapTerrainFromPathAttested(path, checksum64))
}

// MMapTerrainFromDTEDTileList builds a canonical memory-mappable terrain store
// from an explicit DTED tile list and opens it directly with DigestVerified
// provenance without re-hashing the tile payloads.
func MMapTerrainFromDTEDTileList(entries []DTEDTileListEntry) (*MMapTerrain, error) {
	if err := checkedEnvironmentAllocation(len(entries), unsafe.Sizeof(native.DtedTileListEntry{})); err != nil {
		return nil, err
	}
	nativeEntries := make([]native.DtedTileListEntry, len(entries))
	for i, entry := range entries {
		nativeEntries[i] = native.DtedTileListEntry{
			TileID: native.TerrainTileID{LatIndex: entry.TileID.LatIndex, LonIndex: entry.TileID.LonIndex},
			Path:   entry.Path,
		}
	}
	return mmapTerrain(native.MmapTerrainFromDtedTileList(nativeEntries))
}

// MMapTerrainFromDTEDTree builds a canonical memory-mappable terrain store from
// a DTED directory tree rooted at root and opens it directly with
// DigestVerified provenance without re-hashing the tile payloads.
func MMapTerrainFromDTEDTree(root string) (*MMapTerrain, error) {
	return mmapTerrain(native.MmapTerrainFromDtedTree(root))
}

// Close releases the memory-mappable terrain reader and is idempotent.
func (t *MMapTerrain) Close() error {
	if t == nil || t.native == nil {
		return nil
	}
	return publicError(t.native.Close())
}

// Checksum64 returns the full terrain-store checksum.
func (t *MMapTerrain) Checksum64() (uint64, error) {
	if t == nil || t.native == nil {
		return 0, ErrClosed
	}
	value, err := t.native.Checksum64()
	return value, publicError(err)
}

// DigestProvenance returns the checksum provenance carried by the reader.
func (t *MMapTerrain) DigestProvenance() (DigestProvenance, error) {
	if t == nil || t.native == nil {
		return 0, ErrClosed
	}
	value, err := t.native.DigestProvenance()
	return DigestProvenance(value), publicError(err)
}

// HeightM returns bilinear orthometric height in metres.
func (t *MMapTerrain) HeightM(longitudeDeg, latitudeDeg float64) (float64, error) {
	if t == nil || t.native == nil {
		return 0, ErrClosed
	}
	value, err := t.native.HeightM(longitudeDeg, latitudeDeg)
	return value, publicError(err)
}

// HeightMWithOptions returns orthometric height using interpolation options.
func (t *MMapTerrain) HeightMWithOptions(longitudeDeg, latitudeDeg float64, options DTEDLookupOptions) (float64, error) {
	if t == nil || t.native == nil {
		return 0, ErrClosed
	}
	value, err := t.native.HeightMWithOptions(longitudeDeg, latitudeDeg, native.DtedLookupOptions{Interpolation: nativeDTEDInterpolation(options.Interpolation)})
	return value, publicError(err)
}

// OrthometricHeightM returns a typed orthometric terrain height in metres.
func (t *MMapTerrain) OrthometricHeightM(longitudeDeg, latitudeDeg float64) (float64, error) {
	if t == nil || t.native == nil {
		return 0, ErrClosed
	}
	value, err := t.native.OrthometricHeightM(longitudeDeg, latitudeDeg)
	return value, publicError(err)
}

// OrthometricHeightMWithOptions returns typed orthometric height using options.
func (t *MMapTerrain) OrthometricHeightMWithOptions(longitudeDeg, latitudeDeg float64, options DTEDLookupOptions) (float64, error) {
	if t == nil || t.native == nil {
		return 0, ErrClosed
	}
	value, err := t.native.OrthometricHeightMWithOptions(longitudeDeg, latitudeDeg, native.DtedLookupOptions{Interpolation: nativeDTEDInterpolation(options.Interpolation)})
	return value, publicError(err)
}

// EllipsoidalHeightM returns EGM96 one-degree ellipsoidal height in metres.
func (t *MMapTerrain) EllipsoidalHeightM(longitudeDeg, latitudeDeg float64) (float64, error) {
	if t == nil || t.native == nil {
		return 0, ErrClosed
	}
	value, err := t.native.EllipsoidalHeightM(longitudeDeg, latitudeDeg)
	return value, publicError(err)
}

// EllipsoidalHeightMWithOptions returns one-degree ellipsoidal height using
// interpolation options.
// EllipsoidalHeightMWithOptions returns ellipsoidal height in metres using the selected DTED interpolation.
func (t *MMapTerrain) EllipsoidalHeightMWithOptions(longitudeDeg, latitudeDeg float64, options DTEDLookupOptions) (float64, error) {
	if t == nil || t.native == nil {
		return 0, ErrClosed
	}
	value, err := t.native.EllipsoidalHeightMWithOptions(longitudeDeg, latitudeDeg, native.DtedLookupOptions{Interpolation: nativeDTEDInterpolation(options.Interpolation)})
	return value, publicError(err)
}

// EllipsoidalHeightMWithModel returns ellipsoidal height using the selected
// terrain geoid model. The fifteen-minute model requires geoid to be non-nil.
// EllipsoidalHeightMWithModel returns ellipsoidal height in metres using the selected geoid model.
func (t *MMapTerrain) EllipsoidalHeightMWithModel(longitudeDeg, latitudeDeg float64, options DTEDLookupOptions, model TerrainGeoidModel, geoid *EGM96FifteenMinuteGeoid) (float64, error) {
	if t == nil || t.native == nil {
		return 0, ErrClosed
	}
	if !validDTEDInterpolation(options.Interpolation) {
		return 0, errors.New("sidereon: invalid DTED interpolation")
	}
	if !validTerrainGeoidModel(model) {
		return 0, errors.New("sidereon: invalid terrain geoid model")
	}
	if model == EGM96FifteenMinute && (geoid == nil || geoid.native == nil) {
		return 0, errors.New("sidereon: fifteen-minute terrain model requires a geoid")
	}
	if model == EGM96OneDegree && geoid != nil {
		return 0, errors.New("sidereon: one-degree terrain model does not accept a fifteen-minute geoid")
	}
	var nativeGeoid *native.EGM96FifteenMinuteGeoid
	if geoid != nil {
		nativeGeoid = geoid.native
	}
	value, err := t.native.EllipsoidalHeightMWithModel(longitudeDeg, latitudeDeg, native.DtedLookupOptions{Interpolation: nativeDTEDInterpolation(options.Interpolation)}, uint32(model), nativeGeoid)
	return value, publicError(err)
}

// HeightBatch returns typed orthometric heights in input order for degree coordinates.
func (t *MMapTerrain) HeightBatch(points []LonLatDeg, options DTEDLookupOptions) ([]MMapTerrainHeightResult, error) {
	return t.heightBatch(points, options, false)
}

// OrthometricHeightBatch returns typed orthometric heights in input order.
func (t *MMapTerrain) OrthometricHeightBatch(points []LonLatDeg, options DTEDLookupOptions) ([]MMapTerrainHeightResult, error) {
	return t.heightBatch(points, options, true)
}

func (t *MMapTerrain) heightBatch(points []LonLatDeg, options DTEDLookupOptions, typed bool) ([]MMapTerrainHeightResult, error) {
	if t == nil || t.native == nil {
		return nil, ErrClosed
	}
	if !validDTEDInterpolation(options.Interpolation) {
		return nil, errors.New("sidereon: invalid DTED interpolation")
	}
	if err := checkedEnvironmentAllocation(len(points), unsafe.Sizeof(native.LonLatDeg{})); err != nil {
		return nil, err
	}
	nativePoints := make([]native.LonLatDeg, len(points))
	for i, point := range points {
		nativePoints[i] = native.LonLatDeg{LongitudeDeg: point.LongitudeDeg, LatitudeDeg: point.LatitudeDeg}
	}
	var value []native.MmapTerrainHeightResult
	var err error
	if typed {
		value, err = t.native.OrthometricHeightBatch(nativePoints, native.DtedLookupOptions{Interpolation: nativeDTEDInterpolation(options.Interpolation)})
	} else {
		value, err = t.native.HeightBatch(nativePoints, native.DtedLookupOptions{Interpolation: nativeDTEDInterpolation(options.Interpolation)})
	}
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]MMapTerrainHeightResult, len(value))
	for i, item := range value {
		result[i] = MMapTerrainHeightResult{Status: StatusCode(item.Status), HasOrthometricHeightM: item.HasOrthometricHeightM, OrthometricHeightM: item.OrthometricHeightM, Error: item.Error}
	}
	return result, nil
}

// TileIndex returns detached terrain-store tile index rows in native order.
func (t *MMapTerrain) TileIndex() ([]TerrainStoreTileIndex, error) {
	if t == nil || t.native == nil {
		return nil, ErrClosed
	}
	value, err := t.native.TileIndex()
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]TerrainStoreTileIndex, len(value))
	for i, item := range value {
		result[i] = TerrainStoreTileIndex{
			LatIndex: item.LatIndex, LonIndex: item.LonIndex,
			MinLongitudeDeg: item.MinLongitudeDeg, MinLatitudeDeg: item.MinLatitudeDeg,
			MaxLongitudeDeg: item.MaxLongitudeDeg, MaxLatitudeDeg: item.MaxLatitudeDeg,
			LonCount: item.LonCount, LatCount: item.LatCount,
			DataOffset: item.DataOffset, DataLen: item.DataLen, Checksum64: item.Checksum64,
			VerticalDatum: VerticalDatum(item.VerticalDatum),
		}
	}
	return result, nil
}

// ToBytes serializes the complete terrain store into newly owned bytes.
func (t *MMapTerrain) ToBytes() ([]byte, error) {
	if t == nil || t.native == nil {
		return nil, ErrClosed
	}
	value, err := t.native.ToBytes()
	return value, publicError(err)
}

// Verify hashes and verifies the terrain payload, changing attested provenance
// to verified on success.
// Verify checks integrity metadata and checksums of the terrain store.
func (t *MMapTerrain) Verify() error {
	if t == nil || t.native == nil {
		return ErrClosed
	}
	return publicError(t.native.Verify())
}

// VerticalDatum returns the terrain store's vertical datum.
func (t *MMapTerrain) VerticalDatum() (VerticalDatum, error) {
	if t == nil || t.native == nil {
		return 0, ErrClosed
	}
	value, err := t.native.VerticalDatum()
	return VerticalDatum(value), publicError(err)
}

// VerticalDatum identifies a terrain-store vertical datum.
type VerticalDatum uint32

const (
	// EGM96MSLOrthometric is orthometric height above EGM96 mean sea level.
	EGM96MSLOrthometric VerticalDatum = VerticalDatum(native.VerticalDatumEGM96MSLOrthometricValue)
)

// TerrainGeoidModel selects the geoid tier used for terrain datum conversion.
type TerrainGeoidModel uint32

const (
	// EGM96OneDegree selects the embedded one-degree grid.
	EGM96OneDegree TerrainGeoidModel = TerrainGeoidModel(native.TerrainGeoidModelEGM96OneDegreeValue)
	// EGM96FifteenMinute selects a loaded fifteen-minute WW15MGH.DAC grid.
	EGM96FifteenMinute TerrainGeoidModel = TerrainGeoidModel(native.TerrainGeoidModelEGM96FifteenMinuteValue)
)

// TerrainDatumErrorKind identifies a terrain datum diagnostic.
type TerrainDatumErrorKind uint32

const (
	// TerrainDatumErrorNone indicates that the operation produced no error.
	TerrainDatumErrorNone TerrainDatumErrorKind = TerrainDatumErrorKind(native.TerrainDatumErrorNoneValue)
	// TerrainDatumErrorTerrain reports a terrain-source failure.
	TerrainDatumErrorTerrain TerrainDatumErrorKind = TerrainDatumErrorKind(native.TerrainDatumErrorTerrainValue)
	// TerrainDatumErrorGeoid reports a geoid-source failure.
	TerrainDatumErrorGeoid TerrainDatumErrorKind = TerrainDatumErrorKind(native.TerrainDatumErrorGeoidValue)
	// TerrainDatumErrorIO reports an I/O failure.
	TerrainDatumErrorIO TerrainDatumErrorKind = TerrainDatumErrorKind(native.TerrainDatumErrorIOValue)
	// TerrainDatumErrorMissingEGM96DAC reports missing EGM96 digital-arc data.
	TerrainDatumErrorMissingEGM96DAC TerrainDatumErrorKind = TerrainDatumErrorKind(native.TerrainDatumErrorMissingEGM96DACValue)
)

// TerrainStoreErrorKind identifies a terrain-store diagnostic.
type TerrainStoreErrorKind uint32

const (
	// TerrainStoreErrorNone indicates that the operation produced no error.
	TerrainStoreErrorNone TerrainStoreErrorKind = TerrainStoreErrorKind(native.TerrainStoreErrorNoneValue)
	// TerrainStoreErrorIO reports a terrain-store I/O failure.
	TerrainStoreErrorIO TerrainStoreErrorKind = TerrainStoreErrorKind(native.TerrainStoreErrorIOValue)
	// TerrainStoreErrorParse reports a terrain-store parse failure.
	TerrainStoreErrorParse TerrainStoreErrorKind = TerrainStoreErrorKind(native.TerrainStoreErrorParseValue)
	// TerrainStoreErrorUnsupportedVersion reports an unsupported terrain-store version.
	TerrainStoreErrorUnsupportedVersion TerrainStoreErrorKind = TerrainStoreErrorKind(native.TerrainStoreErrorUnsupportedVersionValue)
	// TerrainStoreErrorUnsupportedDatum reports an unsupported terrain datum.
	TerrainStoreErrorUnsupportedDatum TerrainStoreErrorKind = TerrainStoreErrorKind(native.TerrainStoreErrorUnsupportedDatumValue)
	// TerrainStoreErrorDuplicateTile reports a duplicate terrain tile.
	TerrainStoreErrorDuplicateTile TerrainStoreErrorKind = TerrainStoreErrorKind(native.TerrainStoreErrorDuplicateTileValue)
	// TerrainStoreErrorChecksum reports a checksum mismatch.
	TerrainStoreErrorChecksum TerrainStoreErrorKind = TerrainStoreErrorKind(native.TerrainStoreErrorChecksumValue)
	// TerrainStoreErrorTileIDMismatch reports a tile-identifier mismatch.
	TerrainStoreErrorTileIDMismatch TerrainStoreErrorKind = TerrainStoreErrorKind(native.TerrainStoreErrorTileIDMismatchValue)
	// TerrainStoreErrorAttestedChecksumMismatch reports a mismatch against the attested checksum.
	TerrainStoreErrorAttestedChecksumMismatch TerrainStoreErrorKind = TerrainStoreErrorKind(native.TerrainStoreErrorAttestedChecksumMismatchValue)
	// TerrainStoreErrorTileIDOutOfRange reports a tile id outside geographic bounds.
	TerrainStoreErrorTileIDOutOfRange TerrainStoreErrorKind = TerrainStoreErrorKind(native.TerrainStoreErrorTileIDOutOfRangeValue)
	// TerrainStoreErrorTileBoundsMismatch reports tile bounds inconsistent with its id.
	TerrainStoreErrorTileBoundsMismatch TerrainStoreErrorKind = TerrainStoreErrorKind(native.TerrainStoreErrorTileBoundsMismatchValue)
	// TerrainStoreErrorNonWgs84Tile reports a tile on a non-WGS84 datum.
	TerrainStoreErrorNonWgs84Tile TerrainStoreErrorKind = TerrainStoreErrorKind(native.TerrainStoreErrorNonWgs84TileValue)
	// TerrainStoreErrorTile reports an invalid DTED tile with typed tile detail.
	TerrainStoreErrorTile TerrainStoreErrorKind = TerrainStoreErrorKind(native.TerrainStoreErrorTileValue)
)

// GeoidErrorKind identifies a typed geoid parsing or construction failure.
type GeoidErrorKind uint32

const (
	// GeoidErrorNone means no error or special condition occurred.
	GeoidErrorNone GeoidErrorKind = GeoidErrorKind(native.GeoidErrorNoneValue)
	// GeoidErrorInvalidDimensions means the geoid grid dimensions are inconsistent with its node data.
	GeoidErrorInvalidDimensions GeoidErrorKind = GeoidErrorKind(native.GeoidErrorInvalidDimensionsValue)
	// GeoidErrorInvalidSpacing means the geoid grid has invalid latitude or longitude spacing.
	GeoidErrorInvalidSpacing GeoidErrorKind = GeoidErrorKind(native.GeoidErrorInvalidSpacingValue)
	// GeoidErrorNonFiniteValue means a geoid node contains a non-finite value.
	GeoidErrorNonFiniteValue GeoidErrorKind = GeoidErrorKind(native.GeoidErrorNonFiniteValueValue)
	// GeoidErrorParse means the geoid input could not be decoded.
	GeoidErrorParse GeoidErrorKind = GeoidErrorKind(native.GeoidErrorParseValue)
	// GeoidErrorUnknown preserves a native value not recognized by this version.
	GeoidErrorUnknown GeoidErrorKind = GeoidErrorKind(native.GeoidErrorUnknownValue)
)

// TerrainLookupErrorKind identifies a failed terrain lookup.
type TerrainLookupErrorKind uint32

const (
	// TerrainLookupErrorNone means no error or special condition occurred.
	TerrainLookupErrorNone TerrainLookupErrorKind = TerrainLookupErrorKind(native.TerrainLookupErrorNoneValue)
	// TerrainLookupErrorInvalidInput identifies invalid caller input.
	TerrainLookupErrorInvalidInput TerrainLookupErrorKind = TerrainLookupErrorKind(native.TerrainLookupErrorInvalidInputValue)
	// TerrainLookupErrorMissingTile means no terrain tile covers the requested coordinate.
	TerrainLookupErrorMissingTile TerrainLookupErrorKind = TerrainLookupErrorKind(native.TerrainLookupErrorMissingTileValue)
	// TerrainLookupErrorUnknownElevation means the selected terrain tile has no elevation for the coordinate.
	TerrainLookupErrorUnknownElevation TerrainLookupErrorKind = TerrainLookupErrorKind(native.TerrainLookupErrorUnknownElevationValue)
	// TerrainLookupErrorNonWgs84Tile means the tile uses a datum other than WGS 84.
	TerrainLookupErrorNonWgs84Tile TerrainLookupErrorKind = TerrainLookupErrorKind(native.TerrainLookupErrorNonWgs84TileValue)
	// TerrainLookupErrorParse means the terrain tile could not be decoded.
	TerrainLookupErrorParse TerrainLookupErrorKind = TerrainLookupErrorKind(native.TerrainLookupErrorParseValue)
	// TerrainLookupErrorTile means the terrain tile data is invalid.
	TerrainLookupErrorTile TerrainLookupErrorKind = TerrainLookupErrorKind(native.TerrainLookupErrorTileValue)
	// TerrainLookupErrorTileOrigin means the tile origin does not match its declared identifier.
	TerrainLookupErrorTileOrigin TerrainLookupErrorKind = TerrainLookupErrorKind(native.TerrainLookupErrorTileOriginValue)
	// TerrainLookupErrorOther preserves a native condition outside the named cases.
	TerrainLookupErrorOther TerrainLookupErrorKind = TerrainLookupErrorKind(native.TerrainLookupErrorOtherValue)
)

// TerrainDatumError is the typed terrain-datum detail captured from a failed terrain-datum operation.
type TerrainDatumError struct {
	Kind TerrainDatumErrorKind
	// Path is retained for source compatibility and populated from C's text accessor.
	Path string
	// Message is retained for source compatibility and populated from C's text accessor.
	Message string
	// Remediation is the native remediation text when this error supplies one.
	Remediation string
	// Terrain contains the nested typed terrain lookup failure.
	Terrain TerrainLookupError
	// Geoid contains the nested typed geoid failure.
	Geoid GeoidError
}

// TerrainLookupError is the typed nested result of a terrain lookup failure.
type TerrainLookupError = native.TerrainLookupError

// GeoidError is the typed nested result of a geoid failure.
type GeoidError = native.GeoidError

// HorizontalDatum is the complete typed horizontal datum value carried by C.
type HorizontalDatum = native.HorizontalDatum

// DtedTileError is the complete typed DTED tile diagnostic carried by C.
type DtedTileError = native.DtedTileError

// TerrainStoreError is the typed terrain-store detail captured from a failed terrain-store operation.
type TerrainStoreError struct {
	Kind TerrainStoreErrorKind
	// Path is retained for source compatibility and populated from C's text accessor.
	Path string
	// Message is retained for source compatibility and populated from C's text accessor.
	Message string
	// Reason is the native terrain-store parsing reason when supplied.
	Reason string
	// Version is the tile format version.
	Version uint16
	// Tag is the tile record tag.
	Tag                uint8
	LatIndex           int32
	LonIndex           int32
	ExpectedChecksum   uint64
	FoundChecksum      uint64
	ExpectedTileID     TerrainTileID
	FoundTileID        TerrainTileID
	Field              string
	HasHorizontalDatum bool
	HorizontalDatum    HorizontalDatum
	HasTileError       bool
	TileError          DtedTileError
}

// TerrainStoreChecksum64 returns the native FNV-1a checksum of data.
func TerrainStoreChecksum64(data []byte) (uint64, error) {
	value, err := native.TerrainStoreChecksum64(data)
	return value, publicError(err)
}

// VerticalDatumLabel returns the native vertical-datum label.
func VerticalDatumLabel(datum VerticalDatum) (string, error) {
	if !validVerticalDatum(datum) {
		return "", errors.New("sidereon: invalid vertical datum")
	}
	value, err := native.VerticalDatumLabel(uint32(datum))
	return string(value), publicError(err)
}

// TerrainGeoidModelLabel returns the native terrain geoid-model label.
func TerrainGeoidModelLabel(model TerrainGeoidModel) (string, error) {
	if !validTerrainGeoidModel(model) {
		return "", errors.New("sidereon: invalid terrain geoid model")
	}
	value, err := native.TerrainGeoidModelLabel(uint32(model))
	return string(value), publicError(err)
}

// AtmosphereInput contains the complete NRLMSISE-00 input (Picone et al.,
// 2002; Hedin, 1987), including explicit presence flags for local solar time
// and 3-hour Ap magnetic history.
//
// Domain limits: DayOfYear in 1..=366, AltitudeKm in [0, 1000] km,
// LatitudeDeg in [-90, 90] degrees, and F107, F107A, Ap, and every element of
// ApArray (when HasApArray is true) finite and nonnegative.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type AtmosphereInput struct {
	// Year is the calendar year.
	Year int
	// DayOfYear is the day of year in 1..=366 (values outside return out_of_domain with field "doy").
	DayOfYear int
	// Second is the UTC seconds into the day.
	Second float64
	// AltitudeKm is the geodetic altitude in kilometres, valid in [0, 1000].
	AltitudeKm float64
	// LatitudeDeg is the geodetic latitude in degrees, valid in [-90, 90]
	// (values outside return out_of_domain with field "g_lat").
	LatitudeDeg float64
	// LongitudeDeg is the geodetic longitude in degrees.
	LongitudeDeg float64
	// HasLST reports whether LST is supplied verbatim instead of derived from Second and LongitudeDeg.
	HasLST bool
	// LST is the local apparent solar time in hours;
	// HasLST states it when it is zero.
	LST float64
	// F107 is the daily F10.7 solar flux (finite and nonnegative).
	F107 float64
	// F107A is the 81-day average F10.7 solar flux (finite and nonnegative).
	F107A float64
	// Ap is the daily geomagnetic Ap index (finite and nonnegative), used when HasApArray is false.
	Ap float64
	// HasApArray reports whether ApArray carries a 7-element 3-hour Ap history
	// (evaluating gtd7d in Ap-history mode with switch 9 set to -1).
	HasApArray bool
	// ApArray contains the seven 3-hour geomagnetic Ap history values (finite
	// and nonnegative);
	// HasApArray states it when it is zero.
	ApArray [7]float64
}

// AtmosphereOutput is the NRLMSISE-00 density and temperature result.
type AtmosphereOutput struct {
	DensityKgM3  float64
	TemperatureK float64
}

func atmosphereInputToNative(value AtmosphereInput) native.AtmosphereInput {
	value = atmosphereInputDefaults.complete(value)
	return native.AtmosphereInput{Year: value.Year, DayOfYear: value.DayOfYear, Second: value.Second, AltitudeKm: value.AltitudeKm, LatitudeDeg: value.LatitudeDeg, LongitudeDeg: value.LongitudeDeg, HasLST: value.HasLST, LST: value.LST, F107: value.F107, F107A: value.F107A, Ap: value.Ap, HasApArray: value.HasApArray, ApArray: value.ApArray}
}

// DefaultAtmosphereInput returns an input with zeros for the epoch and the
// location. F107, F107A and Ap are NaN: the density depends on them by factors, so
// NRLMSISE00 refuses an input that leaves them out. DefaultSpaceWeather gives the
// values for a quiet Sun. Set DayOfYear in 1..=366 too.
func DefaultAtmosphereInput() AtmosphereInput {
	value := native.AtmosphereInputDefault()
	return AtmosphereInput{Year: value.Year, DayOfYear: value.DayOfYear, Second: value.Second, AltitudeKm: value.AltitudeKm, LatitudeDeg: value.LatitudeDeg, LongitudeDeg: value.LongitudeDeg, HasLST: value.HasLST, LST: value.LST, F107: value.F107, F107A: value.F107A, Ap: value.Ap, HasApArray: value.HasApArray, ApArray: value.ApArray}
}

// NRLMSISE00 evaluates the NRLMSISE-00 neutral-atmosphere model (Picone et al.,
// 2002; Hedin, 1987) via the engine's gtd7d in metric units. When HasLST is
// false, local solar time is derived from Second and LongitudeDeg; when
// HasApArray is true, switch 9 is set to -1 so ApArray drives 3-hour
// Ap-history forcing instead of daily scalar Ap.
//
// Domain limits: DayOfYear in 1..=366, AltitudeKm in [0, 1000] km,
// LatitudeDeg in [-90, 90] degrees, and F107, F107A, Ap, and ApArray entries
// (when HasApArray is true) finite and nonnegative. F107, F107A and Ap have to be
// stated; an input with all three zero states none and is refused. Violations, non-finite
// inputs, and evaluations with a result that is not finite return
// StatusInvalidArgument with EngineErrorFamilyAtmosphere (kind
// "out_of_domain" or "non_finite_input"). The "missing_ap_array" error
// kind also belongs to EngineErrorFamilyAtmosphere in the engine schema, but
// cannot be triggered through NRLMSISE00 because HasApArray always pairs
// Ap-history mode selection with ApArray.
//
// Every finite result of the model is returned, a negative density included.
func NRLMSISE00(input AtmosphereInput) (AtmosphereOutput, error) {
	value, err := native.AtmosphereNRLMSISE00(atmosphereInputToNative(input))
	return AtmosphereOutput{DensityKgM3: value.DensityKgM3, TemperatureK: value.TemperatureK}, publicError(err)
}

// Met is surface meteorology for troposphere calculations, the weather at the
// receiver whatever its height.
//
// Three zeros state no weather: the values of DefaultMet, of the standard
// atmosphere at sea level, apply. The receiver solves differ: without stated
// weather they take the standard atmosphere at the height of the receiver. A
// humidity of 0 beside a pressure and a temperature is dry air.
type Met struct {
	PressureHPa      float64
	TemperatureK     float64
	RelativeHumidity float64
}

// MappingFactors contains dry and wet troposphere mapping factors.
type MappingFactors struct {
	Dry float64
	Wet float64
}

// TropoMappingErrorKind identifies a checked troposphere mapping failure.
type TropoMappingErrorKind uint32

const (
	// TropoMappingErrorNone indicates that the operation produced no error.
	TropoMappingErrorNone TropoMappingErrorKind = TropoMappingErrorKind(native.TropoMappingErrorNoneValue)
	// TropoMappingErrorLowElevation reports that elevation is too low for mapping.
	TropoMappingErrorLowElevation TropoMappingErrorKind = TropoMappingErrorKind(native.TropoMappingErrorLowElevationValue)
	// TropoMappingErrorInvalidInput reports invalid tropospheric-mapping input.
	TropoMappingErrorInvalidInput TropoMappingErrorKind = TropoMappingErrorKind(native.TropoMappingErrorInvalidInputValue)
)

// TropoMappingError contains typed low-elevation diagnostic fields.
type TropoMappingError struct {
	Kind TropoMappingErrorKind
	// ElevationRad contains radians.
	ElevationRad float64
	// MinElevationRad contains radians.
	MinElevationRad float64
}

// ZenithDelay contains hydrostatic and wet zenith delays in metres.
type ZenithDelay struct {
	// DryM contains metres.
	DryM float64
	// WetM contains metres.
	WetM float64
}

// DefaultMet returns the standard atmosphere at sea level: 1013.25 hPa, 288.15 K
// and a relative humidity of 0.5.
func DefaultMet() (Met, error) {
	value, err := native.DefaultMet()
	return Met{PressureHPa: value.PressureHPa, TemperatureK: value.TemperatureK, RelativeHumidity: value.RelativeHumidity}, publicError(err)
}

// TropoMappingFactors returns native Niell dry and wet mapping factors.
func TropoMappingFactors(elevationRad float64, receiver Geodetic, scale TimeScale, jdWhole, jdFraction float64) (MappingFactors, error) {
	if !validTropoTimeScale(scale) {
		return MappingFactors{}, errors.New("sidereon: invalid troposphere time scale")
	}
	value, err := native.TropoMappingFactors(elevationRad, native.Geodetic{LatitudeRad: receiver.LatitudeRad, LongitudeRad: receiver.LongitudeRad, HeightM: receiver.HeightM}, uint32(scale), jdWhole, jdFraction)
	return MappingFactors{Dry: value.Dry, Wet: value.Wet}, publicError(err)
}

// TropoMappingFactorsChecked returns mapping factors and low-elevation detail.
func TropoMappingFactorsChecked(elevationRad float64, receiver Geodetic, scale TimeScale, jdWhole, jdFraction float64) (MappingFactors, TropoMappingError, error) {
	if !validTropoTimeScale(scale) {
		return MappingFactors{}, TropoMappingError{Kind: TropoMappingErrorInvalidInput}, errors.New("sidereon: invalid troposphere time scale")
	}
	value, detail, err := native.TropoMappingFactorsChecked(elevationRad, native.Geodetic{LatitudeRad: receiver.LatitudeRad, LongitudeRad: receiver.LongitudeRad, HeightM: receiver.HeightM}, uint32(scale), jdWhole, jdFraction)
	return MappingFactors{Dry: value.Dry, Wet: value.Wet}, TropoMappingError{Kind: TropoMappingErrorKind(detail.Kind), ElevationRad: detail.ElevationRad, MinElevationRad: detail.MinElevationRad}, publicError(err)
}

// TropoZenithDelay returns native Saastamoinen zenith delays.
func TropoZenithDelay(receiver Geodetic, met Met) (ZenithDelay, error) {
	met = metDefaults.complete(met)
	value, err := native.TropoZenithDelay(native.Geodetic{LatitudeRad: receiver.LatitudeRad, LongitudeRad: receiver.LongitudeRad, HeightM: receiver.HeightM}, native.Met{PressureHPa: met.PressureHPa, TemperatureK: met.TemperatureK, RelativeHumidity: met.RelativeHumidity})
	return ZenithDelay{DryM: value.DryM, WetM: value.WetM}, publicError(err)
}

// TropoSlantDelay returns total native slant delay in metres.
func TropoSlantDelay(elevationRad float64, receiver Geodetic, met Met, scale TimeScale, jdWhole, jdFraction float64) (float64, error) {
	met = metDefaults.complete(met)
	if !validTropoTimeScale(scale) {
		return 0, errors.New("sidereon: invalid troposphere time scale")
	}
	value, err := native.TropoSlantDelay(elevationRad, native.Geodetic{LatitudeRad: receiver.LatitudeRad, LongitudeRad: receiver.LongitudeRad, HeightM: receiver.HeightM}, native.Met{PressureHPa: met.PressureHPa, TemperatureK: met.TemperatureK, RelativeHumidity: met.RelativeHumidity}, uint32(scale), jdWhole, jdFraction)
	return value, publicError(err)
}

// LinkBudget contains link-budget inputs and received carrier-to-noise ratio in dB-Hz.
type LinkBudget struct {
	// EIRPdBW contains dBW.
	EIRPdBW float64
	// FSPLdB contains dB.
	FSPLdB        float64
	ReceiverGTdBK float64
	// OtherLossesdB contains dB.
	OtherLossesdB float64
	// RequiredCN0dBHz contains hertz.
	RequiredCN0dBHz float64
}

// RFFSPL computes free-space path loss in dB.
func RFFSPL(distanceKm, frequencyMHz float64) (float64, error) {
	value, err := native.RFFSPL(distanceKm, frequencyMHz)
	return value, publicError(err)
}

// RFEIRP computes effective isotropic radiated power in dBW.
func RFEIRP(txPowerdBm, txAntennaGaindBi float64) (float64, error) {
	value, err := native.RFEIRP(txPowerdBm, txAntennaGaindBi)
	return value, publicError(err)
}

// RFCN0 computes received carrier-to-noise density in dB-Hz.
func RFCN0(eirpdBW, fspldB, receiverGTdBK, otherLossesdB float64) (float64, error) {
	value, err := native.RFCN0(eirpdBW, fspldB, receiverGTdBK, otherLossesdB)
	return value, publicError(err)
}

// RFLinkMargin computes received minus required C/N0 in dB.
func RFLinkMargin(budget LinkBudget) (float64, error) {
	value, err := native.RFLinkMargin(native.LinkBudget{EIRPdBW: budget.EIRPdBW, FSPLdB: budget.FSPLdB, ReceiverGTdBK: budget.ReceiverGTdBK, OtherLossesdB: budget.OtherLossesdB, RequiredCN0dBHz: budget.RequiredCN0dBHz})
	return value, publicError(err)
}

// RFWavelength returns wavelength in metres for frequencyHz.
func RFWavelength(frequencyHz float64) (float64, error) {
	value, err := native.RFWavelength(frequencyHz)
	return value, publicError(err)
}

// RFDishGain computes parabolic-dish gain in dBi.
func RFDishGain(diameterM, frequencyHz, efficiency float64) (float64, error) {
	value, err := native.RFDishGain(diameterM, frequencyHz, efficiency)
	return value, publicError(err)
}
