//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import "unsafe"

// catalogText copies the texts of a catalog call for C. An optional text that is
// empty is NULL.
type catalogText struct {
	alloc cRtkAlloc
	err   error
}

func (t *catalogText) stated(value, label string) *C.char {
	if t.err != nil {
		return nil
	}
	var out *C.char
	out, t.err = t.alloc.cstring(value, label)
	return out
}

func (t *catalogText) optional(value, label string) *C.char {
	if value == "" {
		return nil
	}
	return t.stated(value, label)
}

// document runs a call that writes a text of C, after the texts have been copied.
func (t *catalogText) document(label string, call nativeBytesCall) (out []byte, err error) {
	defer t.alloc.close()
	if t.err != nil {
		return nil, t.err
	}
	err = withCThreadError(func() error {
		out, err = copyNativeBytesLocked(label, call)
		return err
	})
	return out, err
}

// ProductCatalogJSON copies the whole product catalog.
func ProductCatalogJSON() ([]byte, error) {
	var text catalogText
	return text.document("product catalog", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_data_catalog_json(out, n, w, r)
	})
}

// CenterCatalogJSON copies the catalog entry of one center.
func CenterCatalogJSON(center string) ([]byte, error) {
	var text catalogText
	code := text.stated(center, "analysis center")
	return text.document("center catalog", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_data_center_catalog_json(code, out, n, w, r)
	})
}

// OpenMirror refuses a pair of center and product that has no open mirror.
func OpenMirror(center, productType string) error {
	var text catalogText
	defer text.alloc.close()
	code, product := text.stated(center, "analysis center"), text.stated(productType, "product type")
	if text.err != nil {
		return text.err
	}
	return statusCall(func() C.enum_SidereonStatus { return C.sidereon_data_open_mirror(code, product) })
}

// UltraIssueCandidatesJSON copies the issues at or before a time.
func UltraIssueCandidatesJSON(center string, at CatalogTime) ([]byte, error) {
	year, err := checkedCatalogYear(at.Year)
	if err != nil {
		return nil, err
	}
	var text catalogText
	code := text.stated(center, "analysis center")
	return text.document("ultra-rapid issues", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_data_ultra_issue_candidates_json(code, year, C.uint8_t(at.Month), C.uint8_t(at.Day), C.uint8_t(at.Hour), C.uint8_t(at.Minute), C.uint8_t(at.Second), out, n, w, r)
	})
}

// LatestUltraSP3JSON copies the latest ultra-rapid orbit at or before a time. Nil
// available issues take the newest one of the schedule.
func LatestUltraSP3JSON(center string, at CatalogTime, sample string, available []UltraIssue) ([]byte, error) {
	year, err := checkedCatalogYear(at.Year)
	if err != nil {
		return nil, err
	}
	var text catalogText
	defer text.alloc.close()
	var first *C.SidereonUltraIssue
	if available != nil {
		// One row more than the list has, so that an empty list has an address.
		rows, err := allocRows[C.SidereonUltraIssue](&text.alloc, len(available)+1, "available issues")
		if err != nil {
			return nil, err
		}
		for i, issue := range available {
			rows[i].year, rows[i].month, rows[i].day = C.int32_t(issue.Year), C.uint8_t(issue.Month), C.uint8_t(issue.Day)
			if err := copyFixedCString(unsafe.Pointer(&rows[i].issue[0]), len(rows[i].issue), issue.Issue); err != nil {
				return nil, err
			}
		}
		first = &rows[0]
	}
	inner := catalogText{}
	code, interval := inner.stated(center, "analysis center"), inner.optional(sample, "product sample")
	return inner.document("latest ultra-rapid orbit", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_data_latest_ultra_sp3_json(code, year, C.uint8_t(at.Month), C.uint8_t(at.Day), C.uint8_t(at.Hour), C.uint8_t(at.Minute), C.uint8_t(at.Second), interval, first, C.size_t(len(available)), out, n, w, r)
	})
}

// UltraSP3LocationsJSON copies the places where one issue may be stored.
func UltraSP3LocationsJSON(center string, date CatalogDate, issue string) ([]byte, error) {
	year, err := checkedCatalogYear(date.Year)
	if err != nil {
		return nil, err
	}
	var text catalogText
	code, clock := text.stated(center, "analysis center"), text.stated(issue, "product issue")
	return text.document("ultra-rapid locations", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_data_ultra_sp3_locations_json(code, year, C.uint8_t(date.Month), C.uint8_t(date.Day), clock, out, n, w, r)
	})
}

