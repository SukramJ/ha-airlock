// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package phrase_test

import (
	"slices"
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
		{
			phrase.Sentence{Form: phrase.SetTo, Object: "input_number.t", Value: phrase.Value{Kind: phrase.Number, Text: "21.5"}},
			"Set input_number.t to 21.5", "input_number.t auf 21,5 setzen",
		},
		{
			phrase.Sentence{Form: phrase.SetTo, Object: "input_number.t", Value: phrase.Value{Kind: phrase.Number, Text: "-3"}},
			"Set input_number.t to -3", "input_number.t auf -3 setzen",
		},
		{
			phrase.Sentence{Form: phrase.SetTo, Object: "input_select.t", Value: phrase.Value{Kind: phrase.Option, Text: "Eco"}},
			"Set input_select.t to \u201cEco\u201d", "input_select.t auf \u201eEco\u201c setzen",
		},
		{phrase.Sentence{Form: phrase.Press, Object: "input_button.t"}, "Press input_button.t", "input_button.t drücken"},
		{phrase.Sentence{Form: phrase.Increment, Object: "counter.t"}, "Increase counter.t", "counter.t erhöhen"},
		{phrase.Sentence{Form: phrase.Decrement, Object: "counter.t"}, "Decrease counter.t", "counter.t verringern"},
		{phrase.Sentence{Form: phrase.Reset, Object: "counter.t"}, "Reset counter.t", "counter.t zurücksetzen"},
		{phrase.Sentence{Form: phrase.Open, Object: "cover.t"}, "Open cover.t", "cover.t öffnen"},
		{phrase.Sentence{Form: phrase.Close, Object: "valve.t"}, "Close valve.t", "valve.t schließen"},
		{phrase.Sentence{Form: phrase.Stop, Object: "cover.t"}, "Stop cover.t", "cover.t anhalten"},
		{phrase.Sentence{Form: phrase.Lock, Object: "lock.t"}, "Lock lock.t", "lock.t verriegeln"},
		{phrase.Sentence{Form: phrase.Unlock, Object: "lock.t"}, "Unlock lock.t", "lock.t entriegeln"},
		{phrase.Sentence{Form: phrase.Unlatch, Object: "lock.t"}, "Unlatch lock.t: the door opens", "lock.t öffnen: die Tür geht auf"},
		{phrase.Sentence{Form: phrase.Disarm, Object: "alarm_control_panel.t"}, "Disarm alarm_control_panel.t", "alarm_control_panel.t unscharf schalten"},
		{phrase.Sentence{Form: phrase.ArmHome, Object: "alarm_control_panel.t"}, "Arm alarm_control_panel.t: home", "alarm_control_panel.t scharf schalten: zu Hause"},
		{phrase.Sentence{Form: phrase.ArmAway, Object: "alarm_control_panel.t"}, "Arm alarm_control_panel.t: away", "alarm_control_panel.t scharf schalten: abwesend"},
		{phrase.Sentence{Form: phrase.ArmNight, Object: "alarm_control_panel.t"}, "Arm alarm_control_panel.t: night", "alarm_control_panel.t scharf schalten: Nacht"},
		{phrase.Sentence{Form: phrase.ArmVacation, Object: "alarm_control_panel.t"}, "Arm alarm_control_panel.t: vacation", "alarm_control_panel.t scharf schalten: Urlaub"},
		{phrase.Sentence{Form: phrase.Play, Object: "media_player.t"}, "Play media_player.t", "media_player.t abspielen"},
		{phrase.Sentence{Form: phrase.Pause, Object: "media_player.t"}, "Pause media_player.t", "media_player.t pausieren"},
		{phrase.Sentence{Form: phrase.NextTrack, Object: "media_player.t"}, "Skip media_player.t to the next track", "media_player.t zum nächsten Titel springen lassen"},
		{phrase.Sentence{Form: phrase.PreviousTrack, Object: "media_player.t"}, "Return media_player.t to the previous track", "media_player.t zum vorherigen Titel springen lassen"},
		{
			phrase.Sentence{Form: phrase.SetVolume, Object: "media_player.t", Value: phrase.Value{Kind: phrase.Percent, Text: "40"}},
			"Set the volume of media_player.t to 40%", "Die Lautstärke von media_player.t auf 40\u00a0% stellen",
		},
		{
			phrase.Sentence{Form: phrase.SelectSource, Object: "media_player.t", Value: phrase.Value{Kind: phrase.Option, Text: "TV"}},
			"Switch media_player.t to the source \u201cTV\u201d", "media_player.t auf die Quelle \u201eTV\u201c umschalten",
		},
		{
			phrase.Sentence{Form: phrase.Activate, Object: "scene.t"},
			"Activate scene.t, which sets each entity listed below", "scene.t aktivieren; sie setzt jede unten aufgeführte Entität",
		},
		{
			phrase.Sentence{Form: phrase.ActivateUnread, Object: "scene.t"},
			"Activate scene.t. ha-airlock cannot read everything it does: it may act on entities that are not listed below",
			"scene.t aktivieren. ha-airlock kann nicht alles lesen, was sie tut: sie kann auf Entitäten wirken, die unten nicht aufgeführt sind",
		},
		{
			phrase.Sentence{Form: phrase.RunScript, Object: "script.t"},
			"Run script.t, which acts on or reads the entities listed below",
			"script.t ausführen; es wirkt auf die unten aufgeführten Entitäten oder liest sie",
		},
		{
			phrase.Sentence{Form: phrase.RunScriptUnread, Object: "script.t"},
			"Run script.t. ha-airlock cannot read everything it does: it may act on entities that are not listed below",
			"script.t ausführen. ha-airlock kann nicht alles lesen, was es tut: es kann auf Entitäten wirken, die unten nicht aufgeführt sind",
		},
		{
			phrase.Sentence{Form: phrase.Trigger, Object: "automation.t"},
			"Run the actions of automation.t where its conditions hold; it acts on or reads the entities listed below",
			"Die Aktionen von automation.t ausführen, wo ihre Bedingungen erfüllt sind; es wirkt auf die unten aufgeführten Entitäten oder liest sie",
		},
		{
			phrase.Sentence{Form: phrase.TriggerUnread, Object: "automation.t"},
			"Run the actions of automation.t where its conditions hold. ha-airlock cannot read everything it does: it may act on entities that are not listed below",
			"Die Aktionen von automation.t ausführen, wo ihre Bedingungen erfüllt sind. ha-airlock kann nicht alles lesen, was es tut: es kann auf Entitäten wirken, die unten nicht aufgeführt sind",
		},
		{
			phrase.Sentence{Form: phrase.Enable, Object: "automation.t"},
			"Turn on automation.t: from now on its triggers start it, and it acts on or reads the entities listed below",
			"automation.t einschalten: ab jetzt starten es seine Auslöser, und es wirkt auf die unten aufgeführten Entitäten oder liest sie",
		},
		{
			phrase.Sentence{Form: phrase.EnableUnread, Object: "automation.t"},
			"Turn on automation.t: from now on its triggers start it. ha-airlock cannot read everything it does: it may act on entities that are not listed below",
			"automation.t einschalten: ab jetzt starten es seine Auslöser. ha-airlock kann nicht alles lesen, was es tut: es kann auf Entitäten wirken, die unten nicht aufgeführt sind",
		},
		{
			phrase.Sentence{Form: phrase.Disable, Object: "automation.t"},
			"Turn off automation.t: its triggers no longer start it and a run in progress stops; it acts on or reads the entities listed below",
			"automation.t ausschalten: seine Auslöser starten es nicht mehr, und ein laufender Durchlauf endet; es wirkt auf die unten aufgeführten Entitäten oder liest sie",
		},
		{
			phrase.Sentence{Form: phrase.DisableUnread, Object: "automation.t"},
			"Turn off automation.t: its triggers no longer start it and a run in progress stops. ha-airlock cannot read everything it does: it may act on entities that are not listed below",
			"automation.t ausschalten: seine Auslöser starten es nicht mehr, und ein laufender Durchlauf endet. ha-airlock kann nicht alles lesen, was es tut: es kann auf Entitäten wirken, die unten nicht aufgeführt sind",
		},
		{
			phrase.Sentence{Form: phrase.StartBackup},
			"Start a backup with the settings stored in Home Assistant. Under their retention it may remove " +
				"older automatic backups; it is reported when it starts, not when it finishes",
			"Ein Backup mit den in Home Assistant gespeicherten Einstellungen starten. Nach deren " +
				"Aufbewahrungsregel kann es ältere automatische Backups entfernen; gemeldet wird der Start, nicht das Ende",
		},
		{
			phrase.Sentence{Form: phrase.RestartCore},
			"Restart Home Assistant Core. Until it is back, every automation stops and ha-airlock cannot reach " +
				"Home Assistant; a restart that runs gives no answer, so its outcome is recorded as unknown",
			"Home Assistant Core neu starten. Bis er zurück ist, halten alle Automationen an und ha-airlock " +
				"erreicht Home Assistant nicht; ein Neustart, der läuft, antwortet nicht, daher wird sein Ergebnis als " +
				"unbekannt verzeichnet",
		},
		{phrase.Sentence{Form: phrase.StartApp, Object: "core_samba"}, "Start the App core_samba", "Die App core_samba starten"},
		{
			phrase.Sentence{Form: phrase.StopApp, Object: "core_samba"},
			"Stop the App core_samba. What it serves stops with it until it is started again",
			"Die App core_samba stoppen. Was sie bereitstellt, hält mit ihr an, bis sie wieder gestartet wird",
		},
		{
			phrase.Sentence{Form: phrase.RestartApp, Object: "core_samba"},
			"Restart the App core_samba. What it serves is gone until it is back",
			"Die App core_samba neu starten. Was sie bereitstellt, fehlt, bis sie zurück ist",
		},
		{
			phrase.Sentence{Form: phrase.UpdateApp, Object: "core_samba", From: "12.3.0", To: "12.4.0"},
			"Update the App core_samba from 12.3.0 to its latest version, 12.4.0 as Home Assistant last read it. Home Assistant first makes a backup of the App and then " +
				"deletes its older update backups beyond the number it keeps",
			"Die App core_samba von 12.3.0 auf ihre neueste Version aktualisieren, nach dem letzten Stand von Home Assistant 12.4.0. Home Assistant sichert zuerst die App und löscht " +
				"dann ihre älteren Update-Backups über die Zahl hinaus, die es behält",
		},
		{
			phrase.Sentence{Form: phrase.UpdateCore, From: "2026.11.0", To: "2026.12.1"},
			"Update Home Assistant Core from 2026.11.0 to its latest version, 2026.12.1 as Home Assistant last read it. Home Assistant first makes a backup, with the " +
				"settings stored in it where they are set, whose retention may remove older automatic backups. Until " +
				"Core is back, every automation stops and ha-airlock cannot reach Home Assistant, so the outcome is " +
				"recorded as unknown",
			"Home Assistant Core von 2026.11.0 auf die neueste Version aktualisieren, nach dem letzten Stand von Home Assistant 2026.12.1. Home Assistant macht zuerst ein Backup, " +
				"mit den darin gespeicherten Einstellungen, wo sie gesetzt sind, deren Aufbewahrungsregel ältere " +
				"automatische Backups entfernen kann. Bis Core zurück ist, halten alle Automationen an und ha-airlock " +
				"erreicht Home Assistant nicht, daher wird das Ergebnis als unbekannt verzeichnet",
		},
		{
			phrase.Sentence{Form: phrase.SetOpen, Object: "cover.t", Value: phrase.Value{Kind: phrase.Percent, Text: "40"}},
			"Set cover.t to 40% open", "cover.t auf 40\u00a0% offen stellen",
		},
		{
			phrase.Sentence{Form: phrase.SetTemperature, Object: "climate.t", Value: phrase.Value{Kind: phrase.Temperature, Text: "21.5", Unit: phrase.Celsius}},
			"Set climate.t to 21.5\u00a0°C", "climate.t auf 21,5\u00a0°C stellen",
		},
		{
			phrase.Sentence{Form: phrase.SetTemperature, Object: "climate.t", Value: phrase.Value{Kind: phrase.Temperature, Text: "70", Unit: phrase.Fahrenheit}},
			"Set climate.t to 70\u00a0°F", "climate.t auf 70\u00a0°F stellen",
		},
		{
			phrase.Sentence{Form: phrase.SetMode, Object: "climate.t", Value: phrase.Value{Kind: phrase.Mode, Text: "heat_cool"}},
			"Set climate.t to the mode Heat/Cool", "climate.t auf den Modus Heizen/Kühlen stellen",
		},
		{
			phrase.Sentence{Form: phrase.SetSpeed, Object: "fan.t", Value: phrase.Value{Kind: phrase.Percent, Text: "40"}},
			"Set fan.t to 40% speed", "fan.t auf 40\u00a0% Geschwindigkeit stellen",
		},
		{
			phrase.Sentence{Form: phrase.SetHumidity, Object: "humidifier.t", Value: phrase.Value{Kind: phrase.Percent, Text: "45"}},
			"Set humidifier.t to 45% humidity", "humidifier.t auf 45\u00a0% Luftfeuchtigkeit stellen",
		},
		{
			phrase.Sentence{Form: phrase.SetMode, Object: "humidifier.t", Value: phrase.Value{Kind: phrase.Option, Text: "eco"}},
			"Set humidifier.t to the mode “eco”", "humidifier.t auf den Modus „eco“ stellen",
		},
		{
			phrase.Sentence{Form: phrase.SetPreset, Object: "climate.t", Value: phrase.Value{Kind: phrase.Option, Text: "away"}},
			"Set climate.t to the preset “away”", "climate.t auf die Voreinstellung „away“ stellen",
		},
		{
			phrase.Sentence{Form: phrase.SetFanMode, Object: "climate.t", Value: phrase.Value{Kind: phrase.Option, Text: "low"}},
			"Set the fan mode of climate.t to “low”", "Den Lüftermodus von climate.t auf „low“ stellen",
		},
		{
			phrase.Sentence{Form: phrase.SetSwingMode, Object: "climate.t", Value: phrase.Value{Kind: phrase.Option, Text: "on"}},
			"Set the swing mode of climate.t to “on”", "Den Schwenkmodus von climate.t auf „on“ stellen",
		},
		{
			phrase.Sentence{Form: phrase.SetSwingHorizontalMode, Object: "climate.t", Value: phrase.Value{Kind: phrase.Option, Text: "off"}},
			"Set the horizontal swing mode of climate.t to “off”", "Den horizontalen Schwenkmodus von climate.t auf „off“ stellen",
		},
		{
			phrase.Sentence{Form: phrase.SetDirection, Object: "fan.t", Value: phrase.Value{Kind: phrase.Direction, Text: "reverse"}},
			"Set the direction of fan.t to reverse", "Die Drehrichtung von fan.t auf rückwärts stellen",
		},
		{
			phrase.Sentence{Form: phrase.Oscillate, Object: "fan.t", Value: phrase.Value{Kind: phrase.OnOff, Text: "true"}},
			"Make fan.t oscillate", "fan.t schwenken lassen",
		},
		{
			phrase.Sentence{Form: phrase.Oscillate, Object: "fan.t", Value: phrase.Value{Kind: phrase.OnOff, Text: "false"}},
			"Stop fan.t oscillating", "Das Schwenken von fan.t beenden",
		},
		{phrase.Sentence{Form: phrase.OpenTilt, Object: "cover.t"}, "Tilt cover.t open", "Die Lamellen von cover.t öffnen"},
		{phrase.Sentence{Form: phrase.CloseTilt, Object: "cover.t"}, "Tilt cover.t closed", "Die Lamellen von cover.t schließen"},
		{
			phrase.Sentence{Form: phrase.SetTiltOpen, Object: "cover.t", Value: phrase.Value{Kind: phrase.Percent, Text: "40"}},
			"Set the tilt of cover.t to 40% open", "Die Lamellen von cover.t auf 40\u00a0% offen stellen",
		},
		{phrase.Sentence{Form: phrase.Clear, Object: "text.t"}, "Clear text.t", "text.t leeren"},
		{phrase.Sentence{Form: phrase.Start, Object: "timer.t"}, "Start timer.t", "timer.t starten"},
		{
			phrase.Sentence{Form: phrase.StartFor, Object: "timer.t", Value: phrase.Value{Kind: phrase.Duration, Text: "0:05:00"}},
			"Start timer.t for 0:05:00 (h:mm:ss)", "timer.t für 0:05:00 (h:mm:ss) starten",
		},
		{phrase.Sentence{Form: phrase.Cancel, Object: "timer.t"}, "Cancel timer.t", "timer.t abbrechen"},
		{phrase.Sentence{Form: phrase.Finish, Object: "timer.t"}, "Finish timer.t: it ends as if it had run out", "timer.t beenden: er endet, als wäre er abgelaufen"},
		{phrase.Sentence{Form: phrase.ReturnToBase, Object: "vacuum.t"}, "Send vacuum.t back to its dock", "vacuum.t zur Ladestation zurückschicken"},
		{phrase.Sentence{Form: phrase.StartMowing, Object: "lawn_mower.m"}, "Start lawn_mower.m mowing", "lawn_mower.m mähen lassen"},
		{phrase.Sentence{Form: phrase.Locate, Object: "vacuum.t"}, "Make vacuum.t signal where it is", "vacuum.t melden lassen, wo er ist"},
		{phrase.Sentence{Form: phrase.CleanSpot, Object: "vacuum.t"}, "Make vacuum.t clean the spot where it stands", "vacuum.t die Stelle reinigen lassen, an der er steht"},
		{
			phrase.Sentence{Form: phrase.SetFanSpeed, Object: "vacuum.t", Value: phrase.Value{Kind: phrase.Option, Text: "max"}},
			"Set the fan speed of vacuum.t to \u201cmax\u201d", "Die Saugstufe von vacuum.t auf \u201emax\u201c stellen",
		},
		{
			phrase.Sentence{Form: phrase.SetAwayMode, Object: "water_heater.t", Value: phrase.Value{Kind: phrase.OnOff, Text: "true"}},
			"Turn on the away mode of water_heater.t", "Den Abwesenheitsmodus von water_heater.t einschalten",
		},
		{
			phrase.Sentence{Form: phrase.SetAwayMode, Object: "water_heater.t", Value: phrase.Value{Kind: phrase.OnOff, Text: "false"}},
			"Turn off the away mode of water_heater.t", "Den Abwesenheitsmodus von water_heater.t ausschalten",
		},
		{phrase.Sentence{Form: phrase.SelectSoundMode, Object: "media_player.t", Value: phrase.Value{Kind: phrase.Option, Text: "Movie"}}, "Switch media_player.t to the sound mode \u201cMovie\u201d", "media_player.t auf den Klangmodus \u201eMovie\u201c umschalten"},
		{phrase.Sentence{Form: phrase.SetMuted, Object: "media_player.t", Value: phrase.Value{Kind: phrase.OnOff, Text: "true"}}, "Mute media_player.t", "media_player.t stummschalten"},
		{phrase.Sentence{Form: phrase.SetMuted, Object: "media_player.t", Value: phrase.Value{Kind: phrase.OnOff, Text: "false"}}, "Unmute media_player.t", "Die Stummschaltung von media_player.t aufheben"},
		{phrase.Sentence{Form: phrase.SetShuffle, Object: "media_player.t", Value: phrase.Value{Kind: phrase.OnOff, Text: "true"}}, "Turn on shuffle on media_player.t", "Die Zufallswiedergabe von media_player.t einschalten"},
		{phrase.Sentence{Form: phrase.SetShuffle, Object: "media_player.t", Value: phrase.Value{Kind: phrase.OnOff, Text: "false"}}, "Turn off shuffle on media_player.t", "Die Zufallswiedergabe von media_player.t ausschalten"},
		{phrase.Sentence{Form: phrase.SetRepeat, Object: "media_player.t", Value: phrase.Value{Kind: phrase.Repeat, Text: "off"}}, "Turn off repeat on media_player.t", "Die Wiederholung von media_player.t ausschalten"},
		{phrase.Sentence{Form: phrase.SetRepeat, Object: "media_player.t", Value: phrase.Value{Kind: phrase.Repeat, Text: "one"}}, "Make media_player.t repeat the current track", "media_player.t den aktuellen Titel wiederholen lassen"},
		{phrase.Sentence{Form: phrase.SetRepeat, Object: "media_player.t", Value: phrase.Value{Kind: phrase.Repeat, Text: "all"}}, "Make media_player.t repeat all tracks", "media_player.t alle Titel wiederholen lassen"},
		{
			phrase.Sentence{Form: phrase.TurnOnAt, Object: "light.t", Value: phrase.Value{Kind: phrase.Percent, Text: "40"}},
			"Turn on light.t at 40% brightness", "light.t mit 40\u00a0% Helligkeit einschalten",
		},
		{
			phrase.Sentence{Form: phrase.TurnOnWithTemperature, Object: "light.t", Value: phrase.Value{Kind: phrase.Kelvin, Text: "2700"}},
			"Turn on light.t at a colour temperature of 2700\u00a0K", "light.t mit einer Farbtemperatur von 2700\u00a0K einschalten",
		},
		{
			phrase.Sentence{Form: phrase.TurnOnInColour, Object: "light.t", Value: phrase.Value{Kind: phrase.Colour, Text: "#FF8800"}},
			"Turn on light.t in the colour #FF8800", "light.t in der Farbe #FF8800 einschalten",
		},
		{
			phrase.Sentence{Form: phrase.TurnOnWithEffect, Object: "light.t", Value: phrase.Value{Kind: phrase.Option, Text: "rainbow"}},
			"Turn on light.t with the effect \u201crainbow\u201d", "light.t mit dem Effekt \u201erainbow\u201c einschalten",
		},
		{
			phrase.Sentence{Form: phrase.SetTo, Object: "input_datetime.t", Value: phrase.Value{Kind: phrase.Moment, Text: "2026-12-20 08:00:00"}},
			"Set input_datetime.t to 2026-12-20 08:00:00", "input_datetime.t auf 2026-12-20 08:00:00 setzen",
		},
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
	if got := (phrase.Value{Text: "1"}).In(phrase.German); got != "" {
		t.Errorf("a value without a kind says %q", got)
	}
	// A temperature is never said without its unit, a mode never as text
	// the server has no word for.
	if got := (phrase.Value{Kind: phrase.Temperature, Text: "21"}).In(phrase.English); got != "" {
		t.Errorf("a temperature without a unit says %q", got)
	}
	if got := (phrase.Value{Kind: phrase.Mode, Text: "Heat"}).In(phrase.English); got != "" {
		t.Errorf("a mode the server has no word for says %q", got)
	}
	for _, v := range []phrase.Value{{Kind: phrase.Direction, Text: "sideways"}, {Kind: phrase.OnOff, Text: "on"}} {
		if got := v.In(phrase.English); got != "" {
			t.Errorf("%+v, which the server has no word for, says %q", v, got)
		}
	}
	// An oscillation is said only for a value the server has a word for.
	if got := (phrase.Sentence{Form: phrase.Oscillate, Object: "fan.t", Value: phrase.Value{Kind: phrase.OnOff, Text: "1"}}).In(phrase.German); got != "" {
		t.Errorf("an oscillation without a known value says %q", got)
	}
}

