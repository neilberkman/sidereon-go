//go:build cgo

package sidereon

import (
	"math"
	"strings"
	"testing"
)

func TestStationTideRefusesDateAndTimeFieldsThatDoNotFit(t *testing.T) {
	station := [3]float64{4075578.385, 931852.890, 4801570.154}
	valid := StationTideEpoch{Year: 2024, Month: 1, Day: 1}
	fields := []struct {
		name string
		at   func(*StationTideEpoch) *int
	}{
		{"month", func(epoch *StationTideEpoch) *int { return &epoch.Month }},
		{"day", func(epoch *StationTideEpoch) *int { return &epoch.Day }},
		{"hour", func(epoch *StationTideEpoch) *int { return &epoch.Hour }},
		{"minute", func(epoch *StationTideEpoch) *int { return &epoch.Minute }},
	}
	want, err := StationTideDisplace(station, valid, StationTideOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range fields {
		// 13 months, 32 days, 24 hours and 60 minutes fit, and the engine refuses them.
		for _, value := range []int{math.MinInt, -256, -255, -1, 60, 255, 256, 257, 1<<32 + 1, math.MaxInt} {
			epoch := valid
			*field.at(&epoch) = value
			fits := value >= 0 && value <= math.MaxUint8
			got, err := StationTideDisplace(station, epoch, StationTideOptions{})
			if err == nil || got != (StationTideDisplacement{}) {
				t.Errorf("%s %d: displacement %v, error %v; want an error", field.name, value, got, err)
			} else if !fits && !strings.Contains(err.Error(), "station tide "+field.name) {
				t.Errorf("%s %d: error %q does not name the field", field.name, value, err)
			}
			rows, err := StationTideDisplaceBatch(station, []StationTideEpoch{valid, epoch}, StationTideOptions{})
			if !fits {
				if err == nil || rows != nil {
					t.Errorf("%s %d: batch gives %v, error %v; want an error", field.name, value, rows, err)
				}
				continue
			}
			if err != nil || len(rows) != 2 || rows[0].Displacement != want || rows[0].Error != nil || rows[1].Error == nil {
				t.Errorf("%s %d: batch gives %+v, error %v; want the error in its row", field.name, value, rows, err)
			}
		}
	}
	last := StationTideEpoch{Year: 2024, Month: 12, Day: 31, Hour: 23, Minute: 59, Second: 59}
	if _, err := StationTideDisplace(station, last, StationTideOptions{}); err != nil {
		t.Errorf("the last second of a year: %v", err)
	}
}
