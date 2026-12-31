// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package phrase renders the sentence that states what a call would do, in
// each language the server speaks. A sentence is a form, a noun the tool's
// declaration names, an identifier of a checked shape and a value of a
// checked shape (ADR 0009); the words are this package's, never the
// client's. It is rendered when it is shown:
// English for the audit log, the administrator's language
// on the sidebar page.
package phrase

import "strings"

// Language is a language a sentence is rendered in.
type Language string

// The languages the server speaks. Any other renders as English.
const (
	English Language = "en"
	German  Language = "de"
)

// Gender is the grammatical gender of a German noun; it chooses the
// article.
type Gender int

// The German genders.
const (
	Masculine Gender = iota + 1
	Feminine
	Neuter
)

// Noun is what a tool's object is called, in every language.
type Noun struct {
	// English is the noun without an article, Article its indefinite
	// article ("a" or "an").
	English, Article string
	// German is the noun without an article, Gender chooses its articles.
	German string
	Gender Gender
}

// Indefinite is the English noun with its indefinite article, for the
// tool's English title and description.
func (n Noun) Indefinite() string { return n.Article + " " + n.English }

// Complete reports whether the noun can be said in every language.
func (n Noun) Complete() bool {
	return n.English != "" && (n.Article == "a" || n.Article == "an") && n.German != "" &&
		(n.Gender == Masculine || n.Gender == Feminine || n.Gender == Neuter)
}

// Form is the shape of a sentence.
type Form int

// The forms. Run names a tool, TurnOn and TurnOff an entity; Create names a
// noun, Change and Delete a noun and an object. SetTo names an entity and a
// value; Press, Increment, Decrement and Reset an entity. Open, Close and
// Stop name an entity; SetOpen an entity and a Percent, how far it is
// open, as Core's position of a cover or a valve is (ADR 0010).
// SetTemperature names an entity and a Temperature, SetMode an entity and a
// Mode, SetSpeed and SetHumidity an entity and a Percent (ADR 0011).
// StartBackup names nothing: a backup with the settings stored in Home
// Assistant, whose retention may remove older automatic backups, reported
// when it starts (ADR 0018, decision 5). RestartCore names nothing: a
// restart of Core, during which every automation and ha-airlock's own
// connection stop, and which gives no answer when it runs, so its outcome
// is recorded as unknown (ADR 0018, decision 6). StartApp, StopApp and
// RestartApp name an App by its slug (ADR 0019, decision 5). UpdateApp
// names an App by its slug and the versions From and To; UpdateCore the
// versions only. Each says the backup made before it (ADR 0019,
// decision 9). Lock, Unlock and Unlatch name a lock, Unlatch with what it
// does: the door opens. Disarm, ArmHome, ArmAway, ArmNight and ArmVacation
// name an alarm panel, each arm form its mode (ADR 0024, decision 4).
// Play, Pause, NextTrack and PreviousTrack name a media player;
// SetVolume a media player and a Percent of its full volume, SelectSource
// a media player and an Option its source list holds (ADR 0025).
// Activate names a scene whose every entity the gate read and decided;
// ActivateUnread one whose content the gate could not read whole, and says
// so (ADR 0026). RunScript names a script, Trigger an automation whose
// actions run where its conditions hold, Enable and Disable an automation
// switched on or off, each with the entities its content acts on or
// reads; the Unread form of each says that the gate could not read it
// whole (ADR 0026). SetPreset names a climate device or a fan and an
// Option, its preset; SetFanMode, SetSwingMode and SetSwingHorizontalMode
// a climate device and an Option; SetDirection a fan and a Direction;
// Oscillate a fan and an OnOff, whether it is to oscillate; OpenTilt and
// CloseTilt a cover, SetTiltOpen a cover and a Percent, how far its tilt
// is open (ADR 0032). SetMode says a humidifier's mode, an Option, too.
// Clear names a text emptied; Start a timer or a vacuum started, StartFor
// a timer and a Duration it runs for; Cancel and Finish a timer ended,
// without or with its finished event; ReturnToBase, Locate and CleanSpot
// a vacuum; SetFanSpeed a vacuum and an Option, its fan speed;
// SetAwayMode a water heater and an OnOff (ADR 0033). TurnOnAt names a
// light and a Percent of its brightness, TurnOnWithTemperature a light
// and a Kelvin, TurnOnInColour a light and a Colour, TurnOnWithEffect a
// light and an Option, its effect: each says that the light is turned
// on, which the service does to a light that is off (ADR 0034). SetMuted
// names a media player and an OnOff, whether it is muted; SetShuffle a
// media player and an OnOff; SetRepeat a media player and a Repeat
// (ADR 0034). SelectSoundMode names a media player and an Option its
// sound mode list holds (ADR 0034).
const (
	Run Form = iota + 1
	TurnOn
	TurnOff
	Create
	Change
	Delete
	SetTo
	Press
	Increment
	Decrement
	Reset
	Open
	Close
	Stop
	SetOpen
	SetTemperature
	SetMode
	SetSpeed
	SetHumidity
	StartBackup
	RestartCore
	StartApp
	StopApp
	RestartApp
	UpdateApp
	UpdateCore
	Lock
	Unlock
	Unlatch
	Disarm
	ArmHome
	ArmAway
	ArmNight
	ArmVacation
	Play
	Pause
	NextTrack
	PreviousTrack
	SetVolume
	SelectSource
	Activate
	ActivateUnread
	RunScript
	RunScriptUnread
	Trigger
	TriggerUnread
	Enable
	EnableUnread
	Disable
	DisableUnread
	SetPreset
	SetFanMode
	SetSwingMode
	SetSwingHorizontalMode
	SetDirection
	Oscillate
	OpenTilt
	CloseTilt
	SetTiltOpen
	Clear
	Start
	StartFor
	Cancel
	Finish
	ReturnToBase
	StartMowing
	Locate
	CleanSpot
	SetFanSpeed
	SetAwayMode
	TurnOnAt
	TurnOnWithTemperature
	TurnOnInColour
	TurnOnWithEffect
	SetMuted
	SetShuffle
	SetRepeat
	SelectSoundMode
)

