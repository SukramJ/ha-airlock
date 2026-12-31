// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact_test

import (
	"encoding/json"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/redact"
)

// A pair of coordinates goes from every result: under a key that names a
// place however rough it is, anywhere else where it is written to a
// hundred metres or finer. Versions, addresses, ranges, sizes and an
// ordinary pair of numbers stay.
func TestJSONRemovesAPositionWhateverItStandsUnder(t *testing.T) {
	t.Parallel()
	const m = `"[redacted]"`
	for in, want := range map[string]string{
		`{"origin":"52.1,4.3"}`:                          `{"origin":` + m + `}`,
		`{"destination":"52.1 / 4.3"}`:                   `{"destination":` + m + `}`,
		`{"homeLocation":"at 52.1, 4.3"}`:                `{"homeLocation":"at [redacted]"}`,
		`{"location":[52.1,4.3]}`:                        `{"location":` + m + `}`,
		`{"coordinates":[13.4,52.5,34]}`:                 `{"coordinates":` + m + `}`,
		`{"coordinates":[[13.4,52.5],[13.5,52.6]]}`:      `{"coordinates":[` + m + `,` + m + `]}`,
		`{"locations":["52.1,4.3"]}`:                     `{"locations":[` + m + `]}`,
		`{"state":"52.5200,13.4050"}`:                    `{"state":` + m + `}`,
		`{"state":"(-33.8688; 151.2093)"}`:               `{"state":"([redacted])"}`,
		`{"state":"52.52, 13.405"}`:                      `{"state":` + m + `}`,
		`{"note":"seen at 52.52001° N, 13.40495° E."}`:   `{"note":"seen at [redacted]."}`,
		`{"url":"https://m.example/?q=52.5200,13.4050"}`: `{"url":"https://m.example/?q=[redacted]"}`,
		`{"place":{"lat":52.5,"lng":13.4,"name":"x"}}`:   `{"place":{"lat":` + m + `,"lng":` + m + `,"name":"x"}}`,
	} {
		if out, n, err := redact.JSON(json.RawMessage(in)); err != nil || string(out) != want || n == 0 {
			t.Errorf("%s: %s (%d, %v), want %s", in, out, n, err, want)
		}
	}
	for _, in := range []string{
		`{"state":"21.5, 22.0"}`, `{"state":"21.55 / 22.05"}`, `{"range":"10.125 - 20.250"}`,
		`{"versions":"2026.12.0, 1.2.345"}`, `{"versions":"1.123, 2.345.6"}`,
		`{"addresses":"192.168.1.100 10.0.0.100"}`, `{"addresses":"192.168.1.1, 10.0.0.1"}`,
		`{"xy":"0.3127, 0.3290"}`, `{"xy_color":[0.3127,0.329]}`, `{"power":"21.125, 22.125kWh"}`,
		`{"pressure":"20.5, 1013.253"}`, `{"hs_color":[30.123,70.5]}`, `{"location":"Garden 2.1"}`,
		`{"location":"home"}`, `{"location":[1200.5,300]}`, `{"allocation":[52.1,4.3]}`, `{"size":"1.500x2.250"}`,
		`{"state":"2026-12-31 10:00:21.123 45.5"}`, `{"lat":"Latvian"}`, `{"state":"52,123 13,456"}`,
	} {
		if out, n, err := redact.JSON(json.RawMessage(in)); err != nil || n != 0 {
			t.Errorf("%s: %s (%d, %v), want it as it was", in, out, n, err)
		}
	}
}

// An integration that has no name for a place titles its entry with the
// position, and Core logs the title unquoted
// (homeassistant/config_entries.py:789 @357c709e39a).
func TestLogTextRemovesAPosition(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"Error setting up entry 52.1,4.3 for buienradar":    "Error setting up entry [redacted] for buienradar",
		"Error setting up entry 52.1, -4.3 for weatherkit":  "Error setting up entry [redacted] for weatherkit",
		"Peers 192.168.1.1, 10.0.0.1 run 1.2.3, 4.5.6":      "Peers 192.168.1.1, 10.0.0.1 run 1.2.3, 4.5.6",
		"Update took 1.5 / 2.5 seconds between 0.5 and 9.5": "Update took 1.5 / 2.5 seconds between 0.5 and 9.5",
	} {
		if got, _ := redact.LogText("homeassistant.config_entries", in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}
