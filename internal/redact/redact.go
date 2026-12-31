// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package redact removes credentials and locations from data before it
// leaves ha-airlock. It is applied to every tool result and to everything
// the audit log stores about a call.
//
// It works on what data looks like, not on where it came from: a value is
// removed because of the name of its key, or because a string has the shape
// of a credential. That catches what Home Assistant's own diagnostics and
// logs are known to contain; it is not a proof that nothing sensitive is
// left.
package redact

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
)

// Mark replaces a removed value.
const Mark = "[redacted]"

// presenceKeys are whole key names, compared as plainKey writes them, whose values
// tell where someone is outside the entity kinds the gate holds back from
// a remote client (ADR 0023, decision 10). A person's and a tracker's
// attributes (core components/person/entity.py:257-273,
// device_tracker/entity.py:364-372, mobile_app/device_tracker.py:53 with
// mobile_app/const.py:70-73 @7cabde12812) and a zone's
// (zone/__init__.py:638-646), and the name a tracker reports for where it
// is (location_name, a property: device_tracker/entity.py:186-192), can be
// copied under these names by templates and integrations; a travel-time sensor holds a
// tracker's position as "lat,lon" under origin and destination
// (waze_travel_time/sensor.py:80-81, google_travel_time/sensor.py:168-182,
// resolved by helpers/location.py:91-103). Whole names, because a part
// such as "zone" would also take time_zone.
var presenceKeys = []string{
	"in_zones", "persons", "device_trackers", "gps_accuracy", "vertical_accuracy",
	"altitude", "course", "speed", "location", "location_name", "origin", "destination",
}

// PresenceKeys returns the key names removed for a caller who may not learn
// where someone is; pass them to JSON.
func PresenceKeys() []string {
	return append([]string(nil), presenceKeys...)
}

// codeKeys are whole key names, compared as plainKey writes them, whose values in
// what a client sends are a code that unlocks, opens or disarms: the code
// of a lock's and an alarm panel's services
// (components/lock/services.py:9-31,
// components/alarm_control_panel/services.py:18-68 @7cabde12812), a PIN,
// and the names integrations and keypads give the same. No tool takes one
// as an argument of its own (ADR 0024, decision 3); a call that carries
// one is refused, and its record keeps the rest. Configuration (R2) is
// shown to the owner as it would be stored, but for these keys (Keys):
// a write refuses a lock's or a panel's code, and an update whose state
// before holds one of these keys is refused (ADR 0027, decision 4). Whole names, and never for a result: a part
// such as "code" would also take a "zip_code", and in a result "code" is
// the code of Core's error.
var codeKeys = []string{"code", "pin", "pin_code", "alarm_code", "user_code", "usercode", "access_code", "passcode"}

// CodeKeys returns the key names whose values are a code; pass them to
// JSON for what a client sent.
func CodeKeys() []string {
	return append([]string(nil), codeKeys...)
}

// patterns are shapes of credentials inside strings: log lines and
// messages carry them where no key name gives them away.
var patterns = []*regexp.Regexp{
	// A private key as PEM writes it, whole.
	regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`),
	// JSON Web Tokens, the form of Home Assistant's access tokens.
	regexp.MustCompile(`eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`),
	// A bearer or basic credential in a header rendered into text.
	regexp.MustCompile(`(?i)\b(bearer|basic)\s+[A-Za-z0-9._~+/=-]{8,}`),
	// The user and password of a URL, to its last @. A password can hold
	// an @ and a slash; what begins with a port and a slash is a host and
	// its path. And a user alone, which can be a token.
	regexp.MustCompile(`://[^/\s:@]*:(?:[^/\s]*|\d*[^\d/\s]\S*)@`),
	regexp.MustCompile(`://[^/\s:@?#"'<>]+@`),
	// The path of a webhook, whose id is all it asks for
	// (core components/webhook/__init__.py:33 @cdb49efc161).
	regexp.MustCompile(`/api/webhook/[^\s"'<>?#/\\]+`),
}

