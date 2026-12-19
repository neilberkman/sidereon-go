//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func loadIGSMetadataFixture(t *testing.T) *SatelliteMetadata {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "sat_metadata", "igs_satellite_metadata.snx"))
	if err != nil {
		t.Fatalf("read IGS metadata fixture: %v", err)
	}
	md, err := ParseSatelliteMetadata(raw)
	if err != nil {
		t.Fatalf("ParseSatelliteMetadata: %v", err)
	}
	t.Cleanup(func() { _ = md.Close() })
	return md
}

func TestSatMetadataValueHelpers(t *testing.T) {
	svn, err := NewSVN(GNSSSystemGPS, 74)
	if err != nil {
		t.Fatalf("NewSVN: %v", err)
	}
	formatted, err := svn.Format()
	if err != nil {
		t.Fatalf("SVN.Format: %v", err)
	}
	if formatted != "G074" {
		t.Fatalf("SVN.Format = %q, want G074", formatted)
	}
	parsed, err := ParseSVN(formatted)
	if err != nil || parsed != svn {
		t.Fatalf("ParseSVN(%q) = %+v, %v; want %+v", formatted, parsed, err, svn)
	}

	ep, err := MetadataEpochFromCalendar(2024, 1, 1, 43200)
	if err != nil {
		t.Fatalf("MetadataEpochFromCalendar: %v", err)
	}
	ep2, err := NewMetadataEpoch(2024, 1, 43200)
	if err != nil || ep2 != ep {
		t.Fatalf("NewMetadataEpoch = %+v, %v; want %+v", ep2, err, ep)
	}
	yr, mo, da, err := ep.CalendarDate()
	if err != nil || yr != 2024 || mo != 1 || da != 1 {
		t.Fatalf("CalendarDate = (%d,%d,%d), %v", yr, mo, da, err)
	}
	epStr, err := ep.Format()
	if err != nil {
		t.Fatalf("MetadataEpoch.Format: %v", err)
	}
	epParsed, err := ParseMetadataEpoch(epStr)
	if err != nil || epParsed != ep {
		t.Fatalf("ParseMetadataEpoch(%q) = %+v, %v", epStr, epParsed, err)
	}
	unixUS, err := ep.ToUTCUnixMicros()
	if err != nil {
		t.Fatalf("ToUTCUnixMicros: %v", err)
	}
	// 2024-01-01T12:00:00Z = 1704110400 seconds = 1704110400000000 us
	if unixUS != 1704110400_000000 {
		t.Fatalf("ToUTCUnixMicros = %d, want 1704110400000000", unixUS)
	}
	epFromUnix, err := MetadataEpochFromUTCUnixMicros(unixUS)
	if err != nil || epFromUnix != ep {
		t.Fatalf("MetadataEpochFromUTCUnixMicros = %+v, %v; want %+v", epFromUnix, err, ep)
	}

	start, err := NewMetadataEpoch(2023, 1, 0)
	if err != nil {
		t.Fatalf("start epoch: %v", err)
	}
	end, err := NewMetadataEpoch(2025, 1, 0)
	if err != nil {
		t.Fatalf("end epoch: %v", err)
	}
	v := MetadataValidity{HasStart: true, Start: start, HasEnd: true, End: end}
	inside, err := v.Contains(ep)
	if err != nil || !inside {
		t.Fatalf("Contains(inside) = %v, %v; want true", inside, err)
	}
	outside, err := v.Contains(end)
	if err != nil || outside {
		t.Fatalf("Contains(end) = %v, %v; want false (half-open)", outside, err)
	}
}

