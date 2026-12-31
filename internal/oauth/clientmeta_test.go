// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package oauth_test

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/oauth"
)

// metadataServer serves one document per path over TLS and returns the
// server and a fetcher that trusts it.
func metadataServer(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *oauth.Fetcher) {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())
	return srv, oauth.NewTestFetcher(roots)
}

func fetch(t *testing.T, f *oauth.Fetcher, clientID string) (oauth.ClientMetadata, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return f.Fetch(ctx, clientID)
}

func TestFetchAcceptsAValidDocument(t *testing.T) {
	t.Parallel()
	var srv *httptest.Server
	srv, f := metadataServer(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"client_id":"`+srv.URL+r.URL.Path+`","client_name":"Example Client",
			"redirect_uris":["http://127.0.0.1:3000/callback","https://app.example/cb"],"token_endpoint_auth_method":"none"}`)
	})

	meta, err := fetch(t, f, srv.URL+"/client.json")
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if meta.ClientName != "Example Client" || len(meta.RedirectURIs) != 2 || meta.ClientID != srv.URL+"/client.json" {
		t.Fatalf("metadata = %+v", meta)
	}
}

func TestFetchRejectsDocumentsThatBreakTheRules(t *testing.T) {
	t.Parallel()
	docs := map[string]string{
		"another client id":   `{"client_id":"https://other.example/client.json","client_name":"X","redirect_uris":["https://a.example/cb"]}`,
		"no client name":      `{"client_id":"SELF","redirect_uris":["https://a.example/cb"]}`,
		"no redirect URIs":    `{"client_id":"SELF","client_name":"X","redirect_uris":[]}`,
		"plain http redirect": `{"client_id":"SELF","client_name":"X","redirect_uris":["http://app.example/cb"]}`,
		"custom scheme":       `{"client_id":"SELF","client_name":"X","redirect_uris":["myapp://cb"]}`,
		"client secret":       `{"client_id":"SELF","client_name":"X","redirect_uris":["https://a.example/cb"],"client_secret":"s"}`,
		"confidential client": `{"client_id":"SELF","client_name":"X","redirect_uris":["https://a.example/cb"],"token_endpoint_auth_method":"client_secret_basic"}`,
		"not JSON":            `<html>`,
	}
	for name, doc := range docs {
		var srv *httptest.Server
		srv, f := metadataServer(t, func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, strings.ReplaceAll(doc, "SELF", srv.URL+r.URL.Path))
		})
		if _, err := fetch(t, f, srv.URL+"/client.json"); !errors.Is(err, oauth.ErrInvalidClient) {
			t.Errorf("%s: %v, want invalid_client", name, err)
		}
	}
}

func TestFetchRejectsClientIDsThatAreNotProperURLs(t *testing.T) {
	t.Parallel()
	srv, f := metadataServer(t, func(http.ResponseWriter, *http.Request) {
		t.Error("a request was made for a client id that must be refused before fetching")
	})
	for _, clientID := range []string{
		"http://client.example/metadata.json",
		"https://client.example",
		"https://client.example/",
		"https://client.example/a/../metadata.json",
		"https://client.example/./metadata.json",
		"https://client.example/metadata.json#frag",
		"https://user:pass@client.example/metadata.json",
		"client-123",
		"file:///etc/passwd",
		srv.URL + "/" + strings.Repeat("a", 512),
		"",
	} {
		if _, err := fetch(t, f, clientID); !errors.Is(err, oauth.ErrInvalidClient) {
			t.Errorf("client id %q: %v, want invalid_client", clientID, err)
		}
	}
}

func TestFetchDoesNotFollowRedirectsOrAcceptErrorsOrOversizedDocuments(t *testing.T) {
	t.Parallel()
	cases := map[string]http.HandlerFunc{
		"redirect": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://internal.example/secret", http.StatusFound)
		},
		"not found": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) },
		"oversized": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, `{"client_name":"`+strings.Repeat("x", 70<<10)+`"}`)
		},
	}
	for name, handler := range cases {
		srv, f := metadataServer(t, handler)
		if _, err := fetch(t, f, srv.URL+"/client.json"); !errors.Is(err, oauth.ErrInvalidClient) {
			t.Errorf("%s: %v, want invalid_client", name, err)
		}
	}
}

// The production fetcher must not reach a server on this machine, however
// valid the document it would serve.
func TestProductionFetcherRefusesToConnectToALocalAddress(t *testing.T) {
	t.Parallel()
	reached := false
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	t.Cleanup(srv.Close)

	_, err := fetch(t, oauth.NewFetcher(), srv.URL+"/client.json")

	if !errors.Is(err, oauth.ErrInvalidClient) || !strings.Contains(err.Error(), "not a public address") {
		t.Fatalf("error = %v, want a refusal to connect", err)
	}
	if reached {
		t.Fatal("the local server was reached")
	}
}

func TestOnlyPublicAddressesCountAsPublic(t *testing.T) {
	t.Parallel()
	private := []string{
		"127.0.0.1", "127.8.8.8", "10.0.0.1", "172.16.0.1", "172.30.32.2", "172.31.255.255", "192.168.1.1",
		"169.254.169.254", "100.64.0.1", "0.0.0.0", "0.1.2.3", "224.0.0.1", "255.255.255.255", "192.0.2.1",
		"198.18.0.1", "::1", "::", "fe80::1", "fc00::1", "fd12:3456::1", "ff02::1", "::ffff:192.168.1.1",
		"::ffff:127.0.0.1", "64:ff9b::c0a8:101", "2001:db8::1",
		// With a zone, and the forms that carry another address.
		"64:ff9b::a00:1%eth0", "2606:4700:4700::1111%eth0", "2002:c0a8:101::1", "2001:0:4136:e378::1",
		"64:ff9b:1::a00:1", "::c0a8:101", "fec0::1", "100::1", "3fff::1", "192.88.99.1",
	}
	for _, s := range private {
		if oauth.IsPublicAddress(netip.MustParseAddr(s)) {
			t.Errorf("%s counts as public", s)
		}
	}
	for _, s := range []string{"1.1.1.1", "8.8.8.8", "93.184.216.34", "172.32.0.1", "2606:4700:4700::1111", "2001:4860:4860::8888", "2a00:1450:4001::1"} {
		if !oauth.IsPublicAddress(netip.MustParseAddr(s)) {
			t.Errorf("%s does not count as public", s)
		}
	}
}

func TestMatchRedirectIsExactExceptForTheLoopbackPort(t *testing.T) {
	t.Parallel()
	registered := []string{"http://127.0.0.1:3000/callback", "http://localhost/cb", "https://app.example/cb"}
	accepted := []string{
		"http://127.0.0.1:3000/callback", "http://127.0.0.1:51234/callback", "http://127.0.0.1/callback",
		"http://localhost:8080/cb", "https://app.example/cb",
	}
	refused := []string{
		"http://127.0.0.1:3000/other", "http://127.0.0.1:3000/callback?x=1", "http://127.0.0.2:3000/callback",
		"http://localhost:3000/callback", "https://app.example/cb/", "https://app.example:8443/cb",
		"https://app.example/cb?next=evil", "https://evil.example/cb", "http://app.example/cb",
		"http://user@127.0.0.1:3000/callback", "",
	}
	for _, uri := range accepted {
		if !oauth.MatchRedirect(registered, uri) {
			t.Errorf("%q was refused", uri)
		}
	}
	for _, uri := range refused {
		if oauth.MatchRedirect(registered, uri) {
			t.Errorf("%q was accepted", uri)
		}
	}
}

// A redirect must not be followed even when its target would serve a
// document that is valid for the requested client id.
func TestFetchDoesNotFollowARedirectToAValidDocument(t *testing.T) {
	t.Parallel()
	var srv *httptest.Server
	srv, f := metadataServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/client.json" {
			http.Redirect(w, r, "/elsewhere.json", http.StatusFound)
			return
		}
		_, _ = io.WriteString(w, `{"client_id":"`+srv.URL+`/client.json","client_name":"X","redirect_uris":["https://a.example/cb"]}`)
	})

	if _, err := fetch(t, f, srv.URL+"/client.json"); !errors.Is(err, oauth.ErrInvalidClient) {
		t.Fatalf("fetch: %v, want invalid_client", err)
	}
}

// The port may vary for a loopback redirect only, whatever was registered.
func TestMatchRedirectKeepsThePortOfAHostThatIsNotLoopback(t *testing.T) {
	t.Parallel()
	registered := []string{"http://app.example:3000/cb", "https://app.example:3000/cb"}
	for _, uri := range []string{"http://app.example:4000/cb", "http://app.example/cb", "https://app.example:4000/cb"} {
		if oauth.MatchRedirect(registered, uri) {
			t.Errorf("%q was accepted", uri)
		}
	}
}

// A client's document is fetched from HTTPS's own port only.
func TestOnlyTheHTTPSPortIsConnectedTo(t *testing.T) {
	t.Parallel()
	for address, want := range map[string]bool{
		"1.1.1.1:443": true, "[2606:4700:4700::1111]:443": true, "1.1.1.1:8443": false, "1.1.1.1:22": false, "10.0.0.1:443": false,
	} {
		if err := oauth.Reachable(netip.MustParseAddrPort(address)); (err == nil) != want {
			t.Errorf("%s: %v, want reachable %t", address, err, want)
		}
	}
}

// What the owner compares is written in characters that cannot be taken for
// others: hosts as they are looked up, and a name that shows all it holds.
func TestFetchRefusesWhatTheOwnerCouldMisread(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		client, redirect string
		ok               bool
	}{
		"plain":                      {"Example Client", "https://xn--e1awd7f.example/cb", true},
		"an umlaut and an emoji":     {"Küche ❤️", "https://a.example/cb", true},
		"a hundred characters":       {strings.Repeat("ü", 100), "https://a.example/cb", true},
		"more than a hundred":        {strings.Repeat("a", 101), "https://a.example/cb", false},
		"a turned text":              {"Client \u202egnp", "https://a.example/cb", false},
		"an invisible character":     {"Cli\u200bent", "https://a.example/cb", false},
		"a line break":               {"Client\nApproved", "https://a.example/cb", false},
		"a look-alike redirect host": {"Client", "https://аpp.example/cb", false},
		"an escaped look-alike":      {"Client", "https://%D0%B0pp.example/cb", false},
		"a shortened loopback":       {"Client", "https://127.1/cb", false},
		"a loopback in one number":   {"Client", "https://2130706433/cb", false},
		"a loopback in hexadecimal":  {"Client", "https://0x7f.0.0.0x1/cb", false},
	} {
		var srv *httptest.Server
		srv, f := metadataServer(t, func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"client_id": srv.URL + r.URL.Path, "client_name": c.client, "redirect_uris": []string{c.redirect},
			})
		})
		if _, err := fetch(t, f, srv.URL+"/client.json"); (err == nil) != c.ok || (err != nil && !errors.Is(err, oauth.ErrInvalidClient)) {
			t.Errorf("%s: %v, want accepted %t", name, err, c.ok)
		}
	}
	_, f := metadataServer(t, func(http.ResponseWriter, *http.Request) { t.Error("a refused client id was fetched") })
	for _, id := range []string{"https://аpp.example/c", "https://%D0%B0pp.example/c", "https://app.example/\u202ec", "https://app.example/ü", "https://2130706433/c"} {
		if _, err := fetch(t, f, id); !errors.Is(err, oauth.ErrInvalidClient) || strings.Contains(err.Error(), "fetched") {
			t.Errorf("%q: %v, want a refusal before a fetch", id, err)
		}
	}
}

// A document that was accepted is not fetched again for a while; one that
// was refused is.
func TestAnAcceptedDocumentIsKeptForAWhile(t *testing.T) {
	t.Parallel()
	var fetched atomic.Int64
	var srv *httptest.Server
	srv, f := metadataServer(t, func(w http.ResponseWriter, r *http.Request) {
		fetched.Add(1)
		if r.URL.Path == "/none" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(w, `{"client_id":"`+srv.URL+r.URL.Path+`","client_name":"X","redirect_uris":["https://a.example/cb"]}`)
	})
	at := &clock{now: time.Unix(1_800_000_000, 0)}
	f.SetClock(at.Now)
	expect := func(what, path string, n int64) {
		t.Helper()
		if _, err := fetch(t, f, srv.URL+path); (err == nil) != (path != "/none") {
			t.Fatalf("%s: %v", what, err)
		}
		if got := fetched.Load(); got != n {
			t.Fatalf("%s: %d fetches, want %d", what, got, n)
		}
	}
	expect("first", "/c", 1)
	expect("again", "/c", 1)
	expect("refused", "/none", 2)
	expect("refused again", "/none", 3)
	at.Advance(oauth.CacheLifetime + time.Second)
	expect("later", "/c", 4)
	for i := range oauth.MaxCached {
		at.Advance(time.Millisecond)
		expect("others", fmt.Sprintf("/other%d", i), int64(5+i))
	}
	expect("pushed out by others", "/c", int64(5+oauth.MaxCached))
}

func TestFetchesAtOnceAreBounded(t *testing.T) {
	t.Parallel()
	arrived, release := make(chan struct{}, oauth.MaxFetches), make(chan struct{})
	srv, f := metadataServer(t, func(w http.ResponseWriter, _ *http.Request) {
		arrived <- struct{}{}
		<-release
		w.WriteHeader(http.StatusNotFound)
	})
	var wg sync.WaitGroup
	for range oauth.MaxFetches {
		wg.Go(func() { _, _ = f.Fetch(t.Context(), srv.URL+"/c") })
	}
	for range oauth.MaxFetches {
		<-arrived
	}
	if _, err := fetch(t, f, srv.URL+"/c"); !errors.Is(err, oauth.ErrBusy) {
		t.Errorf("one more fetch: %v, want ErrBusy", err)
	}
	close(release)
	wg.Wait()
	if _, err := fetch(t, f, srv.URL+"/c"); errors.Is(err, oauth.ErrBusy) {
		t.Errorf("a fetch after the others ended: %v", err)
	}
}

func TestADocumentWithOversizedHeadersIsRefused(t *testing.T) {
	t.Parallel()
	var srv *httptest.Server
	srv, f := metadataServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Filler", strings.Repeat("x", 128<<10))
		_, _ = io.WriteString(w, `{"client_id":"`+srv.URL+r.URL.Path+`","client_name":"X","redirect_uris":["https://a.example/cb"]}`)
	})
	if _, err := fetch(t, f, srv.URL+"/c"); !errors.Is(err, oauth.ErrInvalidClient) {
		t.Fatalf("fetch: %v, want invalid_client", err)
	}
}
