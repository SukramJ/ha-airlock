// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"encoding/json"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// The application is served from exactly the files the build wrote: a file
// in internal/panel/dist that the binary does not serve (a name go:embed
// leaves out, a subdirectory) fails here, not on the owner's instance.
func TestTheServedBundleIsTheDistDirectory(t *testing.T) {
	t.Parallel()
	entries, err := os.ReadDir("dist")
	if err != nil {
		t.Fatal(err)
	}
	want := make([]string, 0, 1+len(entries))
	want = append(want, panel.ShellPath)
	for _, e := range entries {
		want = append(want, panel.AppPath+"/"+e.Name())
	}
	slices.Sort(want)
	got := panel.Pages()
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("served %q, dist holds %q", got, want)
	}
}

// The page's policy allows no inline script or style and no evaluated
// code: only files the binary serves run in the page.
func TestThePolicyAllowsOnlyTheOriginsOwnFiles(t *testing.T) {
	t.Parallel()
	policy := panel.ContentSecurityPolicy
	for _, banned := range []string{"'unsafe-inline'", "'unsafe-eval'", "'unsafe-hashes'", "'wasm-unsafe-eval'", "*", "http:", "https:", "blob:"} {
		if strings.Contains(policy, banned) {
			t.Errorf("the policy allows %s: %s", banned, policy)
		}
	}
	want := map[string]string{
		"default-src": "'none'", "script-src": "'self'", "style-src": "'self'",
		"connect-src": "'self'", "img-src": "'self' data:", "base-uri": "'none'", "form-action": "'none'",
		"frame-ancestors": "'self'",
	}
	directives := map[string]string{}
	for _, d := range strings.Split(policy, ";") {
		name, value, _ := strings.Cut(strings.TrimSpace(d), " ")
		if _, twice := directives[name]; twice {
			t.Errorf("%s appears twice", name)
		}
		directives[name] = value
	}
	if !maps.Equal(directives, want) {
		t.Errorf("the policy is %q, want exactly %q", directives, want)
	}
}

// The build writes one file. A file committed beside it would be embedded
// and served although no build made it, and make web-check would not see
// it: the set is pinned here.
func TestTheBundleIsWhatTheBuildWrites(t *testing.T) {
	t.Parallel()
	entries, err := os.ReadDir("dist")
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, []string{"app.js"}) {
		t.Fatalf("dist holds %q; the build writes app.js only (web/package.json, script build)", names)
	}
}

