// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact

import (
	"regexp"
	"slices"
	"strings"
)

// The words of a key that names a credential or a location, one list for
// the keys of a result, the "key: value" pairs of a text and the keys of a
// file. They are compared without case, "-" and "_", so that x-api-key,
// accessKey and api_key are written one way.
var (
	// anywhereWords make a key sensitive wherever they stand in it.
	anywhereWords = []string{
		"password", "passwd", "passphrase", "passcode", "secret", "token", "apikey", "accesskey", "privatekey",
		"encryptionkey", "networkkey", "authorization", "credential", "cookie", "sessionid", "webhookid", "cloudhook",
		"latitude", "longitude",
		// The default code Core adds to a lock's or an alarm panel's call
		// where the client gives none, stored in the entity's registry
		// options (components/lock/entity.py:229-245,
		// components/alarm_control_panel/entity.py:229-240 @7cabde12812).
		"defaultcode",
		// A person's code. "code" alone is not here: in a result it is the
		// code of Core's error, and a part of zip_code.
		"pincode", "usercode", "alarmcode", "accesscode",
	}
	// endWords make a key sensitive that ends in them: "step_skipped"
	// holds psk and names none.
	endWords = []string{"psk", "pwd"}
	// lastWords are its last word: "door_pin", not "spin" or "pin_count".
	lastWords = []string{"pin", "pass", "auth"}

	// fileWords are words that hide a file's value beside those: a file
	// holds what the owner typed, an alarm's code or a lock's pin among it
	// (ADR 0020, decision 9). They are matched as whole words of a key, at
	// any place, so that "code" hides alarm_code but not barcode_format,
	// and "key" hides ssh_key but not monkey.
	fileWords = []string{"elevation", "code", "pin", "username", "auth", "key", "pass", "passphrase", "pwd", "psk"}

	// placeWords are the last word of a key whose value is a place.
	placeWords = []string{
		"location", "locations", "coordinate", "coordinates", "coords", "position", "origin", "destination",
		"gps", "latlon", "latlong", "latlng", "lonlat", "lnglat",
	}
)

// joined takes a key's separators out.
var joined = strings.NewReplacer("-", "", "_", "")

// plainKey is a key without case, "-" and "_".
func plainKey(key string) string { return strings.ToLower(joined.Replace(key)) }

// isSensitiveKey says whether a key of a result names a sensitive value.
func isSensitiveKey(key string) bool {
	plain := plainKey(key)
	return slices.ContainsFunc(anywhereWords, func(w string) bool { return strings.Contains(plain, w) }) ||
		endsSensitive(key)
}

// endsSensitive says whether a key ends in a word that names a sensitive
// value. It is the rule for a text, where "token_count: 3" is no pair of a
// credential.
func endsSensitive(key string) bool {
	plain := plainKey(key)
	ends := func(w string) bool { return strings.HasSuffix(plain, w) }
	return slices.ContainsFunc(anywhereWords, ends) || slices.ContainsFunc(endWords, ends) ||
		slices.Contains(lastWords, lastWord(key))
}

// fileSensitive says whether a key of a file names a sensitive value: a
// key isSensitiveKey names, one with a word of fileWords, or "initial"
// alone: what a text helper starts with is its password in password mode,
// and a file included under input_text does not say which helper it defines
// (Core components/input_text/__init__.py:88, :97-120 @54d338d0c8d).
// initial_state and the like stay.
func fileSensitive(key string) bool {
	if isSensitiveKey(key) || strings.EqualFold(key, "initial") || strings.Contains(plainKey(key), "username") {
		return true
	}
	listed := func(w string) bool { return slices.Contains(fileWords, w) }
	// As it is written as well, for a word with a capital inside.
	return slices.ContainsFunc(words(key), listed) || slices.ContainsFunc(words(strings.ToLower(key)), listed)
}

// namesPlace says whether what stands under a key is a place.
func namesPlace(key string) bool {
	return slices.Contains(placeWords, lastWord(key)) || slices.Contains(placeWords, plainKey(key))
}

// hump is where a word begins without a separator, as in accessKey and
// SSHKey.
var hump = regexp.MustCompile(`([a-z0-9])([A-Z])|([A-Z])([A-Z][a-z])`)

// words are the words of a key in lower case, split at what is no letter
// or digit and before a capital.
func words(key string) []string {
	key = strings.ToLower(hump.ReplaceAllString(key, "${1}${3} ${2}${4}"))
	return strings.FieldsFunc(key, func(c rune) bool { return (c < 'a' || c > 'z') && (c < '0' || c > '9') })
}

