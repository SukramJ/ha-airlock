// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package supervisor_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/supervisor"
)

func serve(t *testing.T, path, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path || r.Header.Get("Authorization") != "Bearer token" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestTheAppsSlugIsWhatTheSupervisorAnswersForSelf(t *testing.T) {
	url := serve(t, "/addons/self/info", `{"result":"ok","data":{"slug":"816cd011_ha_airlock","name":"ha-airlock"}}`)
	slug, err := supervisor.AppSlug(context.Background(), url, "token")
	if err != nil || slug != "816cd011_ha_airlock" {
		t.Fatalf("slug %q, %v", slug, err)
	}
}

func TestAnAnswerWithoutASlugIsAnError(t *testing.T) {
	for _, body := range []string{`{"result":"ok","data":{}}`, `{"result":"error","data":{"slug":"x"}}`, `not json`} {
		url := serve(t, "/addons/self/info", body)
		if slug, err := supervisor.AppSlug(context.Background(), url, "token"); err == nil {
			t.Errorf("%s: slug %q without an error", body, slug)
		}
	}
	if _, err := supervisor.AppSlug(context.Background(), serve(t, "/elsewhere", "{}"), "token"); err == nil {
		t.Error("a refused request gave a slug")
	}
}

func TestCoreURLTakesSchemeAndPortFromTheSupervisor(t *testing.T) {
	url := serve(t, "/core/info", `{"result":"ok","data":{"port":8123,"ssl":true}}`)
	got, err := supervisor.CoreURL(context.Background(), url, "token", "homeassistant")
	if err != nil || got != "https://homeassistant:8123" {
		t.Fatalf("%q, %v", got, err)
	}
}
