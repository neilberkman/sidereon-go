package sidereon

import (
	"encoding/json"
	"fmt"
	"time"

	"sidereon.dev/go/v4/internal/native"
)

// CatalogListing is the whole product catalog.
type CatalogListing struct {
	// Centers has one entry per analysis center.
	Centers []CenterCatalogEntry
	// ProductTypes has the naming of each product family.
	ProductTypes []ProductTypeConvention
	// NoOpenMirrors has the products that OpenMirror refuses.
	NoOpenMirrors []NoOpenMirrorProduct
}

// CenterCatalogEntry is what the catalog knows of one analysis center.
type CenterCatalogEntry struct {
	// Center is the code that the functions of the catalog take, as igs_ult.
	Center string
	// Code is the code of the center in long file names.
	Code string
	// Publisher is the organization that publishes the products.
	Publisher ProductPublisher
	// SolutionClass is the class of the products of the center.
	SolutionClass SolutionClass
	// SolutionToken is the token of the class in a long file name, or empty.
	SolutionToken string
	// HasPredictionHorizonDays says that the center publishes predictions.
	HasPredictionHorizonDays bool
	// PredictionHorizonDays is how many days ahead the products are.
	PredictionHorizonDays uint8
	// Protocol, Host and RootURL say where the archive is.
	Protocol, Host, RootURL string
	// Issues has the issue times as HHMM; it is empty for daily products.
	Issues []string
	// Products has the products of the center.
	Products []CenterProductConvention
}

// CenterProductConvention is one product of an analysis center.
type CenterProductConvention struct {
	// Family is the product family.
	Family ProductFamily
	// SolutionClass is the class of this product.
	SolutionClass SolutionClass
	// Token is the token of the center and campaign in a long file name.
	Token string
	// Layout names how the archive orders its folders, as gps_week.
	Layout string
	// Span and DefaultSample are the tokens of the time covered and of the usual
	// sampling interval, as 02D and 15M.
	Span, DefaultSample string
	// Compression is that of the archive file.
	Compression ArchiveCompression
}

// ProductTypeConvention is the naming of one product family.
type ProductTypeConvention struct {
	// Family is the product family.
	Family ProductFamily
	// ContentCode and Extension are parts of a long file name, as ORB and SP3.
	ContentCode, Extension string
	// FilenameKind is sampled, or nav for a name without a sampling interval.
	FilenameKind string
}

// NoOpenMirrorProduct is a product that no archive gives without an account.
type NoOpenMirrorProduct struct {
	// Center and ProductType are the codes that OpenMirror takes.
	Center, ProductType string
}

// UltraSP3Product is an ultra-rapid orbit file.
type UltraSP3Product struct {
	// Center is the code of the analysis center.
	Center string
	// Issue is the day and time of the issue.
	Issue UltraIssue
	// Sample is the token of the sampling interval, as 15M.
	Sample string
	// Filename is the official file name, and URL the address of the archive file.
	Filename, URL string
}

// UltraSP3Location is one place where an issue of an ultra-rapid orbit may be.
type UltraSP3Location struct {
	// Pattern names the form of the file name.
	Pattern string
	// Span and Sample are the tokens of the time covered and of the sampling interval.
	Span, Sample string
	// Filename is the official file name, and URL the address of the archive file.
	Filename, URL string
	// Compression is that of the archive file.
	Compression ArchiveCompression
}

// PublishedObject is one file of an archive listing.
type PublishedObject struct {
	// Path is the path as the listing has it.
	Path string
	// ObservedAt is the time as the archive writes it; nil means that it gives none.
	ObservedAt *string
}

// ArchiveSource says where an archive is and how it packs its files.
type ArchiveSource struct {
	// Protocol, Host and RootURL say where the archive is.
	Protocol, Host, RootURL string
	// Compression is that of the archive files.
	Compression ArchiveCompression
}

// SpaceWeatherProduct selects a file of space weather records.
type SpaceWeatherProduct uint32

const (
	// SpaceWeatherAll has all records since 1957.
	SpaceWeatherAll SpaceWeatherProduct = 0
	// SpaceWeatherLast5Years has the records of the last five years.
	SpaceWeatherLast5Years SpaceWeatherProduct = 1
)

