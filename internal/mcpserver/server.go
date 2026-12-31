// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package mcpserver presents the tool catalogue over the Model Context
// Protocol. It contains no decision of its own: every tool call, for a
// declared tool or not, goes to the gate, and what the gate returns is what
// the client gets.
package mcpserver

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
)

// profileKey is where a verified token carries the profile of its client,
// grantKey the approval it was issued under.
const (
	profileKey = "ha-airlock/profile"
	grantKey   = "ha-airlock/grant"
)

// TokenInfo describes a verified access token to the server: which client
// it belongs to, which profile that client was given and by which approval.
func TokenInfo(client, profile, grant string, expiration time.Time) *auth.TokenInfo {
	return &auth.TokenInfo{
		UserID:     client,
		Expiration: expiration,
		// any is the SDK's type for transport-specific token data.
		Extra: map[string]any{profileKey: profile, grantKey: grant},
	}
}

// principalOf turns what the verifier says of a token into the gate's
// caller.
func principalOf(info *auth.TokenInfo) *gate.Principal {
	if info.UserID == "" {
		return nil
	}
	profile, _ := info.Extra[profileKey].(string)
	grant, _ := info.Extra[grantKey].(string)
	return &gate.Principal{Client: info.UserID, Profile: profile, Grant: grant}
}

// ErrStopped is the cause of a tool call's context when the server stops
// while the call runs; context.Cause reads it.
var ErrStopped = errors.New("the server is stopping")

// Holding is how a call that waits for the owner stays on the line
// (ADR 0056): it is held until the decision, and then made again, through
// the whole chain, as a client's repetition is.
type Holding struct {
	// For is the longest a call is held. Zero holds none: a waiting call is
	// answered at once and has to be repeated.
	For time.Duration
	// Until ends every hold when it ends: the start of a stop. It ends
	// before the context that cuts running calls, because a held call runs
	// nothing that a stop would have to let finish.
	Until context.Context
	// Await waits for the decision on the request with the key.
	Await func(ctx context.Context, key string) bool
}

// holds says whether the server can hold a call at all.
func (h *Holding) holds() bool { return h.For > 0 && h.Until != nil && h.Await != nil }

// lineKey is where a request's context carries its line.
type lineKey struct{}

// line is what a call needs of its HTTP request.
type line struct {
	// request ends when the client is gone. The context the SDK gives a
	// tool does not (ADR 0015).
	request context.Context
	// verify checks the request's token again: nil where it is no longer
	// good.
	verify func(ctx context.Context) *gate.Principal
}

// New returns an MCP server offering exactly the given tools. Every tool
// call it runs ends when stop ends: the SDK hands a tool handler a context
// that its HTTP request's end does not cancel, so the server's stop has to
// reach the call by this context. A nil stop is refused: a server whose
// calls nothing can end does not start.
//
// A call that waits for the owner is held as hold says.
func New(stop context.Context, g *gate.Gate, tools []catalog.Tool, version string, hold Holding) (*mcp.Server, error) {
	if stop == nil {
		return nil, errors.New("mcpserver: no stop context")
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "ha-airlock", Version: version}, nil)
	declared := make(map[string]bool, len(tools))
	for i := range tools {
		tool := &tools[i]
		declared[tool.Name] = true
		server.AddTool(&mcp.Tool{
			Name:        tool.Name,
			Title:       tool.Title,
			Description: tool.Description,
			InputSchema: tool.InputSchema,
			Annotations: &mcp.ToolAnnotations{ReadOnlyHint: tool.Tier == catalog.R0},
		}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return callGate(ctx, stop, g, &hold, req.Params.Name, req.Params.Arguments), nil
		})
	}

	// The SDK answers a call to a tool it does not know by itself. Such a
	// call is a refusal like any other and has to reach the audit log, so it
	// is taken to the gate here, before the SDK sees it.
	server.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method == "tools/call" {
				if params, ok := req.GetParams().(*mcp.CallToolParamsRaw); ok && !declared[params.Name] {
					return callGate(ctx, stop, g, &hold, params.Name, params.Arguments), nil
				}
			}
			// A list is no call and leaves no record, but its answer is large:
			// it uses the client's allowance as a call does.
			if strings.HasSuffix(method, "/list") {
				if err := g.CountList(ctx, callerOf(ctx)); err != nil {
					return nil, fmt.Errorf("%s: %w", method, err)
				}
			}
			return next(ctx, method, req)
		}
	})
	return server, nil
}

// callerOf is who a call comes from now: what the request's token stands for
// directly before the call, not when the request's headers came. Its body may
// have arrived much later, and the access may have ended in between; the call
// then has no caller, and neither has one that did not come through Handler.
func callerOf(ctx context.Context) *gate.Principal {
	on, ok := ctx.Value(lineKey{}).(line)
	if !ok {
		return nil
	}
	return on.verify(ctx)
}

// callGate runs one call through the gate and renders the outcome. The
// call's context keeps its values, the SDK's own cancellation and the
// gate's timeout, and ends besides when stop ends.
func callGate(ctx, stop context.Context, g *gate.Gate, hold *Holding, name string, args json.RawMessage) *mcp.CallToolResult {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	defer context.AfterFunc(stop, func() { cancel(ErrStopped) })()
	principal := callerOf(ctx)
	outcome, err := g.Call(ctx, principal, name, args)
	if err == nil && outcome.Waiting && hold.holds() {
		outcome, err = held(ctx, g, hold, principal, outcome, name, args)
	}
	if errors.Is(err, audit.ErrFailed) {
		// The log takes no more records until a restart: every further
		// call is refused the same way, so the model is told not to retry.
		return failure("The call could not be recorded: ha-airlock's audit log takes no more records until ha-airlock is restarted, so no result is returned, and no call returns one until then. Do not retry; tell the administrator.")
	}
	if err != nil {
		// The gate withheld the result because it could not record the call.
		return failure("The call could not be recorded in the audit log, so no result is returned.")
	}
	if outcome.Waiting {
		// Not an error and not a result: the call is parked. The text says
		// so in its first words.
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: outcome.Message}}}
	}
	if outcome.Output == nil {
		return failure(outcome.Message)
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(outcome.Output)}}}
}