// ValueKind is what a value is, and so how it is said.
type ValueKind int

// The kinds of value. A Number is said with the digits the call sends, the
// decimal point as the language writes it; an Option in the language's
// quotation marks; a Percent with its digits and the sign as the
// language writes it. A Temperature is said as a Number with its Unit; a
// Mode by the server's own word for one of Core's climate modes; a
// Direction by the server's word for one of a fan's two directions; an
// OnOff, "true" or "false" as JSON writes it, as on or off. A Moment, a
// date, a time or both as Home Assistant's input_datetime state writes
// them, and a Duration, hours, minutes and seconds as a timer's state
// writes it, are said as written: their digits are the same in both
// languages (ADR 0033). A Kelvin, a light's colour temperature as a
// whole number, is said with the sign K; a Colour, six upper-case hex
// digits after #, as written. A Repeat is one of Core's three repeat
// modes, said by the sentence (ADR 0034).
const (
	Number ValueKind = iota + 1
	Option
	Percent
	Temperature
	Mode
	Direction
	OnOff
	Moment
	Duration
	Kelvin
	Colour
	Repeat
)

// Unit is the unit of a Temperature: the unit of the Home Assistant
// instance, which Core reads the value in (ADR 0011). Core knows these two
// and no other (util/unit_system.py:64, const.py:606-611 @640ddbbc619).
type Unit int

// The units. A Temperature without one is not said.
const (
	Celsius Unit = iota + 1
	Fahrenheit
)

func (u Unit) String() string {
	switch u {
	case Celsius:
		return "°C"
	case Fahrenheit:
		return "°F"
	}
	return ""
}

// Value is a value a call sets, as checked by the tool: the digits of a
// plain decimal for a Number and a Temperature, text of a closed shape
// for an Option, the digits of a whole number from 0 to 100 for a
// Percent, one of Modes for a Mode.
type Value struct {
	Kind ValueKind
	Text string
	// Unit is set for a Temperature.
	Unit Unit
}

// modeWords are the server's words for Core's climate modes
// (components/climate/const.py:24-47 @640ddbbc619), English as Core's
// strings.json names them (components/climate/strings.json), German as
// the server says them.
var modeWords = map[string][2]string{
	"off":       {"Off", "Aus"},
	"heat":      {"Heat", "Heizen"},
	"cool":      {"Cool", "Kühlen"},
	"heat_cool": {"Heat/Cool", "Heizen/Kühlen"},
	"auto":      {"Auto", "Automatisch"},
	"dry":       {"Dry", "Entfeuchten"},
	"fan_only":  {"Fan only", "Nur Lüfter"},
}

// Modes returns Core's climate modes, the only text a Mode holds.
func Modes() []string {
	return []string{"off", "heat", "cool", "heat_cool", "auto", "dry", "fan_only"}
}

// directionWords are the server's words for a fan's two directions
// (components/fan/const.py:23-24 @4bd327bcfb7).
var directionWords = map[string][2]string{
	"forward": {"forward", "vorwärts"},
	"reverse": {"reverse", "rückwärts"},
}

// Directions returns a fan's two directions, the only text a Direction
// holds.
func Directions() []string {
	return []string{"forward", "reverse"}
}

// Repeats returns Core's repeat modes (components/media_player/const.py:
// 146-151 @4bd327bcfb7), the only text a Repeat holds.
func Repeats() []string {
	return []string{"off", "one", "all"}
}

// repeatWords are the server's words for Core's repeat modes.
var repeatWords = map[string][2]string{
	"off": {"off", "aus"},
	"one": {"the current track", "den aktuellen Titel"},
	"all": {"all tracks", "alle Titel"},
}

// onOffWords are the server's words for the two values of an OnOff.
var onOffWords = map[string][2]string{
	"true":  {"on", "ein"},
	"false": {"off", "aus"},
}

// said says text by its entry in words, "" where it has none.
func said(words map[string][2]string, text string, l Language) string {
	w, ok := words[text]
	switch {
	case !ok:
		return ""
	case l == German:
		return w[1]
	}
	return w[0]
}

// In renders the value in the language l.
func (v Value) In(l Language) string {
	switch v.Kind {
	case Number:
		if l == German {
			return strings.Replace(v.Text, ".", ",", 1)
		}
		return v.Text
	case Option:
		if l == German {
			return "„" + v.Text + "“"
		}
		return "“" + v.Text + "”"
	case Percent:
		if l == German {
			return v.Text + "\u00a0%"
		}
		return v.Text + "%"
	case Temperature:
		if v.Unit.String() == "" {
			return ""
		}
		return Value{Kind: Number, Text: v.Text}.In(l) + "\u00a0" + v.Unit.String()
	case Mode:
		return said(modeWords, v.Text, l)
	case Direction:
		return said(directionWords, v.Text, l)
	case OnOff:
		return said(onOffWords, v.Text, l)
	case Moment:
		return v.Text
	case Duration:
		return v.Text + " (h:mm:ss)"
	case Kelvin:
		return v.Text + "\u00a0K"
	case Colour:
		return v.Text
	case Repeat:
		return said(repeatWords, v.Text, l)
	}
	return ""
}

