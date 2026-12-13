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
	"strings"
)

// Mark replaces a removed value.
const Mark = "[redacted]"

// sensitiveKeys are substrings of key names whose values are removed
// whatever they contain. Compared in lower case.
var sensitiveKeys = []string{
	"password", "passwd", "secret", "token", "api_key", "apikey", "access_key",
	"private_key", "authorization", "credential", "webhook_id", "cloudhook",
	"latitude", "longitude",
	// The default code Core adds to a lock's or an alarm panel's call
	// where the client gives none, stored in the entity's registry options
	// (components/lock/entity.py:229-245,
	// components/alarm_control_panel/entity.py:229-240 @7cabde12812).
	"default_code",
}

// presenceKeys are whole key names, compared in lower case, whose values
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

// codeKeys are whole key names, compared in lower case, whose values in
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
	// JSON Web Tokens, the form of Home Assistant's access tokens.
	regexp.MustCompile(`eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`),
	// A bearer or basic credential in a header rendered into text.
	regexp.MustCompile(`(?i)\b(bearer|basic)\s+[A-Za-z0-9._~+/=-]{8,}`),
	// The user and password of a URL.
	regexp.MustCompile(`://[^/\s:@]+:[^/\s@]+@`),
	// key=value and key: value pairs whose key names a credential, also
	// where the key word ends a longer key, as in mqtt_password or wpa_psk:
	// an App's options quoted in the Supervisor's refusal of invalid ones
	// carry such keys (supervisor/apps/app.py:1146-1150 @0097bc7).
	regexp.MustCompile(`(?i)\b[a-z0-9_-]*(password|passwd|secret|token|api[_-]?key|access[_-]?key|psk|network[_-]?key)["']?\s*[=:]\s*["']?[^\s"',;&]{4,}`),
}

// JSON returns raw with sensitive values replaced, and how many were. A
// key named exactly as one of keys, compared in lower case, is replaced as
// well.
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
		exact[strings.ToLower(key)] = true
	}
	value = walk(value, exact, &count)
	out, err := json.Marshal(value)
	if err != nil {
		return nil, 0, fmt.Errorf("redact: %w", err)
	}
	return out, count, nil
}

// Keys returns raw with the values of the keys named exactly as one of
// keys, compared in lower case, replaced, and how many were; nothing else
// is touched. It is for configuration shown to the owner, which is shown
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
		exact[strings.ToLower(key)] = true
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
			if exact[strings.ToLower(key)] && child != nil {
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

// String returns s with credential-shaped parts replaced, and how many were.
func String(s string) (clean string, redactions int) {
	count := 0
	for _, pattern := range patterns {
		s = pattern.ReplaceAllStringFunc(s, func(m string) string {
			// A value already removed, and a reference that holds no
			// value, as a redacted file shows them, stay as they are.
			if kept(m) {
				return m
			}
			count++
			return Mark
		})
	}
	return s, count
}

// kept says whether a key=value or key: value match holds exactly a
// removed value or a reference, and no part of a value beside it.
func kept(m string) bool {
	// The key holds no separator: the first one ends it, and all that
	// follows is the value.
	i := strings.IndexAny(m, ":=")
	if i < 0 {
		return false
	}
	v := strings.Trim(m[i+1:], " \t\"'")
	return v == Mark || v == "!secret" || v == "!env_var"
}

// walk redacts one decoded JSON value. any is the shape encoding/json gives
// a value whose structure is not known in advance.
func walk(value any, exact map[string]bool, count *int) any {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			if (isSensitiveKey(key) || exact[strings.ToLower(key)]) && child != nil {
				v[key] = Mark
				*count++
				continue
			}
			v[key] = walk(child, exact, count)
		}
		return v
	case []any:
		for i, child := range v {
			v[i] = walk(child, exact, count)
		}
		return v
	case string:
		out, n := String(v)
		*count += n
		return out
	default:
		return v
	}
}

func isSensitiveKey(key string) bool {
	lower := strings.ToLower(key)
	for _, part := range sensitiveKeys {
		if strings.Contains(lower, part) {
			return true
		}
	}
	return false
}
