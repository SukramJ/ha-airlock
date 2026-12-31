// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/redact"
)

func TestJSONRemovesValuesOfSensitiveKeys(t *testing.T) {
	t.Parallel()
	const secret = "s3cr3t-value-123"
	for _, key := range []string{
		"password", "Password", "db_password", "client_secret", "access_token", "refresh_token",
		"api_key", "apiKey", "private_key", "Authorization", "credentials", "webhook_id",
		"cloudhook_url", "latitude", "longitude", "default_code",
		// The same words written another way, and the ones a text and a
		// file lose.
		"x-api-key", "api-key", "accessKey", "privateKey", "PassPhrase", "psk", "wpaPsk", "noise_psk", "network_key",
		"networkKey", "encryption_key", "pwd", "pass", "wifi_pass", "auth", "cookie", "Set-Cookie", "session_id",
		"pin", "door-pin", "userCode", "usercode", "passcode", "alarm_code", "access_code", "pin_code",
	} {
		raw := `{"outer":[{"` + key + `":"` + secret + `","name":"kept"}]}`
		out, count, err := redact.JSON(json.RawMessage(raw))
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if strings.Contains(string(out), secret) {
			t.Errorf("key %q: the value survived: %s", key, out)
		}
		if count != 1 {
			t.Errorf("key %q: %d redactions, want 1", key, count)
		}
		if !strings.Contains(string(out), `"name":"kept"`) {
			t.Errorf("key %q: a harmless value was lost: %s", key, out)
		}
	}
}

func TestJSONRemovesNonStringValuesOfSensitiveKeys(t *testing.T) {
	t.Parallel()
	out, count, err := redact.JSON(json.RawMessage(`{"latitude":52.5200,"token":{"a":"b"},"password":null}`))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "52.52") || strings.Contains(string(out), `"a"`) {
		t.Fatalf("a value survived: %s", out)
	}
	if count != 2 {
		t.Fatalf("%d redactions, want 2 (null is not a value to remove)", count)
	}
}

func TestStringRemovesCredentialShapes(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"jwt":            "token eyJhbGciOiJIUzI1NiJ9.eyJpc3MiOiJhYmMifQ.c2lnbmF0dXJlLXZhbHVl rejected",
		"bearer header":  "Authorization: Bearer abcdefghijklmnop123456",
		"basic header":   "sent basic dXNlcjpwYXNzd29yZA== to host",
		"url userinfo":   "connecting to mqtt://homeassistant:hunter2pass@192.168.1.5:1883",
		"key equals":     "login failed for password=hunter2pass on host",
		"key colon json": `config was {"api_key": "abcd1234efgh"}`,
		// An App's options as the Supervisor's refusal of invalid ones
		// quotes them, a Python dict, keys prefixed with what they belong to.
		"prefixed password": `App x has invalid options: expected int. Got {'mqtt_password': 'hunter2pass'}`,
		"wifi psk":          `Got {'ssid': 'home', 'wpa_psk': 'hunter2pass'}`,
		"network key":       `Got {'network_key': 'abcd1234efgh'}`,
	}
	secrets := []string{"c2lnbmF0dXJlLXZhbHVl", "abcdefghijklmnop123456", "dXNlcjpwYXNzd29yZA==", "hunter2pass", "abcd1234efgh"}
	for name, text := range cases {
		out, count := redact.String(text)
		if count == 0 {
			t.Errorf("%s: nothing redacted in %q", name, text)
		}
		for _, secret := range secrets {
			if strings.Contains(out, secret) {
				t.Errorf("%s: %q survived in %q", name, secret, out)
			}
		}
	}
}

// A credential in a text goes whole, however it is quoted, and what stands
// beside it stays.
func TestStringRemovesACredentialWhole(t *testing.T) {
	t.Parallel()
	const m = redact.Mark
	for in, want := range map[string]string{
		`password: "abcd efgh V9V9" end`:                    m + `" end`,
		`password="a,V9V9"`:                                 m + `"`,
		`{'api_key': 'a"b\'c V9V9', 'x': 1}`:                `{'` + m + `', 'x': 1}`,
		`password: 'it''s V9V9' end`:                        m + `' end`,
		`{\"password\":\"a \\\"b\\\" V9V9\",\"x\":\"y\"}`:   `{\"` + m + `\",\"x\":\"y\"}`,
		`{"token": {"value": ["V9V9]", 1]}, "x": 1}`:        `{"` + m + `, "x": 1}`,
		`password: "never closed V9V9`:                      m,
		`pin: 7`:                                            m,
		`wpa-psk=V9, x=1`:                                   m + `, x=1`,
		`encryption_key: V9V9`:                              m,
		`passphrase: V9V9`:                                  m,
		`accessKey=V9V9&x=1`:                                m + `&x=1`,
		`Authorization: Digest username="u", response="V9"`: m,
		`Cookie: a=V8; b=V9`:                                m,
		`latitude=52.5, x`:                                  m + `, x`,
		`mqtt://u:p@V9V9@broker:1883`:                       `mqtt` + m + `broker:1883`,
		`rtsp://u:V9/V9@cam/stream`:                         `rtsp` + m + `cam/stream`,
		`git+https://V9V9@host/x`:                           `git+https` + m + `host/x`,
		`post to https://host/api/webhook/V9V9?x=1`:         `post to https://host` + m + `?x=1`,
		"-----BEGIN PRIVATE KEY-----\nV9V9\nV9\n-----END PRIVATE KEY----- end": m + " end",
		// What stays.
		`password: ""`:    `password: ""`,
		`password: '', x`: `password: '', x`,
		`http://host:8123/a/@b and https://host/x?mail=a@b`: `http://host:8123/a/@b and https://host/x?mail=a@b`,
		`spin: 5, bypass: on, token_count: 3, author: Ada`:  `spin: 5, bypass: on, token_count: 3, author: Ada`,
	} {
		got, n := redact.String(in)
		if got != want || (n > 0) != (in != want) {
			t.Errorf("%q: got %q (%d), want %q", in, got, n, want)
		}
		if again, n := redact.String(got); again != got || n != 0 {
			t.Errorf("%q: a second pass made %q (%d)", in, again, n)
		}
	}
	// A key whose end was cut goes from where it begins.
	out, _, err := redact.JSON(json.RawMessage(`{"log":"a\n-----BEGIN RSA PRIVATE KEY-----\nV9V9\nV9"}`))
	if err != nil || string(out) != `{"log":"a\n`+m+`"}` {
		t.Errorf("a cut key: %s, %v", out, err)
	}
}