// Sentence states what one call would do.
type Sentence struct {
	Form Form
	// Noun is set for Create, Change and Delete.
	Noun Noun
	// Object is the tool's name for Run, an identifier of a checked shape
	// otherwise. For Create it is empty, or the identifier the new object
	// will have where the client chose it, such as a script's entity.
	Object string
	// Value is set for SetTo, SetOpen, SetTemperature, SetMode, SetSpeed,
	// SetHumidity, SetVolume, SelectSource, SetPreset, SetFanMode,
	// SetSwingMode, SetSwingHorizontalMode, SetDirection, Oscillate,
	// SetTiltOpen, StartFor, SetFanSpeed, SetAwayMode, TurnOnAt,
	// TurnOnWithTemperature, TurnOnInColour and TurnOnWithEffect.
	Value Value
	// From and To are the installed and the latest version, of a checked
	// shape, for UpdateApp and UpdateCore.
	From, To string
}

// In renders the sentence in the language l.
func (s Sentence) In(l Language) string {
	if l == German {
		return s.german()
	}
	return s.english()
}

func (s Sentence) english() string {
	switch s.Form {
	case Run:
		return "Run " + s.Object
	case TurnOn:
		return "Turn on " + s.Object
	case TurnOff:
		return "Turn off " + s.Object
	case Create:
		if s.Object != "" {
			return "Create the " + s.Noun.English + " " + s.Object
		}
		return "Create " + s.Noun.Article + " " + s.Noun.English
	case Change:
		return "Change the " + s.Noun.English + " " + s.Object
	case Delete:
		return "Delete the " + s.Noun.English + " " + s.Object
	case SetTo:
		return "Set " + s.Object + " to " + s.Value.In(English)
	case Press:
		return "Press " + s.Object
	case Increment:
		return "Increase " + s.Object
	case Decrement:
		return "Decrease " + s.Object
	case Reset:
		return "Reset " + s.Object
	case Open:
		return "Open " + s.Object
	case Close:
		return "Close " + s.Object
	case Stop:
		return "Stop " + s.Object
	case SetOpen:
		return "Set " + s.Object + " to " + s.Value.In(English) + " open"
	case SetTemperature:
		return "Set " + s.Object + " to " + s.Value.In(English)
	case SetMode:
		return "Set " + s.Object + " to the mode " + s.Value.In(English)
	case SetSpeed:
		return "Set " + s.Object + " to " + s.Value.In(English) + " speed"
	case SetHumidity:
		return "Set " + s.Object + " to " + s.Value.In(English) + " humidity"
	case StartBackup:
		return "Start a backup with the settings stored in Home Assistant. Under their retention it may remove " +
			"older automatic backups; it is reported when it starts, not when it finishes"
	case RestartCore:
		return "Restart Home Assistant Core. Until it is back, every automation stops and ha-airlock cannot reach " +
			"Home Assistant; a restart that runs gives no answer, so its outcome is recorded as unknown"
	case StartApp:
		return "Start the App " + s.Object
	case StopApp:
		return "Stop the App " + s.Object + ". What it serves stops with it until it is started again"
	case RestartApp:
		return "Restart the App " + s.Object + ". What it serves is gone until it is back"
	case UpdateApp:
		return "Update the App " + s.Object + " from " + s.From + " to its latest version, " + s.To + " as Home Assistant last read it. Home Assistant first makes a " +
			"backup of the App and then deletes its older update backups beyond the number it keeps"
	case UpdateCore:
		return "Update Home Assistant Core from " + s.From + " to its latest version, " + s.To + " as Home Assistant last read it. Home Assistant first makes a backup, " +
			"with the settings stored in it where they are set, whose retention may remove older automatic backups. " +
			"Until Core is back, every automation stops and ha-airlock cannot reach Home Assistant, so the outcome " +
			"is recorded as unknown"
	default:
		return s.securedEnglish()
	}
}

func (s Sentence) german() string {
	switch s.Form {
	case Run:
		return s.Object + " ausführen"
	case TurnOn:
		return s.Object + " einschalten"
	case TurnOff:
		return s.Object + " ausschalten"
	case Create:
		if s.Object != "" {
			return capitalized(definite(s.Noun.Gender)) + " " + s.Noun.German + " " + s.Object + " anlegen"
		}
		return capitalized(indefinite(s.Noun.Gender)) + " " + s.Noun.German + " anlegen"
	case Change:
		return capitalized(definite(s.Noun.Gender)) + " " + s.Noun.German + " " + s.Object + " ändern"
	case Delete:
		return capitalized(definite(s.Noun.Gender)) + " " + s.Noun.German + " " + s.Object + " löschen"
	case SetTo:
		return s.Object + " auf " + s.Value.In(German) + " setzen"
	case Press:
		return s.Object + " drücken"
	case Increment:
		return s.Object + " erhöhen"
	case Decrement:
		return s.Object + " verringern"
	case Reset:
		return s.Object + " zurücksetzen"
	case Open:
		return s.Object + " öffnen"
	case Close:
		return s.Object + " schließen"
	case Stop:
		return s.Object + " anhalten"
	case SetOpen:
		return s.Object + " auf " + s.Value.In(German) + " offen stellen"
	case SetTemperature:
		return s.Object + " auf " + s.Value.In(German) + " stellen"
	case SetMode:
		return s.Object + " auf den Modus " + s.Value.In(German) + " stellen"
	case SetSpeed:
		return s.Object + " auf " + s.Value.In(German) + " Geschwindigkeit stellen"
	case SetHumidity:
		return s.Object + " auf " + s.Value.In(German) + " Luftfeuchtigkeit stellen"
	case StartBackup:
		return "Ein Backup mit den in Home Assistant gespeicherten Einstellungen starten. Nach deren " +
			"Aufbewahrungsregel kann es ältere automatische Backups entfernen; gemeldet wird der Start, nicht das Ende"
	case RestartCore:
		return "Home Assistant Core neu starten. Bis er zurück ist, halten alle Automationen an und ha-airlock " +
			"erreicht Home Assistant nicht; ein Neustart, der läuft, antwortet nicht, daher wird sein Ergebnis als " +
			"unbekannt verzeichnet"
	case StartApp:
		return "Die App " + s.Object + " starten"
	case StopApp:
		return "Die App " + s.Object + " stoppen. Was sie bereitstellt, hält mit ihr an, bis sie wieder gestartet wird"
	case RestartApp:
		return "Die App " + s.Object + " neu starten. Was sie bereitstellt, fehlt, bis sie zurück ist"
	case UpdateApp:
		return "Die App " + s.Object + " von " + s.From + " auf ihre neueste Version aktualisieren, nach dem letzten Stand von Home Assistant " + s.To + ". Home Assistant sichert " +
			"zuerst die App und löscht dann ihre älteren Update-Backups über die Zahl hinaus, die es behält"
	case UpdateCore:
		return "Home Assistant Core von " + s.From + " auf die neueste Version aktualisieren, nach dem letzten Stand von Home Assistant " + s.To + ". Home Assistant macht zuerst " +
			"ein Backup, mit den darin gespeicherten Einstellungen, wo sie gesetzt sind, deren Aufbewahrungsregel " +
			"ältere automatische Backups entfernen kann. Bis Core zurück ist, halten alle Automationen an und " +
			"ha-airlock erreicht Home Assistant nicht, daher wird das Ergebnis als unbekannt verzeichnet"
	default:
		return s.securedGerman()
	}
}

