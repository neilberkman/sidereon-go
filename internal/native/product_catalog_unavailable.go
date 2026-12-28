//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func ProductCatalogJSON() ([]byte, error) {
	return nil, unavailable()
}

func CenterCatalogJSON(string) ([]byte, error) {
	return nil, unavailable()
}

func OpenMirror(string, string) error {
	return unavailable()
}

func UltraIssueCandidatesJSON(string, CatalogTime) ([]byte, error) {
	return nil, unavailable()
}

func LatestUltraSP3JSON(string, CatalogTime, string, []UltraIssue) ([]byte, error) {
	return nil, unavailable()
}

func UltraSP3LocationsJSON(string, CatalogDate, string) ([]byte, error) {
	return nil, unavailable()
}

func GIMDateCandidatesJSON(string, CatalogDate, uint32) ([]byte, error) {
	return nil, unavailable()
}

func PredictedDayOffset(string) (int64, error) {
	return 0, unavailable()
}

func ParseArchiveListingJSON([]byte) ([]byte, error) {
	return nil, unavailable()
}

func ResolveFirstPublished([]ProductIdentity, []byte) (int, bool, error) {
	return 0, false, unavailable()
}

func PublishedIssueAgeMinutes(CatalogDate, string, CatalogTime) (int64, error) {
	return 0, unavailable()
}

func SpaceWeatherJSON(uint32) ([]byte, error) {
	return nil, unavailable()
}

func StationObservationsJSON(string, CatalogDate, string) ([]byte, error) {
	return nil, unavailable()
}

func TerrainTileIndex(float64, float64) (int32, int32, error) {
	return 0, 0, unavailable()
}

func ParseTerrainTileID(string) (int32, int32, error) {
	return 0, 0, unavailable()
}

func TerrainTileJSON(int32, int32) ([]byte, error) {
	return nil, unavailable()
}

func HGTToDTED(int32, int32, []byte) ([]byte, error) {
	return nil, unavailable()
}

func ExactCacheIdentitySHA256(ProductIdentity) ([]byte, error) {
	return nil, unavailable()
}

func ExactCacheBuildCommitRecord(ProductIdentity, uint32, string, []byte, []byte, []byte) ([]byte, error) {
	return nil, unavailable()
}

func ExactCacheVerifyCommitRecord(ProductIdentity, uint32, []byte, []byte, []byte, []byte) (ExactCacheCommit, error) {
	return ExactCacheCommit{}, unavailable()
}