func TestJSONRedactsCredentialShapesInsideStrings(t *testing.T) {
	t.Parallel()
	raw := `{"entries":[{"message":["Error connecting to http://admin:hunter2pass@cam.local/stream"],"level":"ERROR"}]}`
	out, count, err := redact.JSON(json.RawMessage(raw))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "hunter2pass") || count != 1 {
		t.Fatalf("out = %s, redactions = %d", out, count)
	}
	if !strings.Contains(string(out), `"level":"ERROR"`) {
		t.Fatalf("a harmless value was lost: %s", out)
	}
}

func TestJSONLeavesHarmlessDataAndNumbersAsTheyWere(t *testing.T) {
	t.Parallel()
	raw := `{"code":"not_found","zip_code":"10115","code_format":"number","step_skipped":2,"spin":"on","bypass":"off",` +
		`"pin_count":4,"translation_key":"k","author":"Ada","authenticated":true,"platform":"mqtt","keypad":"a",` +
		`"count":3,"big":12345678901234567890,"ratio":0.10,"name":"sensor.kitchen_temperature","ok":true,"none":null}`
	out, count, err := redact.JSON(json.RawMessage(raw))
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("%d redactions in harmless data: %s", count, out)
	}
	for _, want := range []string{`"big":12345678901234567890`, `"ratio":0.10`, `"name":"sensor.kitchen_temperature"`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("%s is missing from %s", want, out)
		}
	}
}

func TestJSONRejectsWhatIsNotJSON(t *testing.T) {
	t.Parallel()
	if _, _, err := redact.JSON(json.RawMessage(`{"password": "x"`)); err == nil {
		t.Fatal("invalid JSON was accepted")
	}
}

func TestJSONRemovesWholeNamedKeysOnlyWhenAsked(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(`{"attributes":{"In_Zones":["zone.work"],"origin":"Main Street 1","time_zone":"Europe/Berlin","zone_count":1}}`)
	out, count, err := redact.JSON(raw, redact.PresenceKeys()...)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "zone.work") || strings.Contains(string(out), "Main Street") || count != 2 {
		t.Fatalf("%d redactions: %s", count, out)
	}
	if !strings.Contains(string(out), "Europe/Berlin") || !strings.Contains(string(out), `"zone_count":1`) {
		t.Fatalf("a key that is not named whole was removed: %s", out)
	}
	if plain, count, _ := redact.JSON(raw); !strings.Contains(string(plain), "Main Street") || count != 0 {
		t.Fatalf("keys removed without being asked: %d, %s", count, plain)
	}
}

// A code a client sends is removed by its whole key name, whatever its
// value's type; a key that only holds the word, and Core's error code in
// a result redacted without the code keys, stay.
func TestJSONRemovesACodeWhereTheArgumentsAreRedacted(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(`{"entity_id":"lock.front","Code":"4711","data":{"pin":4712},"zip_code":"10115","error":{"code":"not_found"}}`)
	out, count, err := redact.JSON(raw, redact.CodeKeys()...)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "4711") || strings.Contains(string(out), "4712") || count != 3 {
		t.Fatalf("%d redactions: %s", count, out)
	}
	if !strings.Contains(string(out), "10115") || !strings.Contains(string(out), "lock.front") {
		t.Fatalf("a key that is not named whole was removed: %s", out)
	}
	if plain, _, _ := redact.JSON(raw); !strings.Contains(string(plain), "not_found") {
		t.Fatalf("an error code was removed without the code keys: %s", plain)
	}
}

// Keys replaces the values of the named keys and nothing else: a key that
// only contains a sensitive word and a value shaped like a credential are
// the owner's content. Without a match the content is returned as written,
// and with one a template's < stays as written.
func TestKeysReplacesOnlyTheNamedKeys(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, in, want string
		count          int
	}{
		{"none", `{"password": "x", "zip_code": 12, "t": "{{ a < b }}"}`, `{"password": "x", "zip_code": 12, "t": "{{ a < b }}"}`, 0},
		{"code", `{"data":{"code":1234,"t":"{{ a < b }}"},"Pin":"7"}`, `{"Pin":"[redacted]","data":{"code":"[redacted]","t":"{{ a < b }}"}}`, 2},
		{"null", `{"code":null}`, `{"code":null}`, 0},
	} {
		got, n, err := redact.Keys(json.RawMessage(c.in), redact.CodeKeys()...)
		if err != nil || string(got) != c.want || n != c.count {
			t.Errorf("%s: Keys = %s, %d, %v; want %s, %d", c.name, got, n, err, c.want, c.count)
		}
	}
	if _, _, err := redact.Keys(json.RawMessage(`{`), redact.CodeKeys()...); err == nil {
		t.Error("Keys of no JSON did not fail")
	}
}