// definite and indefinite are the German articles in the accusative, the
// case of the object of every form.
func definite(g Gender) string {
	switch g {
	case Feminine:
		return "die"
	case Neuter:
		return "das"
	case Masculine:
	}
	return "den"
}

func indefinite(g Gender) string {
	switch g {
	case Feminine:
		return "eine"
	case Neuter:
		return "ein"
	case Masculine:
	}
	return "einen"
}

func capitalized(word string) string {
	return strings.ToUpper(word[:1]) + word[1:]
}

// Note is a remark of the server on what a change brings with it.
type Note int

// The notes. None is no note.
const (
	None Note = iota
	// AreaFloorMoves is said when an area is moved to another floor.
	AreaFloorMoves
	// SceneWrite is said for every write of a scene: what Core does
	// beside it (components/config/scene.py:27-29, :79-82,
	// components/config/view.py:258-263 @78677c03648).
	SceneWrite
	// ScriptWrite is said for every write of a script: what Core does
	// beside it, and what a script is once written
	// (components/config/view.py:136-143, :258-263,
	// components/script/util.py:149-158, components/script/entity.py:482-485
	// @cb180946f06).
	ScriptWrite
	// AutomationWrite is said for every write of an automation: what Core
	// does beside it, and what an automation is once written
	// (components/config/automation.py:91-92, components/config/view.py:140-143,
	// :258-263, components/automation/util.py:278-282,
	// components/automation/entity.py:433-434, :487-489, :604-610
	// @cb180946f06).
	AutomationWrite
	// SceneDelete, ScriptDelete and AutomationDelete are said for a
	// deletion: what Core does with it, and what an undo gives back
	// (notes/adr0008-delete-plan.md §1: components/config/view.py:147-165,
	// :258-262, config/automation.py:29-38, helpers/entity.py:1717-1738,
	// components/automation/entity.py:603-610,
	// components/script/entity.py:481-485,
	// helpers/entity_registry.py:97, :1689-1712, helpers/restore_state.py:33
	// @cb180946f06).
	SceneDelete
	ScriptDelete
	AutomationDelete
	// DashboardWrite is said for every write of a dashboard: who sees it
	// once written and what its cards do (ADR 0017: lovelace/config has no
	// require_admin, components/lovelace/websocket.py:130-146; a card's
	// action runs on the viewer's connection,
	// panels/lovelace/common/handle-action.ts:166-178 @eb666715ed2).
	DashboardWrite
	// DashboardDelete is said for a deletion of a dashboard: Core deletes
	// its configuration with it (components/lovelace/__init__.py:193-195
	// @7cabde12812), and the undo creates both again (ADR 0017,
	// decision 11).
	DashboardDelete
	// HelperValueMoves is said for a change of a helper's settings that can
	// move its present value: a number and a counter are cut to new limits
	// (components/input_number/entity.py:130-135, counter/entity.py:93-102,
	// :159-163), a text outside them becomes the initial one or none
	// (input_text/entity.py:55-68, :130-135), a dropdown whose option is
	// gone has no state (input_select/entity.py:122-127,
	// components/select/entity.py:49-54), a date or time that is dropped or
	// added gives the state another form (input_datetime/entity.py:271-274
	// @cdb49efc161).
	HelperValueMoves
	// HelperIDUnknown is said for the creation of a helper whose name
	// ha-airlock cannot turn into an entity id as Home Assistant does.
	HelperIDUnknown
)

// Notes returns every note but None, for a check that each is said in
// every language.
func Notes() []Note {
	return []Note{
		AreaFloorMoves, SceneWrite, ScriptWrite, AutomationWrite, SceneDelete, ScriptDelete, AutomationDelete,
		DashboardWrite, DashboardDelete, HelperValueMoves, HelperIDUnknown,
	}
}