// GIMDateCandidatesJSON copies the dates of ionosphere maps to try for a date.
func GIMDateCandidatesJSON(center string, date CatalogDate, lookback uint32) ([]byte, error) {
	year, err := checkedCatalogYear(date.Year)
	if err != nil {
		return nil, err
	}
	var text catalogText
	code := text.stated(center, "analysis center")
	return text.document("ionosphere map dates", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_data_gim_date_candidates_json(code, year, C.uint8_t(date.Month), C.uint8_t(date.Day), C.uint32_t(lookback), out, n, w, r)
	})
}

// PredictedDayOffset returns the days between the day a predicted map is made for
// and the date in its file name.
func PredictedDayOffset(center string) (int64, error) {
	var text catalogText
	defer text.alloc.close()
	code := text.stated(center, "analysis center")
	if text.err != nil {
		return 0, text.err
	}
	var days C.int64_t
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_data_predicted_day_offset(code, &days) })
	return int64(days), err
}

// ParseArchiveListingJSON copies the objects of an archive listing.
func ParseArchiveListingJSON(body []byte) ([]byte, error) {
	var text catalogText
	listing := text.stated(string(body), "listing body")
	return text.document("archive listing", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_data_parse_archive_listing_json(listing, out, n, w, r)
	})
}

// ResolveFirstPublished returns the place of the first product that a listing has.
func ResolveFirstPublished(identities []ProductIdentity, body []byte) (int, bool, error) {
	var text catalogText
	defer text.alloc.close()
	listing := text.stated(string(body), "listing body")
	if text.err != nil {
		return 0, false, text.err
	}
	rows, err := allocRows[C.SidereonProductIdentity](&text.alloc, len(identities), "product identities")
	if err != nil {
		return 0, false, err
	}
	for i, identity := range identities {
		if rows[i], err = cProductIdentity(identity); err != nil {
			return 0, false, err
		}
	}
	var found C.bool
	var index C.size_t
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_data_resolve_first_published(firstRow(rows), C.size_t(len(rows)), listing, &found, &index)
	})
	if err != nil || !bool(found) {
		return 0, false, err
	}
	place, err := sizeTToInt(index, "published product index")
	return place, err == nil, err
}

// PublishedIssueAgeMinutes returns the whole minutes from an issue to a time.
func PublishedIssueAgeMinutes(date CatalogDate, issue string, now CatalogTime) (int64, error) {
	year, err := checkedCatalogYear(date.Year)
	if err != nil {
		return 0, err
	}
	nowYear, err := checkedCatalogYear(now.Year)
	if err != nil {
		return 0, err
	}
	var text catalogText
	defer text.alloc.close()
	clock := text.stated(issue, "product issue")
	if text.err != nil {
		return 0, text.err
	}
	var minutes C.int64_t
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_data_published_issue_age_minutes(year, C.uint8_t(date.Month), C.uint8_t(date.Day), clock, nowYear, C.uint8_t(now.Month), C.uint8_t(now.Day), C.uint8_t(now.Hour), C.uint8_t(now.Minute), C.uint8_t(now.Second), &minutes)
	})
	return int64(minutes), err
}

// SpaceWeatherJSON copies the names and address of a space weather file.
func SpaceWeatherJSON(product uint32) ([]byte, error) {
	var text catalogText
	return text.document("space weather product", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_data_space_weather_json(C.uint32_t(product), out, n, w, r)
	})
}

// StationObservationsJSON copies the name and address of the observations of a
// station.
func StationObservationsJSON(station string, date CatalogDate, sample string) ([]byte, error) {
	year, err := checkedCatalogYear(date.Year)
	if err != nil {
		return nil, err
	}
	var text catalogText
	name, interval := text.stated(station, "station"), text.optional(sample, "product sample")
	return text.document("station observations", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_data_station_observations_json(name, year, C.uint8_t(date.Month), C.uint8_t(date.Day), interval, out, n, w, r)
	})
}

// TerrainTileIndex returns the tile that a point is on.
func TerrainTileIndex(latitudeDeg, longitudeDeg float64) (int32, int32, error) {
	var lat, lon C.int32_t
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_data_terrain_tile_index(C.double(latitudeDeg), C.double(longitudeDeg), &lat, &lon)
	})
	return int32(lat), int32(lon), err
}

// ParseTerrainTileID reads a tile identifier.
func ParseTerrainTileID(id string) (int32, int32, error) {
	var text catalogText
	defer text.alloc.close()
	name := text.stated(id, "terrain tile identifier")
	if text.err != nil {
		return 0, 0, text.err
	}
	var lat, lon C.int32_t
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_data_parse_terrain_tile_id(name, &lat, &lon) })
	return int32(lat), int32(lon), err
}

