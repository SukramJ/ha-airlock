// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact

import (
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// A position is a pair of coordinates in degrees. It is removed for every
// caller, whichever key it stands under: a travel-time sensor holds a
// tracker's as "lat,lon" under origin and destination
// (waze_travel_time/sensor.py:80-81, google_travel_time/sensor.py:168-182
// @7cabde12812), and an integration that has no name for a place titles its
// entry with one (components/buienradar/config_flow.py:106,
// components/weatherkit/config_flow.py:101 @357c709e39a), which Core logs
// when the setup fails (homeassistant/config_entries.py:789).

// pair is two decimal numbers and what may stand between and beside the
// two of a position: a degree sign, a letter of the compass, a separator.
var pair = regexp.MustCompile(`([-+]?\d{1,3}\.\d+)(?:\s?°)?(?:\s?[NSEWnsew]\b)?(\s*[,;/]\s*|\s+)([-+]?\d{1,3}\.\d+)(?:\s?°)?(?:\s?[NSEWnsew]\b)?`)

// fineDigits are the decimals from which a pair counts as a position where
// nothing else says so: a hundred metres. One of the two numbers has to have
// them, since a number is written without its last zeros.
const fineDigits = 3

// how a text is read for positions.
type reading int

const (
	// fine takes a pair written to fineDigits: any text.
	fine reading = iota
	// listed takes any pair with a comma or a semicolon as well: a line of
	// a log, where the integrations put a title.
	listed
	// placed takes any pair: a text that is known to name a place.
	placed
)

// Positions returns a text that names a place, a title among them, with
// every pair of coordinates replaced, however rough, and how many were.
func Positions(s string) (clean string, redactions int) {
	return positions(s, placed)
}

// positions replaces the positions in s. The numbers of an address or a
// version are joined by a dot, a size has a unit and a range a dash: none
// of them is one. Nor is a pair no place on earth has, and one with both
// numbers below one, a colour's share: there is no land.
func positions(s string, as reading) (clean string, redactions int) {
	var b strings.Builder
	done := 0
	for at := 0; ; {
		m := pair.FindStringSubmatchIndex(s[at:])
		if m == nil {
			break
		}
		for i := range m {
			m[i] += at
		}
		first, sep, second := s[m[2]:m[3]], s[m[4]:m[5]], s[m[6]:m[7]]
		rough := as == placed || as == listed && strings.ContainsAny(sep, ",;")
		if !apart(s, m[0], m[1]) || !rough && max(decimals(first), decimals(second)) < fineDigits || !onEarth(first, second) {
			at = m[3]
			continue
		}
		b.WriteString(s[done:m[0]])
		b.WriteString(Mark)
		redactions++
		done, at = m[1], m[1]
	}
	if redactions == 0 {
		return s, 0
	}
	b.WriteString(s[done:])
	return b.String(), redactions
}

// apart says whether what stands from from to to in s is no part of a
// longer number or word, or of a time.
func apart(s string, from, to int) bool {
	if from > 0 && (inWord(rune(s[from-1])) || s[from-1] == '.') {
		return false
	}
	// The seconds of a time.
	if from > 1 && s[from-1] == ':' && s[from-2] >= '0' && s[from-2] <= '9' {
		return false
	}
	rest := s[to:]
	if rest == "" {
		return true
	}
	if rest[0] == '.' {
		return len(rest) == 1 || rest[1] < '0' || rest[1] > '9'
	}
	return !inWord(rune(rest[0]))
}

func decimals(number string) int { return len(number) - strings.IndexByte(number, '.') - 1 }

// onEarth says whether two numbers can be a latitude and a longitude, in
// either order.
func onEarth(first, second string) bool {
	a, errA := strconv.ParseFloat(first, 64)
	b, errB := strconv.ParseFloat(second, 64)
	a, b = math.Abs(a), math.Abs(b)
	return errA == nil && errB == nil && min(a, b) <= 90 && max(a, b) <= 180 && max(a, b) >= 1
}

// isPosition says whether a list is a position: a latitude and a
// longitude, in either order, and perhaps a height.
func isPosition(list []any) bool {
	if len(list) != 2 && len(list) != 3 {
		return false
	}
	numbers := make([]string, len(list))
	for i, v := range list {
		n, ok := v.(json.Number)
		if !ok {
			return false
		}
		numbers[i] = n.String()
	}
	return onEarth(numbers[0], numbers[1])
}

// shortPlace returns the keys of a mapping that holds a position under the
// short names, lat and lon, lng or long, both numbers or numbers as text.
func shortPlace(m map[string]any) []string {
	var lat, lon string
	for key, v := range m {
		var number string
		switch v := v.(type) {
		case json.Number:
			number = v.String()
		case string:
			number = v
		}
		if _, err := strconv.ParseFloat(number, 64); err != nil {
			continue
		}
		switch strings.ToLower(key) {
		case "lat":
			lat = key
		case "lon", "lng", "long":
			lon = key
		}
	}
	if lat == "" || lon == "" {
		return nil
	}
	return []string{lat, lon}
}
