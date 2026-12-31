// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package oauth is ha-airlock's authorization server (ADR 0004): it parks
// authorization requests until an administrator decides on them, issues
// authorization codes, and issues and verifies access and refresh tokens.
//
// This file holds the state and its rules, without HTTP. Everything a
// client may present later — code, access token, refresh token — is random
// and kept only as a SHA-256 hash; a refresh token also carries a tag that
// says which grant gave it out.
package oauth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/datafile"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Lifetimes. An authorization code is redeemed within seconds by a working
// client; a parked request waits for a person.
const (
	pendingLifetime = 10 * time.Minute
	codeLifetime    = time.Minute
	accessLifetime  = 15 * time.Minute
	// refreshIdle is how long a grant survives without being used.
	refreshIdle = 30 * 24 * time.Hour
	// maxPending bounds the parked requests, so that the authorization
	// endpoint cannot be used to fill memory.
	maxPending = 50
	// maxPendingPerClient is how many of them one client may have, so that
	// one client's do not keep out every other's.
	maxPendingPerClient = 10
	// maxRefreshes is how often a grant is refreshed within refreshWindow.
	// An access token lasts far longer, so a working client needs one.
	maxRefreshes  = 5
	refreshWindow = time.Minute
	// accessGrace is how long the access tokens before a refresh still work:
	// a request sent with one may be under way, and its body has half a
	// minute to arrive before the token is looked at again.
	accessGrace = time.Minute
)

// Errors of the token endpoint, named after the OAuth error codes they
// become.
var (
	// ErrInvalidGrant covers a code or refresh token that is unknown, used,
	// expired, revoked, or presented by another client.
	ErrInvalidGrant = errors.New("invalid_grant")
	// ErrUnknownRequest reports a parked request that does not exist or has
	// expired.
	ErrUnknownRequest = errors.New("unknown or expired authorization request")
	// ErrUnknownGrant reports a grant that does not exist, or no longer.
	ErrUnknownGrant = errors.New("oauth: no such grant")
	// ErrTooManyPending reports that no further request can be parked.
	ErrTooManyPending = errors.New("too many authorization requests are waiting")
	// ErrTooManyRefreshes reports a grant refreshed too often. The refresh
	// token presented goes on standing.
	ErrTooManyRefreshes = errors.New("the grant was refreshed too often")
	// ErrInvalidToken reports an access token that is not valid.
	ErrInvalidToken = errors.New("invalid access token")
)

// Appender is the audit log as the authorization server uses it.
type Appender interface {
	Append(ctx context.Context, entry audit.Entry) (audit.Receipt, error)
}

// Log is the audit log as Open uses it.
type Log interface {
	Appender
	Each(ctx context.Context, event string, visit func(audit.Record)) error
}

// EventRevoked is the event of a grant that ended.
const EventRevoked = "grant_revoked"

// EventIssued is the event of a grant that was issued.
const EventIssued = "grant_issued"

// named are the arguments of a grant_issued and of a grant_revoked record:
// which grant was issued or ended. A grant_revoked record written before it
// named one ends nothing at Open.
type named struct {
	Grant string `json:"grant"`
}

// Request is an authorization request as validated by the endpoint.
type Request struct {
	ClientID    string
	ClientName  string
	RedirectURI string
	State       string
	// Challenge is the PKCE code challenge, method S256.
	Challenge string
	Resource  string
}

// Status is where a parked request stands.
type Status string

// The states of a parked request.
const (
	StatusPending  Status = "pending"
	StatusApproved Status = "approved"
	StatusDenied   Status = "denied"
)

// Pending is a parked authorization request as the sidebar page shows it.
type Pending struct {
	// ID identifies the request to the browser that started it. It is a
	// secret of that browser: whoever holds it receives the code.
	ID string
	// UserCode is shown in the waiting browser and on the sidebar page,
	// for the administrator to compare.
	UserCode  string
	Request   Request
	CreatedAt time.Time
	Status    Status
	profile   string
	approver  string
}

