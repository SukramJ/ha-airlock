// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"html/template"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"
)

// dist is the page's built application. web/ is its source; `make web`
// writes it here and `make web-check` fails when the two differ, so the
// image is built without Node.
//
//go:embed dist
var dist embed.FS

// distDir is the directory the bundle is embedded from.
const distDir = "dist"

// ContentSecurityPolicy is the policy of the application's shell and
// files: scripts, styles and requests from the page's own origin only, no
// inline script or style, no plugin, no base element, and no form sent
// anywhere: the page's forms are read by its script, never submitted
// (form-action has no fallback to default-src, so it is named). Only a page
// of the same origin may frame it: Home Assistant's frontend does, from the
// relative Ingress address the Supervisor gives (supervisor/apps/app.py:897
// @82c2aeb, frontend src/panels/app/ha-panel-app.ts:185 @3bbd1b2534). Core
// says the same by X-Frame-Options, unless the owner turned that off
// (homeassistant/components/http/headers.py:30-31 @cdb49efc161). The
// origin is Home Assistant's, which also serves the frontend and every
// other App's page (ADR 0007, the same-origin limit).
const ContentSecurityPolicy = "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; " +
	"img-src 'self' data:; base-uri 'none'; form-action 'none'; frame-ancestors 'self'"

// ShellPath is where the application's shell is served: the address
// Ingress opens. The shell names its files and the API relative to it.
const ShellPath = "/"

// AppPath is the directory the application's files are served under, as
// AppPath + "/" + name.
const AppPath = "/app"

// entryFile is the module the shell loads.
const entryFile = "app.js"

// asset is one file of the bundle as it is served.
type asset struct {
	data        []byte
	contentType string
	etag        string
}

// bundle is the page's application: its files and their hash.
type bundle struct {
	files map[string]asset
	names []string
	hash  string
}

// loadBundle reads the application from fsys. The directory is flat: a
// file in a subdirectory, a directory without the entry module, or a file
// without a known type is an error, so a broken build never starts.
//
// The hash is computed as `sha256sum * | sha256sum` computes it in the
// directory: the SHA-256 of the lines "<hex>  <name>\n" in name order, so
// the hash a running server reports can be checked against a checkout
// (`make web-hash`).
func loadBundle(fsys fs.FS) (*bundle, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("panel: bundle: %w", err)
	}
	b := &bundle{files: make(map[string]asset, len(entries))}
	var listing bytes.Buffer
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			return nil, fmt.Errorf("panel: bundle: %s is a directory", name)
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, fmt.Errorf("panel: bundle: %w", err)
		}
		contentType := mime.TypeByExtension(path.Ext(name))
		if contentType == "" {
			return nil, fmt.Errorf("panel: bundle: %s has no known type", name)
		}
		sum := sha256.Sum256(data)
		digest := hex.EncodeToString(sum[:])
		fmt.Fprintf(&listing, "%s  %s\n", digest, name)
		b.files[name] = asset{data: data, contentType: contentType, etag: `"` + digest + `"`}
		b.names = append(b.names, name)
	}
	if _, ok := b.files[entryFile]; !ok {
		return nil, fmt.Errorf("panel: bundle: no %s", entryFile)
	}
	slices.Sort(b.names)
	sum := sha256.Sum256(listing.Bytes())
	b.hash = hex.EncodeToString(sum[:])
	return b, nil
}

// embedded returns the bundle compiled into the binary.
func embedded() (*bundle, error) {
	sub, err := fs.Sub(dist, distDir)
	if err != nil {
		return nil, fmt.Errorf("panel: bundle: %w", err)
	}
	return loadBundle(sub)
}

// Pages lists the paths the application is served at: the shell and each
// file of the bundle. Each answers only an administrator.
func Pages() []string {
	b, err := embedded()
	if err != nil {
		return []string{ShellPath}
	}
	out := []string{ShellPath}
	for _, name := range b.names {
		out = append(out, AppPath+"/"+name)
	}
	return out
}

// shell is the page that loads the application. The token travels in a
// meta element, so the page needs no inline script; html/template escapes
// it for the attribute. The application reads its language from lang; the
// appearance the administrator chose is on the root element before the
// first paint, so a dark choice never flashes light.
var shell = template.Must(template.New("shell").Parse(`<!doctype html>
<html lang="{{.Lang}}"{{with .Appearance}} data-appearance="{{.}}"{{end}}>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="no-referrer">
<meta name="airlock-token" content="{{.Token}}">
<title>ha-airlock</title>
<script type="module" src="{{.Entry}}"></script>
</head>
<body></body>
</html>
`))

// pageHeaders sets what every answer of the application carries.
func pageHeaders(h http.Header) {
	h.Set("Content-Security-Policy", ContentSecurityPolicy)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
}

// registerApp mounts the shell and the bundle's files, each behind the
// administrator check. The files carry no secret; the shell carries the
// token and is never cached.
func (a *API) registerApp(mux *http.ServeMux) {
	mux.Handle("GET "+ShellPath+"{$}", a.guard.Page(func(w http.ResponseWriter, r *http.Request, userID string) {
		pageHeaders(w.Header())
		w.Header().Set("Cache-Control", "no-store")
		var out bytes.Buffer
		err := shell.Execute(&out, struct{ Lang, Appearance, Token, Entry string }{a.language(r, userID), a.chosenAppearance(userID), a.guard.Token(), strings.TrimPrefix(AppPath, "/") + "/" + entryFile})
		if err != nil {
			a.logger.ErrorContext(r.Context(), "app shell", "error", err)
			http.Error(w, "The page could not be drawn.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(out.Bytes())
	}))
	mux.Handle("GET "+AppPath+"/{file}", a.guard.Page(func(w http.ResponseWriter, r *http.Request, _ string) {
		pageHeaders(w.Header())
		f, ok := a.bundle.files[r.PathValue("file")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		h.Set("Content-Type", f.contentType)
		h.Set("ETag", f.etag)
		h.Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(f.data))
	}))
}