func TestSatMetadataIGSSinexQueriesAndDatedCatalog(t *testing.T) {
	md := loadIGSMetadataFixture(t)

	hdr, err := md.Header()
	if err != nil {
		t.Fatalf("Header: %v", err)
	}
	if hdr.FileAgency == "" || hdr.Version == "" {
		t.Fatalf("unexpected empty SINEX header fields: %+v", hdr)
	}

	idCount, err := md.IdentifierCount()
	if err != nil {
		t.Fatalf("IdentifierCount: %v", err)
	}
	if idCount != 297 {
		t.Fatalf("IdentifierCount = %d, want 297", idCount)
	}
	firstID, err := md.IdentifierAt(0)
	if err != nil {
		t.Fatalf("IdentifierAt(0): %v", err)
	}
	if firstID.COSPARID == "" {
		t.Fatalf("first identifier missing COSPAR ID: %+v", firstID)
	}
	idx, ok, err := md.IdentifierIndex(firstID.SVN)
	if err != nil || !ok || idx != 0 {
		t.Fatalf("IdentifierIndex(%+v) = %d, %v, %v; want 0, true, nil", firstID.SVN, idx, ok, err)
	}

	ep, err := MetadataEpochFromCalendar(2024, 1, 1, 0)
	if err != nil {
		t.Fatalf("MetadataEpochFromCalendar: %v", err)
	}
	svn, ok, err := md.SVNAt("G04", ep)
	if err != nil || !ok {
		t.Fatalf("SVNAt(G04, 2024-01-01) = %+v, %v, %v", svn, ok, err)
	}
	if svn.System != GNSSSystemGPS || svn.Number != 74 {
		t.Fatalf("G04 SVN at 2024-01-01 = %+v, want G074", svn)
	}
	prn, ok, err := md.PRNAt(svn, ep)
	if err != nil || !ok || prn != "G04" {
		t.Fatalf("PRNAt(G074, 2024-01-01) = %q, %v, %v; want G04", prn, ok, err)
	}

	cospar, ok, err := md.COSPARID(svn)
	if err != nil || !ok || cospar == "" {
		t.Fatalf("COSPARID(G074) = %q, %v, %v", cospar, ok, err)
	}
	svnByCospar, ok, err := md.SVNForCOSPARID(cospar)
	if err != nil || !ok || svnByCospar != svn {
		t.Fatalf("SVNForCOSPARID(%q) = %+v, %v, %v", cospar, svnByCospar, ok, err)
	}
	norad, ok, err := md.NORADID(svn)
	if err != nil || !ok || norad != 43873 {
		t.Fatalf("NORADID(G074) = %d, %v, %v; want 43873", norad, ok, err)
	}
	svnByNorad, ok, err := md.SVNForNORADID(norad)
	if err != nil || !ok || svnByNorad != svn {
		t.Fatalf("SVNForNORADID(%d) = %+v, %v, %v", norad, svnByNorad, ok, err)
	}
	block, ok, err := md.Block(svn)
	if err != nil || !ok || block == "" {
		t.Fatalf("Block(G074) = %q, %v, %v", block, ok, err)
	}
	if _, _, err := md.LaunchDate(svn); err != nil {
		t.Fatalf("LaunchDate(G074): %v", err)
	}
	if _, _, err := md.DecommissionEpoch(svn); err != nil {
		t.Fatalf("DecommissionEpoch(G074): %v", err)
	}

	mass, hasMass, err := md.MassKgAt(svn, ep)
	if err != nil || !hasMass || math.Float64bits(mass) != 0x40a0e20000000000 {
		t.Fatalf("MassKgAt(G074) = %v (0x%016x), %v, %v; want 0x40a0e20000000000", mass, math.Float64bits(mass), hasMass, err)
	}
	com, hasCOM, err := md.CenterOfMassAt(svn, ep)
	if err != nil || !hasCOM || math.Float64bits(com[0]) != 0 || math.Float64bits(com[1]) != 0 || math.Float64bits(com[2]) != 0 {
		t.Fatalf("CenterOfMassAt(G074) = %v, %v, %v", com, hasCOM, err)
	}
	if _, _, err := md.TxPowerWAt(svn, ep); err != nil {
		t.Fatalf("TxPowerWAt(G074): %v", err)
	}

	// Bulk block queries
	prns, err := md.PRNAssignments()
	if err != nil || len(prns) < 100 {
		t.Fatalf("PRNAssignments len=%d err=%v", len(prns), err)
	}
	slots, err := md.OrbitalSlots()
	if err != nil || len(slots) == 0 {
		t.Fatalf("OrbitalSlots len=%d err=%v", len(slots), err)
	}
	slotIdx, hasSlot, err := md.OrbitalSlotAt(svn, ep)
	if err != nil || !hasSlot || slotIdx < 0 || slotIdx >= len(slots) {
		t.Fatalf("OrbitalSlotAt(G074) = %d, %v, %v", slotIdx, hasSlot, err)
	}
	chans, err := md.FrequencyChannels()
	if err != nil || len(chans) == 0 {
		t.Fatalf("FrequencyChannels len=%d err=%v", len(chans), err)
	}
	// Check GLONASS frequency channel query on first channel's SVN & start epoch
	chanEpoch := chans[0].Validity.Start
	if !chans[0].Validity.HasStart {
		chanEpoch = ep
	}
	if _, _, err := md.FrequencyChannelAt(chans[0].SVN, chanEpoch); err != nil {
		t.Fatalf("FrequencyChannelAt: %v", err)
	}
	masses, err := md.Masses()
	if err != nil || len(masses) == 0 {
		t.Fatalf("Masses len=%d err=%v", len(masses), err)
	}
	coms, err := md.CentersOfMass()
	if err != nil || len(coms) == 0 {
		t.Fatalf("CentersOfMass len=%d err=%v", len(coms), err)
	}
	eccs, err := md.Eccentricities()
	if err != nil || len(eccs) == 0 {
		t.Fatalf("Eccentricities len=%d err=%v", len(eccs), err)
	}
	eccIdx, err := md.EccentricitiesOf(svn)
	if err != nil || len(eccIdx) == 0 {
		t.Fatalf("EccentricitiesOf(G074) len=%d err=%v", len(eccIdx), err)
	}
	powers, err := md.TransmitPowers()
	if err != nil || len(powers) == 0 {
		t.Fatalf("TransmitPowers len=%d err=%v", len(powers), err)
	}
	otherCount, err := md.OtherBlockCount()
	if err != nil {
		t.Fatalf("OtherBlockCount: %v", err)
	}
	for i := 0; i < otherCount; i++ {
		if _, err := md.OtherBlock(i); err != nil {
			t.Fatalf("OtherBlock(%d): %v", i, err)
		}
	}

	hist, err := md.PRNHistory("G04")
	if err != nil || len(hist) == 0 {
		t.Fatalf("PRNHistory(G04) len=%d err=%v", len(hist), err)
	}
	s2019, err := NewMetadataEpoch(2019, 1, 0)
	if err != nil {
		t.Fatalf("2019 epoch: %v", err)
	}
	s2020, err := NewMetadataEpoch(2020, 1, 0)
	if err != nil {
		t.Fatalf("2020 epoch: %v", err)
	}
	reassignments, err := md.PRNReassignments(s2019, s2020)
	if err != nil || len(reassignments) != 8 {
		t.Fatalf("PRNReassignments(2019..2020) len=%d err=%v; want 8", len(reassignments), err)
	}

	idBySVN, ok, err := md.IdentityAt(svn, ep)
	if err != nil || !ok || idBySVN.PRN != "G04" || !idBySVN.HasMassKg || math.Float64bits(idBySVN.MassKg) != math.Float64bits(mass) {
		t.Fatalf("IdentityAt(G074) = %+v, %v, %v", idBySVN, ok, err)
	}
	idByPRN, ok, err := md.IdentityForPRNAt("G04", ep)
	if err != nil || !ok || idByPRN.SVN != svn || idByPRN.NORADID != norad {
		t.Fatalf("IdentityForPRNAt(G04) = %+v, %v, %v", idByPRN, ok, err)
	}

	list, err := md.SatellitesAt(ep)
	if err != nil {
		t.Fatalf("SatellitesAt: %v", err)
	}
	defer func() { _ = list.Close() }()
	listCount, err := list.Count()
	if err != nil || listCount < 80 {
		t.Fatalf("SatelliteIdentityList.Count = %d, %v", listCount, err)
	}
	allSats, err := list.All()
	if err != nil || len(allSats) != listCount {
		t.Fatalf("SatelliteIdentityList.All len=%d want %d err=%v", len(allSats), listCount, err)
	}

	// Dated constellation catalog + merge overlay
	dated, err := ConstellationFromSatMetadataAt(GNSSSystemGPS, md, ep)
	if err != nil {
		t.Fatalf("ConstellationFromSatMetadataAt: %v", err)
	}
	defer func() { _ = dated.Close() }()
	catEpoch, hasCatEpoch, err := dated.Epoch()
	if err != nil || !hasCatEpoch || catEpoch != ep {
		t.Fatalf("DatedCatalog.Epoch = %+v, %v, %v", catEpoch, hasCatEpoch, err)
	}
	recCount, err := dated.RecordCount()
	if err != nil || recCount != 32 {
		t.Fatalf("DatedCatalog.RecordCount = %d, %v; want 32", recCount, err)
	}
	records, err := dated.Records()
	if err != nil || len(records) != recCount {
		t.Fatalf("DatedCatalog.Records len=%d want %d err=%v", len(records), recCount, err)
	}
	if records[0].Metadata == nil {
		t.Fatalf("DatedCatalog record[0] missing Metadata source: %+v", records[0])
	}
	if _, err := dated.WithoutNORADID(); err != nil {
		t.Fatalf("DatedCatalog.WithoutNORADID: %v", err)
	}

	plain, err := dated.ToConstellation()
	if err != nil {
		t.Fatalf("DatedCatalog.ToConstellation: %v", err)
	}
	defer func() { _ = plain.Close() }()
	overlay, err := plain.MergeSatMetadataAt(md, ep)
	if err != nil {
		t.Fatalf("Constellation.MergeSatMetadataAt: %v", err)
	}
	defer func() { _ = overlay.Close() }()
	overlayCount, err := overlay.RecordCount()
	if err != nil || overlayCount != recCount {
		t.Fatalf("overlay RecordCount = %d, want %d, err=%v", overlayCount, recCount, err)
	}

	// Error typing: invalid SINEX populates SatMetadataError
	if _, err := ParseSatelliteMetadata([]byte("not a sinex file\n")); err == nil {
		t.Fatal("expected error for invalid SINEX")
	} else {
		var smErr *SatMetadataError
		if !errors.As(err, &smErr) {
			t.Fatalf("expected *SatMetadataError, got %T: %v", err, err)
		}
	}

	// Closed handles return ErrClosed
	if err := overlay.Close(); err != nil {
		t.Fatalf("overlay.Close: %v", err)
	}
	if _, err := overlay.RecordCount(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed DatedCatalog.RecordCount = %v, want ErrClosed", err)
	}
	if err := list.Close(); err != nil {
		t.Fatalf("list.Close: %v", err)
	}
	if _, err := list.Count(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SatelliteIdentityList.Count = %v, want ErrClosed", err)
	}
}

