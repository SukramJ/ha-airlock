// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// standing is what let a call in and can end while the call runs: the kill
// switch, the client's access, the rule set it was decided under, and the
// work session it runs in, if any. Its connection asks holds directly before
// the first request that writes.
type standing struct {
	g                         *Gate
	grant, rulesHash, session string
	// over is why it no longer holds; nil while it does. It is written and
	// read by the call's own goroutine and under its connection's lock.
	over *refusal
}

// holds asks each of them again, and keeps the first that no longer holds.
func (s *standing) holds(ctx context.Context) bool {
	s.over = s.ended(ctx)
	return s.over == nil
}

// shut is why no call of the grant runs or waits, whatever the rules say:
// tool calls are halted, or the client's access ended; nil where neither is.
func (g *Gate) shut(grant string) *refusal {
	if g.halted() {
		return &refusal{
			decision: "halted", reason: "tool calls were halted before the write was sent",
			message: "ha-airlock was halted by its kill switch before this call wrote anything, so it did not run; no tool runs until an administrator releases it",
		}
	}
	if g.granted == nil || !g.granted(grant) {
		return &refusal{
			decision: "unauthenticated", reason: "the client's access ended before the write was sent",
			message: "this client's access to ha-airlock has ended, so the call did not run",
		}
	}
	return nil
}

// Ended is the answer to a call of the principal that waited and is not made
// again, where no call of it runs any more; false where one could.
func (g *Gate) Ended(principal *Principal) (Outcome, bool) {
	over := g.shut(principal.Grant)
	if over == nil {
		return Outcome{}, false
	}
	return Outcome{Message: over.message}, true
}

func (s *standing) ended(ctx context.Context) *refusal {
	g := s.g
	if over := g.shut(s.grant); over != nil {
		return over
	}
	_, hash, err := g.rules.InForce()
	switch {
	case err != nil:
		return &refusal{decision: "rules_broken", reason: "the rules were no longer the ones last recorded when the write was to be sent", message: rulesBroken}
	case hash != s.rulesHash:
		return &refusal{
			reason:  "the rules changed before the write was sent",
			message: "the owner's rules changed while this call was on its way, so it did not run; called again, it is decided by the new ones",
		}
	case s.session != "" && (g.session == nil || !g.session.Holds(ctx, s.session)):
		return &refusal{
			reason:  "the work session ended before the write was sent",
			message: "the work session this call would have run in has ended, so it did not run; called again, it waits for the owner",
		}
	}
	return nil
}

// outcome is that of a call stopped before its first writing request was
// sent. Its record keeps what the rules decided where nothing but their
// change or the session's end stopped it.
func (s *standing) outcome(entry *audit.Entry) Outcome {
	if s.over.decision != "" {
		entry.Decision = s.over.decision
	}
	entry.Result = "refused: " + s.over.reason
	return Outcome{Message: s.over.message}
}
