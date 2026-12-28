//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"encoding/binary"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestProductCatalogListsEveryCenter(t *testing.T) {
	listing := orbitalResult[CatalogListing](t)(ProductCatalog())
	if len(listing.Centers) == 0 || len(listing.ProductTypes) != 4 || len(listing.NoOpenMirrors) == 0 {
		t.Fatalf("%d centers, %d product types, %d without a mirror", len(listing.Centers), len(listing.ProductTypes), len(listing.NoOpenMirrors))
	}
	day := time.Date(2026, 7, 12, 0, 0, 0, 0, time.UTC)
	for _, center := range listing.Centers {
		if one := orbitalResult[CenterCatalogEntry](t)(CenterCatalog(center.Center)); !reflect.DeepEqual(one, center) {
			t.Errorf("%s = %+v, want %+v", center.Center, one, center)
		}
		if center.Host == "" || len(center.Products) == 0 {
			t.Errorf("center = %+v", center)
		}
		for _, product := range center.Products {
			if class := orbitalResult[SolutionClass](t)(ProductSolutionClass(center.Center, product.Family)); class != product.SolutionClass {
				t.Errorf("%s %s has the class %s, want %s", center.Center, product.Family, product.SolutionClass, class)
			}
		}
	}
	center := orbitalResult[CenterCatalogEntry](t)(CenterCatalog("igs_ult"))
	if center.Publisher != ProductPublisherIGS || center.SolutionClass != SolutionClassUltraRapid || !slices.Contains(center.Issues, "0600") {
		t.Errorf("igs_ult = %+v", center)
	}
	if sample := orbitalResult[string](t)(DefaultSampleForDate("igs_ult", ProductFamilySP3, day)); center.Products[0].DefaultSample != sample {
		t.Errorf("sample = %q, want %q", center.Products[0].DefaultSample, sample)
	}
	for _, pair := range listing.NoOpenMirrors {
		requireStatusCode(t, pair.Center, OpenMirror(pair.Center, pair.ProductType), StatusInvalidArgument)
	}
	if err := OpenMirror("esa", "sp3"); err != nil {
		t.Error(err)
	}
	if _, err := CenterCatalog("nobody"); err == nil || !strings.Contains(err.Error(), "nobody") {
		t.Errorf("an unknown center: %v", err)
	}
}

func TestIssuesAndPlacesToTry(t *testing.T) {
	at := time.Date(2026, 7, 12, 13, 5, 0, 999, time.UTC)
	day := time.Date(2026, 7, 12, 0, 0, 0, 0, time.UTC)
	issues := orbitalResult[[]UltraIssue](t)(UltraIssueCandidates("igs_ult", at))
	if len(issues) < 2 || issues[0] != (UltraIssue{day, "1200"}) || issues[1] != (UltraIssue{day, "0600"}) {
		t.Fatalf("issues = %+v", issues)
	}
	if newest := orbitalResult[UltraSP3Product](t)(LatestUltraSP3("igs_ult", at, "", nil)); newest.Issue != issues[0] || newest.Center != "igs_ult" {
		t.Errorf("latest = %+v", newest)
	}
	served := orbitalResult[UltraSP3Product](t)(LatestUltraSP3("igs_ult", at, "", []UltraIssue{{day.AddDate(0, 0, -1), "1800"}, {day, "0600"}}))
	if served.Issue != issues[1] || !strings.HasSuffix(served.URL, served.Filename+".gz") {
		t.Errorf("latest of an archive = %+v", served)
	}
	_, err := LatestUltraSP3("igs_ult", at, "", []UltraIssue{})
	requireInvalidArgumentNaming(t, "no available issue", err, "available_issues")
	_, err = LatestUltraSP3("igs_ult", at, "", []UltraIssue{{day.AddDate(0, 0, -11), "0600"}})
	requireStatusCode(t, "old issues only", err, StatusInvalidArgument)
	places := orbitalResult[[]UltraSP3Location](t)(UltraSP3Locations("igs_ult", issues[1]))
	if len(places) == 0 || places[0].URL != served.URL || places[0].Compression != ArchiveCompressionGZIP {
		t.Errorf("places = %+v", places)
	}
	march := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	for center, offset := range map[string]int64{"cod_prd1": 0, "cod_prd2": 1} {
		if days := orbitalResult[int64](t)(PredictedDayOffset(center)); days != offset {
			t.Errorf("%s has the offset %d", center, days)
		}
		want := []time.Time{march.AddDate(0, 0, int(offset)), march.AddDate(0, 0, int(offset)-1), march.AddDate(0, 0, int(offset)-2)}
		if dates := orbitalResult[[]time.Time](t)(GIMDateCandidates(center, march, 2)); !slices.Equal(dates, want) {
			t.Errorf("dates of %s = %v, want %v", center, dates, want)
		}
	}
}