// The hash is the one `sha256sum * | sha256sum` prints in the directory,
// so the hash a running server reports can be checked against a checkout.
// The expected value was printed by that command over these two files.
func TestTheBundleHashIsTheSha256sumOfTheListing(t *testing.T) {
	t.Parallel()
	hash, names, err := panel.LoadBundle(fstest.MapFS{
		"app.js": {Data: []byte("console.log(1)\n")},
		"b.css":  {Data: []byte("p{}\n")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := "f206eefe4cf6d04167bf741beb3a7f361abda662407efbb7394078759e97769a"; hash != want {
		t.Errorf("hash %s, want %s", hash, want)
	}
	if !slices.Equal(names, []string{"app.js", "b.css"}) {
		t.Errorf("names %q", names)
	}
}

// A bundle the server could not serve whole is refused when the server
// starts.
func TestABrokenBundleIsRefused(t *testing.T) {
	t.Parallel()
	for name, fsys := range map[string]fs.FS{
		"no entry module": fstest.MapFS{"other.js": {Data: []byte("x")}},
		"a subdirectory":  fstest.MapFS{"app.js": {Data: []byte("x")}, "chunks/a.js": {Data: []byte("y")}},
		"an unknown type": fstest.MapFS{"app.js": {Data: []byte("x")}, "app.js.map0": {Data: []byte("y")}},
		"empty":           fstest.MapFS{},
	} {
		if _, _, err := panel.LoadBundle(fsys); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

var (
	metaTokenRE = regexp.MustCompile(`<meta name="airlock-token" content="([^"]+)">`)
	scriptRE    = regexp.MustCompile(`<script type="module" src="([^"]+)"></script>`)
)

// An administrator gets the shell with the token in a meta element, the
// module it names and the policy on every answer; anyone else gets 403
// and no token.
func TestTheShellHandsTheTokenToTheAdministratorOnly(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{Hash: "h"}, false)
	for _, p := range panel.Pages() {
		for name, c := range map[string]struct {
			who  caller
			want int
		}{
			"nobody":        {caller{}, http.StatusForbidden},
			"user":          {caller{user: "user-id"}, http.StatusForbidden},
			"administrator": {caller{admin: true, user: "admin-id"}, http.StatusOK},
		} {
			status, header, data := f.do(t, c.who, http.MethodGet, p, "", nil)
			if status != c.want {
				t.Errorf("%s, %s: status %d, want %d", p, name, status, c.want)
			}
			if strings.Contains(string(data), f.guard.Token()) && c.want != http.StatusOK {
				t.Errorf("%s, %s: the token is in a refusal", p, name)
			}
			if status == http.StatusOK && header.Get("Content-Security-Policy") != panel.ContentSecurityPolicy {
				t.Errorf("%s: policy %q", p, header.Get("Content-Security-Policy"))
			}
			if header.Get("X-Content-Type-Options") != "nosniff" {
				t.Errorf("%s, %s: no nosniff", p, name)
			}
			if header.Get("Content-Security-Policy") != panel.ContentSecurityPolicy || header.Get("Referrer-Policy") != "no-referrer" {
				t.Errorf("%s, %s: policy %q, referrer %q", p, name,
					header.Get("Content-Security-Policy"), header.Get("Referrer-Policy"))
			}
		}
	}
	_, header, data := f.do(t, caller{admin: true, user: "admin-id"}, http.MethodGet, panel.ShellPath, "", nil)
	if m := metaTokenRE.FindSubmatch(data); len(m) < 2 || string(m[1]) != f.guard.Token() {
		t.Errorf("the shell carries no token:\n%s", data)
	}
	if header.Get("Cache-Control") != "no-store" {
		t.Errorf("the shell may be cached: %q", header.Get("Cache-Control"))
	}
	// The module is named relative to the shell's address.
	m := scriptRE.FindSubmatch(data)
	if len(m) < 2 || !slices.Contains(panel.Pages(), panel.ShellPath+string(m[1])) {
		t.Errorf("the shell loads a module that is not served:\n%s", data)
	}
	if status, _, _ := f.do(t, caller{admin: true, user: "admin-id"}, http.MethodGet, panel.AppPath+"/missing.js", "", nil); status != http.StatusNotFound {
		t.Errorf("a missing file: status %d", status)
	}
	// The shell has one address; the directory of its files is not another.
	for _, p := range []string{panel.AppPath, panel.AppPath + "/"} {
		if status, _, _ := f.do(t, caller{admin: true, user: "admin-id"}, http.MethodGet, p, "", nil); status != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404", p, status)
		}
	}
}

// A file revalidates by its hash: the browser keeps a copy and asks again.
func TestABundleFileRevalidatesByItsHash(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{Hash: "h"}, false)
	admin := caller{admin: true, user: "admin-id"}
	status, header, _ := f.do(t, admin, http.MethodGet, panel.AppPath+"/app.js", "", nil)
	etag := header.Get("ETag")
	if status != http.StatusOK || len(etag) != 66 || !strings.HasPrefix(header.Get("Content-Type"), "text/javascript") {
		t.Fatalf("status %d, ETag %q, Content-Type %q", status, etag, header.Get("Content-Type"))
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, f.server.URL+panel.AppPath+"/app.js", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Remote-User-Id", "admin-id")
	req.Header.Set("X-Remote-User-Groups", "system-admin")
	req.Header.Set("If-None-Match", etag)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotModified {
		t.Errorf("revalidation: status %d", resp.StatusCode)
	}
}

// The status names the bundle the server serves.
func TestStatusNamesTheBundle(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{Hash: "h"}, false)
	_, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/status", "", nil)
	var got struct {
		BundleHash string `json:"bundle_hash"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	sub, err := fs.Sub(os.DirFS("."), "dist")
	if err != nil {
		t.Fatal(err)
	}
	want, _, err := panel.LoadBundle(sub)
	if err != nil {
		t.Fatal(err)
	}
	if got.BundleHash != want {
		t.Errorf("bundle_hash %q, want %q", got.BundleHash, want)
	}
}