// Every one of Core's climate modes has a word in both languages, and the
// words differ from Core's identifier where the language needs it.
func TestEveryModeIsSaidInEnglishAndGerman(t *testing.T) {
	t.Parallel()
	if len(phrase.Modes()) != 7 {
		t.Fatalf("modes: %v, want Core's seven", phrase.Modes())
	}
	for _, m := range phrase.Modes() {
		v := phrase.Value{Kind: phrase.Mode, Text: m}
		if v.In(phrase.English) == "" || v.In(phrase.German) == "" {
			t.Errorf("mode %s: English %q, German %q", m, v.In(phrase.English), v.In(phrase.German))
		}
	}
}

// Each of a fan's two directions has a word in both languages.
func TestEveryDirectionIsSaidInEnglishAndGerman(t *testing.T) {
	t.Parallel()
	if !slices.Equal(phrase.Directions(), []string{"forward", "reverse"}) {
		t.Fatalf("directions: %v, want Core's two", phrase.Directions())
	}
	for _, d := range phrase.Directions() {
		v := phrase.Value{Kind: phrase.Direction, Text: d}
		if v.In(phrase.English) == "" || v.In(phrase.German) == "" {
			t.Errorf("direction %s: English %q, German %q", d, v.In(phrase.English), v.In(phrase.German))
		}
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
