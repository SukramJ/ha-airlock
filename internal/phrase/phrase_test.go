// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package phrase_test

import (
	"testing"

	"github.com/SukramJ/ha-airlock/internal/phrase"
)

func TestEveryFormIsSaidInEnglishAndGerman(t *testing.T) {
	t.Parallel()
	area := phrase.Noun{English: "area", Article: "an", German: "Bereich", Gender: phrase.Masculine}
	entity := phrase.Noun{English: "entity", Article: "an", German: "Entität", Gender: phrase.Feminine}
	label := phrase.Noun{English: "label", Article: "a", German: "Label", Gender: phrase.Neuter}
	for _, c := range []struct {
		sentence    phrase.Sentence
		english, de string
	}{
		{phrase.Sentence{Form: phrase.Run, Object: "states_get"}, "Run states_get", "states_get ausführen"},
		{phrase.Sentence{Form: phrase.TurnOn, Object: "light.desk"}, "Turn on light.desk", "light.desk einschalten"},
		{phrase.Sentence{Form: phrase.TurnOff, Object: "light.desk"}, "Turn off light.desk", "light.desk ausschalten"},
		{phrase.Sentence{Form: phrase.Create, Noun: area}, "Create an area", "Einen Bereich anlegen"},
		{phrase.Sentence{Form: phrase.Create, Noun: entity}, "Create an entity", "Eine Entität anlegen"},
		{phrase.Sentence{Form: phrase.Create, Noun: label}, "Create a label", "Ein Label anlegen"},
		{phrase.Sentence{Form: phrase.Create, Noun: label, Object: "spare"}, "Create the label spare", "Das Label spare anlegen"},
		{phrase.Sentence{Form: phrase.Change, Noun: area, Object: "kitchen"}, "Change the area kitchen", "Den Bereich kitchen ändern"},
		{phrase.Sentence{Form: phrase.Change, Noun: entity, Object: "light.desk"}, "Change the entity light.desk", "Die Entität light.desk ändern"},
		{phrase.Sentence{Form: phrase.Delete, Noun: label, Object: "spare"}, "Delete the label spare", "Das Label spare löschen"},
	} {
		if got := c.sentence.In(phrase.English); got != c.english {
			t.Errorf("%+v in English: %q, want %q", c.sentence, got, c.english)
		}
		if got := c.sentence.In(phrase.German); got != c.de {
			t.Errorf("%+v in German: %q, want %q", c.sentence, got, c.de)
		}
		// A language the server does not speak is English, never empty.
		if got := c.sentence.In(phrase.Language("fr")); got != c.english {
			t.Errorf("%+v in an unknown language: %q", c.sentence, got)
		}
	}
	if got := (phrase.Sentence{}).In(phrase.English); got != "" {
		t.Errorf("a sentence without a form says %q", got)
	}
}

func TestEveryNoteIsSaidInEnglishAndGerman(t *testing.T) {
	t.Parallel()
	for _, n := range phrase.Notes() {
		english, german := n.In(phrase.English), n.In(phrase.German)
		if english == "" || german == "" || english == german {
			t.Errorf("note %d: English %q, German %q", n, english, german)
		}
	}
	if phrase.None.In(phrase.German) != "" {
		t.Error("no note says something")
	}
}

func TestNounIsCompleteOnlyWithEveryWord(t *testing.T) {
	t.Parallel()
	whole := phrase.Noun{English: "timer", Article: "a", German: "Timer", Gender: phrase.Masculine}
	if !whole.Complete() || whole.Indefinite() != "a timer" {
		t.Fatalf("%+v: complete %t, %q", whole, whole.Complete(), whole.Indefinite())
	}
	for _, broken := range []phrase.Noun{
		{Article: "a", German: "Timer", Gender: phrase.Masculine},
		{English: "timer", Article: "the", German: "Timer", Gender: phrase.Masculine},
		{English: "timer", Article: "a", Gender: phrase.Masculine},
		{English: "timer", Article: "a", German: "Timer"},
	} {
		if broken.Complete() {
			t.Errorf("%+v counts as complete", broken)
		}
	}
}