// SpaceWeatherLocation is the address of a file of space weather records.
type SpaceWeatherLocation struct {
	// Code is the code of the product.
	Code string
	// Filename is the official file name, and URL the address.
	Filename, URL string
	// CacheRelativePath is the path below a cache root, with forward slashes.
	CacheRelativePath string
	// Source is the archive.
	Source ArchiveSource
}

// StationObservationFile is the file of the daily observations of a station.
type StationObservationFile struct {
	// Station is the long name of nine characters, as WTZR00DEU.
	Station string
	// Date is the UTC day.
	Date time.Time
	// Sample is the token of the sampling interval, as 30S.
	Sample string
	// Filename is the official file name, and URL the address of the archive file.
	Filename, URL string
	// Protocol is that of the archive.
	Protocol string
}

// TerrainTileIndex names a terrain tile of one degree by the whole degrees of its
// south-west corner.
type TerrainTileIndex struct {
	// LatitudeDeg and LongitudeDeg are the degrees north and east.
	LatitudeDeg, LongitudeDeg int32
}

// TerrainTile has the names and the address of a terrain tile of one degree.
type TerrainTile struct {
	// ID is the name of the SRTM tile, as N46E007.
	ID string
	// Band is the folder of the archive for the latitude.
	Band string
	// URL is the address of the SRTM tile.
	URL string
	// DTEDFilename and DTEDBlockDir are the name and the folder of the DTED tile.
	DTEDFilename, DTEDBlockDir string
	// DTEDCacheRelativePath is the path below a cache root, with forward slashes.
	DTEDCacheRelativePath string
	// Source is the archive of the SRTM tile.
	Source ArchiveSource
}

func compressionFromCode(value string) (ArchiveCompression, error) {
	for _, compression := range []ArchiveCompression{ArchiveCompressionNone, ArchiveCompressionGZIP, ArchiveCompressionUnixCompress} {
		if value == compression.String() {
			return compression, nil
		}
	}
	return 0, fmt.Errorf("sidereon: unknown C archive compression %q", value)
}

type archiveSourceJSON struct {
	Protocol    string `json:"protocol"`
	Host        string `json:"host"`
	Compression string `json:"compression"`
	RootURL     string `json:"root_url"`
}

func (value archiveSourceJSON) public() (ArchiveSource, error) {
	compression, err := compressionFromCode(value.Compression)
	return ArchiveSource{Protocol: value.Protocol, Host: value.Host, RootURL: value.RootURL, Compression: compression}, err
}

type centerCatalogJSON struct {
	Center                string   `json:"center"`
	Code                  string   `json:"code"`
	Publisher             string   `json:"publisher"`
	SolutionClass         string   `json:"solution_class"`
	SolutionToken         *string  `json:"solution_token"`
	PredictionHorizonDays *uint8   `json:"prediction_horizon_days"`
	Protocol              string   `json:"protocol"`
	Host                  string   `json:"host"`
	RootURL               string   `json:"root_url"`
	Issues                []string `json:"issues"`
	Products              []struct {
		ProductType   string `json:"product_type"`
		SolutionClass string `json:"solution_class"`
		Token         string `json:"token"`
		Layout        string `json:"layout"`
		Span          string `json:"span"`
		DefaultSample string `json:"default_sample"`
		Compression   string `json:"compression"`
	} `json:"products"`
}

func (value centerCatalogJSON) public() (CenterCatalogEntry, error) {
	entry := CenterCatalogEntry{Center: value.Center, Code: value.Code, Protocol: value.Protocol, Host: value.Host, RootURL: value.RootURL, Issues: value.Issues}
	var err error
	if entry.Publisher, err = publisherFromCode(value.Publisher); err != nil {
		return CenterCatalogEntry{}, err
	}
	if entry.SolutionClass, err = solutionFromCode(value.SolutionClass); err != nil {
		return CenterCatalogEntry{}, err
	}
	if value.SolutionToken != nil {
		entry.SolutionToken = *value.SolutionToken
	}
	if value.PredictionHorizonDays != nil {
		entry.HasPredictionHorizonDays, entry.PredictionHorizonDays = true, *value.PredictionHorizonDays
	}
	entry.Products = make([]CenterProductConvention, len(value.Products))
	for i, product := range value.Products {
		row := CenterProductConvention{Token: product.Token, Layout: product.Layout, Span: product.Span, DefaultSample: product.DefaultSample}
		if row.Family, err = familyFromCode(product.ProductType); err != nil {
			return CenterCatalogEntry{}, err
		}
		if row.SolutionClass, err = solutionFromCode(product.SolutionClass); err != nil {
			return CenterCatalogEntry{}, err
		}
		if row.Compression, err = compressionFromCode(product.Compression); err != nil {
			return CenterCatalogEntry{}, err
		}
		entry.Products[i] = row
	}
	return entry, nil
}

