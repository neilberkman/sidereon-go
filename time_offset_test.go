//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestTimeZoneOffsetsMatchUTC(t *testing.T) {
	west := time.FixedZone("UTC-8", -8*3600)
	east := time.FixedZone("UTC+8", +8*3600)

	// Instants chosen near midnight UTC so west shifts to the previous calendar day
	// and east shifts to the next calendar day.
	earlyDayUTC := time.Date(2026, 8, 3, 1, 30, 0, 0, time.UTC)
	lateDayUTC := time.Date(2026, 8, 3, 22, 30, 0, 0, time.UTC)
	if earlyDayUTC.In(west).Day() == earlyDayUTC.Day() {
		t.Fatal("expected west offset to shift calendar day backward")
	}
	if lateDayUTC.In(east).Day() == lateDayUTC.Day() {
		t.Fatal("expected east offset to shift calendar day forward")
	}

	t.Run("catalog_and_product_identity", func(t *testing.T) {
		baseReq := CatalogRequest{
			Center: "gfz_ult",
			Family: ProductFamilySP3,
			Date:   earlyDayUTC,
			Issue:  "0000",
		}
		baseIdentity, err := ResolveProductIdentity(baseReq)
		if err != nil {
			t.Fatal(err)
		}
		baseKey, err := CatalogIdentityCacheKey(baseIdentity)
		if err != nil {
			t.Fatal(err)
		}
		baseSamples, err := SupportedSamples(baseReq)
		if err != nil {
			t.Fatal(err)
		}
		baseLoc, err := DistributionLocationFor(baseReq, DistributionSourceDirect)
		if err != nil {
			t.Fatal(err)
		}
		baseListings, err := PublicationListingURLs(baseReq)
		if err != nil {
			t.Fatal(err)
		}
		baseDefaultSample, err := DefaultSampleForDate("gfz_ult", ProductFamilySP3, earlyDayUTC)
		if err != nil {
			t.Fatal(err)
		}
		baseIonex, err := PredictedIONEXLineCandidates(earlyDayUTC, "01H")
		if err != nil {
			t.Fatal(err)
		}

		for _, tc := range []struct {
			name string
			ts   time.Time
		}{
			{"west_prev_day", earlyDayUTC.In(west)},
			{"east_next_day", lateDayUTC.In(east)},
		} {
			req := baseReq
			req.Date = tc.ts

			id, err := ResolveProductIdentity(req)
			if err != nil || !reflect.DeepEqual(id, baseIdentity) {
				t.Fatalf("%s ResolveProductIdentity = (%+v, %v), want %+v", tc.name, id, err, baseIdentity)
			}
			idFor, err := ProductIdentityFor("gfz_ult", ProductFamilySP3, tc.ts, "", "0000")
			if err != nil || !reflect.DeepEqual(idFor, baseIdentity) {
				t.Fatalf("%s ProductIdentityFor = (%+v, %v), want %+v", tc.name, idFor, err, baseIdentity)
			}
			defSample, err := DefaultSampleForDate("gfz_ult", ProductFamilySP3, tc.ts)
			if err != nil || defSample != baseDefaultSample {
				t.Fatalf("%s DefaultSampleForDate = (%q, %v), want %q", tc.name, defSample, err, baseDefaultSample)
			}
			samples, err := SupportedSamples(req)
			if err != nil || !reflect.DeepEqual(samples, baseSamples) {
				t.Fatalf("%s SupportedSamples = (%v, %v), want %v", tc.name, samples, err, baseSamples)
			}
			loc, err := DistributionLocationFor(req, DistributionSourceDirect)
			if err != nil || loc != baseLoc {
				t.Fatalf("%s DistributionLocationFor = (%+v, %v), want %+v", tc.name, loc, err, baseLoc)
			}
			listings, err := PublicationListingURLs(req)
			if err != nil || !reflect.DeepEqual(listings, baseListings) {
				t.Fatalf("%s PublicationListingURLs = (%v, %v), want %v", tc.name, listings, err, baseListings)
			}
			ionex, err := PredictedIONEXLineCandidates(tc.ts, "01H")
			if err != nil || !reflect.DeepEqual(ionex, baseIonex) {
				t.Fatalf("%s PredictedIONEXLineCandidates = (%+v, %v), want %+v", tc.name, ionex, err, baseIonex)
			}

			// ProductIdentity with a shifted local date must match UTC in all identityToNative callers.
			zonedID := baseIdentity
			zonedID.Date = tc.ts
			key, err := CatalogIdentityCacheKey(zonedID)
			if err != nil || !bytes.Equal(key, baseKey) {
				t.Fatalf("%s CatalogIdentityCacheKey = (%x, %v), want %x", tc.name, key, err, baseKey)
			}
			if err := ValidateExactProductSet([]ProductIdentity{baseIdentity}, []ProductIdentity{zonedID}); err != nil {
				t.Fatalf("%s ValidateExactProductSet failed: %v", tc.name, err)
			}
			exactReq, err := ExactSP3RequestFromIdentity(zonedID)
			if err != nil {
				t.Fatalf("%s ExactSP3RequestFromIdentity failed: %v", tc.name, err)
			}
			if err := exactReq.Close(); err != nil {
				t.Fatalf("%s ExactSP3Request.Close failed: %v", tc.name, err)
			}

			// Verify ExactSP3RequestFromIdentity validates a real SP3 for the UTC date (2024-01-04)
			// even when ProductIdentity.Date carries an east or west offset on an adjacent local day.
			rawSP3, err := os.ReadFile(filepath.Join("testdata", "sp3", "IGS0OPSFIN_20240040000_01D_15M_ORB_G03_G04_G05.SP3"))
			if err != nil {
				t.Fatal(err)
			}
			// Match the header satellite table to the trimmed 3-satellite body so ValidateExact checks the date.
			sp3Text := strings.Replace(
				string(rawSP3),
				"+   32   G01G02G03G04G05G06G07G08G09G10G11G12G13G14G15G16G17\n"+
					"+        G18G19G20G21G22G23G24G25G26G27G28G29G30G31G32  0  0\n",
				"+    3   G03G04G05  0  0  0  0  0  0  0  0  0  0  0  0  0  0\n"+
					"+          0  0  0  0  0  0  0  0  0  0  0  0  0  0  0  0  0\n",
				1,
			)
			parsedSP3, err := LoadSP3([]byte(sp3Text))
			if err != nil {
				t.Fatal(err)
			}
			sp3DateUTC := time.Date(2024, 1, 4, 1, 30, 0, 0, time.UTC)
			wrongDateUTC := time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC)
			if tc.name == "east_next_day" {
				sp3DateUTC = time.Date(2024, 1, 4, 22, 30, 0, 0, time.UTC)
				wrongDateUTC = time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC)
			}
			sp3ID, err := ResolveProductIdentity(CatalogRequest{
				Center: "igs",
				Family: ProductFamilySP3,
				Date:   sp3DateUTC,
			})
			if err != nil {
				_ = parsedSP3.Close()
				t.Fatal(err)
			}
			utcSP3Req, err := ExactSP3RequestFromIdentity(sp3ID)
			if err != nil {
				_ = parsedSP3.Close()
				t.Fatal(err)
			}
			wantCov, wantValErr := parsedSP3.ValidateExact(utcSP3Req)
			_ = utcSP3Req.Close()
			if wantValErr != nil {
				_ = parsedSP3.Close()
				t.Fatalf("%s ValidateExact(utc) failed: %v", tc.name, wantValErr)
			}
			zonedSP3ID := sp3ID
			if tc.name == "west_prev_day" {
				zonedSP3ID.Date = sp3DateUTC.In(west)
			} else {
				zonedSP3ID.Date = sp3DateUTC.In(east)
			}
			exactSP3Req, err := ExactSP3RequestFromIdentity(zonedSP3ID)
			if err != nil {
				_ = parsedSP3.Close()
				t.Fatalf("%s ExactSP3RequestFromIdentity(igs) failed: %v", tc.name, err)
			}
			gotCov, err := parsedSP3.ValidateExact(exactSP3Req)
			_ = exactSP3Req.Close()
			if err != nil || gotCov != wantCov {
				_ = parsedSP3.Close()
				t.Fatalf("%s ValidateExact(zoned) = (%v, %v), want (%v, nil)", tc.name, gotCov, err, wantCov)
			}
			// Confirm the adjacent calendar day itself is rejected by ValidateExact.
			wrongSP3ID := sp3ID
			wrongSP3ID.Date = wrongDateUTC
			wrongReq, err := ExactSP3RequestFromIdentity(wrongSP3ID)
			if err == nil {
				_, wrongErr := parsedSP3.ValidateExact(wrongReq)
				_ = wrongReq.Close()
				if wrongErr == nil {
					_ = parsedSP3.Close()
					t.Fatalf("%s ValidateExact unexpectedly accepted wrong date %v", tc.name, wrongDateUTC)
				}
			}
			_ = parsedSP3.Close()

			zonedID.HasFormatVersion = true
			zonedID.FormatVersion = "c"
			art := SP3ArtifactIdentity{
				RequestedIdentity: zonedID,
				ResolvedIdentity:  zonedID,
				Distribution:      DistributionSourceInMemory,
				OfficialFilename:  zonedID.OfficialFilename,
				ProductSHA256:     strings.Repeat("a", 64),
				ProductByteLength: 1024,
				ArchiveSHA256:     strings.Repeat("b", 64),
				ArchiveByteLength: 512,
				Compression:       ArchiveCompressionNone,
			}
			mergeOpts, err := NewSP3MergeOptions()
			if err != nil {
				t.Fatal(err)
			}
			mergeID, err := BuildSP3MergeInputIdentity([]SP3ArtifactIdentity{art}, &mergeOpts)
			if err != nil {
				t.Fatalf("%s BuildSP3MergeInputIdentity failed: %v", tc.name, err)
			}
			contrib, err := mergeID.Contributor(0)
			_ = mergeID.Close()
			if err != nil {
				t.Fatalf("%s Contributor(0) failed: %v", tc.name, err)
			}
			wantUTCDate := time.Date(2026, 8, 3, 0, 0, 0, 0, time.UTC)
			if !contrib.RequestedIdentity.Date.Equal(wantUTCDate) || !contrib.ResolvedIdentity.Date.Equal(wantUTCDate) {
				t.Fatalf("%s BuildSP3MergeInputIdentity dates = (%v, %v), want %v",
					tc.name, contrib.RequestedIdentity.Date, contrib.ResolvedIdentity.Date, wantUTCDate)
			}
		}

		// NextIssueDue must evaluate the exact UTC instant across offsets.
		whenUTC := time.Date(2026, 8, 3, 23, 30, 0, 0, time.UTC)
		wantDue, err := NextIssueDue("gfz_ult", ProductFamilySP3, whenUTC)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			name string
			ts   time.Time
		}{
			{"west", whenUTC.In(west)},
			{"east", whenUTC.In(east)},
		} {
			gotDue, err := NextIssueDue("gfz_ult", ProductFamilySP3, tc.ts)
			if err != nil || !reflect.DeepEqual(gotDue, wantDue) {
				t.Fatalf("%s NextIssueDue = (%+v, %v), want %+v", tc.name, gotDue, err, wantDue)
			}
		}
	})

	t.Run("exact_cache_and_http_acquirer", func(t *testing.T) {
		baseIdentity, err := ResolveProductIdentity(CatalogRequest{
			Center: "gfz_ult",
			Family: ProductFamilySP3,
			Date:   earlyDayUTC,
			Issue:  "0000",
		})
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
			stablePath := filepath.Join(t.TempDir(), baseIdentity.OfficialFilename)
			product := []byte("cached product payload")
			archive := []byte("cached archive payload")
			provenance := []byte(`{"source":"offset-test"}`)

			westID := baseIdentity
			westID.Date = earlyDayUTC.In(west)
			eastID := baseIdentity
			eastID.Date = lateDayUTC.In(east)

			cache, err := NewExactProductCache(stablePath, westID, DistributionSourceDirect)
			if err != nil {
				t.Fatalf("NewExactProductCache(west): %v", err)
			}
			published, err := cache.Publish(product, archive, provenance)
			if err != nil {
				_ = cache.Close()
				t.Fatalf("Publish(west): %v", err)
			}
			if err := cache.Close(); err != nil {
				t.Fatal(err)
			}

			readEast, err := ReadExactProductCache(stablePath, eastID, DistributionSourceDirect)
			if err != nil || readEast == nil || readEast.EntryID != published.EntryID {
				t.Fatalf("ReadExactProductCache(east) = (%+v, %v), want EntryID %x", readEast, err, published.EntryID)
			}
			openedEast, err := OpenExactProductCache(stablePath, eastID, DistributionSourceDirect, 50*time.Millisecond)
			if err != nil {
				t.Fatalf("OpenExactProductCache(east): %v", err)
			}
			lockedRead, err := openedEast.Read()
			_ = openedEast.Close()
			if err != nil || lockedRead == nil || lockedRead.EntryID != published.EntryID {
				t.Fatalf("OpenExactProductCache(east).Read = (%+v, %v), want EntryID %x", lockedRead, err, published.EntryID)
			}
			sfEast, err := OpenExactCacheSingleFlight(stablePath, eastID, DistributionSourceDirect, nil)
			if err != nil || sfEast.Files == nil || sfEast.Files.EntryID != published.EntryID {
				t.Fatalf("OpenExactCacheSingleFlight(east) = (%+v, %v), want hit with EntryID %x", sfEast, err, published.EntryID)
			}
		}

		// HTTPAcquirer.Acquire and AcquireLatest with non-UTC CatalogRequest.Date and non-UTC Now clock.
		var seen []string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.Contains(r.URL.Path, "GFZ0OPSULT") {
				writeTestResponse(t, w, gzipBytes(t, []byte("acquired payload")))
				return
			}
			writeTestResponse(t, w, []byte(`<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<html><head><title>Index of /listing</title></head><body><h1>Index of /listing</h1>
<pre><hr><a href="GFZ0OPSULT_20262150000_02D_05M_ORB.SP3.gz">GFZ0OPSULT_20262150000_02D_05M_ORB.SP3.gz</a> 2026-08-04 04:26 1.3M<hr></pre></body></html>`))
		}))
		t.Cleanup(server.Close)

		nowUTC := time.Date(2026, 8, 3, 23, 45, 0, 0, time.UTC)
		acquirer := NewHTTPAcquirer(routedClient(server, &seen))
		acquirer.Retries = 1
		acquirer.Now = func() time.Time { return nowUTC.In(east) }

		reqWest := CatalogRequest{
			Center: "gfz_ult",
			Family: ProductFamilySP3,
			Date:   earlyDayUTC.In(west),
			Issue:  "0000",
		}
		gotAcq, err := acquirer.Acquire(context.Background(), AcquireRequest{
			CatalogRequest: reqWest,
			Source:         DistributionSourceDirect,
		})
		if err != nil {
			t.Fatalf("Acquire(west): %v", err)
		}
		if gotAcq.Provenance.ResolvedIdentity.OfficialFilename != baseIdentity.OfficialFilename ||
			!gotAcq.Provenance.RetrievedAt.Equal(nowUTC) || gotAcq.Provenance.RetrievedAt.Location() != time.UTC {
			t.Fatalf("Acquire provenance mismatch: %+v", gotAcq.Provenance)
		}

		reqEast := reqWest
		reqEast.Date = lateDayUTC.In(east)
		gotLatest, err := acquirer.AcquireLatest(context.Background(), reqEast, DistributionSourceDirect)
		if err != nil {
			t.Fatalf("AcquireLatest(east): %v", err)
		}
		if gotLatest.Provenance.RequestedIdentity.OfficialFilename != baseIdentity.OfficialFilename ||
			!gotLatest.Provenance.RetrievedAt.Equal(nowUTC) || gotLatest.Provenance.RetrievedAt.Location() != time.UTC {
			t.Fatalf("AcquireLatest provenance mismatch: %+v", gotLatest.Provenance)
		}
	})

	t.Run("almanac_and_planetary_ephemeris", func(t *testing.T) {
		station := AlmanacStation{LatitudeDeg: 51.4769, LongitudeDeg: -0.0005, AltitudeKm: 0.046}
		ep1UTC := time.Date(2023, 12, 21, 22, 30, 0, 0, time.UTC)
		ep2UTC := time.Date(2023, 12, 22, 2, 30, 0, 0, time.UTC)

		wantSunECEF, wantMoonECEF, err := SunMoonECEF(ep1UTC)
		if err != nil {
			t.Fatal(err)
		}
		wantBatchECISun, wantBatchECIMoon, err := SunMoonECIBatch([]time.Time{ep1UTC, ep2UTC})
		if err != nil {
			t.Fatal(err)
		}
		wantBatchECEFSun, wantBatchECEFMoon, err := SunMoonECEFBatch([]time.Time{ep1UTC, ep2UTC})
		if err != nil {
			t.Fatal(err)
		}
		wantSunAzEl, err := SunAzEl(station, ep1UTC)
		if err != nil {
			t.Fatal(err)
		}
		wantMoonAzEl, err := MoonAzEl(station, ep1UTC)
		if err != nil {
			t.Fatal(err)
		}
		wantMoonEl, err := MoonElevation(station, ep1UTC)
		if err != nil {
			t.Fatal(err)
		}
		wantMoonIllum, err := MoonIlluminationAt(station, ep1UTC)
		if err != nil {
			t.Fatal(err)
		}
		wantGCRS, err := SunMoonGCRSAt(ep1UTC)
		if err != nil {
			t.Fatal(err)
		}

		winStartUTC := time.Date(2023, 12, 21, 0, 30, 0, 0, time.UTC)
		winEndUTC := time.Date(2023, 12, 22, 23, 30, 0, 0, time.UTC)
		wantCrossings, err := FindMoonElevationCrossings(station, winStartUTC, winEndUTC, nil)
		if err != nil {
			t.Fatal(err)
		}
		wantTransits, err := FindMoonTransits(station, winStartUTC, winEndUTC, 1800, 1)
		if err != nil {
			t.Fatal(err)
		}

		spkBytes, err := os.ReadFile(filepath.Join("testdata", "spk", "observe_de.bsp"))
		if err != nil {
			t.Fatal(err)
		}
		spk, err := LoadSPK(spkBytes)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = spk.Close() })

		wantObsBody, err := ObserveBody(station, ep1UTC, ObserveSPK, spk, 10, nil, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		wantObsSPK, err := ObserveSPKBody(station, ep1UTC, spk, 10)
		if err != nil {
			t.Fatal(err)
		}
		seasonStartUTC := time.Date(2023, 12, 15, 0, 30, 0, 0, time.UTC)
		seasonEndUTC := time.Date(2023, 12, 28, 23, 30, 0, 0, time.UTC)
		wantSeasons, err := AlmanacSeasons(spk, seasonStartUTC, seasonEndUTC, 86400, 1)
		if err != nil || len(wantSeasons) == 0 {
			t.Fatalf("AlmanacSeasons = (%+v, %v)", wantSeasons, err)
		}
		wantMeridian, err := AlmanacMeridianTransits(spk, station, TransitBodySun, Mercury, winStartUTC, winEndUTC, 1800, 1)
		if err != nil || len(wantMeridian) == 0 {
			t.Fatalf("AlmanacMeridianTransits = (%+v, %v)", wantMeridian, err)
		}
		wantPlanetary, wantPlanetaryErr := AlmanacPlanetaryEvents(spk, Mars, PlanetaryOpposition, seasonStartUTC, seasonEndUTC, 86400, 1)
		wantMoonPhases, wantMoonPhasesErr := AlmanacMoonPhases(spk, winStartUTC, winEndUTC, 21600, 1)
		wantEclipses, wantEclipsesErr := AlmanacEclipses(spk, winStartUTC, winEndUTC, 21600, 1)

		for _, tc := range []struct {
			name string
			loc  *time.Location
		}{
			{"west", west},
			{"east", east},
		} {
			ep1 := ep1UTC.In(tc.loc)
			ep2 := ep2UTC.In(tc.loc)
			ws := winStartUTC.In(tc.loc)
			we := winEndUTC.In(tc.loc)
			ss := seasonStartUTC.In(tc.loc)
			se := seasonEndUTC.In(tc.loc)

			sunE, moonE, err := SunMoonECEF(ep1)
			if err != nil || sunE != wantSunECEF || moonE != wantMoonECEF {
				t.Fatalf("%s SunMoonECEF mismatch: (%v, %v, %v)", tc.name, sunE, moonE, err)
			}
			bECIS, bECIM, err := SunMoonECIBatch([]time.Time{ep1, ep2})
			if err != nil || !reflect.DeepEqual(bECIS, wantBatchECISun) || !reflect.DeepEqual(bECIM, wantBatchECIMoon) {
				t.Fatalf("%s SunMoonECIBatch mismatch: err=%v", tc.name, err)
			}
			bECEFS, bECEFM, err := SunMoonECEFBatch([]time.Time{ep1, ep2})
			if err != nil || !reflect.DeepEqual(bECEFS, wantBatchECEFSun) || !reflect.DeepEqual(bECEFM, wantBatchECEFMoon) {
				t.Fatalf("%s SunMoonECEFBatch mismatch: err=%v", tc.name, err)
			}
			if got, err := SunAzEl(station, ep1); err != nil || got != wantSunAzEl {
				t.Fatalf("%s SunAzEl = (%+v, %v), want %+v", tc.name, got, err, wantSunAzEl)
			}
			if got, err := MoonAzEl(station, ep1); err != nil || got != wantMoonAzEl {
				t.Fatalf("%s MoonAzEl = (%+v, %v), want %+v", tc.name, got, err, wantMoonAzEl)
			}
			if got, err := MoonElevation(station, ep1); err != nil || math.Float64bits(got) != math.Float64bits(wantMoonEl) {
				t.Fatalf("%s MoonElevation = (%v, %v), want %v", tc.name, got, err, wantMoonEl)
			}
			if got, err := MoonIlluminationAt(station, ep1); err != nil || got != wantMoonIllum {
				t.Fatalf("%s MoonIlluminationAt = (%+v, %v), want %+v", tc.name, got, err, wantMoonIllum)
			}
			if got, err := SunMoonGCRSAt(ep1); err != nil || got != wantGCRS {
				t.Fatalf("%s SunMoonGCRSAt = (%+v, %v), want %+v", tc.name, got, err, wantGCRS)
			}
			if got, err := FindMoonElevationCrossings(station, ws, we, nil); err != nil || !reflect.DeepEqual(got, wantCrossings) {
				t.Fatalf("%s FindMoonElevationCrossings mismatch: err=%v", tc.name, err)
			}
			if got, err := FindMoonTransits(station, ws, we, 1800, 1); err != nil || !reflect.DeepEqual(got, wantTransits) {
				t.Fatalf("%s FindMoonTransits mismatch: err=%v", tc.name, err)
			}
			if got, err := ObserveBody(station, ep1, ObserveSPK, spk, 10, nil, nil, nil); err != nil || got != wantObsBody {
				t.Fatalf("%s ObserveBody mismatch: err=%v", tc.name, err)
			}
			if got, err := ObserveSPKBody(station, ep1, spk, 10); err != nil || got != wantObsSPK {
				t.Fatalf("%s ObserveSPKBody mismatch: err=%v", tc.name, err)
			}
			if got, err := AlmanacSeasons(spk, ss, se, 86400, 1); err != nil || !reflect.DeepEqual(got, wantSeasons) {
				t.Fatalf("%s AlmanacSeasons mismatch: (%+v, %v) vs %+v", tc.name, got, err, wantSeasons)
			}
			if got, err := AlmanacMeridianTransits(spk, station, TransitBodySun, Mercury, ws, we, 1800, 1); err != nil || !reflect.DeepEqual(got, wantMeridian) {
				t.Fatalf("%s AlmanacMeridianTransits mismatch: (%+v, %v) vs %+v", tc.name, got, err, wantMeridian)
			}
			gotPlanetary, gotPlanetaryErr := AlmanacPlanetaryEvents(spk, Mars, PlanetaryOpposition, ss, se, 86400, 1)
			if (gotPlanetaryErr == nil) != (wantPlanetaryErr == nil) || !reflect.DeepEqual(gotPlanetary, wantPlanetary) {
				t.Fatalf("%s AlmanacPlanetaryEvents = (%+v, %v), want (%+v, %v)", tc.name, gotPlanetary, gotPlanetaryErr, wantPlanetary, wantPlanetaryErr)
			}
			gotMoonPhases, gotMoonPhasesErr := AlmanacMoonPhases(spk, ws, we, 21600, 1)
			if (gotMoonPhasesErr == nil) != (wantMoonPhasesErr == nil) || !reflect.DeepEqual(gotMoonPhases, wantMoonPhases) {
				t.Fatalf("%s AlmanacMoonPhases = (%+v, %v), want (%+v, %v)", tc.name, gotMoonPhases, gotMoonPhasesErr, wantMoonPhases, wantMoonPhasesErr)
			}
			if gotMoonPhasesErr != nil && wantMoonPhasesErr != nil && gotMoonPhasesErr.Error() != wantMoonPhasesErr.Error() {
				t.Fatalf("%s AlmanacMoonPhases err = %v, want %v", tc.name, gotMoonPhasesErr, wantMoonPhasesErr)
			}
			gotEclipses, gotEclipsesErr := AlmanacEclipses(spk, ws, we, 21600, 1)
			if (gotEclipsesErr == nil) != (wantEclipsesErr == nil) || !reflect.DeepEqual(gotEclipses, wantEclipses) {
				t.Fatalf("%s AlmanacEclipses = (%+v, %v), want (%+v, %v)", tc.name, gotEclipses, gotEclipsesErr, wantEclipses, wantEclipsesErr)
			}
			if gotEclipsesErr != nil && wantEclipsesErr != nil && gotEclipsesErr.Error() != wantEclipsesErr.Error() {
				t.Fatalf("%s AlmanacEclipses err = %v, want %v", tc.name, gotEclipsesErr, wantEclipsesErr)
			}
		}
		// Cross-zone start (UTC+8, later wall clock) before end (UTC-8, earlier wall clock)
		// proves UTC instant ordering is preserved for AlmanacMoonPhases and AlmanacEclipses.
		crossStart := ep1UTC.In(east) // 2023-12-22 06:30 +08:00 (2023-12-21 22:30 UTC)
		crossEnd := ep2UTC.In(west)   // 2023-12-21 18:30 -08:00 (2023-12-22 02:30 UTC)
		if _, err := AlmanacMoonPhases(spk, crossStart, crossEnd, 3600, 1); err == nil || (wantMoonPhasesErr != nil && err.Error() != wantMoonPhasesErr.Error()) {
			t.Fatalf("cross-zone AlmanacMoonPhases err = %v, want %v", err, wantMoonPhasesErr)
		}
		if _, err := AlmanacEclipses(spk, crossStart, crossEnd, 3600, 1); err == nil || (wantEclipsesErr != nil && err.Error() != wantEclipsesErr.Error()) {
			t.Fatalf("cross-zone AlmanacEclipses err = %v, want %v", err, wantEclipsesErr)
		}
	})

	t.Run("tle_passes_coverage_and_constellation", func(t *testing.T) {
		rawTLE, err := os.ReadFile(filepath.Join("testdata", "iss.tle"))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(rawTLE)), "\n")
		line1 := strings.TrimSpace(lines[len(lines)-2])
		line2 := strings.TrimSpace(lines[len(lines)-1])
		tle, err := ParseTLE(line1, line2)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = tle.Close() })

		sc, err := NewSatelliteConstellation([]*TLE{tle})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = sc.Close() })

		station := PassStation{LatitudeDeg: 51.5074, LongitudeDeg: -0.1278, AltitudeM: 80}
		ep1UTC := time.Date(2018, 7, 3, 23, 0, 0, 0, time.UTC)
		ep2UTC := time.Date(2018, 7, 4, 1, 0, 0, 0, time.UTC)
		epochsUTC := []time.Time{ep1UTC, ep2UTC}
		passStartUTC := time.Date(2018, 7, 3, 22, 0, 0, 0, time.UTC)
		passEndUTC := time.Date(2018, 7, 4, 10, 0, 0, 0, time.UTC)
		pairs := []TLEPair{{Line1: line1, Line2: line2}}

		wantProp, err := tle.Propagate(epochsUTC)
		if err != nil {
			t.Fatal(err)
		}
		wantPassList, err := tle.FindPasses(station, passStartUTC, passEndUTC, nil)
		if err != nil {
			t.Fatal(err)
		}
		wantPasses, err := wantPassList.Values()
		_ = wantPassList.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantPassValues, err := tle.FindPassesValues(station, passStartUTC, passEndUTC, nil)
		if err != nil {
			t.Fatal(err)
		}
		wantGT, err := tle.GroundTrack(epochsUTC)
		if err != nil {
			t.Fatal(err)
		}
		wantGTPoints, err := wantGT.Values()
		_ = wantGT.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantLA, err := tle.LookAngles(station, epochsUTC)
		if err != nil {
			t.Fatal(err)
		}
		wantLAPoints, err := wantLA.Values()
		_ = wantLA.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantCov, err := CoverageLookAngles([]*TLE{tle}, []PassStation{station}, ep1UTC)
		if err != nil {
			t.Fatal(err)
		}
		wantCovCell, err := wantCov.LookAngle(0, 0)
		_ = wantCov.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantBatchPropH, err := PropagateTLEBatch(pairs, epochsUTC, OpsModeAFSPC, false)
		if err != nil {
			t.Fatal(err)
		}
		wantBatchProp, err := wantBatchPropH.States()
		_ = wantBatchPropH.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantBatchLAH, err := BatchTLELookAngles(pairs, station, epochsUTC, OpsModeAFSPC, false)
		if err != nil {
			t.Fatal(err)
		}
		wantBatchLA, err := wantBatchLAH.Values()
		_ = wantBatchLAH.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantBatchGTH, err := BatchTLEGroundTracks(pairs, epochsUTC, OpsModeAFSPC, false)
		if err != nil {
			t.Fatal(err)
		}
		wantBatchGT, err := wantBatchGTH.Values()
		_ = wantBatchGTH.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantVisH, err := VisibleSatellites([]*TLE{tle}, []string{"25544"}, station, ep1UTC, -90)
		if err != nil {
			t.Fatal(err)
		}
		wantVis, err := wantVisH.Values()
		_ = wantVisH.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantSCPropH, err := sc.Propagate(epochsUTC, false)
		if err != nil {
			t.Fatal(err)
		}
		wantSCProp, err := wantSCPropH.States()
		_ = wantSCPropH.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantSCVisH, err := sc.Visible(station, ep1UTC, -90)
		if err != nil {
			t.Fatal(err)
		}
		wantSCVis, err := wantSCVisH.Values()
		_ = wantSCVisH.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantSCLAH, err := sc.LookAngles(station, epochsUTC, false)
		if err != nil {
			t.Fatal(err)
		}
		wantSCLA, err := wantSCLAH.Values()
		_ = wantSCLAH.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantSCGTH, err := sc.GroundTracks(epochsUTC)
		if err != nil {
			t.Fatal(err)
		}
		wantSCGT, err := wantSCGTH.Values()
		_ = wantSCGTH.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantSCPassesH, err := sc.Passes(station, passStartUTC, passEndUTC, nil)
		if err != nil {
			t.Fatal(err)
		}
		wantSCPasses, err := wantSCPassesH.Values()
		_ = wantSCPassesH.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantExactPassesH, err := tle.FindExactPasses(station, passStartUTC, passEndUTC, nil)
		if err != nil {
			t.Fatal(err)
		}
		wantExactPasses, err := wantExactPassesH.Values()
		_ = wantExactPassesH.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantExactPassValues, err := tle.FindExactPassesValues(station, passStartUTC, passEndUTC, nil)
		if err != nil {
			t.Fatal(err)
		}
		wantExactValidityH, err := tle.FindExactPassesWithValidity(station, passStartUTC, passEndUTC, nil)
		if err != nil {
			t.Fatal(err)
		}
		wantExactValidity, err := wantExactValidityH.Values()
		_ = wantExactValidityH.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantBatchExactH, err := BatchTLEFindExactPasses(pairs, station, passStartUTC, passEndUTC, OpsModeAFSPC, false, nil)
		if err != nil {
			t.Fatal(err)
		}
		wantBatchExact, err := wantBatchExactH.Values(0)
		_ = wantBatchExactH.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantSCExactH, err := sc.ExactPasses(station, passStartUTC, passEndUTC, nil)
		if err != nil {
			t.Fatal(err)
		}
		wantSCExact, err := wantSCExactH.Values()
		_ = wantSCExactH.Close()
		if err != nil {
			t.Fatal(err)
		}

		for _, tc := range []struct {
			name string
			loc  *time.Location
		}{
			{"west", west},
			{"east", east},
		} {
			ep1 := ep1UTC.In(tc.loc)
			epochs := []time.Time{ep1UTC.In(tc.loc), ep2UTC.In(tc.loc)}
			ps := passStartUTC.In(tc.loc)
			pe := passEndUTC.In(tc.loc)

			if got, err := tle.Propagate(epochs); err != nil || !reflect.DeepEqual(got, wantProp) {
				t.Fatalf("%s TLE.Propagate mismatch: err=%v", tc.name, err)
			}
			pl, err := tle.FindPasses(station, ps, pe, nil)
			if err != nil {
				t.Fatalf("%s TLE.FindPasses: %v", tc.name, err)
			}
			gotPasses, err := pl.Values()
			_ = pl.Close()
			if err != nil || !reflect.DeepEqual(gotPasses, wantPasses) {
				t.Fatalf("%s TLE.FindPasses mismatch: err=%v", tc.name, err)
			}
			if got, err := tle.FindPassesValues(station, ps, pe, nil); err != nil || !reflect.DeepEqual(got, wantPassValues) {
				t.Fatalf("%s TLE.FindPassesValues mismatch: err=%v", tc.name, err)
			}
			gt, err := tle.GroundTrack(epochs)
			if err != nil {
				t.Fatalf("%s TLE.GroundTrack: %v", tc.name, err)
			}
			gotGT, err := gt.Values()
			_ = gt.Close()
			if err != nil || !reflect.DeepEqual(gotGT, wantGTPoints) {
				t.Fatalf("%s TLE.GroundTrack mismatch: err=%v", tc.name, err)
			}
			la, err := tle.LookAngles(station, epochs)
			if err != nil {
				t.Fatalf("%s TLE.LookAngles: %v", tc.name, err)
			}
			gotLA, err := la.Values()
			_ = la.Close()
			if err != nil || !reflect.DeepEqual(gotLA, wantLAPoints) {
				t.Fatalf("%s TLE.LookAngles mismatch: err=%v", tc.name, err)
			}
			cov, err := CoverageLookAngles([]*TLE{tle}, []PassStation{station}, ep1)
			if err != nil {
				t.Fatalf("%s CoverageLookAngles: %v", tc.name, err)
			}
			gotCov, err := cov.LookAngle(0, 0)
			_ = cov.Close()
			if err != nil || gotCov != wantCovCell {
				t.Fatalf("%s CoverageLookAngles = (%+v, %v), want %+v", tc.name, gotCov, err, wantCovCell)
			}
			bp, err := PropagateTLEBatch(pairs, epochs, OpsModeAFSPC, false)
			if err != nil {
				t.Fatalf("%s PropagateTLEBatch: %v", tc.name, err)
			}
			gotBP, err := bp.States()
			_ = bp.Close()
			if err != nil || !reflect.DeepEqual(gotBP, wantBatchProp) {
				t.Fatalf("%s PropagateTLEBatch mismatch: err=%v", tc.name, err)
			}
			bla, err := BatchTLELookAngles(pairs, station, epochs, OpsModeAFSPC, false)
			if err != nil {
				t.Fatalf("%s BatchTLELookAngles: %v", tc.name, err)
			}
			gotBLA, err := bla.Values()
			_ = bla.Close()
			if err != nil || !reflect.DeepEqual(gotBLA, wantBatchLA) {
				t.Fatalf("%s BatchTLELookAngles mismatch: err=%v", tc.name, err)
			}
			bgt, err := BatchTLEGroundTracks(pairs, epochs, OpsModeAFSPC, false)
			if err != nil {
				t.Fatalf("%s BatchTLEGroundTracks: %v", tc.name, err)
			}
			gotBGT, err := bgt.Values()
			_ = bgt.Close()
			if err != nil || !reflect.DeepEqual(gotBGT, wantBatchGT) {
				t.Fatalf("%s BatchTLEGroundTracks mismatch: err=%v", tc.name, err)
			}
			vis, err := VisibleSatellites([]*TLE{tle}, []string{"25544"}, station, ep1, -90)
			if err != nil {
				t.Fatalf("%s VisibleSatellites: %v", tc.name, err)
			}
			gotVis, err := vis.Values()
			_ = vis.Close()
			if err != nil || !reflect.DeepEqual(gotVis, wantVis) {
				t.Fatalf("%s VisibleSatellites mismatch: err=%v", tc.name, err)
			}
			scp, err := sc.Propagate(epochs, false)
			if err != nil {
				t.Fatalf("%s SatelliteConstellation.Propagate: %v", tc.name, err)
			}
			gotSCP, err := scp.States()
			_ = scp.Close()
			if err != nil || !reflect.DeepEqual(gotSCP, wantSCProp) {
				t.Fatalf("%s SatelliteConstellation.Propagate mismatch: err=%v", tc.name, err)
			}
			scv, err := sc.Visible(station, ep1, -90)
			if err != nil {
				t.Fatalf("%s SatelliteConstellation.Visible: %v", tc.name, err)
			}
			gotSCV, err := scv.Values()
			_ = scv.Close()
			if err != nil || !reflect.DeepEqual(gotSCV, wantSCVis) {
				t.Fatalf("%s SatelliteConstellation.Visible mismatch: err=%v", tc.name, err)
			}
			scla, err := sc.LookAngles(station, epochs, false)
			if err != nil {
				t.Fatalf("%s SatelliteConstellation.LookAngles: %v", tc.name, err)
			}
			gotSCLA, err := scla.Values()
			_ = scla.Close()
			if err != nil || !reflect.DeepEqual(gotSCLA, wantSCLA) {
				t.Fatalf("%s SatelliteConstellation.LookAngles mismatch: err=%v", tc.name, err)
			}
			scgt, err := sc.GroundTracks(epochs)
			if err != nil {
				t.Fatalf("%s SatelliteConstellation.GroundTracks: %v", tc.name, err)
			}
			gotSCGT, err := scgt.Values()
			_ = scgt.Close()
			if err != nil || !reflect.DeepEqual(gotSCGT, wantSCGT) {
				t.Fatalf("%s SatelliteConstellation.GroundTracks mismatch: err=%v", tc.name, err)
			}
			scpass, err := sc.Passes(station, ps, pe, nil)
			if err != nil {
				t.Fatalf("%s SatelliteConstellation.Passes: %v", tc.name, err)
			}
			gotSCPass, err := scpass.Values()
			_ = scpass.Close()
			if err != nil || !reflect.DeepEqual(gotSCPass, wantSCPasses) {
				t.Fatalf("%s SatelliteConstellation.Passes mismatch: err=%v", tc.name, err)
			}
			epl, err := tle.FindExactPasses(station, ps, pe, nil)
			if err != nil {
				t.Fatalf("%s TLE.FindExactPasses: %v", tc.name, err)
			}
			gotExactPasses, err := epl.Values()
			_ = epl.Close()
			if err != nil || !reflect.DeepEqual(gotExactPasses, wantExactPasses) {
				t.Fatalf("%s TLE.FindExactPasses mismatch: err=%v", tc.name, err)
			}
			if got, err := tle.FindExactPassesValues(station, ps, pe, nil); err != nil || !reflect.DeepEqual(got, wantExactPassValues) {
				t.Fatalf("%s TLE.FindExactPassesValues mismatch: err=%v", tc.name, err)
			}
			evpl, err := tle.FindExactPassesWithValidity(station, ps, pe, nil)
			if err != nil {
				t.Fatalf("%s TLE.FindExactPassesWithValidity: %v", tc.name, err)
			}
			gotExactValidity, err := evpl.Values()
			_ = evpl.Close()
			if err != nil || !reflect.DeepEqual(gotExactValidity, wantExactValidity) {
				t.Fatalf("%s TLE.FindExactPassesWithValidity mismatch: err=%v", tc.name, err)
			}
			bep, err := BatchTLEFindExactPasses(pairs, station, ps, pe, OpsModeAFSPC, false, nil)
			if err != nil {
				t.Fatalf("%s BatchTLEFindExactPasses: %v", tc.name, err)
			}
			gotBatchExact, err := bep.Values(0)
			_ = bep.Close()
			if err != nil || !reflect.DeepEqual(gotBatchExact, wantBatchExact) {
				t.Fatalf("%s BatchTLEFindExactPasses mismatch: err=%v", tc.name, err)
			}
			scep, err := sc.ExactPasses(station, ps, pe, nil)
			if err != nil {
				t.Fatalf("%s SatelliteConstellation.ExactPasses: %v", tc.name, err)
			}
			gotSCExact, err := scep.Values()
			_ = scep.Close()
			if err != nil || !reflect.DeepEqual(gotSCExact, wantSCExact) {
				t.Fatalf("%s SatelliteConstellation.ExactPasses mismatch: err=%v", tc.name, err)
			}
		}
	})

	t.Run("iso8601_offsets", func(t *testing.T) {
		cases := []struct {
			name          string
			utcText       string
			offsetText    string
			offsetMinutes int16
		}{
			{
				name:          "west_cross_prev_day",
				utcText:       "2026-08-03T01:30:12.125Z",
				offsetText:    "2026-08-02T17:30:12.125-08:00",
				offsetMinutes: -480,
			},
			{
				name:          "east_cross_next_day",
				utcText:       "2026-08-03T22:30:12.125Z",
				offsetText:    "2026-08-04T06:30:12.125+08:00",
				offsetMinutes: +480,
			},
			{
				name:          "half_hour_offset",
				utcText:       "2026-01-01T00:15:00.5Z",
				offsetText:    "2026-01-01T05:45:00.5+05:30",
				offsetMinutes: +330,
			},
			{
				name:          "leap_second_with_offset",
				utcText:       "2016-12-31T23:59:60.25Z",
				offsetText:    "2016-12-31T15:59:60.25-08:00",
				offsetMinutes: -480,
			},
		}
		for _, tc := range cases {
			wantDT, err := ParseISO8601DateTime(tc.utcText, UTC, nil)
			if err != nil {
				t.Fatalf("%s utc ParseISO8601DateTime: %v", tc.name, err)
			}
			gotDT, err := ParseISO8601DateTime(tc.offsetText, UTC, nil)
			if err != nil {
				t.Fatalf("%s offset ParseISO8601DateTime: %v", tc.name, err)
			}
			if !gotDT.HasOffset || gotDT.OffsetMinutes != tc.offsetMinutes {
				t.Fatalf("%s offset metadata = (%v, %d), want (true, %d)", tc.name, gotDT.HasOffset, gotDT.OffsetMinutes, tc.offsetMinutes)
			}
			if gotDT.Instant != wantDT.Instant || gotDT.Year != wantDT.Year || gotDT.Month != wantDT.Month ||
				gotDT.Day != wantDT.Day || gotDT.Hour != wantDT.Hour || gotDT.Minute != wantDT.Minute ||
				gotDT.Second != wantDT.Second || gotDT.Attosecond != wantDT.Attosecond {
				t.Fatalf("%s normalized datetime = %+v, want %+v", tc.name, gotDT, wantDT)
			}

			wantInst, err := ParseISO8601Instant(tc.utcText, UTC, nil)
			if err != nil {
				t.Fatalf("%s utc ParseISO8601Instant: %v", tc.name, err)
			}
			gotInst, err := ParseISO8601Instant(tc.offsetText, UTC, nil)
			if err != nil {
				t.Fatalf("%s offset ParseISO8601Instant: %v", tc.name, err)
			}
			if gotInst != wantInst {
				t.Fatalf("%s ParseISO8601Instant = %+v, want %+v", tc.name, gotInst, wantInst)
			}

			wantTS, err := ParseISO8601TimeScales(tc.utcText, UTC, nil)
			if err != nil {
				t.Fatalf("%s utc ParseISO8601TimeScales: %v", tc.name, err)
			}
			gotTS, err := ParseISO8601TimeScales(tc.offsetText, UTC, nil)
			if err != nil {
				t.Fatalf("%s offset ParseISO8601TimeScales: %v", tc.name, err)
			}
			if gotTS != wantTS {
				t.Fatalf("%s ParseISO8601TimeScales = %+v, want %+v", tc.name, gotTS, wantTS)
			}
		}
	})

	t.Run("constellation_metadata_and_navcen", func(t *testing.T) {
		navcenHTML := []byte(
			`<table><tr>` +
				`<td class="views-field-field-gps-prn">19</td>` +
				`<td class="views-field-field-gps-svn">59</td>` +
				`<td class="views-field-field-gps-con-block-type">IIR</td>` +
				`<td class="views-field-field-nanu-outage-start-date">24 JUL 2026</td>` +
				`<td class="views-field-field-nanu-type">FCSTDV</td>` +
				`<td class="views-field-field-nanu-subject">SVN59 (PRN19) FORECAST OUTAGE JDAY 205/0115 - JDAY 205/1315</td>` +
				`<td class="nanu-active-check">1</td>` +
				`</tr></table>`,
		)
		gpsOMM := []byte(`[{"OBJECT_NAME":"GPS BIIR-11  (PRN 19)","OBJECT_ID":"2004-009A","EPOCH":"2026-07-24T00:00:00.000000","MEAN_MOTION":2.00563,"ECCENTRICITY":0.005,"INCLINATION":55.0,"RA_OF_ASC_NODE":100.0,"ARG_OF_PERICENTER":20.0,"MEAN_ANOMALY":30.0,"EPHEMERIS_TYPE":0,"CLASSIFICATION_TYPE":"U","NORAD_CAT_ID":28190,"ELEMENT_SET_NO":999,"REV_AT_EPOCH":16000,"BSTAR":0,"MEAN_MOTION_DOT":0,"MEAN_MOTION_DDOT":0}]`)

		// 2026-07-24 01:15:00 UTC is the exact outage start (JDAY 205/0115).
		// In UTC-8 this is 2026-07-23 17:15:00 -08:00 (previous day); in UTC+8 it is 09:15:00 +08:00.
		evalUTC := time.Date(2026, 7, 24, 1, 15, 0, 0, time.UTC)

		wantAssessH, err := ParseNAVCENAt(navcenHTML, evalUTC)
		if err != nil {
			t.Fatal(err)
		}
		wantCount, err := wantAssessH.Count()
		if err != nil || wantCount != 1 {
			_ = wantAssessH.Close()
			t.Fatalf("ParseNAVCENAt Count = (%d, %v)", wantCount, err)
		}
		wantAssess, err := wantAssessH.Assessment(0)
		_ = wantAssessH.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantConstH, err := BuildConstellationAt(GNSSSystemGPS, gpsOMM, navcenHTML, evalUTC)
		if err != nil {
			t.Fatal(err)
		}
		wantConst, err := wantConstH.Records()
		_ = wantConstH.Close()
		if err != nil || len(wantConst) != 1 {
			t.Fatalf("BuildConstellationAt = (%+v, %v)", wantConst, err)
		}

		for _, tc := range []struct {
			name string
			loc  *time.Location
		}{
			{"west", west},
			{"east", east},
		} {
			eval := evalUTC.In(tc.loc)
			ah, err := ParseNAVCENAt(navcenHTML, eval)
			if err != nil {
				t.Fatalf("%s ParseNAVCENAt: %v", tc.name, err)
			}
			gotCount, err := ah.Count()
			if err != nil || gotCount != wantCount {
				_ = ah.Close()
				t.Fatalf("%s ParseNAVCENAt Count = (%d, %v), want %d", tc.name, gotCount, err, wantCount)
			}
			gotAssess, err := ah.Assessment(0)
			_ = ah.Close()
			if err != nil || !reflect.DeepEqual(gotAssess, wantAssess) {
				t.Fatalf("%s ParseNAVCENAt = (%+v, %v), want %+v", tc.name, gotAssess, err, wantAssess)
			}
			ch, err := BuildConstellationAt(GNSSSystemGPS, gpsOMM, navcenHTML, eval)
			if err != nil {
				t.Fatalf("%s BuildConstellationAt: %v", tc.name, err)
			}
			gotConst, err := ch.Records()
			_ = ch.Close()
			if err != nil || !reflect.DeepEqual(gotConst, wantConst) {
				t.Fatalf("%s BuildConstellationAt = (%+v, %v), want %+v", tc.name, gotConst, err, wantConst)
			}
		}
	})
}