func TestSatMetadataPRNHistoryPreservesComments(t *testing.T) {
	md := loadIGSMetadataFixture(t)

	allPRNs, err := md.PRNAssignments()
	if err != nil {
		t.Fatalf("PRNAssignments: %v", err)
	}
	expectedByLine := make(map[int]PRNAssignment)
	for _, row := range allPRNs {
		if row.PRN == "G13" {
			expectedByLine[row.Line] = row
		}
	}
	if len(expectedByLine) == 0 {
		t.Fatal("expected G13 rows in PRNAssignments")
	}

	hist, err := md.PRNHistory("G13")
	if err != nil {
		t.Fatalf("PRNHistory(G13): %v", err)
	}
	if len(hist) != len(expectedByLine) {
		t.Fatalf("PRNHistory(G13) len = %d, want %d", len(hist), len(expectedByLine))
	}
	nonEmptyComments := 0
	for _, row := range hist {
		want, ok := expectedByLine[row.Line]
		if !ok {
			t.Fatalf("unexpected PRNHistory line %d not in PRNAssignments", row.Line)
		}
		if row != want {
			t.Fatalf("PRNHistory(G13) line %d = %+v, want %+v", row.Line, row, want)
		}
		if row.Comment != "" {
			nonEmptyComments++
		}
	}
	if nonEmptyComments == 0 {
		t.Fatal("expected at least one G13 PRNHistory entry with a non-empty Comment")
	}
}