// catalogDocument decodes a document of the catalog.
func catalogDocument[T any](what string, data []byte, err error) (T, error) {
	var value T
	if err != nil {
		return value, publicError(err)
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return value, fmt.Errorf("sidereon: C %s JSON: %w", what, err)
	}
	return value, nil
}

func catalogDate(value time.Time) native.CatalogDate {
	year, month, day := value.UTC().Date()
	return native.CatalogDate{Year: year, Month: uint8(month), Day: uint8(day)}
}

// catalogTime drops the fraction of the second, which decides nothing: every
// issue is at a whole minute.
func catalogTime(value time.Time) native.CatalogTime {
	value = value.UTC()
	year, month, day := value.Date()
	return native.CatalogTime{Year: year, Month: uint8(month), Day: uint8(day), Hour: uint8(value.Hour()), Minute: uint8(value.Minute()), Second: uint8(value.Second())}
}

// ProductCatalog returns the whole product catalog.
func ProductCatalog() (CatalogListing, error) {
	data, err := native.ProductCatalogJSON()
	value, err := catalogDocument[struct {
		Centers      []centerCatalogJSON `json:"centers"`
		ProductTypes []struct {
			ProductType  string `json:"product_type"`
			ContentCode  string `json:"content_code"`
			Extension    string `json:"extension"`
			FilenameKind string `json:"filename_kind"`
		} `json:"product_types"`
		NoOpenMirrors []struct {
			Center      string `json:"center"`
			ProductType string `json:"product_type"`
		} `json:"no_open_mirrors"`
	}]("product catalog", data, err)
	if err != nil {
		return CatalogListing{}, err
	}
	var listing CatalogListing
	for _, center := range value.Centers {
		entry, err := center.public()
		if err != nil {
			return CatalogListing{}, err
		}
		listing.Centers = append(listing.Centers, entry)
	}
	for _, kind := range value.ProductTypes {
		family, err := familyFromCode(kind.ProductType)
		if err != nil {
			return CatalogListing{}, err
		}
		listing.ProductTypes = append(listing.ProductTypes, ProductTypeConvention{Family: family, ContentCode: kind.ContentCode, Extension: kind.Extension, FilenameKind: kind.FilenameKind})
	}
	for _, pair := range value.NoOpenMirrors {
		listing.NoOpenMirrors = append(listing.NoOpenMirrors, NoOpenMirrorProduct(pair))
	}
	return listing, nil
}

// CenterCatalog returns the entry of one analysis center.
func CenterCatalog(center string) (CenterCatalogEntry, error) {
	data, err := native.CenterCatalogJSON(center)
	value, err := catalogDocument[centerCatalogJSON]("center catalog", data, err)
	if err != nil {
		return CenterCatalogEntry{}, err
	}
	return value.public()
}

// OpenMirror refuses a product that no archive gives without an account, one of
// CatalogListing.NoOpenMirrors, with the reason. It accepts every other pair,
// also a center that is not in the catalog.
func OpenMirror(center, productType string) error {
	return publicError(native.OpenMirror(center, productType))
}

type ultraIssueJSON struct {
	Date  string `json:"date"`
	Issue string `json:"issue"`
}

func (value ultraIssueJSON) public() (UltraIssue, error) {
	date, err := parseCatalogDate(value.Date)
	return UltraIssue{Date: date, Issue: value.Issue}, err
}

