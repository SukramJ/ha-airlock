// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/worksession"
)

// coveringSession is an open work session that covers every call it is
// asked for.
type coveringSession struct{}

var _ gate.Sessions = coveringSession{}

func (coveringSession) Take(context.Context, *worksession.Call) (worksession.Cover, bool) {
	return worksession.Cover{Session: "s1", Approver: "owner"}, true
}
func (coveringSession) Covers(context.Context, *worksession.Call) bool { return true }
func (coveringSession) Holds(context.Context, string) bool             { return true }
func (coveringSession) Left(string, rules.Class, string, string, bool) {}
func (coveringSession) Disown(rules.Class, string)                     {}
func (coveringSession) Refused(context.Context, string)                {}

// A creation that existing configuration already names waits for the owner
// in an open work session, with what names it on the card: from then on that
// configuration acts by the new object. The control: one nothing names runs
// in the session.
func TestACreationThatIsAlreadyNamedWaitsInASession(t *testing.T) {
	t.Parallel()
	for name, referrers := range map[string][]string{"nothing names it": nil, "named": {"automation.wake_up"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var f *fixture
			var h *helpers
			named := (&helpers{}).tools(nil)[2]
			named.Name, named.InSession = "helper_new_covered", true
			named.Plan = func(ctx context.Context, core catalog.Core, args json.RawMessage) (catalog.Change, error) {
				plan, err := h.tools(f)[2].Plan(ctx, core, args)
				plan.Referrers = referrers
				return plan, err
			}
			f, h = changingLogged(t, nil, changeRules(), named)
			f.gate.SetSessions(coveringSession{})

			out := f.call(t, localClient, "helper_new_covered", `{"name":"New"}`)
			pending := f.approvals.Pending()
			if referrers == nil {
				if out.Waiting || h.state("input_boolean.new") == "" || len(pending) != 0 {
					t.Fatalf("control: %+v, %d wait", out, len(pending))
				}
				return
			}
			if !out.Waiting || h.state("input_boolean.new") != "" || len(pending) != 1 || len(pending[0].Change.Referrers) != 1 {
				t.Fatalf("a creation something names: %+v, waiting %+v", out, pending)
			}
		})
	}
}