// In renders the note in the language l; None renders empty.
func (n Note) In(l Language) string {
	switch n {
	case AreaFloorMoves:
		if l == German {
			return "Die Entitäten dieses Bereichs ziehen mit ihm auf die neue Etage um. Eine Regel über eine Etage " +
				"erreicht sie dort; eine Rückfrage für jede einzelne gibt es nicht."
		}
		return "The entities of this area move to the new floor with it. A rule over a floor " +
			"reaches them there; they are not asked about one by one."
	case SceneWrite:
		if l == German {
			return "Home Assistant lädt dabei alle Szenen neu. Szenen ohne ID bekommen eine, und scenes.yaml wird " +
				"neu geschrieben: Kommentare darin gehen verloren. Jede Entität unten wird beim Aktivieren der Szene " +
				"in den genannten Zustand gebracht; neben ihr steht die Regel, die sie zugelassen hat."
		}
		return "Home Assistant reloads every scene with it. Scenes without an id get one, and scenes.yaml is " +
			"written anew: comments in it are lost. Each entity below is set to the stated state when the scene is " +
			"activated; beside it is the rule that allowed it."
	case ScriptWrite:
		if l == German {
			return "Home Assistant lädt dabei seine Skripte neu: Läufe dieses Skripts werden angehalten, andere Skripte " +
				"laufen weiter. scripts.yaml wird neu geschrieben: Kommentare darin gehen verloren. Einmal geschrieben, " +
				"führt jeder das Skript aus, der in Home Assistant Skripte ausführen darf, ohne ha-airlock. Auf jede " +
				"Entität unten wirkt das Skript, oder es liest sie; neben ihr steht die Regel, die das zugelassen hat."
		}
		return "Home Assistant reloads its scripts with it: runs of this script in progress are stopped, other scripts " +
			"keep running. scripts.yaml is written anew: comments in it are lost. Once written, anyone who may run " +
			"scripts in Home Assistant runs it, without ha-airlock. Each entity below is acted on or read by the " +
			"script; beside it is the rule that allowed that."
	case AutomationWrite:
		if l == German {
			return "Einmal geschrieben, läuft die Automation von selbst, sobald einer ihrer Auslöser eintritt: ohne " +
				"Benutzer und ohne ha-airlock. Eine neue Automation ist sofort eingeschaltet. Bei einer Änderung werden " +
				"laufende Ausführungen dieser Automation angehalten; andere Automationen laufen weiter. automations.yaml " +
				"wird neu geschrieben: Kommentare darin gehen verloren, und Automationen ohne ID bekommen eine. Auf " +
				"jede Entität unten wirkt die Automation, oder sie liest sie; neben ihr steht die Regel, die das " +
				"zugelassen hat."
		}
		return "Once written, the automation runs by itself whenever one of its triggers fires: without a user and " +
			"without ha-airlock. A new automation is switched on at once. On a change, runs of this automation in " +
			"progress are stopped; other automations keep running. automations.yaml is written anew: comments in it " +
			"are lost, and automations without an id get one. Each entity below is acted on or read by the " +
			"automation; beside it is the rule that allowed that."
	case DashboardWrite:
		if l == German {
			return "Einmal geschrieben, sieht jeder das Dashboard, der es in Home Assistant öffnet, ohne ha-airlock. " +
				"„Nur für Administratoren“ blendet es nur in der Seitenleiste aus: seine Konfiguration kann jeder " +
				"Benutzer lesen. ha-airlock hat jede Aktion der Karten selbst geschrieben: keine, oder das Umschalten " +
				"der Entität einer Kachel beim Tippen auf ihr Symbol (Halten wirkt wie einmal, Doppeltippen wie zweimal " +
				"Tippen), das über die Verbindung des Betrachters läuft. " +
				"Jede Entität unten wird vom Dashboard gezeigt oder geschaltet; neben ihr steht die Regel, die das " +
				"zugelassen hat."
		}
		return "Once written, the dashboard is shown to everyone who opens it in Home Assistant, without ha-airlock. " +
			"Administrators only hides it from the sidebar only: any user can read its configuration. ha-airlock " +
			"wrote every action of its cards itself: none, or the toggle of a tile's entity on a tap on its icon " +
			"(a hold acts as one tap, a double tap as two), " +
			"which runs on the viewer's connection. Each entity below is shown or switched by the dashboard; beside " +
			"it is the rule that allowed that."
	case DashboardDelete:
		if l == German {
			return "Gelöscht verschwindet das Dashboard mit seiner Konfiguration aus der Seitenleiste. Rückgängig " +
				"machen legt es unter seinem URL-Pfad wieder an, mit seinen Feldern und seinen Ansichten. Jede " +
				"Entität unten wird darin genannt; neben ihr steht die Regel, die das zugelassen hat."
		}
		return "Once deleted, the dashboard and its configuration are gone from the sidebar. An undo creates it " +
			"again under its URL path, with its fields and its views. Each entity below is named by it; beside it " +
			"is the rule that allowed that."
	case HelperValueMoves:
		if l == German {
			return "Diese Änderung kann den jetzigen Wert des Helfers verändern: Passt er nicht mehr zu den neuen " +
				"Einstellungen, ersetzt oder verwirft Home Assistant ihn. Was auf den Helfer reagiert, reagiert auch darauf."
		}
		return "This change can move the helper's present value: where it no longer fits the new settings, Home " +
			"Assistant replaces or drops it. Whatever reacts to the helper reacts to that as well."
	case HelperIDUnknown:
		if l == German {
			return "Home Assistant bildet die Entitäts-ID aus dem Namen; welche es wird, kann ha-airlock bei diesem " +
				"Namen nicht vorhersagen. Nennt deine Konfiguration diese ID schon, wirkt der neue Helfer dort sofort."
		}
		return "Home Assistant makes the entity id from the name; ha-airlock cannot say which it will be for this " +
			"name. Where your configuration names that id already, the new helper takes effect there at once."
	case SceneDelete, ScriptDelete, AutomationDelete:
		return n.deletion(l)
	case None:
	}
	return ""
}