// held keeps a waiting call on the line and makes it again once the owner
// decided. Nothing is remembered from the first pass but the request's key:
// the token is verified anew, and the gate decides the call from the start,
// so a client revoked, a rule tightened or a kill switch engaged meanwhile
// stops it. A call that waits again, because what it would change is no
// longer what the owner was shown, is held for what is left of the time.
//
// Where the hold ends without a decision, or the client is gone, the call
// stays parked and the answer is the one of a call that is not held. An
// approval is then left for the repetition: nothing runs that nobody
// listens to.
func held(ctx context.Context, g *gate.Gate, hold *Holding, principal *gate.Principal, waiting gate.Outcome, name string, args json.RawMessage) (gate.Outcome, error) {
	on, ok := ctx.Value(lineKey{}).(line)
	if !ok {
		return waiting, nil
	}
	holdCtx, cancel := context.WithTimeout(ctx, hold.For)
	defer cancel()
	// The hold ends with either of two more contexts, which are no parents
	// of the call's: the stop's beginning and the client's request.
	defer context.AfterFunc(hold.Until, cancel)() //nolint:contextcheck // see above
	defer context.AfterFunc(on.request, cancel)() //nolint:contextcheck // see above
	for hold.Await(holdCtx, waiting.Key) {
		again := on.verify(holdCtx)
		if holdCtx.Err() != nil {
			break
		}
		if again == nil || again.Client != principal.Client {
			// Its access was revoked and the request withdrawn, or its token
			// ran out and an approval is left for the repetition.
			if ended, ok := g.Ended(principal); ok {
				return ended, nil
			}
			break
		}
		outcome, err := g.Call(ctx, again, name, args)
		if err != nil || !outcome.Waiting {
			return outcome, err
		}
		waiting = outcome
	}
	return waiting, nil
}

// maxBody bounds one request. The largest one that is genuine carries a
// change of configuration, whose states before and after are at most 64 KiB
// together (approval.MaxDifferenceBytes); the rest is room for the client's
// spacing and escapes.
const maxBody = 1 << 20

// oneMessage lets through a request that carries one JSON-RPC message of at
// most maxBody bytes, and refuses a batch: its messages would run at once and
// their answers be kept until the last one is there. The SDK refuses one by
// itself only from protocol 2025-06-18 on.
func oneMessage(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limited := http.MaxBytesReader(w, r.Body, maxBody)
		body := bufio.NewReader(limited)
		for {
			first, err := body.ReadByte()
			if err == nil && strings.IndexByte(" \t\r\n", first) >= 0 {
				continue
			}
			if err == nil && first == '[' {
				http.Error(w, "This server takes one message per request, not a JSON-RPC batch.", http.StatusBadRequest)
				return
			}
			// An error is met again by whoever reads the body next.
			if err == nil {
				_ = body.UnreadByte()
			}
			break
		}
		r.Body = struct {
			io.Reader
			io.Closer
		}{body, limited}
		next.ServeHTTP(w, r)
	})
}

func failure(message string) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: message}}}
}

// Handler serves the MCP server over Streamable HTTP. Every request must
// name publicHost in its Host header and carry an access token the verifier
// accepts; without a token the answer is 401 and points to
// resourceMetadataURL, as RFC 9728 describes.
func Handler(server *mcp.Server, verifier auth.TokenVerifier, resourceMetadataURL, publicHost string) http.Handler {
	streamable := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{
			Stateless:    true,
			JSONResponse: true,
			// The SDK's own protection refuses any Host that is not a
			// loopback name on a loopback connection. Here the expected Host
			// is known exactly, and is checked below for every connection.
			DisableLocalhostProtection: true,
			MaxRequestBodyBytes:        maxBody,
		},
	)
	protected := auth.RequireBearerToken(verifier, &auth.RequireBearerTokenOptions{
		ResourceMetadataURL: resourceMetadataURL,
	})(oneMessage(streamable))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A browser led to this port under another name — DNS rebinding —
		// is turned away before anything else is looked at.
		if !strings.EqualFold(r.Host, publicHost) {
			http.Error(w, "This server answers under its configured public address only.", http.StatusMisdirectedRequest)
			return
		}
		on := line{request: r.Context(), verify: func(ctx context.Context) *gate.Principal { return verified(ctx, verifier, r) }}
		protected.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), lineKey{}, on)))
	})
}

// verified is the caller the request's access token stands for now; nil
// where the verifier no longer accepts it or it has expired. The header was
// read by the SDK's own check before a call ran, in the same shape.
func verified(ctx context.Context, verifier auth.TokenVerifier, r *http.Request) *gate.Principal {
	fields := strings.Fields(r.Header.Get("Authorization"))
	if len(fields) != 2 || !strings.EqualFold(fields[0], "bearer") {
		return nil
	}
	info, err := verifier(ctx, fields[1], r)
	if err != nil || info == nil || !time.Now().Before(info.Expiration) {
		return nil
	}
	return principalOf(info)
}
