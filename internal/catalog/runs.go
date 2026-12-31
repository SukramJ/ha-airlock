// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"encoding/json"
	"errors"

	"github.com/SukramJ/ha-airlock/internal/phrase"
)

// runTools are the tools of tier R1 that run configuration: each is decided
// for its entity and for every entity its content names, read by the gate
// at the call (ADR 0026).
func runTools() []Tool {
	return []Tool{sceneTurnOn(), scriptTurnOn(), automationTrigger(), automationTurnOn(), automationTurnOff()}
}

// decidedOnly is what every run tool's description adds: how its content
// is decided and when it waits.
const decidedOnly = " The owner's rules decide it and every entity its content acts on or reads, as Home Assistant " +
	"runs it at the call; one the rules do not allow refuses the call. Where it acts on a lock, an alarm panel, a " +
	"garage, door or gate cover, a gas valve, a setting or a button of a device that holds one, the switch one is made of or a text in password mode, " +
	"or what it does cannot be read whole, the call waits for the owner's " +
	"approval. A step is read whole where it calls a service a control tool calls, with the data that tool sends, or notify.send_message with a fixed text. " +
	"A scene, a script or an automation it calls through one of the run tools' services, without data, is read " +
	"through the call and decided the same way; the approval holds while each of them is the same. " +
	"Depending on the rules it waits for the approval in any case: it runs once the owner approves while the call is open; otherwise it returns without having run, and " +
	"runs when it is repeated with the same arguments after the approval, while its content is the same."

// readsContent makes t a run: the gate reads its content (RunContent) and
// decides it before the tool states its action, and the sentence says
// where the content could not be read whole (unread).
func readsContent(t Tool, unread phrase.Form) Tool {
	t.Reads = RunContent
	act := t.Act
	t.Act = func(args json.RawMessage, facts Facts) (Action, error) {
		if facts.Content == nil {
			// Nothing is run without the gate's read of what it does.
			return Action{}, errors.New("what it does was not read")
		}
		action, err := act(args, facts)
		if err == nil && facts.Content.Unread != "" {
			action.Sentence.Form = unread
		}
		return action, err
	}
	return t
}

// sceneTurnOn activates one scene. scene.turn_on takes a transition only
// (components/scene/services.py:12-21 @7cabde12812), which the tool does
// not take (ADR 0026, decision 13 of the plan): the frontend sends the
// entity alone (src/data/scene.ts:150 @b92b7af8ab0). A scene of Home
// Assistant's own platform reproduces the states it stores and names
// their entities in its attribute entity_id
// (components/homeassistant/scene.py:373-392 @7cabde12812), which the
// gate reads as the RunContent and decides entity by entity.
func sceneTurnOn() Tool {
	t := entityService("scene", "turn_on", "Activate a scene", phrase.Activate)
	t.Description = "Activates one scene: calls the service scene.turn_on on it, without a transition. The owner's " +
		"rules decide the scene and every entity it sets, as Home Assistant names them at the call; one the rules " +
		"do not allow refuses the call. Where the scene sets a lock, an alarm panel, a garage, door or gate cover, " +
		"a gas valve, a setting or a button of a device that holds one, the switch one is made of or a text in password mode, or what it does cannot be read whole, the call waits for the owner's approval. Depending " +
		"on the rules it waits for the approval in any case: it runs once the owner approves while the call is open; otherwise it returns without having run, and runs when it " +
		"is repeated with the same arguments after the approval, while the scene sets the same entities, " +
		"and a lock, a cover or an alarm panel to the same state. Where it " +
		"sets an entity whose state or attributes Home Assistant may reproduce through a service no control tool " +
		"calls (a media player, a dropdown helper, a number, a counter, a date helper, a water heater, an alarm panel " +
		"and others), what it sets is read from the scene editor's configuration: what reaches only the control " +
		"tools' services runs by the rules, and so do a source or a sound mode the player lists and a helper's own options; " +
		"anything else, such as a source the player does not list, other options, a counter's value that is not " +
		"whole or an alarm triggered, waits for the owner's approval, which then holds while the scene's " +
		"configuration stays the same. A scene ha-airlock just wrote waits for the approval too until Home Assistant " +
		"has loaded it, which usually takes a moment."
	return readsContent(t, phrase.ActivateUnread)
}

// scriptTurnOn starts one script through script.turn_on, without
// variables, which feed templates only and which the content check does
// not read (ADR 0026, plan D6). The frontend calls the script's own
// service instead (src/data/script.ts:299-303 @b92b7af8ab0); that service
// is named by the script at run time, which no static declaration can
// name, and it returns what the script responds.
func scriptTurnOn() Tool {
	t := entityService("script", "turn_on", "Run a script", phrase.RunScript)
	t.Description = "Starts one script: calls the service script.turn_on on it, without variables, and returns " +
		"when the script has started, not when it ends." + decidedOnly
	return readsContent(t, phrase.RunScriptUnread)
}

// automationTrigger runs one automation's actions with its conditions
// checked: skip_condition is sent false, against Core's default and the
// frontend, which skip them (ADR 0026, plan D7): a condition is the
// owner's guard. No variables are sent.
func automationTrigger() Tool {
	t := fixedService("automation", "trigger", "Trigger an automation", phrase.Trigger,
		map[string]json.RawMessage{"skip_condition": json.RawMessage("false")})
	t.Description = "Runs one automation's actions where its conditions hold: calls the service automation.trigger " +
		"on it with skip_condition false, so that its conditions are checked, and without variables." + decidedOnly
	return readsContent(t, phrase.TriggerUnread)
}

// automationTurnOn switches one automation on: from then on its triggers
// start it, so it is decided by its content as a run is (ADR 0026, plan
// D7).
func automationTurnOn() Tool {
	t := entityService("automation", "turn_on", "Turn an automation on", phrase.Enable)
	t.Description = "Turns one automation on: calls the service automation.turn_on on it; from then on its " +
		"triggers start it." + decidedOnly
	return readsContent(t, phrase.EnableUnread)
}

// automationTurnOff switches one automation off with Core's default for
// stop_actions, which stops a run in progress. It is decided by its
// content as a run is (ADR 0026, plan D7): an automation that keeps a
// door locked is a guard the owner set, and switching it off acts on
// that door.
func automationTurnOff() Tool {
	t := entityService("automation", "turn_off", "Turn an automation off", phrase.Disable)
	t.Description = "Turns one automation off: calls the service automation.turn_off on it with Home Assistant's " +
		"default, which stops a run in progress; its triggers no longer start it." + decidedOnly
	return readsContent(t, phrase.DisableUnread)
}
