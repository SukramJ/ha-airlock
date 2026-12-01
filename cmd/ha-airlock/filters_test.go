// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// The server as main builds it keeps saved filters per administrator, by
// the user Home Assistant's Ingress names, never by the request's body:
// another administrator neither reads nor deletes them, and a view keeps at
// most twenty. The control is the owner, who reads and deletes their own.
func TestSavedFiltersBelongToTheirAdministrator(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	token := r.pageToken(t)
	send := func(user, path, body string) page {
		t.Helper()
		method := http.MethodPost
		if body == "" {
			method = http.MethodGet
		}
		return r.apiSend(t, method, path, body, user, "system-admin", token)
	}

	if named := send("admin-a", "/api/v1/filters", `{"view":"audit","name":"Denied","query":"decision=deny","user":"admin-b"}`); named.status != http.StatusBadRequest {
		t.Errorf("a body that names a user: status %d, want 400: %s", named.status, named.body)
	}
	saved := send("admin-a", "/api/v1/filters", `{"view":"audit","name":"Denied","query":"decision=deny"}`)
	if saved.status != http.StatusOK || !strings.Contains(saved.body, `"audit":[{"name":"Denied","query":"decision=deny"}]`) {
		t.Fatalf("save: status %d: %s", saved.status, saved.body)
	}
	if other := send("admin-b", "/api/v1/filters", ""); other.status != http.StatusOK || strings.Contains(other.body, "Denied") {
		t.Errorf("another administrator reads the filter: %d %s", other.status, other.body)
	}
	if other := send("admin-b", "/api/v1/filters/delete", `{"view":"audit","name":"Denied"}`); other.status != http.StatusNotFound {
		t.Errorf("another administrator deletes the filter: status %d: %s", other.status, other.body)
	}
	if own := send("admin-a", "/api/v1/filters", ""); !strings.Contains(own.body, `"name":"Denied"`) {
		t.Errorf("the owner of the filter lost it: %s", own.body)
	}

	for i := 2; i <= 20; i++ {
		if got := send("admin-a", "/api/v1/filters", fmt.Sprintf(`{"view":"audit","name":"f%d","query":"q=%d"}`, i, i)); got.status != http.StatusOK {
			t.Fatalf("filter %d: status %d: %s", i, got.status, got.body)
		}
	}
	if got := send("admin-a", "/api/v1/filters", `{"view":"audit","name":"f21","query":"q=21"}`); got.status != http.StatusConflict ||
		!strings.Contains(got.body, "error.filters.too_many") {
		t.Errorf("the 21st filter of a view: status %d: %s", got.status, got.body)
	}
	if got := send("admin-a", "/api/v1/filters", `{"view":"audit","name":"Denied","query":"decision=ask"}`); got.status != http.StatusOK {
		t.Errorf("replacing a filter of the same name at the bound: status %d: %s", got.status, got.body)
	}
	if got := send("admin-a", "/api/v1/filters/delete", `{"view":"audit","name":"Denied"}`); got.status != http.StatusOK || strings.Contains(got.body, `"Denied"`) {
		t.Errorf("the owner deletes the filter: status %d: %s", got.status, got.body)
	}
}