// UltraIssueCandidates returns the issues of a center at or before a time, newest
// first.
func UltraIssueCandidates(center string, at time.Time) ([]UltraIssue, error) {
	data, err := native.UltraIssueCandidatesJSON(center, catalogTime(at))
	values, err := catalogDocument[[]ultraIssueJSON]("ultra-rapid issue", data, err)
	if err != nil {
		return nil, err
	}
	issues := make([]UltraIssue, len(values))
	for i, value := range values {
		if issues[i], err = value.public(); err != nil {
			return nil, err
		}
	}
	return issues, nil
}

// LatestUltraSP3 returns the latest ultra-rapid orbit of a center at or before a
// time. An empty sample takes the default of the catalog. available has the issues
// that an archive has: nil takes the newest one of the schedule, and an empty list
// is refused.
func LatestUltraSP3(center string, at time.Time, sample string, available []UltraIssue) (UltraSP3Product, error) {
	var issues []native.UltraIssue
	if available != nil {
		issues = make([]native.UltraIssue, len(available))
		for i, issue := range available {
			date := catalogDate(issue.Date)
			if int(int32(date.Year)) != date.Year {
				return UltraSP3Product{}, refusedArgument("the year of an available issue does not fit in an int32")
			}
			issues[i] = native.UltraIssue{Year: int32(date.Year), Month: date.Month, Day: date.Day, Issue: issue.Issue}
		}
	}
	data, err := native.LatestUltraSP3JSON(center, catalogTime(at), sample, issues)
	value, err := catalogDocument[struct {
		ultraIssueJSON
		Center   string `json:"center"`
		Sample   string `json:"sample"`
		Filename string `json:"filename"`
		URL      string `json:"url"`
	}]("ultra-rapid orbit", data, err)
	if err != nil {
		return UltraSP3Product{}, err
	}
	issue, err := value.public()
	if err != nil {
		return UltraSP3Product{}, err
	}
	return UltraSP3Product{Center: value.Center, Issue: issue, Sample: value.Sample, Filename: value.Filename, URL: value.URL}, nil
}

// UltraSP3Locations returns the places where one issue of an ultra-rapid orbit may
// be stored, in the order to try them.
func UltraSP3Locations(center string, issue UltraIssue) ([]UltraSP3Location, error) {
	data, err := native.UltraSP3LocationsJSON(center, catalogDate(issue.Date), issue.Issue)
	values, err := catalogDocument[[]struct {
		Pattern     string `json:"pattern"`
		Span        string `json:"span"`
		Sample      string `json:"sample"`
		Filename    string `json:"filename"`
		URL         string `json:"url"`
		Compression string `json:"compression"`
	}]("ultra-rapid location", data, err)
	if err != nil {
		return nil, err
	}
	locations := make([]UltraSP3Location, len(values))
	for i, value := range values {
		compression, err := compressionFromCode(value.Compression)
		if err != nil {
			return nil, err
		}
		locations[i] = UltraSP3Location{Pattern: value.Pattern, Span: value.Span, Sample: value.Sample, Filename: value.Filename, URL: value.URL, Compression: compression}
	}
	return locations, nil
}

// GIMDateCandidates returns the dates of ionosphere maps to try for a date, newest
// first: the date itself, moved by PredictedDayOffset, and lookback days before it.
func GIMDateCandidates(center string, date time.Time, lookback uint32) ([]time.Time, error) {
	data, err := native.GIMDateCandidatesJSON(center, catalogDate(date), lookback)
	values, err := catalogDocument[[]string]("ionosphere map date", data, err)
	if err != nil {
		return nil, err
	}
	dates := make([]time.Time, len(values))
	for i, value := range values {
		if dates[i], err = parseCatalogDate(value); err != nil {
			return nil, err
		}
	}
	return dates, nil
}

// PredictedDayOffset returns the days between the day a predicted map of the center
// is made for and the date in its file name: 1 for the two-day prediction, 0 for
// every other center.
func PredictedDayOffset(center string) (int64, error) {
	days, err := native.PredictedDayOffset(center)
	return days, publicError(err)
}

// ParseArchiveListing returns the files of an archive listing. A body of no known
// listing format is refused.
func ParseArchiveListing(body []byte) ([]PublishedObject, error) {
	data, err := native.ParseArchiveListingJSON(body)
	values, err := catalogDocument[[]struct {
		Path       string  `json:"path"`
		ObservedAt *string `json:"observed_at"`
	}]("archive listing", data, err)
	if err != nil {
		return nil, err
	}
	objects := make([]PublishedObject, len(values))
	for i, value := range values {
		objects[i] = PublishedObject(value)
	}
	return objects, nil
}

