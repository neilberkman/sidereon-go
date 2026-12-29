//go:build cgo

package sidereon

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestStationTideRefusesDateAndTimeFieldsThatDoNotFit(t *testing.T) {
	station := [3]float64{4075578.385, 931852.890, 4801570.154}
	valid := StationTideEpoch{Year: 2024, Month: 1, Day: 1}
	later := StationTideEpoch{Year: 2024, Month: 6, Day: 15, Hour: 12}
	fields := []struct {
		name    string
		at      func(*StationTideEpoch) *int
		refused []int
		bounds  string
	}{
		{"month", func(epoch *StationTideEpoch) *int { return &epoch.Month }, []int{-256, -255, -1, 256, 257}, "0 to 255"},
		{"day", func(epoch *StationTideEpoch) *int { return &epoch.Day }, []int{-256, -255, -1, 256, 257}, "0 to 255"},
		{"hour", func(epoch *StationTideEpoch) *int { return &epoch.Hour }, []int{-256, -255, -1, 256, 257}, "0 to 255"},
		{"minute", func(epoch *StationTideEpoch) *int { return &epoch.Minute }, []int{-256, -255, -1, 256, 257}, "0 to 255"},
		{"year", func(epoch *StationTideEpoch) *int { return &epoch.Year }, nil, "-2147483648 to 2147483647"},
	}
	first, err := StationTideDisplace(station, valid, StationTideOptions{})
	if err != nil {
		t.Fatal(err)
	}
	last, err := StationTideDisplace(station, later, StationTideOptions{})
	if err != nil {
		t.Fatal(err)
	}
	// batch puts the epoch between two valid ones and returns its row.
	batch := func(epoch StationTideEpoch) StationTideBatchRow {
		t.Helper()
		rows, err := StationTideDisplaceBatch(station, []StationTideEpoch{valid, epoch, later}, StationTideOptions{})
		if err != nil || len(rows) != 3 {
			t.Fatalf("batch with %+v: %d rows, error %v", epoch, len(rows), err)
		}
		if rows[0].Displacement != first || rows[2].Displacement != last || rows[0].Error != nil || rows[2].Error != nil {
			t.Errorf("batch with %+v: the other rows are %+v and %+v", epoch, rows[0], rows[2])
		}
		return rows[1]
	}
	for _, field := range fields {
		values := field.refused
		if strconv.IntSize == 64 {
			values = append(values, math.MinInt, math.MaxInt)
		}
		for _, value := range values {
			epoch := valid
			*field.at(&epoch) = value
			got, err := StationTideDisplace(station, epoch, StationTideOptions{})
			row := batch(epoch)
			var tide *StationTideError
			if got != (StationTideDisplacement{}) || !errors.As(err, &tide) || !reflect.DeepEqual(tide, row.Error) {
				t.Fatalf("%s %d: displacement %v, error %v, in its row %v", field.name, value, got, err, row.Error)
			}
			var status *StatusError
			text := fmt.Sprintf("%s %d is not from %s", field.name, value, field.bounds)
			if !strings.HasSuffix(err.Error(), text) || !errors.As(err, &status) || status.Code != StatusInvalidArgument {
				t.Errorf("%s %d: error %q", field.name, value, err)
			}
			if tide.Kind != 1 || tide.InputKind != 5 || !tide.HasField || tide.Field != field.name || !tide.HasReason {
				t.Errorf("%s %d: error %+v", field.name, value, tide)
			}
			if row.Status != uint32(StatusInvalidArgument) || row.Displacement != (StationTideDisplacement{}) {
				t.Errorf("%s %d: row %+v", field.name, value, row)
			}
		}
	}
	// What fits is left to the engine.
	for _, epoch := range []StationTideEpoch{
		{Year: 2024, Month: 13, Day: 1},
		{Year: 2024, Month: 255, Day: 1},
		{Year: 2024, Day: 1},
		{Year: 2024, Month: 2, Day: 30},
		{Year: 2024, Month: 1, Day: 1, Hour: 24},
		{Year: 2024, Month: 1, Day: 1, Minute: 60},
	} {
		_, err := StationTideDisplace(station, epoch, StationTideOptions{})
		row := batch(epoch)
		if err == nil || row.Error == nil || row.Error.Field != "civil datetime" || row.Status != uint32(StatusInvalidArgument) {
			t.Errorf("%+v: error %v, row %+v", epoch, err, row)
		}
	}
	end := StationTideEpoch{Year: 2024, Month: 12, Day: 31, Hour: 23, Minute: 59, Second: 59}
	if _, err := StationTideDisplace(station, end, StationTideOptions{}); err != nil {
		t.Errorf("the last second of a year: %v", err)
	}
}

func TestStationTideBatchOfRefusedEpochsAlone(t *testing.T) {
	station := [3]float64{4075578.385, 931852.890, 4801570.154}
	epochs := []StationTideEpoch{{Year: 2024, Month: 256, Day: 1}, {Year: 2024, Month: 1, Day: -1}}
	rows, err := StationTideDisplaceBatch(station, epochs, StationTideOptions{})
	if err != nil || len(rows) != 2 || rows[0].Error == nil || rows[1].Error == nil {
		t.Fatalf("rows %+v, error %v", rows, err)
	}
	if rows[0].Error.Field != "month" || rows[1].Error.Field != "day" {
		t.Errorf("fields %q and %q", rows[0].Error.Field, rows[1].Error.Field)
	}
}
