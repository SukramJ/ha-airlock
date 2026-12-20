// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// scriptedCore answers the commands it is sent with its answers in turn,
// and with {} once they are used up.
type scriptedCore struct {
	answers []string
	params  []string
}

func (s *scriptedCore) Call(_ context.Context, _ string, params, out any) error {
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	answer := `{}`
	if n := len(s.params); n < len(s.answers) {
		answer = s.answers[n]
	}
	s.params = append(s.params, string(raw))
	return json.Unmarshal([]byte(answer), out)
}

func (*scriptedCore) Do(context.Context, string, string, string, any, any) error {
	return errors.New("not a history read")
}

func (*scriptedCore) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("not a history read")
}

// lookBackSent is what a look-back request names.
type lookBackSent struct {
	StartTime  string   `json:"start_time"`
	EndTime    string   `json:"end_time"`
	EntityIDs  []string `json:"entity_ids"`
	StartState bool     `json:"include_start_time_state"`
}

func readScripted(t *testing.T, args string, answers ...string) (*scriptedCore, []historyOut) {
	t.Helper()
	tool, _ := catalog.Lookup("history_read")
	core := &scriptedCore{answers: answers}
	raw, err := tool.Handler(context.Background(), declared(t, "history_read", core, false), json.RawMessage(args))
	if err != nil {
		t.Fatalf("history_read: %v", err)
	}
	var out struct {
		Entities []historyOut `json:"entities"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	return core, out.Entities
}

type historyOut struct {
	EntityID string `json:"entity_id"`
	States   []struct {
		State       *string `json:"state"`
		LastUpdated string  `json:"last_updated"`
	} `json:"states"`
}

func sentLookBack(t *testing.T, core *scriptedCore, i int) lookBackSent {
	t.Helper()
	var sent lookBackSent
	if err := json.Unmarshal([]byte(core.params[i]), &sent); err != nil {
		t.Fatalf("request %d: %v", i, err)
	}
	return sent
}

// An id whose answer holds a state at the start is not looked back for;
// the others are, with the caller's filters, without the state at the
// start, and the latest row found before the start comes first, with its
// own time, whatever order Core answers in. A row at the start found in a
// look-back is not one before it.
func TestALookBackNamesOnlyIDsWithoutAStartState(t *testing.T) {
	t.Parallel()
	args := `{"start_time":"2026-11-12T08:00:00Z","end_time":"2026-11-12T10:00:00Z","entity_ids":["sensor.a","sensor.b","sensor.c"]}`
	first := fmt.Sprintf(`{"sensor.a":[{"s":"1","lu":%d},{"s":"2","lu":%d}],"sensor.b":[{"s":"5","lu":%d}]}`, at, at+60, at+120)
	back := fmt.Sprintf(`{"sensor.b":[{"s":"4","lu":%d},{"s":"3","lu":%d}],"sensor.c":[{"s":"9","lu":%d}]}`, at-60, at-3600, at)
	core, entities := readScripted(t, args, first, back)

	if len(core.params) != 3 {
		t.Fatalf("sent %d requests, want the read and two look-backs: %v", len(core.params), core.params)
	}
	sent := sentLookBack(t, core, 1)
	if !slices.Equal(sent.EntityIDs, []string{"sensor.b", "sensor.c"}) || sent.StartState {
		t.Errorf("the look-back names %v with the state at the start %t, want sensor.b and sensor.c without it", sent.EntityIDs, sent.StartState)
	}
	var params map[string]any
	_ = json.Unmarshal([]byte(core.params[1]), &params)
	if params["significant_changes_only"] != true || params["no_attributes"] != true || params["minimal_response"] != true {
		t.Errorf("the look-back does not keep the caller's filters: %s", core.params[1])
	}
	if again := sentLookBack(t, core, 2); !slices.Equal(again.EntityIDs, []string{"sensor.c"}) {
		t.Errorf("the second look-back names %v, want only sensor.c, which the first found nothing before the start for", again.EntityIDs)
	}

	want := map[string][]string{"sensor.a": {"1", "2"}, "sensor.b": {"4", "5"}, "sensor.c": {}}
	for _, e := range entities {
		var got []string
		for _, s := range e.States {
			got = append(got, *s.State)
		}
		if !slices.Equal(got, want[e.EntityID]) {
			t.Errorf("%s holds %v, want %v", e.EntityID, got, want[e.EntityID])
		}
	}
	if b := entities[1].States; len(b) == 0 || b[0].LastUpdated != "2026-11-12T07:59:00Z" {
		t.Errorf("sensor.b's first state is %+v, want the one at 07:59 with its own time", b)
	}

	every := fmt.Sprintf(`{"sensor.a":[{"s":"1","lu":%d}],"sensor.b":[{"s":"1","lu":%d}],"sensor.c":[{"s":"1","lu":%d}]}`, at, at, at)
	if core, _ := readScripted(t, args, every); len(core.params) != 1 {
		t.Errorf("every id holds a state at the start, and %d requests are sent: %v", len(core.params), core.params)
	}
}

// Where nothing is found, the tool looks back twice, a day and then 7
// days up to the start, and no further.
func TestALookBackEndsSevenDaysBeforeTheStart(t *testing.T) {
	t.Parallel()
	core, entities := readScripted(t, `{"start_time":"2026-11-12T08:00:00+01:00","end_time":"2026-11-12T09:00:00+01:00","entity_ids":["sensor.a"]}`)
	if len(core.params) != 3 {
		t.Fatalf("sent %d requests, want the read and two look-backs: %v", len(core.params), core.params)
	}
	for i, want := range []string{"2026-11-11T08:00:00+01:00", "2026-11-05T08:00:00+01:00"} {
		sent := sentLookBack(t, core, i+1)
		if sent.StartTime != want || sent.EndTime != "2026-11-12T08:00:00+01:00" {
			t.Errorf("look-back %d reads from %s to %s, want from %s to the start", i+1, sent.StartTime, sent.EndTime, want)
		}
	}
	if len(entities) != 1 || len(entities[0].States) != 0 {
		t.Errorf("entities %+v, want sensor.a without a state", entities)
	}
}

// A start with a fraction of a second is sent without it, and Core's
// state at the start carries the start as sent: it is found, and nothing
// is looked back for.
func TestAStartWithAFractionFindsTheStateAtTheStart(t *testing.T) {
	t.Parallel()
	args := `{"start_time":"2026-11-12T08:00:00.5Z","end_time":"2026-11-12T10:00:00Z","entity_ids":["sensor.a"]}`
	core, entities := readScripted(t, args, fmt.Sprintf(`{"sensor.a":[{"s":"1","lu":%d}]}`, at))
	if len(core.params) != 1 {
		t.Errorf("sent %d requests, want the read alone: %v", len(core.params), core.params)
	}
	if len(entities) != 1 || len(entities[0].States) != 1 {
		t.Errorf("entities %+v, want sensor.a's state at the start alone", entities)
	}
}
