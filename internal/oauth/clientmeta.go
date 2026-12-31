// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package oauth

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/SukramJ/ha-airlock/internal/content"
)

// Limits on fetching a client's metadata document. The document is a few
// hundred bytes of JSON; anything slower or larger is not one.
const (
	metadataTimeout = 5 * time.Second
	metadataMaxSize = 64 << 10
	// metadataMaxHeader bounds the headers of its answer.
	metadataMaxHeader = 64 << 10
	// maxFetches is how many documents are fetched at once. Anyone can make
	// the server fetch one, from an address of their choice.
	maxFetches = 8
	// cacheLifetime is how long an accepted document stands for its client
	// id, and maxCached how many are kept.
	cacheLifetime = 5 * time.Minute
	maxCached     = 64
	// maxClientName bounds a client's name, in characters.
	maxClientName = 100
)

// ErrInvalidClient reports a client id, or the document behind it, that
// does not meet the rules. It becomes OAuth's invalid_client.
var ErrInvalidClient = errors.New("invalid_client")

// ErrBusy reports that a document is not fetched now, because too many are.
var ErrBusy = errors.New("too many client metadata documents are being fetched")

// errNotReachable marks an address no document is fetched from.
var errNotReachable = errors.New("refusing to connect")

// clientError is an ErrInvalidClient with its reason, which is a text of
// ha-airlock's own. The cause may repeat what the client sent.
type clientError struct {
	reason string
	cause  error
}

func refuse(reason string, cause error) error { return &clientError{reason: reason, cause: cause} }

func (e *clientError) Error() string {
	if e.cause == nil {
		return ErrInvalidClient.Error() + ": " + e.reason
	}
	return ErrInvalidClient.Error() + ": " + e.reason + ": " + e.cause.Error()
}

func (e *clientError) Unwrap() []error { return []error{ErrInvalidClient, e.cause} }

// reasonOf is why a client is refused, in ha-airlock's own words only.
func reasonOf(err error) string {
	var refused *clientError
	switch {
	case errors.Is(err, ErrBusy):
		return ErrBusy.Error()
	case errors.Is(err, errNotReachable):
		return "the metadata document is not at a public address on port 443"
	case errors.As(err, &refused):
		return refused.reason
	}
	return "the client could not be identified"
}

// ClientMetadata is what ha-airlock uses of a client's metadata document.
type ClientMetadata struct {
	ClientID     string
	ClientName   string
	RedirectURIs []string
}

// Fetcher retrieves Client ID Metadata Documents.
//
// A client names the URL, so the request it causes must not be usable
// against the home network: the fetcher speaks HTTPS only, follows no
// redirect, and refuses, at the moment of connecting, every address that is
// not a public one. Checking at connect time, not at lookup time, also
// covers a name that resolves differently on a second lookup.
//
// Anyone can cause a request, so few run at once, and a document that was
// accepted is kept for a while.
type Fetcher struct {
	client *http.Client
	now    func() time.Time
	// slots holds one element for each fetch under way.
	slots chan struct{}

	mu    sync.Mutex
	known map[string]cached
}

// cached is an accepted document and when it was fetched.
type cached struct {
	meta ClientMetadata
	at   time.Time
}

// NewFetcher returns the fetcher used in production.
func NewFetcher() *Fetcher {
	return newFetcher(reachable, nil)
}