// Grant is one approved client. It is what the administrator sees and
// revokes.
type Grant struct {
	ID         string    `json:"id"`
	ClientID   string    `json:"client_id"`
	ClientName string    `json:"client_name"`
	Profile    string    `json:"profile"`
	Resource   string    `json:"resource"`
	ApprovedBy string    `json:"approved_by"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsed   time.Time `json:"last_used"`
	// RefreshHash is the hash of the refresh token in force, PreviousHash
	// the one it replaced: presenting a replaced one again means the
	// token was copied, and ends the grant.
	RefreshHash  string `json:"refresh_hash"`
	PreviousHash string `json:"previous_hash,omitempty"`
	// RefreshKey is what every refresh token of the grant is tagged with, so
	// that one replaced long ago is still known as the grant's without
	// keeping it. It lets nobody in: only the token RefreshHash names does.
	// A grant stored by a version without it gets one with its next token.
	RefreshKey string `json:"refresh_key,omitempty"`
	// refreshed are the times of the refreshes within the last
	// refreshWindow. They are not stored.
	refreshed []time.Time
}

// unused says whether the grant ran out because nothing used it.
func (g *Grant) unused(now time.Time) bool { return now.Sub(g.LastUsed) > refreshIdle }

// admitRefresh counts a refresh and says whether the grant has one left.
func (g *Grant) admitRefresh(now time.Time) bool {
	g.refreshed = slices.DeleteFunc(slices.Clone(g.refreshed), func(at time.Time) bool { return now.Sub(at) >= refreshWindow })
	if len(g.refreshed) >= maxRefreshes {
		return false
	}
	g.refreshed = append(g.refreshed, now)
	return true
}

// Tokens is what the token endpoint returns.
type Tokens struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    time.Duration
}

// Identity is what a valid access token stands for.
type Identity struct {
	GrantID    string
	ClientID   string
	Profile    string
	Expiration time.Time
}

type code struct {
	request   Request
	profile   string
	approver  string
	expires   time.Time
	used      bool
	grantedID string
}

type access struct {
	grantID string
	expires time.Time
}

// Store is the authorization server's state. It is safe for concurrent use.
type Store struct {
	mu      sync.Mutex
	path    string
	audit   Appender
	now     func() time.Time
	grants  map[string]*Grant
	pending map[string]*Pending
	codes   map[string]*code
	access  map[string]*access
	// serves is the resource tokens are taken for; see Serve.
	serves string
	// changed is told of a client whose access changed; see OnChange.
	changed func(ctx context.Context, client, profile string)
}

// Serve sets the resource this server is: the identifier grants are issued
// for. A grant for another one, issued before the public address changed, is
// refused and kept: under its own address it works again. Until a resource is
// set, no grant is taken.
func (s *Store) Serve(resource string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.serves = resource
}

// OnChange sets what is told, once it has taken effect, that a grant was
// issued to a client, with its profile, or that one of the client's was
// revoked, with an empty profile. It is set before the store is used, and
// called with the store locked: it must not call the store. A grant that ran
// out unused is not told of.
func (s *Store) OnChange(changed func(ctx context.Context, client, profile string)) {
	s.changed = changed
}

// tell tells of a changed access.
func (s *Store) tell(ctx context.Context, client, profile string) {
	if s.changed != nil {
		s.changed(ctx, client, profile)
	}
}

// grantsTemp is the pattern of the grants' temp file.
const grantsTemp = ".grants-*"

// Open loads the grants stored at path, or starts empty if the file does
// not exist. Parked requests, codes and access tokens are not stored: they
// are short-lived, and a client whose access token is gone uses its refresh
// token.
//
// A grant the audit log says was revoked is not loaded, whatever the file
// holds: the write that took it out may have failed, or the file may be an
// older one. The log is the record, as it is for the kill switch.
func Open(ctx context.Context, path string, log Log) (*Store, error) {
	s := &Store{
		path: path, audit: log, now: time.Now,
		grants: map[string]*Grant{}, pending: map[string]*Pending{},
		codes: map[string]*code{}, access: map[string]*access{},
	}
	// A write killed between its temp file and the rename left the temp
	// file, a copy of the grants. Removing it is safe because Open runs
	// under the data directory's lock (ADR 0014).
	if err := datafile.Sweep(path, grantsTemp); err != nil {
		return nil, fmt.Errorf("oauth: remove leftover temp files: %w", err)
	}
	data, err := os.ReadFile(path) //nolint:gosec // the path is the operator's configuration, not client input
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("oauth: read grants: %w", err)
	}
	var grants []*Grant
	if err := json.Unmarshal(data, &grants); err != nil {
		return nil, fmt.Errorf("oauth: read grants: %w", err)
	}
	for _, g := range grants {
		s.grants[g.ID] = g
	}
	if err := s.dropRevoked(ctx, log); err != nil {
		return nil, err
	}
	return s, nil
}

// EndAll ends every grant stored at path, each on record with the reason.
// It is for a data directory that came from a backup, before a store is
// opened on it: the grants are the backup's, one revoked since among them.
// Every end is on record before the file is written, so that a grant never
// ends without one; cut short, it is run again by the next start.
func EndAll(ctx context.Context, path string, log Log, reason string) error {
	s, err := Open(ctx, path, log)
	if err != nil {
		return err
	}
	// No other goroutine has the store: its lock is not needed.
	for _, id := range slices.Sorted(maps.Keys(s.grants)) {
		if err := s.recordRevoked(ctx, s.grants[id], reason); err != nil {
			return err
		}
	}
	if len(s.grants) == 0 {
		return nil
	}
	clear(s.grants)
	return s.saveLocked()
}

// recordRevoked records the end of a grant, naming it.
func (s *Store) recordRevoked(ctx context.Context, g *Grant, reason string) error {
	args, err := json.Marshal(named{g.ID})
	if err != nil {
		return fmt.Errorf("oauth: encode the revocation: %w", err)
	}
	if _, err := s.audit.Append(context.WithoutCancel(ctx), audit.Entry{
		Event: EventRevoked, Client: g.ClientID, Result: reason, Arguments: args,
	}); err != nil {
		return fmt.Errorf("oauth: record the revocation: %w", err)
	}
	return nil
}

// recordIssued records that a grant is issued, naming it.
func (s *Store) recordIssued(ctx context.Context, g *Grant) error {
	args, err := json.Marshal(named{g.ID})
	if err != nil {
		return fmt.Errorf("oauth: encode the grant: %w", err)
	}
	if _, err := s.audit.Append(ctx, audit.Entry{
		Event: EventIssued, Client: g.ClientID, Approver: g.ApprovedBy, Decision: "profile " + g.Profile, Result: "issued", Arguments: args,
	}); err != nil {
		return fmt.Errorf("oauth: record the grant: %w", err)
	}
	return nil
}

// dropRevoked takes out the loaded grants a record says were revoked, and
// stores what is left. A file that cannot be brought to the record fails
// the start, as the kill switch's flag does.
func (s *Store) dropRevoked(ctx context.Context, log Log) error {
	if len(s.grants) == 0 {
		return nil
	}
	loaded := len(s.grants)
	var unreadable error
	err := log.Each(ctx, EventRevoked, func(r audit.Record) {
		if len(r.Arguments) == 0 {
			return
		}
		var ended named
		if err := json.Unmarshal(r.Arguments, &ended); err != nil {
			unreadable = fmt.Errorf("record %d: %w", r.Seq, err)
			return
		}
		delete(s.grants, ended.Grant)
	})
	if err := errors.Join(err, unreadable); err != nil {
		return fmt.Errorf("oauth: read the revoked grants: %w", err)
	}
	if len(s.grants) == loaded {
		return nil
	}
	return s.saveLocked()
}

// Park stores a validated authorization request until an administrator
// decides on it.
func (s *Store) Park(req *Request) (Pending, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire()
	// A denied request waits for its browser only, not for the owner.
	all, own := 0, 0
	for _, p := range s.pending {
		if p.Status == StatusDenied {
			continue
		}
		all++
		if p.Request.ClientID == req.ClientID {
			own++
		}
	}
	if all >= maxPending || own >= maxPendingPerClient {
		return Pending{}, ErrTooManyPending
	}
	id, err := randomToken()
	if err != nil {
		return Pending{}, err
	}
	userCode, err := randomUserCode()
	if err != nil {
		return Pending{}, err
	}
	p := &Pending{ID: id, UserCode: userCode, Request: *req, CreatedAt: s.now(), Status: StatusPending}
	s.pending[id] = p
	return *p, nil
}

// PendingRequests returns the parked requests that still wait for a
// decision, oldest first.
func (s *Store) PendingRequests() []Pending {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire()
	out := make([]Pending, 0, len(s.pending))
	for _, p := range s.pending {
		if p.Status == StatusPending {
			out = append(out, *p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

// Decide records an administrator's decision on the request with the given
// user code. approver is the Home Assistant user the Supervisor named.
func (s *Store) Decide(ctx context.Context, userCode string, approve bool, profile, approver string) error {
	if approve && profile != rules.ProfileLocal && profile != rules.ProfileRemote {
		return fmt.Errorf("oauth: unknown profile %q", profile)
	}
	if approver == "" {
		return errors.New("oauth: a decision needs the user who took it")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire()
	var p *Pending
	for _, candidate := range s.pending {
		if candidate.Status == StatusPending && subtle.ConstantTimeCompare([]byte(candidate.UserCode), []byte(userCode)) == 1 {
			p = candidate
		}
	}
	if p == nil {
		return ErrUnknownRequest
	}

	entry := audit.Entry{Client: p.Request.ClientID, Approver: approver}
	if approve {
		entry.Event, entry.Decision = "client_approved", "profile "+profile
	} else {
		entry.Event, entry.Decision = "client_denied", "denied"
	}
	entry.Result = "redirect host " + hostOf(p.Request.RedirectURI)
	// The decision takes effect only once it is on record.
	if _, err := s.audit.Append(ctx, entry); err != nil {
		return fmt.Errorf("oauth: record decision: %w", err)
	}
	if approve {
		p.Status, p.profile, p.approver = StatusApproved, profile, approver
	} else {
		p.Status = StatusDenied
	}
	return nil
}

// Collect is called for the browser that waits on a parked request. While
// the request is pending it returns it unchanged. Once it is decided the
// request is consumed: for an approval a fresh authorization code is
// returned, exactly once.
func (s *Store) Collect(id string) (p Pending, authorizationCode string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire()
	found, ok := s.pending[id]
	if !ok {
		return Pending{}, "", ErrUnknownRequest
	}
	if found.Status == StatusPending {
		return *found, "", nil
	}
	delete(s.pending, id)
	if found.Status == StatusDenied {
		return *found, "", nil
	}
	value, err := randomToken()
	if err != nil {
		return Pending{}, "", err
	}
	s.codes[hash(value)] = &code{
		request: found.Request, profile: found.profile, approver: found.approver,
		expires: s.now().Add(codeLifetime),
	}
	return *found, value, nil
}

// Exchange redeems an authorization code. The client must present the same
// client id and redirect URI as in the authorization request, the resource
// if it names one, and the PKCE verifier matching the challenge.
func (s *Store) Exchange(ctx context.Context, authorizationCode, clientID, redirectURI, resource, verifier string) (Tokens, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire()
	c, ok := s.codes[hash(authorizationCode)]
	if !ok {
		return Tokens{}, ErrInvalidGrant
	}
	if c.used {
		// A code presented twice was intercepted or replayed: what it
		// produced is withdrawn.
		if c.grantedID != "" {
			if err := s.revokeLocked(ctx, c.grantedID, "authorization code presented twice"); err != nil {
				return Tokens{}, fmt.Errorf("%w: %w", ErrInvalidGrant, err)
			}
		}
		return Tokens{}, ErrInvalidGrant
	}
	if c.request.ClientID != clientID ||
		(redirectURI != "" && redirectURI != c.request.RedirectURI) ||
		(resource != "" && resource != c.request.Resource) ||
		!verifierMatches(verifier, c.request.Challenge) {
		return Tokens{}, ErrInvalidGrant
	}
	c.used = true

	id, err := randomToken()
	if err != nil {
		return Tokens{}, err
	}
	now := s.now()
	g := &Grant{
		ID: id[:16], ClientID: c.request.ClientID, ClientName: c.request.ClientName,
		Profile: c.profile, Resource: c.request.Resource, ApprovedBy: c.approver,
		CreatedAt: now, LastUsed: now,
	}
	tokens, err := s.issueLocked(g)
	if err != nil {
		return Tokens{}, err
	}
	// The grant takes effect only once it is on record. One that then cannot
	// be stored ends on record too: the file may hold it all the same.
	if err := s.recordIssued(ctx, g); err != nil {
		return Tokens{}, err
	}
	s.grants[g.ID] = g
	c.grantedID = g.ID
	if err := s.saveLocked(); err != nil {
		delete(s.grants, g.ID)
		return Tokens{}, errors.Join(err, s.recordRevoked(ctx, g, "ended: the grant could not be stored"))
	}
	s.tell(ctx, g.ClientID, g.Profile)
	return tokens, nil
}

// Refresh exchanges a refresh token for new tokens. The refresh token is
// replaced on every use; one that was already replaced ends the grant. The
// access tokens before it work for accessGrace more. A grant refreshed too
// often is ErrTooManyRefreshes, and the token presented stays the one in
// force.
func (s *Store) Refresh(ctx context.Context, refreshToken, clientID string) (Tokens, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire()
	h := hash(refreshToken)
	for _, g := range s.grants {
		if g.PreviousHash != "" && g.PreviousHash == h {
			if err := s.revokeLocked(ctx, g.ID, "replaced refresh token presented again"); err != nil {
				return Tokens{}, fmt.Errorf("%w: %w", ErrInvalidGrant, err)
			}
			return Tokens{}, ErrInvalidGrant
		}
		if g.RefreshHash != h {
			continue
		}
		now := s.now()
		if g.ClientID != clientID || !sameResource(g.Resource, s.serves) || g.unused(now) {
			return Tokens{}, ErrInvalidGrant
		}
		if !g.admitRefresh(now) {
			return Tokens{}, ErrTooManyRefreshes
		}
		previous := *g
		g.PreviousHash = g.RefreshHash
		g.LastUsed = now
		tokens, err := s.issueLocked(g)
		if err != nil {
			*g = previous
			return Tokens{}, err
		}
		if err := s.saveLocked(); err != nil {
			*g = previous
			return Tokens{}, err
		}
		fresh := hash(tokens.AccessToken)
		for h, a := range s.access {
			if end := now.Add(accessGrace); a.grantID == g.ID && h != fresh && a.expires.After(end) {
				a.expires = end
			}
		}
		return tokens, nil
	}
	for _, g := range s.grants {
		if !g.gaveOut(refreshToken) {
			continue
		}
		if err := s.revokeLocked(ctx, g.ID, "replaced refresh token presented again"); err != nil {
			return Tokens{}, fmt.Errorf("%w: %w", ErrInvalidGrant, err)
		}
		break
	}
	return Tokens{}, ErrInvalidGrant
}

// tag is what a refresh token of the grant carries after its random part.
func (g *Grant) tag(random string) string {
	mac := hmac.New(sha256.New, []byte(g.RefreshKey))
	mac.Write([]byte(random))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// gaveOut says whether the token is one this grant was given, at any time
// since it has its key.
func (g *Grant) gaveOut(refreshToken string) bool {
	random, tag, ok := strings.Cut(refreshToken, ".")
	return ok && g.RefreshKey != "" && hmac.Equal([]byte(tag), []byte(g.tag(random)))
}

// Verify returns what an access token stands for.
func (s *Store) Verify(accessToken string) (Identity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire()
	a, ok := s.access[hash(accessToken)]
	if !ok {
		return Identity{}, ErrInvalidToken
	}
	g, ok := s.grants[a.grantID]
	if !ok || !sameResource(g.Resource, s.serves) {
		return Identity{}, ErrInvalidToken
	}
	return Identity{GrantID: g.ID, ClientID: g.ClientID, Profile: g.Profile, Expiration: a.expires}, nil
}

// Stands says whether the grant is still one: neither revoked nor run out.
func (s *Store) Stands(grantID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire()
	_, ok := s.grants[grantID]
	return ok
}

// Grants returns the approved clients, newest first.
func (s *Store) Grants() []Grant {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire()
	out := make([]Grant, 0, len(s.grants))
	for _, g := range s.grants {
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}

// Revoke ends a grant: its access and refresh tokens stop working at once,
// also where an error says that this was not recorded or not stored.
func (s *Store) Revoke(ctx context.Context, grantID, revokedBy string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.grants[grantID]; !ok {
		return ErrUnknownGrant
	}
	return s.revokeLocked(ctx, grantID, "revoked by "+revokedBy)
}

// RevokeClient ends every grant of the client, whatever its profile, and
// what an administrator already approved but it has not collected: a code,
// or a request that would become one. A client without any is no error:
// another call ended it first.
func (s *Store) RevokeClient(ctx context.Context, clientID, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	maps.DeleteFunc(s.codes, func(_ string, c *code) bool { return c.request.ClientID == clientID })
	maps.DeleteFunc(s.pending, func(_ string, p *Pending) bool {
		return p.Request.ClientID == clientID && p.Status == StatusApproved
	})
	var errs []error
	for _, id := range slices.Sorted(maps.Keys(s.grants)) {
		if s.grants[id].ClientID == clientID {
			errs = append(errs, s.revokeLocked(ctx, id, reason))
		}
	}
	return errors.Join(errs...)
}

// revokeLocked removes a grant and everything issued under it. The record
// names the grant: it stands against a file that still holds it (Open).
func (s *Store) revokeLocked(ctx context.Context, grantID, reason string) error {
	g, ok := s.grants[grantID]
	if !ok {
		return nil
	}
	delete(s.grants, grantID)
	for h, a := range s.access {
		if a.grantID == grantID {
			delete(s.access, h)
		}
	}
	// The grant is gone whether or not this can be written; a failure to
	// record must not keep a compromised grant alive.
	err := s.recordRevoked(ctx, g, reason)
	s.tell(ctx, g.ClientID, "")
	return errors.Join(err, s.saveLocked())
}

// issueLocked gives a grant a new access token and a new refresh token.
func (s *Store) issueLocked(g *Grant) (Tokens, error) {
	accessToken, err := randomToken()
	if err != nil {
		return Tokens{}, err
	}
	random, err := randomToken()
	if err != nil {
		return Tokens{}, err
	}
	if g.RefreshKey == "" {
		if g.RefreshKey, err = randomToken(); err != nil {
			return Tokens{}, err
		}
	}
	refreshToken := random + "." + g.tag(random)
	s.access[hash(accessToken)] = &access{grantID: g.ID, expires: s.now().Add(accessLifetime)}
	g.RefreshHash = hash(refreshToken)
	return Tokens{AccessToken: accessToken, RefreshToken: refreshToken, ExpiresIn: accessLifetime}, nil
}

// unusedReason is the result of the record of a grant that ran out unused.
const unusedReason = "ended: not used for 30 days"

// expire drops what has run out. Callers hold the lock. The end of a grant is
// recorded whichever call finds it, so not under that call's context.
//
//nolint:contextcheck // see above
func (s *Store) expire() {
	now := s.now()
	for id, p := range s.pending {
		if now.Sub(p.CreatedAt) > pendingLifetime {
			delete(s.pending, id)
		}
	}
	for h, c := range s.codes {
		// A used code is kept until it expires, so that a second
		// presentation is recognised as one.
		if now.After(c.expires) {
			delete(s.codes, h)
		}
	}
	for h, a := range s.access {
		if now.After(a.expires) {
			delete(s.access, h)
		}
	}
	changed := false
	for id, g := range s.grants {
		if !g.unused(now) {
			continue
		}
		// One whose end the log does not take is kept, refused by Refresh,
		// until it does.
		if s.recordRevoked(context.Background(), g, unusedReason) == nil {
			delete(s.grants, id)
			changed = true
		}
	}
	if changed {
		_ = s.saveLocked()
	}
}

// saveLocked writes the grants so that the file is complete or unchanged.
func (s *Store) saveLocked() error {
	grants := make([]*Grant, 0, len(s.grants))
	for _, g := range s.grants {
		grants = append(grants, g)
	}
	sort.Slice(grants, func(i, j int) bool { return grants[i].ID < grants[j].ID })
	data, err := json.Marshal(grants) //nolint:gosec // the key is stored on purpose: it recognises a replaced token and lets nobody in
	if err != nil {
		return fmt.Errorf("oauth: store grants: %w", err)
	}
	if err := datafile.Write(s.path, grantsTemp, data); err != nil {
		return fmt.Errorf("oauth: store grants: %w", err)
	}
	return nil
}

// sameResource reports whether two resource identifiers are the same address:
// scheme and host in any case, and HTTPS's port written out or not. An empty
// one is none.
func sameResource(a, b string) bool {
	x, errX := url.Parse(a)
	y, errY := url.Parse(b)
	if errX != nil || errY != nil || x.Host == "" {
		return false
	}
	return origin(x) == origin(y) && x.EscapedPath() == y.EscapedPath() && x.RawQuery == y.RawQuery && x.Fragment == y.Fragment
}

// origin is the scheme and the host of a URL in lower case, without the port
// that is the scheme's own.
func origin(u *url.URL) string {
	host := strings.ToLower(u.Host)
	if u.Scheme == "https" {
		host = strings.TrimSuffix(host, ":443")
	}
	return u.Scheme + "://" + host
}

// isS256Challenge reports whether a PKCE challenge has the form of an S256
// one: a SHA-256 hash in URL-safe base64.
func isS256Challenge(challenge string) bool {
	raw, err := base64.RawURLEncoding.DecodeString(challenge)
	return err == nil && len(raw) == sha256.Size && len(challenge) == base64.RawURLEncoding.EncodedLen(sha256.Size)
}

// verifierMatches checks a PKCE verifier against an S256 challenge.
func verifierMatches(verifier, challenge string) bool {
	if len(verifier) < 43 || len(verifier) > 128 {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	computed := base64.RawURLEncoding.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(computed), []byte(challenge)) == 1
}

// randomToken returns 32 random bytes in URL-safe base64.
func randomToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("oauth: random: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// userCodeAlphabet leaves out characters that are easily confused.
const userCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// randomUserCode returns a code of the form XXXX-XXXX for a person to
// compare.
func randomUserCode() (string, error) {
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("oauth: random: %w", err)
	}
	out := make([]byte, 0, 9)
	for i, b := range raw {
		if i == 4 {
			out = append(out, '-')
		}
		// 256 is a multiple of the alphabet's 32 characters: no bias.
		out = append(out, userCodeAlphabet[int(b)%len(userCodeAlphabet)])
	}
	return string(out), nil
}

func hash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// hostOf returns the host of a URL for display, or the whole value if it
// is not a URL.
func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	return u.Host
}