func esaIdentities(t *testing.T, issues ...string) (identities []ProductIdentity) {
	t.Helper()
	for _, issue := range issues {
		identities = append(identities, orbitalResult[ProductIdentity](t)(ProductIdentityFor("esa_ult", ProductFamilySP3, time.Date(2026, 7, 12, 0, 0, 0, 0, time.UTC), "", issue)))
	}
	return identities
}

func TestArchiveListings(t *testing.T) {
	products := esaIdentities(t, "1200", "0600", "0000")
	var listing []byte
	for _, product := range []ProductIdentity{products[2], products[1]} {
		listing = append(listing, "-rw-r--r--   1 ftp      ftp        812345 Jul 12 06:51 "+product.OfficialFilename+".gz\n"...)
	}
	objects := orbitalResult[[]PublishedObject](t)(ParseArchiveListing(listing))
	if len(objects) != 2 || !strings.HasSuffix(objects[1].Path, products[1].OfficialFilename+".gz") || objects[1].ObservedAt == nil {
		t.Errorf("objects = %+v", objects)
	}
	if _, err := ParseArchiveListing([]byte("<html>moved</html>")); err == nil {
		t.Error("a page that is no listing is accepted")
	}
	if index, found, err := ResolveFirstPublished(products, listing); index != 1 || !found || err != nil {
		t.Errorf("first published = %d, %v, %v", index, found, err)
	}
	if index, found, err := ResolveFirstPublished(products[:1], listing); index != 0 || found || err != nil {
		t.Errorf("product that is not there = %d, %v, %v", index, found, err)
	}
	_, _, err := ResolveFirstPublished(nil, listing)
	requireInvalidArgumentNaming(t, "no products", err, "identities must not be empty")
	day := time.Date(2026, 7, 12, 0, 0, 0, 0, time.UTC)
	for hour, want := range map[int]int64{8: 150, 5: -30} {
		if age := orbitalResult[int64](t)(PublishedIssueAgeMinutes(day, "0600", day.Add(time.Duration(hour)*time.Hour+30*time.Minute+59*time.Second))); age != want {
			t.Errorf("age at %d h = %d, want %d", hour, age, want)
		}
	}
	if _, err := PublishedIssueAgeMinutes(day, "6", day); err == nil {
		t.Error("an issue that is not HHMM is accepted")
	}
}

func TestStationTerrainAndSpaceWeatherNames(t *testing.T) {
	day := time.Date(2020, 6, 25, 0, 0, 0, 0, time.UTC)
	usual := orbitalResult[StationObservationFile](t)(StationObservationsFor("WTZR00DEU", day, ""))
	if usual.Filename != "WTZR00DEU_R_20201770000_01D_30S_MO.crx" || usual.Protocol != "https" || usual.Date != day || !strings.Contains(usual.URL, usual.Filename) {
		t.Errorf("observations = %+v", usual)
	}
	if stated := orbitalResult[StationObservationFile](t)(StationObservationsFor("WTZR00DEU", day, "30S")); stated != usual {
		t.Errorf("observations with a stated interval = %+v", stated)
	}
	if _, err := StationObservationsFor("WTZR", day, ""); err == nil {
		t.Error("a short station name is accepted")
	}
	all := orbitalResult[SpaceWeatherLocation](t)(SpaceWeatherLocationFor(SpaceWeatherAll))
	recent := orbitalResult[SpaceWeatherLocation](t)(SpaceWeatherLocationFor(SpaceWeatherLast5Years))
	if all.Filename == recent.Filename || !strings.HasSuffix(all.URL, all.Filename) || !strings.HasSuffix(all.CacheRelativePath, all.Filename) || all.Source.Host == "" {
		t.Errorf("space weather = %+v, %+v", all, recent)
	}
	if _, err := SpaceWeatherLocationFor(2); err == nil {
		t.Error("an unknown space weather product is accepted")
	}
	index := orbitalResult[TerrainTileIndex](t)(TerrainTileAt(-0.5, 7.25))
	tile := orbitalResult[TerrainTile](t)(index.Tile())
	if index != (TerrainTileIndex{-1, 7}) || tile.ID != "S01E007" || !strings.Contains(tile.URL, tile.ID) || !strings.HasSuffix(tile.DTEDCacheRelativePath, tile.DTEDFilename) || tile.Source.Compression != ArchiveCompressionGZIP {
		t.Errorf("tile %+v = %+v", index, tile)
	}
	if parsed := orbitalResult[TerrainTileIndex](t)(ParseTerrainTileID(tile.ID)); parsed != index {
		t.Errorf("tile of %s = %+v", tile.ID, parsed)
	}
	if _, err := ParseTerrainTileID("S1E7"); err == nil {
		t.Error("a short tile identifier is accepted")
	}
	if _, err := TerrainTileAt(91, 7); err == nil {
		t.Error("a latitude of 91 degrees is accepted")
	}
	if _, err := (TerrainTileIndex{90, 7}).Tile(); err == nil {
		t.Error("a tile north of the pole is accepted")
	}
}