// deletion renders the note of a deletion.
func (n Note) deletion(l Language) string {
	german := l == German
	var what string
	switch n {
	case SceneDelete:
		what = "Once deleted, the scene can no longer be activated; whatever activates it fails. scenes.yaml is " +
			"written anew: comments in it are lost."
		if german {
			what = "Gelöscht lässt sich die Szene nicht mehr aktivieren; was sie aktiviert, schlägt fehl. scenes.yaml " +
				"wird neu geschrieben: Kommentare darin gehen verloren."
		}
	case ScriptDelete:
		what = "Once deleted, the script no longer runs: runs in progress are stopped, and its action script.<key> " +
			"is gone, so every automation, script or dashboard that calls it fails. scripts.yaml is written anew: " +
			"comments in it are lost."
		if german {
			what = "Gelöscht läuft das Skript nicht mehr: laufende Ausführungen werden angehalten, und seine Aktion " +
				"script.<Schlüssel> verschwindet, sodass jede Automation, jedes Skript und jedes Dashboard, das sie " +
				"aufruft, fehlschlägt. scripts.yaml wird neu geschrieben: Kommentare darin gehen verloren."
		}
	case AutomationDelete:
		what = "Once deleted, the automation no longer runs, so what it did by itself no longer happens; runs in " +
			"progress are stopped. automations.yaml is written anew: comments in it are lost."
		if german {
			what = "Gelöscht läuft die Automation nicht mehr: was sie von selbst tat, geschieht nicht mehr; laufende " +
				"Ausführungen werden angehalten. automations.yaml wird neu geschrieben: Kommentare darin gehen verloren."
		}
	default:
		return ""
	}
	refers := " What refers to it, listed below, is not changed. Each entity below is named by it; beside it is " +
		"the rule that allowed that."
	kept := "entity id, labels, area, name and icon"
	window := "29 days"
	if n == AutomationDelete {
		kept, window = "entity id, labels, area, name, icon, and whether it is on", "29 days, 6 if it is switched off"
	}
	undo := " An undo is offered for " + window + " and creates it again under its key with what Home Assistant kept " +
		"of it: " + kept + "."
	if german {
		refers = " Was darauf verweist, unten aufgeführt, wird nicht geändert. Jede Entität unten wird darin genannt; " +
			"neben ihr steht die Regel, die das zugelassen hat."
		kept, window = "Entitäts-ID, Labels, Bereich, Name und Symbol", "29 Tage lang"
		if n == AutomationDelete {
			kept, window = "Entitäts-ID, Labels, Bereich, Name, Symbol und ob es eingeschaltet ist",
				"29 Tage lang (6, wenn die Automation ausgeschaltet ist)"
		}
		undo = " Rückgängig machen wird " + window + " angeboten und legt das Objekt unter seinem Schlüssel " +
			"wieder an, mit dem, was Home Assistant davon behalten hat: " + kept + "."
	}
	return what + refers + undo
}

// securedEnglish and securedGerman say the forms of a lock and an alarm
// panel (ADR 0024), the kinds under the lock minimum; "" for any other.
func (s Sentence) securedEnglish() string {
	switch s.Form {
	case Lock:
		return "Lock " + s.Object
	case Unlock:
		return "Unlock " + s.Object
	case Unlatch:
		return "Unlatch " + s.Object + ": the door opens"
	case Disarm:
		return "Disarm " + s.Object
	case ArmHome:
		return "Arm " + s.Object + ": home"
	case ArmAway:
		return "Arm " + s.Object + ": away"
	case ArmNight:
		return "Arm " + s.Object + ": night"
	case ArmVacation:
		return "Arm " + s.Object + ": vacation"
	default:
	}
	return s.mediaEnglish()
}

func (s Sentence) securedGerman() string {
	switch s.Form {
	case Lock:
		return s.Object + " verriegeln"
	case Unlock:
		return s.Object + " entriegeln"
	case Unlatch:
		return s.Object + " öffnen: die Tür geht auf"
	case Disarm:
		return s.Object + " unscharf schalten"
	case ArmHome:
		return s.Object + " scharf schalten: zu Hause"
	case ArmAway:
		return s.Object + " scharf schalten: abwesend"
	case ArmNight:
		return s.Object + " scharf schalten: Nacht"
	case ArmVacation:
		return s.Object + " scharf schalten: Urlaub"
	default:
	}
	return s.mediaGerman()
}

// mediaEnglish and mediaGerman say the forms of a media player (ADR
// 0025); "" for any other.
func (s Sentence) mediaEnglish() string {
	switch s.Form {
	case Play:
		return "Play " + s.Object
	case Pause:
		return "Pause " + s.Object
	case NextTrack:
		return "Skip " + s.Object + " to the next track"
	case PreviousTrack:
		return "Return " + s.Object + " to the previous track"
	case SetVolume:
		return "Set the volume of " + s.Object + " to " + s.Value.In(English)
	case SelectSource:
		return "Switch " + s.Object + " to the source " + s.Value.In(English)
	case Activate:
		return "Activate " + s.Object + ", which sets each entity listed below"
	case ActivateUnread:
		return "Activate " + s.Object + ". ha-airlock cannot read everything it does: it may act on entities that are not listed below"
	default:
	}
	return s.runEnglish()
}

// unreadEnglish and unreadGerman are what the Unread form of a run adds.
const (
	unreadEnglish = ". ha-airlock cannot read everything it does: it may act on entities that are not listed below"
	unreadGerman  = ". ha-airlock kann nicht alles lesen, was es tut: es kann auf Entitäten wirken, die unten nicht aufgeführt sind"
)

// runEnglish and runGerman say the forms of a script and an automation
// (ADR 0026); "" for any other.
func (s Sentence) runEnglish() string {
	switch s.Form {
	case RunScript:
		return "Run " + s.Object + ", which acts on or reads the entities listed below"
	case RunScriptUnread:
		return "Run " + s.Object + unreadEnglish
	case Trigger:
		return "Run the actions of " + s.Object + " where its conditions hold; it acts on or reads the entities listed below"
	case TriggerUnread:
		return "Run the actions of " + s.Object + " where its conditions hold" + unreadEnglish
	case Enable:
		return "Turn on " + s.Object + ": from now on its triggers start it, and it acts on or reads the entities listed below"
	case EnableUnread:
		return "Turn on " + s.Object + ": from now on its triggers start it" + unreadEnglish
	case Disable:
		return "Turn off " + s.Object + ": its triggers no longer start it and a run in progress stops; it acts on or reads the entities listed below"
	case DisableUnread:
		return "Turn off " + s.Object + ": its triggers no longer start it and a run in progress stops" + unreadEnglish
	default:
	}
	return s.deviceEnglish()
}

