//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

const recordsTable = "STR;MOUNT;ID;RTCM 3;1004(1);2;GPS;NET;USA;40.1;-105.2;1;0;gen;none;B;N;9600;misc\r\n" +
	"CAS;caster.example.test;2101;Caster;Op;0;USA;40.0;-105.0;backup.example.test;;cas;misc\r\n" +
	"NET;NET;Op;D;Y;https://net;https://str;https://reg;net misc\r\nXYZ;one;;three\r\nENDSOURCETABLE\r\n"

func TestEveryRecordOfASourcetableIsReadable(t *testing.T) {
	table := orbitalResource[*NTRIPSourcetable](t)(ParseNTRIPSourcetable([]byte(recordsTable)))
	casters := orbitalResult[[]NTRIPCaster](t)(table.Casters())
	wantCaster := NTRIPCaster{
		RecordIndex: 1, Host: "caster.example.test", HasPort: true, Port: 2101, Identifier: "Caster", Operator: "Op", HasNMEARequired: true, Country: "USA",
		HasLatitudeDeg: true, LatitudeDeg: 40, HasLongitudeDeg: true, LongitudeDeg: -105, FallbackHost: "backup.example.test", Misc: "cas;misc",
	}
	if !reflect.DeepEqual(casters, []NTRIPCaster{wantCaster}) {
		t.Errorf("casters %+v, want %+v", casters, wantCaster)
	}
	networks := orbitalResult[[]NTRIPNetwork](t)(table.Networks())
	wantNetwork := NTRIPNetwork{
		RecordIndex: 2, Identifier: "NET", Operator: "Op", Authentication: NTRIPSourcetableAuthDigest, HasFee: true, Fee: true,
		WebNetwork: "https://net", WebStreams: "https://str", WebRegistration: "https://reg", Misc: "net misc",
	}
	if !reflect.DeepEqual(networks, []NTRIPNetwork{wantNetwork}) {
		t.Errorf("networks %+v, want %+v", networks, wantNetwork)
	}
	records := orbitalResult[[]NTRIPRecord](t)(table.Records())
	lines := strings.Split(recordsTable, "\r\n")
	if len(records) != 4 {
		t.Fatalf("%d records", len(records))
	}
	for i, kind := range []NTRIPRecordKind{NTRIPRecordStream, NTRIPRecordCaster, NTRIPRecordNetwork, NTRIPRecordOther} {
		// Numbers are written in their shortest form.
		want := strings.Replace(lines[i], ";40.0;-105.0;", ";40;-105;", 1)
		if got := strings.Join(records[i].Fields, ";"); records[i].Kind != kind || got != want {
			t.Errorf("record %d is %d %q, want %d %q", i, records[i].Kind, got, kind, want)
		}
	}
	_ = table.Close()
	for name, err := range map[string]error{"casters": second(table.Casters()), "networks": second(table.Networks()), "records": second(table.Records())} {
		if !errors.Is(err, ErrClosed) {
			t.Errorf("%s of a closed table: %v", name, err)
		}
	}
}

func TestPositionMessageOfAClient(t *testing.T) {
	position := NTRIPGGAPosition{LatitudeDeg: 40.1, LongitudeDeg: -105.2, HeightM: 1600, FixQuality: 1, Satellites: 10, HDOP: 1}
	line := string(orbitalResult[[]byte](t)(FormatNTRIPGGA(position, 45319)))
	if !strings.HasPrefix(line, "$GPGGA,123519.00,4006.0") || !strings.HasSuffix(line, "\r\n") || !strings.Contains(line, ",W,1,10,1.0") {
		t.Errorf("position message %q", line)
	}
	position.LatitudeDeg = 95
	requireStatusCode(t, "latitude", second(FormatNTRIPGGA(position, 45319)), StatusInvalidArgument)
}