func lastWord(key string) string {
	if w := words(key); len(w) > 0 {
		return w[len(w)-1]
	}
	return ""
}

// pairKey is a key and what parts it from its value, inside a text: a key
// may stand in quotes, and those be escaped where JSON holds JSON.
var pairKey = regexp.MustCompile(`([A-Za-z0-9_-]+)\\*["']?\s*[=:]\s*`)

// pairs replaces the key and the value of every pair in s whose key ends
// as a sensitive one, also where the key word ends a longer key, as in
// mqtt_password or wpa_psk: an App's options quoted in the Supervisor's
// refusal of invalid ones carry such keys (supervisor/apps/app.py:1146-1150
// @0097bc7). A value already removed, and a reference that holds no value,
// as a redacted file shows them, stay as they are.
func pairs(s string, count *int) string {
	var b strings.Builder
	at := 0
	for at < len(s) {
		m := pairKey.FindStringSubmatchIndex(s[at:])
		if m == nil {
			break
		}
		start, value := at+m[0], at+m[1]
		b.WriteString(s[at:start])
		key := s[at+m[2] : at+m[3]]
		end := value
		if endsSensitive(key) {
			end = valueEnd(s, value, key)
			// A value on the next line has to look like one: a key
			// without a value stands before the next.
			if strings.ContainsAny(s[start:value], "\r\n") && end-value < 4 {
				end = value
			}
		}
		if end == value || kept(s[start:end]) {
			b.WriteString(s[start:end])
		} else {
			b.WriteString(Mark)
			*count++
		}
		at = end
	}
	b.WriteString(s[at:])
	return b.String()
}

// valueEnd returns where the value that starts at i ends: a quoted one
// before its closing quote, a mapping or a list behind its last bracket,
// any other before white space, a quote, a comma, a semicolon or an
// ampersand. What is not closed goes on to the end of its line. i is
// returned where there is no value.
func valueEnd(s string, i int, key string) int {
	line := len(s)
	if n := strings.IndexAny(s[i:], "\r\n"); n >= 0 {
		line = i + n
	}
	rest := s[i:line]
	open := len(rest) - len(strings.TrimLeft(rest, `\`))
	switch {
	case strings.HasPrefix(rest, Mark):
		if after := rest[len(Mark):]; after != "" && strings.IndexByte("]})", after[0]) >= 0 {
			return i + len(Mark)
		}
	case rest == "":
	case open < len(rest) && (rest[open] == '"' || rest[open] == '\''):
		return i + quotedEnd(rest, open)
	case rest[0] == '{' || rest[0] == '[':
		return i + bracketEnd(rest)
	case strings.HasSuffix(plainKey(key), "authorization") || strings.HasSuffix(plainKey(key), "cookie"):
		// A scheme and its credential, or several cookies.
		if !strings.HasPrefix(rest, "!") {
			return line
		}
	}
	if n := strings.IndexAny(rest, " \t\v\f\"',;&"); n >= 0 {
		return i + n
	}
	return line
}

// quotedEnd returns where the closing quote of s begins, whose first quote
// has open backslashes before it: JSON inside JSON doubles them with every
// level, and a quote with more is a part of the value. An empty value ends
// where it starts.
func quotedEnd(s string, open int) int {
	quote := s[open]
	slashes := 0
	for i := open + 1; i < len(s); i++ {
		switch {
		case s[i] == '\\':
			slashes++
			continue
		case s[i] != quote || slashes%(2*open+2) != open:
		case quote == '\'' && open == 0 && i > 1 && strings.HasPrefix(s[i+1:], "'"):
			// YAML doubles a quote inside single ones.
			i++
		case i == 2*open+1:
			return 0
		default:
			return i - open
		}
		slashes = 0
	}
	return len(s)
}

// bracketEnd returns where the brackets that s opens with are closed, its
// end where they are not. A bracket inside quotes is none.
func bracketEnd(s string) int {
	var quote byte
	depth := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\':
			i++
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '{' || c == '[':
			depth++
		case c == '}' || c == ']':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return len(s)
}

// kept says whether a pair holds exactly a removed value or a reference,
// and no part of a value beside it.
func kept(m string) bool {
	// The key holds no separator: the first one ends it, and all that
	// follows is the value.
	i := strings.IndexAny(m, ":=")
	if i < 0 {
		return false
	}
	v := strings.Trim(m[i+1:], " \t\r\n\\\"'")
	return v == Mark || v == "!secret" || v == "!env_var"
}