func (s Sentence) runGerman() string {
	switch s.Form {
	case RunScript:
		return s.Object + " ausführen; es wirkt auf die unten aufgeführten Entitäten oder liest sie"
	case RunScriptUnread:
		return s.Object + " ausführen" + unreadGerman
	case Trigger:
		return "Die Aktionen von " + s.Object + " ausführen, wo ihre Bedingungen erfüllt sind; es wirkt auf die unten aufgeführten Entitäten oder liest sie"
	case TriggerUnread:
		return "Die Aktionen von " + s.Object + " ausführen, wo ihre Bedingungen erfüllt sind" + unreadGerman
	case Enable:
		return s.Object + " einschalten: ab jetzt starten es seine Auslöser, und es wirkt auf die unten aufgeführten Entitäten oder liest sie"
	case EnableUnread:
		return s.Object + " einschalten: ab jetzt starten es seine Auslöser" + unreadGerman
	case Disable:
		return s.Object + " ausschalten: seine Auslöser starten es nicht mehr, und ein laufender Durchlauf endet; es wirkt auf die unten aufgeführten Entitäten oder liest sie"
	case DisableUnread:
		return s.Object + " ausschalten: seine Auslöser starten es nicht mehr, und ein laufender Durchlauf endet" + unreadGerman
	default:
	}
	return s.deviceGerman()
}

// deviceEnglish and deviceGerman say the forms of a climate device's, a
// fan's, a humidifier's and a cover's further settings (ADR 0032); "" for
// any other. Oscillate is said by its value; one it has no word for is
// not said.
func (s Sentence) deviceEnglish() string {
	switch s.Form {
	case SetPreset:
		return "Set " + s.Object + " to the preset " + s.Value.In(English)
	case SetFanMode:
		return "Set the fan mode of " + s.Object + " to " + s.Value.In(English)
	case SetSwingMode:
		return "Set the swing mode of " + s.Object + " to " + s.Value.In(English)
	case SetSwingHorizontalMode:
		return "Set the horizontal swing mode of " + s.Object + " to " + s.Value.In(English)
	case SetDirection:
		return "Set the direction of " + s.Object + " to " + s.Value.In(English)
	case Oscillate:
		switch s.Value {
		case Value{Kind: OnOff, Text: "true"}:
			return "Make " + s.Object + " oscillate"
		case Value{Kind: OnOff, Text: "false"}:
			return "Stop " + s.Object + " oscillating"
		}
	case OpenTilt:
		return "Tilt " + s.Object + " open"
	case CloseTilt:
		return "Tilt " + s.Object + " closed"
	case SetTiltOpen:
		return "Set the tilt of " + s.Object + " to " + s.Value.In(English) + " open"
	case Clear:
		return "Clear " + s.Object
	case Start:
		return "Start " + s.Object
	case StartFor:
		return "Start " + s.Object + " for " + s.Value.In(English)
	case Cancel:
		return "Cancel " + s.Object
	case Finish:
		return "Finish " + s.Object + ": it ends as if it had run out"
	case ReturnToBase:
		return "Send " + s.Object + " back to its dock"
	case StartMowing:
		return "Start " + s.Object + " mowing"
	case Locate:
		return "Make " + s.Object + " signal where it is"
	case CleanSpot:
		return "Make " + s.Object + " clean the spot where it stands"
	case SetFanSpeed:
		return "Set the fan speed of " + s.Object + " to " + s.Value.In(English)
	case SetAwayMode:
		switch s.Value {
		case Value{Kind: OnOff, Text: "true"}:
			return "Turn on the away mode of " + s.Object
		case Value{Kind: OnOff, Text: "false"}:
			return "Turn off the away mode of " + s.Object
		}
	default:
		return s.lightEnglish()
	}
	return ""
}

// lightEnglish and lightGerman say the forms of a light with a value
// (ADR 0034); "" for any other.
func (s Sentence) lightEnglish() string {
	switch s.Form {
	case TurnOnAt:
		return "Turn on " + s.Object + " at " + s.Value.In(English) + " brightness"
	case TurnOnWithTemperature:
		return "Turn on " + s.Object + " at a colour temperature of " + s.Value.In(English)
	case TurnOnInColour:
		return "Turn on " + s.Object + " in the colour " + s.Value.In(English)
	case TurnOnWithEffect:
		return "Turn on " + s.Object + " with the effect " + s.Value.In(English)
	default:
	}
	return s.playbackEnglish()
}

// playbackEnglish and playbackGerman say a media player's mute, shuffle
// and repeat (ADR 0034); "" for any other form or value.
func (s Sentence) playbackEnglish() string {
	switch {
	case s.Form == SetMuted && s.Value == Value{Kind: OnOff, Text: "true"}:
		return "Mute " + s.Object
	case s.Form == SetMuted && s.Value == Value{Kind: OnOff, Text: "false"}:
		return "Unmute " + s.Object
	case s.Form == SetShuffle && s.Value == Value{Kind: OnOff, Text: "true"}:
		return "Turn on shuffle on " + s.Object
	case s.Form == SetShuffle && s.Value == Value{Kind: OnOff, Text: "false"}:
		return "Turn off shuffle on " + s.Object
	case s.Form == SetRepeat && s.Value == Value{Kind: Repeat, Text: "off"}:
		return "Turn off repeat on " + s.Object
	case s.Form == SetRepeat && s.Value == Value{Kind: Repeat, Text: "one"}:
		return "Make " + s.Object + " repeat the current track"
	case s.Form == SetRepeat && s.Value == Value{Kind: Repeat, Text: "all"}:
		return "Make " + s.Object + " repeat all tracks"
	case s.Form == SelectSoundMode && s.Value.Kind == Option:
		return "Switch " + s.Object + " to the sound mode " + s.Value.In(English)
	}
	return ""
}