func TestHeightTileBecomesDTED(t *testing.T) {
	hgt := make([]byte, 3601*3601*2)
	binary.BigEndian.PutUint16(hgt, 123)
	missing := int16(math.MinInt16)
	binary.BigEndian.PutUint16(hgt[2:], uint16(missing))
	index := TerrainTileIndex{LatitudeDeg: 46, LongitudeDeg: 7}
	tile := orbitalResult[[]byte](t)(index.HGTToDTED(hgt))
	if len(tile) != 25981042 || !bytes.HasPrefix(tile, []byte("UHL1")) {
		t.Fatalf("%d bytes that start with %q", len(tile), tile[:min(4, len(tile))])
	}
	// The records go east from the west edge, and north in each of them: the first
	// height of the source is the last one of the first record.
	const header, record = 80 + 648 + 2700, 8 + 2*3601 + 4
	if height := binary.BigEndian.Uint16(tile[header+record-6:]); height != 123 {
		t.Errorf("north-west height = %d", height)
	}
	if height := binary.BigEndian.Uint16(tile[header+2*record-6:]); height != 0xffff {
		t.Errorf("missing height = %#x", height)
	}
	_, err := index.HGTToDTED(hgt[:10])
	requireInvalidArgumentNaming(t, "a short tile", err, "expected 25934402, got 10")
	if _, err := index.HGTToDTED(nil); err == nil {
		t.Error("no heights are accepted")
	}
	if _, err := (TerrainTileIndex{90, 7}).HGTToDTED(hgt); err == nil {
		t.Error("a tile north of the pole is accepted")
	}
}

func TestCommitRecordTiesBytesToTheirIdentity(t *testing.T) {
	identities := esaIdentities(t, "0600", "1200")
	contents := ExactCacheContents{Product: []byte("orbit"), Archive: []byte("packed orbit"), Provenance: []byte("{}")}
	const entry = "00112233445566778899aabbccddeeff"
	record := orbitalResult[[]byte](t)(BuildExactCacheCommitRecord(identities[0], DistributionSourceDirect, entry, contents))
	commit := orbitalResult[ExactCacheCommit](t)(VerifyExactCacheCommitRecord(identities[0], DistributionSourceDirect, record, contents))
	digest := orbitalResult[string](t)(identities[0].SHA256())
	if commit.EntryID != entry || commit.Source != DistributionSourceDirect || commit.IdentitySHA256 != digest || len(digest) != 64 || commit.ProductByteLength != 5 || commit.ArchiveByteLength != 12 || commit.ProvenanceByteLength != 2 {
		t.Errorf("commit = %+v", commit)
	}
	changed := contents
	changed.Product = []byte("0rbit")
	for name, err := range map[string]error{
		"other bytes":       second(VerifyExactCacheCommitRecord(identities[0], DistributionSourceDirect, record, changed)),
		"another identity":  second(VerifyExactCacheCommitRecord(identities[1], DistributionSourceDirect, record, contents)),
		"another source":    second(VerifyExactCacheCommitRecord(identities[0], DistributionSourceNASACDDIS, record, contents)),
		"a short entry":     second(BuildExactCacheCommitRecord(identities[0], DistributionSourceDirect, "0011", contents)),
		"an unknown source": second(BuildExactCacheCommitRecord(identities[0], 99, entry, contents)),
	} {
		if err == nil {
			t.Errorf("%s is accepted", name)
		}
	}
}
