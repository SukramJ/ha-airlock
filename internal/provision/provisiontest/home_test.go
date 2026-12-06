// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package provisiontest

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

// send makes one REST request to the stand-in Core and returns the status
// and the body.
func send(t *testing.T, h *Home, method, path, body string) (status int, answer string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, h.Core.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+AccessToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(out)
}

const automationPath = "/api/config/automation/config/evening"

func TestDeleteOfAnUnknownKeyIsAnswered400AsCoreAnswersIt(t *testing.T) {
	h := NewHome(t)
	h.Automations = map[string]string{}
	status, body := send(t, h, http.MethodDelete, automationPath, "")
	if status != http.StatusBadRequest || body != `{"message":"Resource not found"}` {
		t.Fatalf("DELETE of an unknown key: %d %s, want 400 Resource not found", status, body)
	}
}

func TestDeletedAutomationIsRestoredWithItsEntryAndState(t *testing.T) {
	h := NewHome(t)
	h.Automations = map[string]string{}
	if status, _ := send(t, h, http.MethodPost, automationPath, `{"alias":"Evening"}`); status != http.StatusOK {
		t.Fatalf("POST: %d", status)
	}
	entry := h.Entry("automation.evening")
	if entry == nil || entry["id"] == nil || entry["area_id"] != nil {
		t.Fatalf("fresh entry: %v", entry)
	}
	id := entry["id"]
	if status, body := send(t, h, http.MethodGet, "/api/states/automation.evening", ""); status != http.StatusOK || !strings.Contains(body, `"state":"on"`) {
		t.Fatalf("state of a fresh automation: %d %s", status, body)
	}
	h.SetEntry("automation.evening", map[string]any{"labels": []any{"airlock", "gone"}, "area_id": "kitchen"})
	h.Mu.Lock()
	h.States["automation.evening"] = "off"
	h.DropLabelsOnRestore = []string{"gone"}
	h.Mu.Unlock()

	if status, _ := send(t, h, http.MethodDelete, automationPath, ""); status != http.StatusOK {
		t.Fatalf("DELETE: %d", status)
	}
	if h.Entry("automation.evening") != nil || !h.Kept("automation", "evening") {
		t.Fatalf("after DELETE the entry is listed or not kept")
	}
	if status, body := send(t, h, http.MethodGet, "/api/states/automation.evening", ""); status != http.StatusNotFound || body != `{"message":"Entity not found."}` {
		t.Fatalf("state after DELETE: %d %s", status, body)
	}
	if _, code := h.coreCommand("config/entity_registry/get", []byte(`{"type":"config/entity_registry/get","entity_id":"automation.evening"}`)); code != "not_found" {
		t.Fatalf("get of a deleted entry: code %q, want not_found", code)
	}

	if status, _ := send(t, h, http.MethodPost, automationPath, `{"alias":"Evening"}`); status != http.StatusOK {
		t.Fatalf("POST again: %d", status)
	}
	restored := h.Entry("automation.evening")
	labels, _ := restored["labels"].([]any)
	if restored["id"] != id || restored["area_id"] != "kitchen" || !slices.Equal(labels, []any{"airlock"}) || h.Kept("automation", "evening") {
		t.Fatalf("restored entry: %v (kept %v)", restored, h.Kept("automation", "evening"))
	}
	if status, body := send(t, h, http.MethodGet, "/api/states/automation.evening", ""); status != http.StatusOK || !strings.Contains(body, `"state":"off"`) {
		t.Fatalf("state of a restored automation: %d %s", status, body)
	}
	got, code := h.coreCommand("config/entity_registry/get", []byte(`{"type":"config/entity_registry/get","entity_id":"automation.evening"}`))
	if code != "" || !strings.Contains(got, `"area_id":"kitchen"`) {
		t.Fatalf("get of the restored entry: %s %q", got, code)
	}
}

func TestRestoredEntityIDYieldsToAnEntryHoldingItNow(t *testing.T) {
	h := NewHome(t)
	h.Automations = map[string]string{}
	send(t, h, http.MethodPost, automationPath, `{}`)
	h.SetEntry("automation.evening", map[string]any{"entity_id": "automation.dusk"})
	send(t, h, http.MethodDelete, automationPath, "")
	h.Mu.Lock()
	h.setEntries(append(h.entries(), map[string]any{"entity_id": "automation.dusk", "platform": "other", "unique_id": "x"}))
	h.RestoreOn = true
	h.Mu.Unlock()
	send(t, h, http.MethodPost, automationPath, `{}`)
	if h.Entry("automation.evening") == nil {
		t.Fatalf("restored entry did not take the fresh entity id")
	}
}

func TestKeepEntryOnDeleteLeavesTheEntryListed(t *testing.T) {
	h := NewHome(t)
	h.Scripts = map[string]string{}
	h.KeepEntryOnDelete = true
	send(t, h, http.MethodPost, "/api/config/script/config/wake", `{}`)
	send(t, h, http.MethodDelete, "/api/config/script/config/wake", "")
	if h.Entry("script.wake") == nil || h.Kept("script", "wake") {
		t.Fatalf("entry not listed or kept as deleted")
	}
}

// The control of the dashboard tests' check that every lovelace/config
// command names its dashboard: one without a url_path, with an empty one
// or with force is counted and refused, one that names it is not.
func TestLovelaceConfigWithoutItsDashboardIsCounted(t *testing.T) {
	t.Parallel()
	h := NewHome(t)
	h.Dashboards = map[string]string{"airlock-a": `{"id":"airlock_a","url_path":"airlock-a","mode":"storage","title":"A"}`}
	for _, msg := range []string{`{}`, `{"url_path":null}`, `{"url_path":""}`, `{"url_path":"airlock-a","force":false}`} {
		if _, code := h.lovelaceCommand("lovelace/config", json.RawMessage(msg)); code == "" {
			t.Errorf("%s was answered", msg)
		}
	}
	if _, code := h.lovelaceCommand("lovelace/config", json.RawMessage(`{"url_path":"airlock-a"}`)); code != "config_not_found" {
		t.Errorf("a named read without a configuration: %q", code)
	}
	if h.Unnamed != 4 {
		t.Errorf("Unnamed = %d, want 4", h.Unnamed)
	}
}