// TerrainTileJSON copies the names and address of a terrain tile.
func TerrainTileJSON(latitude, longitude int32) ([]byte, error) {
	var text catalogText
	return text.document("terrain tile", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_data_terrain_tile_json(C.int32_t(latitude), C.int32_t(longitude), out, n, w, r)
	})
}

// dtedTileBytes is the length of every DTED tile that HGTToDTED gives. Asking C
// for it would convert the tile twice.
const dtedTileBytes = 25981042

// HGTToDTED converts an SRTM tile to a DTED tile.
func HGTToDTED(latitude, longitude int32, hgt []byte) ([]byte, error) {
	buffer := make([]byte, dtedTileBytes)
	var written, required C.size_t
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_data_hgt_to_dted(C.int32_t(latitude), C.int32_t(longitude), (*C.uint8_t)(unsafe.Pointer(unsafe.SliceData(hgt))), C.size_t(len(hgt)), (*C.uint8_t)(unsafe.Pointer(&buffer[0])), C.size_t(len(buffer)), &written, &required)
	})
	if err != nil {
		return nil, err
	}
	count, err := validateTwoPassCounts("DTED tile", len(buffer), len(buffer), uint64(written), uint64(required))
	if err != nil {
		return nil, err
	}
	return buffer[:count], nil
}

// ExactCacheIdentitySHA256 returns the digest that a commit record has of an
// identity.
func ExactCacheIdentitySHA256(value ProductIdentity) ([]byte, error) {
	identity, err := cProductIdentity(value)
	if err != nil {
		return nil, err
	}
	var text catalogText
	return text.document("product identity digest", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_exact_cache_identity_sha256(&identity, out, n, w, r)
	})
}

func bytePointer(value []byte) (*C.uint8_t, C.size_t) {
	return (*C.uint8_t)(unsafe.Pointer(unsafe.SliceData(value))), C.size_t(len(value))
}

// ExactCacheBuildCommitRecord returns the record that ties bytes to an identity.
func ExactCacheBuildCommitRecord(value ProductIdentity, source uint32, entryID string, product, archive, provenance []byte) ([]byte, error) {
	identity, err := cProductIdentity(value)
	if err != nil {
		return nil, err
	}
	var text catalogText
	entry := text.stated(entryID, "cache entry identifier")
	return text.document("cache commit record", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		productBytes, productLength := bytePointer(product)
		archiveBytes, archiveLength := bytePointer(archive)
		provenanceBytes, provenanceLength := bytePointer(provenance)
		return C.sidereon_exact_cache_build_commit_record(&identity, C.uint32_t(source), entry, productBytes, productLength, archiveBytes, archiveLength, provenanceBytes, provenanceLength, out, n, w, r)
	})
}

// ExactCacheVerifyCommitRecord checks a record against an identity and the bytes.
func ExactCacheVerifyCommitRecord(value ProductIdentity, source uint32, record, product, archive, provenance []byte) (ExactCacheCommit, error) {
	identity, err := cProductIdentity(value)
	if err != nil {
		return ExactCacheCommit{}, err
	}
	var commit C.SidereonExactCacheCommit
	err = statusCall(func() C.enum_SidereonStatus {
		recordBytes, recordLength := bytePointer(record)
		productBytes, productLength := bytePointer(product)
		archiveBytes, archiveLength := bytePointer(archive)
		provenanceBytes, provenanceLength := bytePointer(provenance)
		return C.sidereon_exact_cache_verify_commit_record(&identity, C.uint32_t(source), recordBytes, recordLength, productBytes, productLength, archiveBytes, archiveLength, provenanceBytes, provenanceLength, &commit)
	})
	if err != nil {
		return ExactCacheCommit{}, err
	}
	return ExactCacheCommit{
		EntryID: fixedCString(&commit.entry_id[0]), DistributionSource: uint32(commit.distribution_source), IdentitySHA256: fixedCString(&commit.identity_sha256[0]),
		ProductSHA256: fixedCString(&commit.product_sha256[0]), ProductByteLength: uint64(commit.product_byte_length),
		ArchiveSHA256: fixedCString(&commit.archive_sha256[0]), ArchiveByteLength: uint64(commit.archive_byte_length),
		ProvenanceSHA256: fixedCString(&commit.provenance_sha256[0]), ProvenanceByteLength: uint64(commit.provenance_byte_length),
	}, nil
}