// TestNumericEpochFunctionsIgnoreLocalZone extends the table above to the body
// frame, binary PCK, lunar frame, and modern navigation calls. Each takes its
// time as TDB seconds past J2000 or GPST seconds past J2000 (a float64, never a
// time.Time), so no zone can be read from it, and each returns the same bits
// whatever the process's local zone is.
func TestNumericEpochFunctionsIgnoreLocalZone(t *testing.T) {
	float64Type := reflect.TypeOf(float64(0))
	pck, err := ParseBinaryPCK(readBodyFrameKernel(t, "moon_pa_de440_excerpt.bpc"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = pck.Close() }()
	pool, err := NewBinaryPCKKernels()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = pool.Close() }()
	if err := pool.Push(pck); err != nil {
		t.Fatal(err)
	}
	store, err := ParseBroadcastEphemeris(readModernNav(t, "beidou.rnx"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	if err := store.SetNavMessagePreference(NavMessagePreferModern); err != nil {
		t.Fatal(err)
	}
	orientationBits := func(o *BodyOrientation, err error) []uint64 {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = o.Close() }()
		info, err := o.Info()
		if err != nil {
			t.Fatal(err)
		}
		out := []uint64{math.Float64bits(info.ETTDBS)}
		for _, v := range flat3(info.RotationICRFToFixed) {
			out = append(out, math.Float64bits(v))
		}
		return out
	}
	transformBits := func(v PCKTransform, err error) []uint64 {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		out := []uint64{math.Float64bits(v.ETTDBS)}
		for _, x := range flat3(v.RotationRate) {
			out = append(out, math.Float64bits(x))
		}
		return out
	}
	recordBits := func(r ModernBroadcastRecord, present bool, err error) []uint64 {
		t.Helper()
		if err != nil || !present {
			t.Fatalf("selection = %v, %v", present, err)
		}
		return []uint64{math.Float64bits(r.Toe.TOWSeconds), uint64(r.Message)}
	}
	cases := []struct {
		name      string
		fn        any
		timeParam int
		eval      func() []uint64
	}{
		{"IAUOrientation", IAUOrientation, 1, func() []uint64 { return orientationBits(IAUOrientation(IAUBodyMars, bodyFrameET)) }},
		{"IAUOrientationByNAIFID", IAUOrientationByNAIFID, 1, func() []uint64 { return orientationBits(IAUOrientationByNAIFID(301, bodyFrameET)) }},
		{"IAUOrientationAnglesAt", IAUOrientationAnglesAt, 1, func() []uint64 {
			v, err := IAUOrientationAnglesAt(IAUBodyJupiter, bodyFrameET)
			if err != nil {
				t.Fatal(err)
			}
			return []uint64{math.Float64bits(v.PrimeMeridianRad), math.Float64bits(v.PoleRARad)}
		}},
		{"BinaryPCK.RawTransform", (*BinaryPCK).RawTransform, 2, func() []uint64 { return transformBits(pck.RawTransform(31008, bodyFrameET)) }},
		{"BinaryPCK.TransformFromInertialFrame", (*BinaryPCK).TransformFromInertialFrame, 3, func() []uint64 {
			return transformBits(pck.TransformFromInertialFrame(31008, 17, bodyFrameET))
		}},
		{"BinaryPCK.Orientation", (*BinaryPCK).Orientation, 3, func() []uint64 { return orientationBits(pck.Orientation(31008, 301, bodyFrameET)) }},
		{"BinaryPCKKernels.RawTransform", (*BinaryPCKKernels).RawTransform, 2, func() []uint64 { return transformBits(pool.RawTransform(31008, bodyFrameET)) }},
		{"BinaryPCKKernels.TransformFromInertialFrame", (*BinaryPCKKernels).TransformFromInertialFrame, 3, func() []uint64 {
			return transformBits(pool.TransformFromInertialFrame(31008, 1, bodyFrameET))
		}},
		{"BinaryPCKKernels.Orientation", (*BinaryPCKKernels).Orientation, 3, func() []uint64 { return orientationBits(pool.Orientation(31008, 301, bodyFrameET)) }},
		{"MoonPAOrientationFromPCK", MoonPAOrientationFromPCK, 2, func() []uint64 {
			return orientationBits(MoonPAOrientationFromPCK(pck, MoonFrameSeriesDE440, bodyFrameET))
		}},
		{"MoonMEOrientationFromPCK", MoonMEOrientationFromPCK, 2, func() []uint64 {
			return orientationBits(MoonMEOrientationFromPCK(pck, MoonFrameSeriesDE440, bodyFrameET))
		}},
		{"MoonPAOrientationFromKernels", MoonPAOrientationFromKernels, 2, func() []uint64 {
			return orientationBits(MoonPAOrientationFromKernels(pool, MoonFrameSeriesDE440, bodyFrameET))
		}},
		{"MoonMEOrientationFromKernels", MoonMEOrientationFromKernels, 2, func() []uint64 {
			return orientationBits(MoonMEOrientationFromKernels(pool, MoonFrameSeriesDE440, bodyFrameET))
		}},
		{"BroadcastEphemeris.SelectModernRecordAt", (*BroadcastEphemeris).SelectModernRecordAt, 2, func() []uint64 {
			return recordBits(store.SelectModernRecordAt("C19", stationTRxJ2000S+1800.0))
		}},
		{"BroadcastEphemeris.SelectModernByIssueAt", (*BroadcastEphemeris).SelectModernByIssueAt, 4, func() []uint64 {
			records, err := store.ModernRecords()
			if err != nil {
				t.Fatal(err)
			}
			issue, _, err := records[0].Issue()
			if err != nil {
				t.Fatal(err)
			}
			return recordBits(store.SelectModernByIssueAt(records[0].SatelliteID, records[0].Message, issue, stationTRxJ2000S+1800.0))
		}},
	}
	original := time.Local
	defer func() { time.Local = original }()
	for _, tc := range cases {
		if got := reflect.TypeOf(tc.fn).In(tc.timeParam); got != float64Type {
			t.Fatalf("%s time parameter is %v, want float64 seconds", tc.name, got)
		}
		time.Local = time.UTC
		want := tc.eval()
		for _, zone := range []*time.Location{time.FixedZone("UTC-8", -8*3600), time.FixedZone("UTC+5:30", 5*3600+1800)} {
			time.Local = zone
			if got := tc.eval(); !reflect.DeepEqual(got, want) {
				t.Fatalf("%s under %s = %x, want %x", tc.name, zone, got, want)
			}
		}
	}
}

func TestRequestOptionTimeFunctionsIgnoreLocalZone(t *testing.T) {
	ionex := orbitalResource[*IONEX](t)(ParseIONEX(readPositioningFixture(t, "ionex/synthetic_2map_7x7.20i")))
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	swTable := orbitalResource[*SpaceWeatherTable](t)(ParseSpaceWeatherCSV([]byte(requestOptionsSWCSV)))
	lenient, err := LenientSpaceWeatherPolicy()
	if err != nil {
		t.Fatal(err)
	}
	exactEpoch := orbitalResource[*ExactEpoch](t)(NewExactEpoch(646_272_000, 0))
	v3Def, err := SPPInputsV3Init()
	if err != nil {
		t.Fatal(err)
	}
	rx := [3]float64{4_484_537.56180868, 550_328.016017378, 4_487_719.615357698}
	var obs []SPPObservation
	for _, sat := range []string{"G08", "G10", "G16", "G18", "G20", "G21", "G26", "G27"} {
		pred, err := sp3.PredictObservables(sat, ECEF{X: rx[0], Y: rx[1], Z: rx[2]}, 646_272_000.0, nil)
		if err != nil {
			t.Fatal(err)
		}
		satClk := 0.0
		if pred.HasSatelliteClock {
			satClk = pred.SatelliteClockS * 299792458.0
		}
		obs = append(obs, SPPObservation{SatelliteID: sat, PseudorangeM: pred.GeometricRangeM - satClk + 15.0})
	}
	v3Def.Base.Base.Observations = obs
	v3Def.Base.Base.TRxJ2000S = 646_272_000.0
	v3Def.Base.Base.TRxSecondOfDayS = 43_200.0
	v3Def.Base.Base.DayOfYear = 176.5
	v3Def.Base.Base.InitialGuess = [4]float64{rx[0] + 10, rx[1] - 10, rx[2] + 5, 0}
	// SP3 has no coefficients.
	if v3Def.Base.Base.KlobucharAlpha, v3Def.Base.Base.KlobucharBeta, err = KlobucharGPS20040101(); err != nil {
		t.Fatal(err)
	}

	epochIn := int64(646232400)
	epochHold := int64(646243200)
	fullPolicy := IONEXSlantPolicy{Coverage: IONEXCoveragePolicyHold, MissingNodes: IONEXMissingNodesRenormalize, Mapping: IONEXMappingSingleLayer}
	instIn := utcNanosClockEpoch(epochIn, 375_000_000)
	instHold := utcNanosClockEpoch(epochHold, 250_000_000)
	degToRad := math.Pi / 180.0
	geo := Geodetic{LatitudeRad: 47.0 * degToRad, LongitudeRad: 11.0 * degToRad, HeightM: 1250.0}
	vmf1 := TropoMappingOptions{Model: TropoMappingModelVMF1, VMF1Ah: 0.00123, VMF1Aw: 0.00056}
	zwdDef, err := DefaultZWDSlantOptions()
	if err != nil {
		t.Fatal(err)
	}
	zwdDef.UnixNanos = 1_700_000_000_000_000_000
	zwdDef.DayOfYear = 185
	rcvXYZ := [3]float64{4_269_993.0, 829_915.0, 4_642_670.0}
	satXYZ := [3]float64{rcvXYZ[0] + 12_000_000.0, rcvXYZ[1] + 8_000_000.0, rcvXYZ[2] + 14_000_000.0}
	tcaStart := JulianDate{Whole: 2459025.0, Fraction: 0.0}
	tcaEnd := JulianDate{Whole: 2459025.0, Fraction: 0.25}
	tcaPC, err := DefaultTCAPCOptionsV2()
	if err != nil {
		t.Fatal(err)
	}
	tcaPC.HardBodyRadiusKm = 0.02
	decayCfg, err := DefaultDecayConfig()
	if err != nil {
		t.Fatal(err)
	}
	decayCfg.Drag = DragParameters{BCFactorM2PerKg: 0.02, CutoffAltitudeKm: 100.0, Weather: SpaceWeather{F107: 150, F107A: 150, Ap: 15}}
	decayCfg.ScanStepS = 30.0
	decayCfg.MaxDurationS = 86_400.0
	decayState := CartesianState{EpochTDBSeconds: 771_724_800.0, PositionKm: [3]float64{6528.137, 0, 0}, VelocityKmPerS: [3]float64{0, 7.814, 0}}

	timeType := reflect.TypeOf(time.Time{})
	cases := []struct {
		name string
		fn   any
		eval func() []uint64
	}{
		{"IONEX.SlantDelayAtHeight", (*IONEX).SlantDelayAtHeight, func() []uint64 {
			v, err := ionex.SlantDelayAtHeight(40, 10, 3000, 0, 10, epochIn, 1575.42e6)
			if err != nil {
				t.Fatal(err)
			}
			return []uint64{math.Float64bits(v)}
		}},
		{"IONEX.SlantDelayWithPolicyAtHeight", (*IONEX).SlantDelayWithPolicyAtHeight, func() []uint64 {
			v, _, err := ionex.SlantDelayWithPolicyAtHeight(40, 10, 3000, 0, 10, epochHold, 1575.42e6, IONEXCoveragePolicyHold)
			if err != nil {
				t.Fatal(err)
			}
			return []uint64{math.Float64bits(v.DelayM)}
		}},
		{"IONEX.SlantDelayWithSlantPolicyAtHeight", (*IONEX).SlantDelayWithSlantPolicyAtHeight, func() []uint64 {
			v, _, err := ionex.SlantDelayWithSlantPolicyAtHeight(40, 10, 3000, 0, 10, epochHold, 1575.42e6, fullPolicy)
			if err != nil {
				t.Fatal(err)
			}
			return []uint64{math.Float64bits(v.DelayM)}
		}},
		{"IONEX.SlantDelayAtInstantAtHeight", (*IONEX).SlantDelayAtInstantAtHeight, func() []uint64 {
			v, _, err := ionex.SlantDelayAtInstantAtHeight(40, 10, 3000, 0, 10, instIn, 1575.42e6)
			if err != nil {
				t.Fatal(err)
			}
			return []uint64{math.Float64bits(v)}
		}},
		{"IONEX.SlantDelayAtInstantWithPolicyAtHeight", (*IONEX).SlantDelayAtInstantWithPolicyAtHeight, func() []uint64 {
			v, err := ionex.SlantDelayAtInstantWithPolicyAtHeight(40, 10, 3000, 0, 10, instHold, 1575.42e6, fullPolicy)
			if err != nil || !v.IsOK {
				t.Fatalf("row=%+v err=%v", v, err)
			}
			return []uint64{math.Float64bits(v.Evaluation.DelayM)}
		}},
		{"TropoZWDDelayXYZ", TropoZWDDelayXYZ, func() []uint64 {
			v, err := TropoZWDDelayXYZ(zwdDef, satXYZ, rcvXYZ, nil)
			if err != nil {
				t.Fatal(err)
			}
			return []uint64{math.Float64bits(v)}
		}},
		{"TropoMappingFactorsWithOptions", TropoMappingFactorsWithOptions, func() []uint64 {
			v, err := TropoMappingFactorsWithOptions(12*degToRad, geo, GPST, 2459025.0, 0.25, &vmf1)
			if err != nil {
				t.Fatal(err)
			}
			return []uint64{math.Float64bits(v.Dry), math.Float64bits(v.Wet)}
		}},
		{"TropoMappingFactorsCheckedWithOptions", TropoMappingFactorsCheckedWithOptions, func() []uint64 {
			v, _, err := TropoMappingFactorsCheckedWithOptions(12*degToRad, geo, GPST, 2459025.0, 0.25, &vmf1)
			if err != nil {
				t.Fatal(err)
			}
			return []uint64{math.Float64bits(v.Dry), math.Float64bits(v.Wet)}
		}},
		{"SolveSPPV3AtExactEpoch", SolveSPPV3AtExactEpoch, func() []uint64 {
			h, err := SolveSPPV3AtExactEpoch(EphemerisSourceFromSP3(sp3), v3Def, exactEpoch)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = h.Close() }()
			sol, err := h.Solution()
			if err != nil {
				t.Fatal(err)
			}
			return []uint64{math.Float64bits(sol.PositionM[0]), math.Float64bits(sol.ReceiverClockS)}
		}},
		{"FindTCAConjunctionsV2", FindTCAConjunctionsV2, func() []uint64 {
			hits, err := FindTCAConjunctionsV2(requestOptionsTCAP1, requestOptionsTCAP2, requestOptionsTCAS1, requestOptionsTCAS2, tcaStart, tcaEnd, nil, tcaPC)
			if err != nil {
				t.Fatal(err)
			}
			return []uint64{math.Float64bits(hits[0].CollisionProbability.PC)}
		}},
		{"ScreenTCAConjunctionsFromTLECatalogV2", ScreenTCAConjunctionsFromTLECatalogV2, func() []uint64 {
			hits, err := ScreenTCAConjunctionsFromTLECatalogV2(requestOptionsTCAP1, requestOptionsTCAP2, []TCATLEPair{{Line1: requestOptionsTCAS1, Line2: requestOptionsTCAS2}}, tcaStart, tcaEnd, 1e9, nil, tcaPC)
			if err != nil {
				t.Fatal(err)
			}
			return []uint64{math.Float64bits(hits[0].Conjunction.CollisionProbability.PC)}
		}},
		{"EstimateDecayWithSpaceWeatherTableAndPolicy", EstimateDecayWithSpaceWeatherTableAndPolicy, func() []uint64 {
			est, err := EstimateDecayWithSpaceWeatherTableAndPolicy(decayState, decayCfg, swTable, &lenient)
			if err != nil {
				t.Fatal(err)
			}
			return []uint64{math.Float64bits(est.TimeToDecayS)}
		}},
		{"EstimateDecayWithSourcePolicyAndContext", EstimateDecayWithSourcePolicyAndContext, func() []uint64 {
			est, err := EstimateDecayWithSourcePolicyAndContext(decayState, decayCfg, swTable, &lenient, nil)
			if err != nil {
				t.Fatal(err)
			}
			return []uint64{math.Float64bits(est.TimeToDecayS)}
		}},
	}
	original := time.Local
	defer func() { time.Local = original }()
	for _, tc := range cases {
		ft := reflect.TypeOf(tc.fn)
		for i := 0; i < ft.NumIn(); i++ {
			if ft.In(i) == timeType {
				t.Fatalf("%s parameter %d is time.Time; expected numeric or explicit-scale epoch", tc.name, i)
			}
		}
		time.Local = time.UTC
		want := tc.eval()
		for _, zone := range []*time.Location{time.FixedZone("UTC-8", -8*3600), time.FixedZone("UTC+5:30", 5*3600+1800)} {
			time.Local = zone
			if got := tc.eval(); !reflect.DeepEqual(got, want) {
				t.Fatalf("%s under %s = %x, want %x", tc.name, zone, got, want)
			}
		}
	}
}