func newFetcher(allow func(netip.AddrPort) error, roots *x509.CertPool) *Fetcher {
	dialer := &net.Dialer{
		Timeout: metadataTimeout,
		Control: func(_, address string, _ syscall.RawConn) error {
			addrPort, err := netip.ParseAddrPort(address)
			if err != nil {
				return fmt.Errorf("%w to %q: %w", errNotReachable, address, err)
			}
			return allow(addrPort)
		},
	}
	return &Fetcher{now: time.Now, slots: make(chan struct{}, maxFetches), known: map[string]cached{}, client: &http.Client{
		Timeout: metadataTimeout,
		Transport: &http.Transport{
			// No proxy: a proxy would make the connection for us and take
			// the address check out of our hands.
			Proxy:                 nil,
			DialContext:           dialer.DialContext,
			TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots},
			TLSHandshakeTimeout:   metadataTimeout,
			ResponseHeaderTimeout: metadataTimeout,
			DisableKeepAlives:     true,

			MaxResponseHeaderBytes: metadataMaxHeader,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
}

// reachable refuses an address no document is fetched from: one that is not
// public, and any port but HTTPS's own, so that the server cannot be made to
// knock on others.
func reachable(address netip.AddrPort) error {
	if !isPublicAddress(address.Addr()) {
		return fmt.Errorf("%w to %s: not a public address", errNotReachable, address.Addr())
	}
	if address.Port() != 443 {
		return fmt.Errorf("%w to port %d: only 443 is used", errNotReachable, address.Port())
	}
	return nil
}

// Fetch retrieves and validates the metadata document of a client id, or
// returns the one it accepted a short while ago.
func (f *Fetcher) Fetch(ctx context.Context, clientID string) (ClientMetadata, error) {
	if err := validateClientID(clientID); err != nil {
		return ClientMetadata{}, err
	}
	if meta, ok := f.recall(clientID); ok {
		return meta, nil
	}
	select {
	case f.slots <- struct{}{}:
		defer func() { <-f.slots }()
	default:
		return ClientMetadata{}, ErrBusy
	}
	meta, err := f.fetch(ctx, clientID)
	if err == nil {
		f.keep(clientID, meta)
	}
	return meta, err
}

// recall returns the document kept for a client id, if it still stands.
func (f *Fetcher) recall(clientID string) (ClientMetadata, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.known[clientID]
	return c.meta, ok && f.now().Sub(c.at) <= cacheLifetime
}

// keep keeps an accepted document. Where there is no room, the oldest goes.
func (f *Fetcher) keep(clientID string, meta ClientMetadata) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.known[clientID]; !ok && len(f.known) >= maxCached {
		oldest := ""
		for id, c := range f.known {
			if oldest == "" || c.at.Before(f.known[oldest].at) {
				oldest = id
			}
		}
		delete(f.known, oldest)
	}
	f.known[clientID] = cached{meta: meta, at: f.now()}
}

// fetch retrieves and validates a document over the network.
func (f *Fetcher) fetch(ctx context.Context, clientID string) (ClientMetadata, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, clientID, http.NoBody)
	if err != nil {
		return ClientMetadata{}, refuse("the client id is not a URL", err)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := f.client.Do(req)
	if err != nil {
		return ClientMetadata{}, refuse("the metadata document could not be fetched", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return ClientMetadata{}, refuse("the metadata document was not answered with status 200", fmt.Errorf("status %d", resp.StatusCode))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, metadataMaxSize+1))
	if err != nil {
		return ClientMetadata{}, refuse("the metadata document could not be read", err)
	}
	if len(body) > metadataMaxSize {
		return ClientMetadata{}, refuse("the metadata document is too large", nil)
	}
	return parseClientMetadata(clientID, body)
}

// maxClientID bounds a client id: it stands in every record of its calls.
const maxClientID = 512

// validateClientID applies the rules for a client id that is a URL.
func validateClientID(clientID string) error {
	if len(clientID) > maxClientID {
		return refuse("the client id is too long", nil)
	}
	// A URL is written in ASCII. The owner reads the client id, and the
	// rules select on it: it holds nothing that looks like something else.
	if strings.ContainsFunc(clientID, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return refuse("the client id holds characters a URL does not", nil)
	}
	u, err := url.Parse(clientID)
	if err != nil {
		return refuse("the client id is not a URL", nil)
	}
	switch {
	case u.Scheme != "https":
		return refuse("the client id must be an https URL", nil)
	case u.Host == "":
		return refuse("the client id has no host", nil)
	case !isPlainHost(u.Hostname()):
		return refuse("the host of the client id is not written as it is looked up", nil)
	case u.Path == "" || u.Path == "/":
		return refuse("the client id must contain a path", nil)
	case u.Fragment != "" || strings.Contains(clientID, "#"):
		return refuse("the client id must not contain a fragment", nil)
	case u.User != nil:
		return refuse("the client id must not contain a user or password", nil)
	}
	for _, segment := range strings.Split(u.EscapedPath(), "/") {
		if segment == "." || segment == ".." {
			return refuse("the client id must not contain dot segments", nil)
		}
	}
	return nil
}

func parseClientMetadata(clientID string, body []byte) (ClientMetadata, error) {
	var doc struct {
		ClientID                string   `json:"client_id"`
		ClientName              string   `json:"client_name"`
		RedirectURIs            []string `json:"redirect_uris"`
		TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
		ClientSecret            *string  `json:"client_secret"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return ClientMetadata{}, refuse("the metadata document is not JSON", nil)
	}
	switch {
	case doc.ClientID != clientID:
		return ClientMetadata{}, refuse("the metadata document names another client id", nil)
	case strings.TrimSpace(doc.ClientName) == "":
		return ClientMetadata{}, refuse("the metadata document has no client_name", nil)
	case !isLegibleName(doc.ClientName):
		return ClientMetadata{}, refuse("the client_name is too long or holds characters that are not seen", nil)
	case len(doc.RedirectURIs) == 0:
		return ClientMetadata{}, refuse("the metadata document has no redirect_uris", nil)
	case doc.ClientSecret != nil:
		return ClientMetadata{}, refuse("the metadata document must not contain a client_secret", nil)
	case doc.TokenEndpointAuthMethod != "" && doc.TokenEndpointAuthMethod != "none":
		// ha-airlock issues tokens to public clients only.
		return ClientMetadata{}, refuse("only token_endpoint_auth_method none is supported", nil)
	}
	for _, uri := range doc.RedirectURIs {
		if !isAcceptableRedirect(uri) {
			return ClientMetadata{}, refuse("a redirect URI is neither https nor a loopback address, or its host is not written as it is looked up", nil)
		}
	}
	return ClientMetadata{ClientID: doc.ClientID, ClientName: doc.ClientName, RedirectURIs: doc.RedirectURIs}, nil
}

// isAcceptableRedirect reports whether a redirect URI is https, or http on
// a loopback address.
func isAcceptableRedirect(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || !isPlainHost(u.Hostname()) || u.Fragment != "" || u.User != nil {
		return false
	}
	return u.Scheme == "https" || (u.Scheme == "http" && isLoopbackHost(u.Hostname()))
}

// isPlainHost reports whether a host is written as it is looked up: an IP
// address, or a name in ASCII, an international one in its xn-- form. The
// owner compares hosts, and a letter of another script can look like one of
// this. A name whose last part is a number is refused too: a browser reads
// it as an IPv4 address, 127.1 as 127.0.0.1.
func isPlainHost(host string) bool {
	if addr, err := netip.ParseAddr(host); err == nil {
		return addr.Zone() == ""
	}
	for i := range len(host) {
		c := host[i]
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '-' && c != '.' && c != '_' {
			return false
		}
	}
	name := strings.TrimSuffix(host, ".")
	last := name[strings.LastIndexByte(name, '.')+1:]
	return last != "" && (last[0] < '0' || last[0] > '9')
}

// isLegibleName reports whether a client's name shows all it holds: no
// character that is not seen or turns the text around it, and not so long
// that it pushes away what stands beside it.
func isLegibleName(name string) bool {
	if utf8.RuneCountInString(name) > maxClientName {
		return false
	}
	for i := range name {
		if !content.SeenAt(name, i) {
			return false
		}
	}
	return true
}

func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	addr, err := netip.ParseAddr(host)
	return err == nil && addr.IsLoopback()
}

// MatchRedirect reports whether a redirect URI presented in an
// authorization request is one the client registered. The comparison is
// exact, except that a loopback redirect may differ in its port: a native
// client listens on whatever port it was given.
func MatchRedirect(registered []string, presented string) bool {
	for _, candidate := range registered {
		if candidate == presented {
			return true
		}
		c, errC := url.Parse(candidate)
		p, errP := url.Parse(presented)
		if errC != nil || errP != nil {
			continue
		}
		if c.Scheme == "http" && p.Scheme == "http" &&
			isLoopbackHost(c.Hostname()) && c.Hostname() == p.Hostname() &&
			c.EscapedPath() == p.EscapedPath() && c.RawQuery == p.RawQuery &&
			p.Fragment == "" && p.User == nil {
			return true
		}
	}
	return false
}

// nonPublic are address ranges that are not reachable as public unicast
// addresses, beyond what netip itself classifies.
var nonPublic = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),       // "this network"
	netip.MustParsePrefix("100.64.0.0/10"),   // carrier-grade NAT
	netip.MustParsePrefix("192.0.0.0/24"),    // IETF protocol assignments
	netip.MustParsePrefix("192.0.2.0/24"),    // documentation
	netip.MustParsePrefix("192.88.99.0/24"),  // relays from IPv6 to IPv4 (6to4)
	netip.MustParsePrefix("198.18.0.0/15"),   // benchmarking
	netip.MustParsePrefix("198.51.100.0/24"), // documentation
	netip.MustParsePrefix("203.0.113.0/24"),  // documentation
	netip.MustParsePrefix("240.0.0.0/4"),     // reserved, and broadcast
	netip.MustParsePrefix("2001::/23"),       // IETF protocol assignments, Teredo among them: maps onto IPv4
	netip.MustParsePrefix("2001:db8::/32"),   // documentation
	netip.MustParsePrefix("2002::/16"),       // 6to4: maps onto IPv4
	netip.MustParsePrefix("3fff::/20"),       // documentation
}

// globalIPv6 is the one IPv6 range public unicast addresses are given out
// from. NAT64's prefixes, which map onto IPv4, lie outside it.
var globalIPv6 = netip.MustParsePrefix("2000::/3")

// isPublicAddress reports whether addr is a public unicast address. One with
// a zone is none, and no prefix would contain it.
func isPublicAddress(addr netip.Addr) bool {
	if addr.Zone() != "" {
		return false
	}
	addr = addr.Unmap()
	if !addr.IsValid() || addr.IsUnspecified() || addr.IsLoopback() || addr.IsPrivate() ||
		addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsMulticast() ||
		addr.IsInterfaceLocalMulticast() {
		return false
	}
	if addr.Is6() && !globalIPv6.Contains(addr) {
		return false
	}
	for _, prefix := range nonPublic {
		if prefix.Contains(addr) {
			return false
		}
	}
	return true
}