// pemHead is how a private key begins. Left behind by patterns, it is one
// whose end was cut.
var pemHead = regexp.MustCompile(`-{5}BEGIN [A-Z0-9 ]*PRIVATE KEY-{5}`)

// JSON returns raw with sensitive values replaced, and how many were. A
// key named exactly as one of keys, compared without case, "-" and "_", is
// replaced as well.
func JSON(raw json.RawMessage, keys ...string) (clean json.RawMessage, redactions int, err error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	// Numbers stay as written; decoding them to float64 would change them.
	dec.UseNumber()
	var value any // wire-decoded JSON before type-dispatch
	if err := dec.Decode(&value); err != nil {
		return nil, 0, fmt.Errorf("redact: %w", err)
	}
	count := 0
	exact := make(map[string]bool, len(keys))
	for _, key := range keys {
		exact[plainKey(key)] = true
	}
	value = walk(value, exact, false, &count)
	out, err := json.Marshal(value)
	if err != nil {
		return nil, 0, fmt.Errorf("redact: %w", err)
	}
	return out, count, nil
}

// Keys returns raw with the values of the keys named exactly as one of
// keys, compared without case, "-" and "_", replaced, and how many were;
// nothing else is touched. It is for configuration shown to the owner, which is shown
// as it would be stored but for a code (CodeKeys): there a key that only
// contains a sensitive word, or a value shaped like a credential, is the
// owner's content.
func Keys(raw json.RawMessage, keys ...string) (clean json.RawMessage, redactions int, err error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var value any // wire-decoded JSON before type-dispatch
	if err := dec.Decode(&value); err != nil {
		return nil, 0, fmt.Errorf("redact: %w", err)
	}
	exact := make(map[string]bool, len(keys))
	for _, key := range keys {
		exact[plainKey(key)] = true
	}
	count := 0
	value = walkKeys(value, exact, &count)
	if count == 0 {
		// Nothing removed: the owner's content stays as written.
		return raw, 0, nil
	}
	// A template's < and > stay as written, not escaped for HTML.
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return nil, 0, fmt.Errorf("redact: %w", err)
	}
	return bytes.TrimSuffix(out.Bytes(), []byte("\n")), count, nil
}

// walkKeys replaces the values of the keys in exact in one decoded JSON
// value; any is the shape encoding/json gives a value whose structure is
// not known in advance.
func walkKeys(value any, exact map[string]bool, count *int) any {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			if exact[plainKey(key)] && child != nil {
				v[key] = Mark
				*count++
				continue
			}
			v[key] = walkKeys(child, exact, count)
		}
		return v
	case []any:
		for i, child := range v {
			v[i] = walkKeys(child, exact, count)
		}
		return v
	default:
		return v
	}
}

// String returns s with credential-shaped parts and positions replaced,
// and how many were.
func String(s string) (clean string, redactions int) {
	count := 0
	for _, pattern := range patterns {
		s = pattern.ReplaceAllStringFunc(s, func(string) string {
			count++
			return Mark
		})
	}
	s, n := positions(pairs(s, &count), fine)
	return s, count + n
}

// walk redacts one decoded JSON value; place says that its key names a
// place. any is the shape encoding/json gives a value whose structure is
// not known in advance.
func walk(value any, exact map[string]bool, place bool, count *int) any {
	switch v := value.(type) {
	case map[string]any:
		for _, key := range shortPlace(v) {
			v[key] = Mark
			*count++
		}
		for key, child := range v {
			if child == nil {
				continue
			}
			if isSensitiveKey(key) || exact[plainKey(key)] {
				v[key] = Mark
				*count++
				continue
			}
			v[key] = walk(child, exact, namesPlace(key), count)
		}
		return v
	case []any:
		if place && isPosition(v) {
			*count++
			return Mark
		}
		for i, child := range v {
			v[i] = walk(child, exact, place, count)
		}
		return v
	case string:
		out, n := String(v)
		*count += n
		if at := pemHead.FindStringIndex(out); at != nil {
			out = out[:at[0]] + Mark
			*count++
		}
		if place {
			out, n = Positions(out)
			*count += n
		}
		return out
	default:
		return v
	}
}
