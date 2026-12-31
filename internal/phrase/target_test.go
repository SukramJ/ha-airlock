// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package phrase_test

import (
	"testing"

	"github.com/SukramJ/ha-airlock/internal/phrase"
)

func TestTheStatesASceneSetsAreSaidInEnglishAndGerman(t *testing.T) {
	t.Parallel()
	sets := []phrase.Set{
		{Object: "lock.front", To: phrase.Target{State: "unlocking"}},
		{Object: "cover.garage", To: phrase.Target{State: "open", Position: "30", Tilt: "0"}},
		{Object: "alarm_control_panel.home", To: phrase.Target{State: "armed_away"}},
	}
	for l, want := range map[phrase.Language]string{
		phrase.English: ". It sets lock.front to: unlocked; cover.garage to: open, position 30%, tilt 0%; alarm_control_panel.home to: armed, away",
		phrase.German:  ". Gesetzt wird lock.front auf: entriegelt; cover.garage auf: offen, Position 30\u00a0%, Neigung 0\u00a0%; alarm_control_panel.home auf: scharf, abwesend",
	} {
		if got := phrase.Sets(sets, l); got != want {
			t.Errorf("%s: %q, want %q", l, got, want)
		}
		if got := phrase.Sets(nil, l); got != "" {
			t.Errorf("%s: nothing set is said as %q", l, got)
		}
	}
}
