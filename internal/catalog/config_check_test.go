// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// checkHome answers Core's check of the configuration and records what it
// was sent.
type checkHome struct {
	answer string
	sent   []string
}

func (h *checkHome) Call(context.Context, string, any, any) error {
	h.sent = append(h.sent, "websocket")
	return nil
}

func (h *checkHome) Do(_ context.Context, method, path, key string, body, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	h.sent = append(h.sent, method+" "+path+" "+key+" "+string(raw))
	return json.Unmarshal([]byte(h.answer), out)
}

// The check is one POST without a body, as the frontend sends it, and Core's
// answer comes back with its messages rebuilt: where the error stands, never
// what it quotes.
func TestConfigCheckSendsOnePostWithoutABodyAndReturnsCoresAnswer(t *testing.T) {
	t.Parallel()
	tool, ok := catalog.Lookup("config_check")
	if !ok {
		t.Fatal("config_check is not in the catalogue")
	}
	const answer = `{"result":"invalid","errors":"Invalid config for 'http' at configuration.yaml, line 26: ` +
		`value must be one of ['intermediate', 'modern'] for dictionary value 'http->ssl_profile', got 'hunter2-in-error'","warnings":null}`
	home := &checkHome{answer: answer}
	out, err := tool.Handler(context.Background(), declared(t, "config_check", home, false), json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(home.sent) != 1 || home.sent[0] != "POST /api/config/core/check_config  null" {
		t.Errorf("sent %q, want one POST without a body", home.sent)
	}
	const want = `{"result":"invalid","errors":"Invalid config for 'http' at configuration.yaml, line 26: ` +
		`the value at 'http-\u003essl_profile' is invalid: [redacted]","warnings":null,"redactions":1}`
	if string(out) != want || strings.Contains(string(out), "hunter2") {
		t.Errorf("result %s, want %s", out, want)
	}
	if _, err := tool.Handler(context.Background(), declared(t, "config_check", home, false), json.RawMessage(`{"path":"x"}`)); err == nil {
		t.Error("an argument was taken")
	}
}

// An answer that is neither valid nor invalid is not passed on.
func TestConfigCheckRefusesAnAnswerOfAnotherShape(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("config_check")
	home := &checkHome{answer: `{"result":"maybe","errors":"x"}`}
	if out, err := tool.Handler(context.Background(), declared(t, "config_check", home, false), nil); err == nil {
		t.Errorf("passed on %s", out)
	}
}

// The gate lets a tool of R0 send Core's check as a read; config_check is
// the one tool that declares it, so that no other tool, and no plan, sends
// it on the strength of that.
func TestOnlyConfigCheckDeclaresTheCheck(t *testing.T) {
	t.Parallel()
	for _, tool := range catalog.All() {
		for _, e := range tool.Endpoints {
			if e.AdmitsREST(http.MethodPost, "/api/config/core/check_config", "") && tool.Name != "config_check" {
				t.Errorf("tool %q declares Core's check of the configuration", tool.Name)
			}
		}
	}
}

func (*checkHome) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}
