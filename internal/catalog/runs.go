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
// at the call (ADR 0026). A scene now; scripts and automations follow.
func runTools() []Tool {
	return []Tool{sceneTurnOn()}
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
		"do not allow refuses the call. Where the scene sets a lock, an alarm panel, a garage, door or gate cover " +
		"or a gas valve, or what it does cannot be read whole, the call waits for the owner's approval. Depending " +
		"on the rules it waits for the approval in any case: it then returns without having run, and runs when it " +
		"is repeated with the same arguments after the approval, while the scene sets the same entities."
	t.Reads = RunContent
	act := t.Act
	t.Act = func(args json.RawMessage, facts Facts) (Action, error) {
		if facts.Content == nil {
			// No scene is activated without the gate's read of what it sets.
			return Action{}, errors.New("what the scene sets was not read")
		}
		action, err := act(args, facts)
		if err == nil && facts.Content.Unread != "" {
			action.Sentence.Form = phrase.ActivateUnread
		}
		return action, err
	}
	return t
}