func (s Sentence) playbackGerman() string {
	switch {
	case s.Form == SetMuted && s.Value == Value{Kind: OnOff, Text: "true"}:
		return s.Object + " stummschalten"
	case s.Form == SetMuted && s.Value == Value{Kind: OnOff, Text: "false"}:
		return "Die Stummschaltung von " + s.Object + " aufheben"
	case s.Form == SetShuffle && s.Value == Value{Kind: OnOff, Text: "true"}:
		return "Die Zufallswiedergabe von " + s.Object + " einschalten"
	case s.Form == SetShuffle && s.Value == Value{Kind: OnOff, Text: "false"}:
		return "Die Zufallswiedergabe von " + s.Object + " ausschalten"
	case s.Form == SetRepeat && s.Value == Value{Kind: Repeat, Text: "off"}:
		return "Die Wiederholung von " + s.Object + " ausschalten"
	case s.Form == SetRepeat && s.Value == Value{Kind: Repeat, Text: "one"}:
		return s.Object + " den aktuellen Titel wiederholen lassen"
	case s.Form == SetRepeat && s.Value == Value{Kind: Repeat, Text: "all"}:
		return s.Object + " alle Titel wiederholen lassen"
	case s.Form == SelectSoundMode && s.Value.Kind == Option:
		return s.Object + " auf den Klangmodus " + s.Value.In(German) + " umschalten"
	}
	return ""
}

func (s Sentence) lightGerman() string {
	switch s.Form {
	case TurnOnAt:
		return s.Object + " mit " + s.Value.In(German) + " Helligkeit einschalten"
	case TurnOnWithTemperature:
		return s.Object + " mit einer Farbtemperatur von " + s.Value.In(German) + " einschalten"
	case TurnOnInColour:
		return s.Object + " in der Farbe " + s.Value.In(German) + " einschalten"
	case TurnOnWithEffect:
		return s.Object + " mit dem Effekt " + s.Value.In(German) + " einschalten"
	default:
	}
	return s.playbackGerman()
}

func (s Sentence) deviceGerman() string {
	switch s.Form {
	case SetPreset:
		return s.Object + " auf die Voreinstellung " + s.Value.In(German) + " stellen"
	case SetFanMode:
		return "Den Lüftermodus von " + s.Object + " auf " + s.Value.In(German) + " stellen"
	case SetSwingMode:
		return "Den Schwenkmodus von " + s.Object + " auf " + s.Value.In(German) + " stellen"
	case SetSwingHorizontalMode:
		return "Den horizontalen Schwenkmodus von " + s.Object + " auf " + s.Value.In(German) + " stellen"
	case SetDirection:
		return "Die Drehrichtung von " + s.Object + " auf " + s.Value.In(German) + " stellen"
	case Oscillate:
		switch s.Value {
		case Value{Kind: OnOff, Text: "true"}:
			return s.Object + " schwenken lassen"
		case Value{Kind: OnOff, Text: "false"}:
			return "Das Schwenken von " + s.Object + " beenden"
		}
	case OpenTilt:
		return "Die Lamellen von " + s.Object + " öffnen"
	case CloseTilt:
		return "Die Lamellen von " + s.Object + " schließen"
	case SetTiltOpen:
		return "Die Lamellen von " + s.Object + " auf " + s.Value.In(German) + " offen stellen"
	case Clear:
		return s.Object + " leeren"
	case Start:
		return s.Object + " starten"
	case StartFor:
		return s.Object + " für " + s.Value.In(German) + " starten"
	case Cancel:
		return s.Object + " abbrechen"
	case Finish:
		return s.Object + " beenden: er endet, als wäre er abgelaufen"
	case ReturnToBase:
		return s.Object + " zur Ladestation zurückschicken"
	case StartMowing:
		return s.Object + " mähen lassen"
	case Locate:
		return s.Object + " melden lassen, wo er ist"
	case CleanSpot:
		return s.Object + " die Stelle reinigen lassen, an der er steht"
	case SetFanSpeed:
		return "Die Saugstufe von " + s.Object + " auf " + s.Value.In(German) + " stellen"
	case SetAwayMode:
		switch s.Value {
		case Value{Kind: OnOff, Text: "true"}:
			return "Den Abwesenheitsmodus von " + s.Object + " einschalten"
		case Value{Kind: OnOff, Text: "false"}:
			return "Den Abwesenheitsmodus von " + s.Object + " ausschalten"
		}
	default:
		return s.lightGerman()
	}
	return ""
}

func (s Sentence) mediaGerman() string {
	switch s.Form {
	case Play:
		return s.Object + " abspielen"
	case Pause:
		return s.Object + " pausieren"
	case NextTrack:
		return s.Object + " zum nächsten Titel springen lassen"
	case PreviousTrack:
		return s.Object + " zum vorherigen Titel springen lassen"
	case SetVolume:
		return "Die Lautstärke von " + s.Object + " auf " + s.Value.In(German) + " stellen"
	case SelectSource:
		return s.Object + " auf die Quelle " + s.Value.In(German) + " umschalten"
	case Activate:
		return s.Object + " aktivieren; sie setzt jede unten aufgeführte Entität"
	case ActivateUnread:
		return s.Object + " aktivieren. ha-airlock kann nicht alles lesen, was sie tut: sie kann auf Entitäten wirken, die unten nicht aufgeführt sind"
	default:
	}
	return s.runGerman()
}
