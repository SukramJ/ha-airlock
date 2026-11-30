// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package phrase_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/phrase"
)

func TestEveryRefusalIsSaidInEveryLanguage(t *testing.T) {
	t.Parallel()
	for _, reason := range phrase.Reasons() {
		r := phrase.Refusal{Reason: reason, Parameter: "state"}
		en, de := r.In(phrase.English), r.In(phrase.German)
		if en == "" || de == "" || en == de {
			t.Errorf("reason %d: en %q, de %q", reason, en, de)
		}
	}
	r := phrase.Refusal{Reason: phrase.RepeatedParameter, Parameter: "state"}
	for _, l := range phrase.Languages() {
		if !strings.Contains(r.In(l), "state") {
			t.Errorf("%s: the repeated parameter is not named: %q", l, r.In(l))
		}
	}
	if got := (phrase.Refusal{Reason: phrase.UnknownClient}).In("fr"); got != (phrase.Refusal{Reason: phrase.UnknownClient}).In(phrase.English) {
		t.Errorf("an unknown language renders %q, not English", got)
	}
}

func TestEveryAuthorizeWordIsSaidInEveryLanguage(t *testing.T) {
	t.Parallel()
	en := reflect.ValueOf(phrase.AuthorizeWordsIn(phrase.English))
	de := reflect.ValueOf(phrase.AuthorizeWordsIn(phrase.German))
	for i := range en.NumField() {
		name := en.Type().Field(i).Name
		e, d := en.Field(i).String(), de.Field(i).String()
		if e == "" || d == "" || e == d {
			t.Errorf("%s: en %q, de %q", name, e, d)
		}
	}
}

func TestMatchChoosesASpokenLanguageFromTheHeaderAndNeverEchoesIt(t *testing.T) {
	t.Parallel()
	for header, want := range map[string]phrase.Language{
		"de-DE,de;q=0.9,en;q=0.8": phrase.German,
		"en-US,en;q=0.9,de;q=0.8": phrase.English,
		"fr-FR,fr;q=0.9,de;q=0.5": phrase.German,
		"":                        phrase.English,
		`de"><script>x</script>`:  phrase.English,
		"de;q=0,en;q=0.1":         phrase.English,
		"DE-at":                   phrase.German,
		"en;q=0.5,de;q=0.5":       phrase.English,
		"de;q=0.5,en;q=0.5":       phrase.German,
		"de;q=2":                  phrase.English,
		"*":                       phrase.English,
	} {
		if got := phrase.Match(header); got != want {
			t.Errorf("Match(%q) = %q, want %q", header, got, want)
		}
	}
}