// ResolveFirstPublished returns the place of the first of several products, in
// their order, that an archive listing has, and whether it has one. An empty list
// of products is refused.
func ResolveFirstPublished(products []ProductIdentity, body []byte) (int, bool, error) {
	identities := make([]native.ProductIdentity, len(products))
	for i, product := range products {
		identity, err := nativeProductIdentity(product)
		if err != nil {
			return 0, false, err
		}
		identities[i] = identity
	}
	index, found, err := native.ResolveFirstPublished(identities, body)
	return index, found, publicError(err)
}

// PublishedIssueAgeMinutes returns the whole minutes from the nominal time of an
// issue, as PublishedProduct has it, to a time. An issue in the future has a
// negative age.
func PublishedIssueAgeMinutes(date time.Time, issue string, now time.Time) (int64, error) {
	minutes, err := native.PublishedIssueAgeMinutes(catalogDate(date), issue, catalogTime(now))
	return minutes, publicError(err)
}

// SpaceWeatherLocationFor returns the file name and address of a space weather
// file.
func SpaceWeatherLocationFor(product SpaceWeatherProduct) (SpaceWeatherLocation, error) {
	data, err := native.SpaceWeatherJSON(uint32(product))
	value, err := catalogDocument[struct {
		Code         string            `json:"code"`
		Filename     string            `json:"filename"`
		URL          string            `json:"url"`
		CacheRelpath string            `json:"cache_relpath"`
		Source       archiveSourceJSON `json:"source"`
	}]("space weather", data, err)
	if err != nil {
		return SpaceWeatherLocation{}, err
	}
	source, err := value.Source.public()
	if err != nil {
		return SpaceWeatherLocation{}, err
	}
	return SpaceWeatherLocation{Code: value.Code, Filename: value.Filename, URL: value.URL, CacheRelativePath: value.CacheRelpath, Source: source}, nil
}

// StationObservationsFor returns the file name and address of the daily
// observations of a station. station is the long name of nine characters, as
// WTZR00DEU; an empty sample takes the engine's default.
func StationObservationsFor(station string, date time.Time, sample string) (StationObservationFile, error) {
	data, err := native.StationObservationsJSON(station, catalogDate(date), sample)
	value, err := catalogDocument[struct {
		Station  string `json:"station"`
		Date     string `json:"date"`
		Sample   string `json:"sample"`
		Filename string `json:"filename"`
		URL      string `json:"url"`
		Protocol string `json:"protocol"`
	}]("station observations", data, err)
	if err != nil {
		return StationObservationFile{}, err
	}
	day, err := parseCatalogDate(value.Date)
	if err != nil {
		return StationObservationFile{}, err
	}
	return StationObservationFile{Station: value.Station, Date: day, Sample: value.Sample, Filename: value.Filename, URL: value.URL, Protocol: value.Protocol}, nil
}

// TerrainTileAt returns the terrain tile that a point is on, from its latitude and
// longitude in degrees.
func TerrainTileAt(latitudeDeg, longitudeDeg float64) (TerrainTileIndex, error) {
	latitude, longitude, err := native.TerrainTileIndex(latitudeDeg, longitudeDeg)
	return TerrainTileIndex{LatitudeDeg: latitude, LongitudeDeg: longitude}, publicError(err)
}

// ParseTerrainTileID returns the tile of an identifier as N46E007.
func ParseTerrainTileID(id string) (TerrainTileIndex, error) {
	latitude, longitude, err := native.ParseTerrainTileID(id)
	return TerrainTileIndex{LatitudeDeg: latitude, LongitudeDeg: longitude}, publicError(err)
}

