//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

const (
	AlmanacHealthyValue          uint32 = 0
	AlmanacPartiallyHealthyValue uint32 = 1
	AlmanacUnhealthyValue        uint32 = 2
)

func AtmosphereLocalSolarTime(float64, float64) (float64, error) {
	return 0, unavailable()
}

func AtmosphereOptionsDefault() (AtmosphereOptions, error) {
	return AtmosphereOptions{}, unavailable()
}

func AtmosphereNRLMSISE00Detailed(AtmosphereInput, *AtmosphereOptions) (AtmosphereComposition, error) {
	return AtmosphereComposition{}, unavailable()
}

func GeodesicEllipsoidPropertiesOf(*GeodesicEllipsoid) (GeodesicEllipsoidProperties, error) {
	return GeodesicEllipsoidProperties{}, unavailable()
}

func NewGRS80GeodesicEllipsoid() (*GeodesicEllipsoid, error) {
	return nil, unavailable()
}

func (*Geofence) EdgeCount() (int, error) {
	return 0, unavailable()
}

func (*Geofence) Vertices() ([]Geodetic, error) {
	return nil, unavailable()
}

func (*Geofence) PlanarFastPathApplies(Geodetic) (bool, error) {
	return false, unavailable()
}

func (*Geofence) DistancePlanarFast(Geodetic) (float64, bool, uint32, error) {
	return 0, false, 0, unavailable()
}

func (*Geofence) Crossings([]Geodetic) ([]GeofenceCrossingEvent, uint32, error) {
	return nil, 0, unavailable()
}

func CoarseOrthometricHeight(float64, float64, float64) (float64, error) {
	return 0, unavailable()
}

func CoarseEllipsoidalHeight(float64, float64, float64) (float64, error) {
	return 0, unavailable()
}

func (*GeoidGrid) Info() (GeoidGridInfo, error) {
	return GeoidGridInfo{}, unavailable()
}

func (*GeoidGrid) Sample(int, int) (float64, bool, error) {
	return 0, false, unavailable()
}

func (GNSSAlmanacRecord) DecodedHealth() (AlmanacHealth, error) {
	return AlmanacHealth{}, unavailable()
}

func (GNSSAlmanacRecord) TOAInstant() (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}

func BroadcastIonosphereDelayM(Geodetic, float64, float64, NativeClockEpoch, float64, BroadcastIonosphereModel) (float64, error) {
	return 0, unavailable()
}

func GalileoEffectiveIonisationLevel(float64, float64, float64, float64) (float64, error) {
	return 0, unavailable()
}

func SiderealPeriodicityStrengthWithSampleInterval([]float64, []float64, float64) ([]SiderealPeriodicityStrengthValue, error) {
	return nil, unavailable()
}

func SignalWeightedPSDHz([]NativeSignalComponent, float64) (float64, error) {
	return 0, unavailable()
}

func SignalWeightedCodeRateHz([]NativeSignalComponent) (float64, error) {
	return 0, unavailable()
}

func SignalWeightedAutocorrelation([]NativeSignalComponent, float64, float64) (float64, error) {
	return 0, unavailable()
}

func SignalReplicaWithLimit(int64, NativeReplicaOptions, uint64) ([]int8, error) {
	return nil, unavailable()
}