// Tile returns the names and the address of the tile.
func (index TerrainTileIndex) Tile() (TerrainTile, error) {
	data, err := native.TerrainTileJSON(index.LatitudeDeg, index.LongitudeDeg)
	value, err := catalogDocument[struct {
		ID           string            `json:"tile_id"`
		Band         string            `json:"band"`
		URL          string            `json:"url"`
		DTEDFilename string            `json:"dted_filename"`
		DTEDBlockDir string            `json:"dted_block_dir"`
		DTEDCache    string            `json:"dted_cache_relpath"`
		Source       archiveSourceJSON `json:"source"`
	}]("terrain tile", data, err)
	if err != nil {
		return TerrainTile{}, err
	}
	source, err := value.Source.public()
	if err != nil {
		return TerrainTile{}, err
	}
	return TerrainTile{ID: value.ID, Band: value.Band, URL: value.URL, DTEDFilename: value.DTEDFilename, DTEDBlockDir: value.DTEDBlockDir, DTEDCacheRelativePath: value.DTEDCache, Source: source}, nil
}

// HGTToDTED converts the uncompressed bytes of the SRTM tile (HGT, one arc second,
// 3601 by 3601 heights) to a DTED tile. Missing heights stay missing.
func (index TerrainTileIndex) HGTToDTED(hgt []byte) ([]byte, error) {
	tile, err := native.HGTToDTED(index.LatitudeDeg, index.LongitudeDeg, hgt)
	return tile, publicError(err)
}

// ExactCacheCommit is what a checked commit record holds.
type ExactCacheCommit struct {
	// EntryID is the identifier of the entry, 32 lower-case hexadecimal digits.
	EntryID string
	// Source is the distributor of the entry.
	Source DistributionSource
	// IdentitySHA256 is the digest of the product identity, as
	// ProductIdentity.SHA256 returns it.
	IdentitySHA256 string
	// ProductSHA256, ArchiveSHA256 and ProvenanceSHA256 are the digests of the
	// three files in hexadecimal digits.
	ProductSHA256, ArchiveSHA256, ProvenanceSHA256 string
	// ProductByteLength, ArchiveByteLength and ProvenanceByteLength are their lengths.
	ProductByteLength, ArchiveByteLength, ProvenanceByteLength uint64
}

// ExactCacheContents has the bytes of a cache entry: the product, the archive file
// that it came in, and the record of its origin.
type ExactCacheContents struct {
	Product, Archive, Provenance []byte
}

// SHA256 returns the digest of the identity that a commit record has, as 64
// hexadecimal digits.
func (identity ProductIdentity) SHA256() (string, error) {
	value, err := nativeProductIdentity(identity)
	if err != nil {
		return "", err
	}
	digest, err := native.ExactCacheIdentitySHA256(value)
	return string(digest), publicError(err)
}

// BuildExactCacheCommitRecord returns the record that ties the bytes of a cache
// entry to its product identity, for a program that stores the entry itself;
// ExactProductCache writes it by its own. entryID has 32 lower-case hexadecimal
// digits and must be new for every entry.
func BuildExactCacheCommitRecord(identity ProductIdentity, source DistributionSource, entryID string, contents ExactCacheContents) ([]byte, error) {
	value, err := nativeProductIdentity(identity)
	if err != nil {
		return nil, err
	}
	record, err := native.ExactCacheBuildCommitRecord(value, uint32(source), entryID, contents.Product, contents.Archive, contents.Provenance)
	return record, publicError(err)
}

// VerifyExactCacheCommitRecord checks that a commit record and the bytes of an
// entry belong to a product identity and a distributor, and returns what the
// record holds. A record that does not match is refused.
func VerifyExactCacheCommitRecord(identity ProductIdentity, source DistributionSource, record []byte, contents ExactCacheContents) (ExactCacheCommit, error) {
	value, err := nativeProductIdentity(identity)
	if err != nil {
		return ExactCacheCommit{}, err
	}
	commit, err := native.ExactCacheVerifyCommitRecord(value, uint32(source), record, contents.Product, contents.Archive, contents.Provenance)
	if err != nil {
		return ExactCacheCommit{}, publicError(err)
	}
	return ExactCacheCommit{
		EntryID: commit.EntryID, Source: DistributionSource(commit.DistributionSource), IdentitySHA256: commit.IdentitySHA256,
		ProductSHA256: commit.ProductSHA256, ArchiveSHA256: commit.ArchiveSHA256, ProvenanceSHA256: commit.ProvenanceSHA256,
		ProductByteLength: commit.ProductByteLength, ArchiveByteLength: commit.ArchiveByteLength, ProvenanceByteLength: commit.ProvenanceByteLength,
	}, nil
}
