// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Command measure puts an unreleased build of ha-airlock on the test
// instance's installed App and takes it off again (ADR 0043). It restores a rewritten backup of the App
// (internal/measure): the same slug, the installed data or none, and the
// untouched backup as the way back (notes/measuring-unreleased.md). It pushes nothing to a registry and
// writes nothing to addon/; it talks to the test instance only, whose
// address is a constant and whose admin token is .ha-test.cred.
//
//	go run ./tools/measure build          # image of the clean tree at HEAD
//	go run ./tools/measure backup         # B0: the App and Home Assistant
//	go run ./tools/measure put [-fresh]   # the build on the installed App
//	go run ./tools/measure put -grow 200  # the same, its audit log made longer by 200 MiB
//	go run ./tools/measure put -of 0.0.0-m.<sha12> # another build, whose image is there
//	go run ./tools/measure control        # the negative control: no image
//	go run ./tools/measure back [-core]   # B0 restored
//	go run ./tools/measure status         # the versions, read back
//	go run ./tools/measure clean          # the instance's backups removed
//
// Run from the repository's root. Files are kept under .measure/unreleased
// (ignored by git); a downloaded backup holds credentials and is removed
// as soon as it has been rewritten.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/measure"
)

// The test instance (CLAUDE.md, "The test instance is free to use") and the
// App's slug there: the repository's hash and the App's name
// (supervisor/store/utils.py:12-15 @6ebc26e, ADR 0039). There is no flag
// for another instance: a restore replaces an App's data, and on the
// owner's instance that is a write the owner names.
const (
	instance  = "http://172.18.4.36:8123"
	appSlug   = "816cd011_ha_airlock"
	credFile  = ".ha-test.cred" //nolint:gosec // a file name, not a credential
	workDir   = ".measure/unreleased"
	stateFile = workDir + "/state.json"
	imageRepo = "ghcr.io/sukramj/ha-airlock-amd64"

	// controlVersion names an image that exists nowhere: the control's
	// restore can only start the App by pulling it, which fails.
	controlVersion = "0.0.0-m.000000000000"
)

// state is what one step leaves for the next.
type state struct {
	B0        string   `json:"b0"`
	Installed string   `json:"installed"`
	RulesHash string   `json:"rules_hash"`
	Uploaded  []string `json:"uploaded"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: measure build|backup|put [-fresh]|control|back [-core]|status|clean")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	err := run(ctx, os.Args[1], os.Args[2:])
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "measure:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cmd string, args []string) error {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fresh := fs.Bool("fresh", false, "put: start the build on an empty data directory")
	core := fs.Bool("core", false, "back: restore Home Assistant's part of B0 too (after a fresh run)")
	hot := fs.Bool("hot-backup", false, "put: set ADR 0047's backup keys in the App's system configuration, before the release that ships them")
	grow := fs.Int64("grow", 0, "put: make the backup's audit log longer by this many MiB, in the one file it is")
	of := fs.String("of", "", "put: the measured version to put, whose image build left, instead of HEAD's")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("flags: %w", err)
	}
	if err := os.MkdirAll(workDir, 0o700); err != nil {
		return fmt.Errorf("work directory: %w", err)
	}
	switch cmd {
	case "build":
		return build(ctx)
	case "backup":
		return takeBackup(ctx)
	case "put":
		o := putOptions{version: *of, fresh: *fresh, image: true, hot: *hot, grow: *grow << 20}
		if o.version == "" {
			var err error
			if o.version, err = headVersion(ctx); err != nil {
				return err
			}
		}
		return put(ctx, o)
	case "control":
		return put(ctx, putOptions{version: controlVersion})
	case "back":
		return back(ctx, *core)
	case "status":
		return status(ctx)
	case "clean":
		return clean(ctx)
	}
	return fmt.Errorf("unknown step %q", cmd)
}

// headVersion is the measured version of the clean tree at HEAD; a dirty
// tree is refused, so the version names what the image was built from.
func headVersion(ctx context.Context) (string, error) {
	porcelain, err := output(ctx, "git", "status", "--porcelain")
	if err != nil {
		return "", err
	}
	if porcelain != "" {
		return "", errors.New("the work tree is not clean: commit or stash first, the version names a commit")
	}
	sha, err := output(ctx, "git", "rev-parse", "--short=12", "HEAD")
	if err != nil {
		return "", err
	}
	return "0.0.0-m." + sha, nil
}

func imagePath(v string) string { return filepath.Join(workDir, "image-"+v+".tar") }

// build builds the image as release.yml does for amd64 (its build
// arguments and labels, .github/workflows/release.yml:108-115) into the
// local Docker and saves it; nothing is pushed.
func build(ctx context.Context) error {
	v, err := headVersion(ctx)
	if err != nil {
		return err
	}
	sha, err := output(ctx, "git", "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	tag := imageRepo + ":" + v
	if err := runCmd(ctx, "docker", "build", "--platform", "linux/amd64", "--provenance=false",
		"--build-arg", "BUILD_VERSION="+v, "--build-arg", "BUILD_ARCH=amd64",
		"--label", "io.hass.version="+v, "--label", "io.hass.arch=amd64",
		"--label", "io.hass.type=app", "--label", "io.hass.name=ha-airlock",
		"--label", "io.hass.url=https://github.com/SukramJ/ha-airlock",
		"--label", "org.opencontainers.image.source=https://github.com/SukramJ/ha-airlock",
		"--label", "org.opencontainers.image.version="+v,
		"--label", "org.opencontainers.image.revision="+sha,
		"--tag", tag, "."); err != nil {
		return err
	}
	if err := runCmd(ctx, "docker", "save", "--output", imagePath(v), tag); err != nil {
		return err
	}
	fmt.Println("built", tag, "->", imagePath(v))
	return nil
}

// takeBackup takes B0, a partial backup of the App and Home Assistant,
// unprotected, and records what the installed App reads.
func takeBackup(ctx context.Context) error {
	if st, err := loadState(); err == nil {
		return fmt.Errorf("B0 %s is recorded already: run back and clean first, or B0 would be lost", st.B0)
	}
	if info, err := appInfo(ctx); err != nil {
		return err
	} else if strings.HasPrefix(info.Version, "0.0.0-") {
		return fmt.Errorf("the installed App runs %s, a measured build: B0 must be a release", info.Version)
	}
	var created struct {
		Slug string `json:"slug"`
	}
	if err := supervisor(ctx, http.MethodPost, "/backups/new/partial", map[string]any{
		"name": "measure B0 " + time.Now().UTC().Format(time.RFC3339), "addons": []string{appSlug}, "homeassistant": true,
	}, &created); err != nil {
		return err
	}
	if created.Slug == "" {
		return errors.New("the Supervisor named no backup")
	}
	info, err := appInfo(ctx)
	if err != nil {
		return err
	}
	st := state{B0: created.Slug, Installed: info.Version}
	if page, err := pageStatus(ctx); err == nil {
		st.RulesHash = page.RulesHash
	} else {
		fmt.Println("page not read:", err)
	}
	if err := saveState(st); err != nil {
		return err
	}
	fmt.Printf("B0 %s: installed %s, rule set %s\n", st.B0, st.Installed, st.RulesHash)
	return nil
}

// put downloads B0, rewrites it to restore version v (with the image, or
// without it for the control), uploads it and restores the App from it.
// hotBackup are ADR 0047's backup keys as the release commit sets them in
// addon/config.yaml.
var hotBackup = map[string]any{
	"backup":         "hot",
	"backup_pre":     "/app/ha-airlock backup snapshot",
	"backup_post":    "/app/ha-airlock backup snapshot --remove",
	"backup_exclude": []any{"not-in-a-backup"},
}

// putOptions are what put restores: the measured version, with its image or
// without, on an empty data directory or the installed one, its audit log
// grown by so many bytes.
type putOptions struct {
	version           string
	fresh, image, hot bool
	grow              int64
}

func put(ctx context.Context, o putOptions) error {
	v, fresh, withImage := o.version, o.fresh, o.image
	st, err := loadState()
	if err != nil {
		return err
	}
	if withImage {
		if err := sameAppFolder(ctx, st.Installed); err != nil {
			return err
		}
	}
	b0 := filepath.Join(workDir, "b0.tar")
	out := filepath.Join(workDir, "put.tar")
	defer func() { _ = os.Remove(b0); _ = os.Remove(out) }()
	if err := download(ctx, st.B0, b0); err != nil {
		return err
	}
	slugBytes := make([]byte, 4)
	if _, err := rand.Read(slugBytes); err != nil {
		return fmt.Errorf("backup slug: %w", err)
	}
	p := measure.Plan{AppSlug: appSlug, Version: v, BackupSlug: hex.EncodeToString(slugBytes), Fresh: fresh}
	if o.hot {
		p.System = hotBackup
	}
	if o.grow > 0 {
		p.Data = func(files map[string][]byte) (map[string][]byte, error) { return growLog(ctx, files, o.grow) }
	}
	if withImage {
		img, err := os.Open(imagePath(v))
		if err != nil {
			return fmt.Errorf("the image of %s (run build first): %w", v, err)
		}
		defer func() { _ = img.Close() }()
		fi, err := img.Stat()
		if err != nil {
			return fmt.Errorf("stat the image: %w", err)
		}
		p.Image, p.ImageSize = img, fi.Size()
	}
	if err := rewriteFile(b0, out, p); err != nil {
		return err
	}
	uploaded, err := upload(ctx, out)
	if err != nil {
		return err
	}
	st.Uploaded = append(st.Uploaded, uploaded)
	if err := saveState(st); err != nil {
		return err
	}
	fmt.Println("uploaded", uploaded, "for", v, map[bool]string{true: "(fresh)", false: ""}[fresh])
	restoreErr := supervisor(ctx, http.MethodPost, "/backups/"+uploaded+"/restore/partial",
		map[string]any{"addons": []string{appSlug}}, nil)
	if !withImage {
		// The control: the restore must fail and the App must not run.
		info, err := settled(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("supervisor: version %s, state %s (restore: %v)\n", info.Version, info.State, restoreErr)
		if restoreErr == nil || info.State == "started" {
			return errors.New("the control started: the measurement cannot tell a carried image from another")
		}
		fmt.Println("control holds: no image, no start")
		return nil
	}
	if restoreErr != nil {
		return fmt.Errorf("restore: %w", restoreErr)
	}
	if fresh {
		return expectFresh(ctx, v)
	}
	return expect(ctx, v)
}

// expectFresh reads a fresh run. Beside the installed user it stops by
// ADR 0041: that is a result, read from the App's log, not a failure of
// the tool.
func expectFresh(ctx context.Context, v string) error {
	info, page, err := read(ctx)
	if err != nil {
		return err
	}
	if info.Version != v {
		return fmt.Errorf("want %s, the Supervisor holds %s", v, info.Version)
	}
	if page.Version == "" {
		fmt.Println("the binary does not answer: read the App's log (beside the installed user, ADR 0041 stops it)")
		return nil
	}
	if page.Version != v {
		return fmt.Errorf("want %s, the binary reports %s", v, page.Version)
	}
	return nil
}

// sameAppFolder refuses a build whose addon/config.yaml or apparmor.txt
// differs from the installed release's: the restore keeps the installed
// system configuration and profile (the backup's), so the measurement
// would not be of what the build declares.
func sameAppFolder(ctx context.Context, installed string) error {
	cmd := exec.CommandContext(ctx, "git", "diff", "--quiet", "v"+installed, "HEAD", "--", "addon/config.yaml", "addon/apparmor.txt") //nolint:gosec // git with fixed arguments and a version read from the instance
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("addon/config.yaml or addon/apparmor.txt differs from v%s (or the tag is missing): not performable by a rewritten backup, which keeps the installed ones", installed)
	}
	return nil
}

func rewriteFile(src, dst string, p measure.Plan) error {
	in, err := os.Open(src) //nolint:gosec // a file of the work directory
	if err != nil {
		return fmt.Errorf("open B0: %w", err)
	}
	defer func() { _ = in.Close() }()
	fi, err := in.Stat()
	if err != nil {
		return fmt.Errorf("stat B0: %w", err)
	}
	outF, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600) //nolint:gosec // a file of the work directory
	if err != nil {
		return fmt.Errorf("create the rewritten backup: %w", err)
	}
	found, err := measure.Rewrite(outF, in, fi.Size(), p)
	if cerr := outF.Close(); err == nil && cerr != nil {
		err = fmt.Errorf("close the rewritten backup: %w", cerr)
	}
	if err != nil {
		return fmt.Errorf("rewrite: %w", err)
	}
	fmt.Printf("rewritten: %s -> %s, %d member(s) dropped\n", found.InstalledVersion, p.Version, len(found.Dropped))
	return nil
}

// back restores B0 and dismisses a missing_image issue the control left.
func back(ctx context.Context, withCore bool) error {
	st, err := loadState()
	if err != nil {
		return err
	}
	body := map[string]any{"addons": []string{appSlug}}
	if withCore {
		body["homeassistant"] = true
	}
	restoreErr := supervisor(ctx, http.MethodPost, "/backups/"+st.B0+"/restore/partial", body, nil)
	if !withCore && restoreErr != nil {
		return fmt.Errorf("restore: %w", restoreErr)
	}
	if withCore {
		// Core restarts with its part of B0, which closes the call above,
		// while the Supervisor restores and starts the App, which then
		// finds no Core and stops (measured 2026-12-21; the order is
		// supervisor/backups/manager.py:751-779 @f5fedf8). Wait for Core,
		// then for the restore job, then start the App once more.
		fmt.Println("restore (Core restarts):", restoreErr)
		if err := waitForCore(ctx); err != nil {
			return err
		}
		if err := waitForRestore(ctx); err != nil {
			return err
		}
		info, err := settled(ctx)
		if err != nil {
			return err
		}
		if info.State != "started" {
			if err := supervisor(ctx, http.MethodPost, "/addons/"+appSlug+"/start", nil, nil); err != nil {
				return err
			}
			fmt.Println("started the App again after Core's restart")
		}
	}
	var res struct {
		Issues []struct {
			Type, Reference, UUID string
		} `json:"issues"`
	}
	if err := supervisor(ctx, http.MethodGet, "/resolution/info", nil, &res); err != nil {
		return err
	}
	for _, i := range res.Issues {
		if i.Type == "missing_image" && i.Reference == appSlug {
			if err := supervisor(ctx, http.MethodDelete, "/resolution/issue/"+i.UUID, nil, nil); err != nil {
				return err
			}
			fmt.Println("dismissed missing_image", i.UUID)
		}
	}
	return expect(ctx, st.Installed)
}

// settled waits for the App to leave its start-up and returns what the
// Supervisor holds.
func settled(ctx context.Context) (appState, error) {
	var info appState
	for range 60 {
		var err error
		if info, err = appInfo(ctx); err != nil {
			return info, err
		}
		if info.State != "startup" {
			break
		}
		time.Sleep(2 * time.Second)
	}
	return info, nil
}

// read prints the version the Supervisor holds and the one the running
// binary reports; the binary's is empty when the App does not run.
func read(ctx context.Context) (appState, pageState, error) {
	var page pageState
	info, err := settled(ctx)
	if err != nil {
		return info, page, err
	}
	fmt.Printf("supervisor: version %s, state %s, latest %s\n", info.Version, info.State, info.VersionLatest)
	if info.State != "started" {
		return info, page, nil
	}
	for range 15 {
		if page, err = pageStatus(ctx); err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		fmt.Println("binary: not read:", err)
		return info, page, nil
	}
	fmt.Printf("binary: version %s, rule set %s\n", page.Version, page.RulesHash)
	return info, page, nil
}

func status(ctx context.Context) error {
	_, _, err := read(ctx)
	return err
}

// expect fails unless the App runs and both the Supervisor and the binary
// read want.
func expect(ctx context.Context, want string) error {
	info, page, err := read(ctx)
	if err != nil {
		return err
	}
	if info.State != "started" || info.Version != want || page.Version != want {
		return fmt.Errorf("want %s running, read supervisor %s (%s) and binary %q", want, info.Version, info.State, page.Version)
	}
	return nil
}

// waitForRestore waits up to ten minutes until the Supervisor runs no
// backup job.
func waitForRestore(ctx context.Context) error {
	deadline := time.Now().Add(10 * time.Minute)
	for {
		var jobs struct {
			Jobs []struct {
				Name string `json:"name"`
				Done bool   `json:"done"`
			} `json:"jobs"`
		}
		err := supervisor(ctx, http.MethodGet, "/jobs/info", nil, &jobs)
		running := err != nil
		for _, j := range jobs.Jobs {
			if strings.HasPrefix(j.Name, "backup_manager") && !j.Done {
				running = true
			}
		}
		if !running {
			return nil
		}
		if time.Now().After(deadline) {
			if err != nil {
				return fmt.Errorf("the restore did not finish: %w", err)
			}
			return errors.New("the restore did not finish")
		}
		time.Sleep(5 * time.Second)
	}
}

// clean removes the backups this tool uploaded and B0 from the instance.
func clean(ctx context.Context) error {
	st, err := loadState()
	if err != nil {
		return err
	}
	for _, s := range append(st.Uploaded, st.B0) {
		if err := supervisor(ctx, http.MethodDelete, "/backups/"+s, nil, nil); err != nil {
			fmt.Println("delete", s, ":", err)
			continue
		}
		fmt.Println("deleted", s)
	}
	return os.Remove(stateFile)
}

// waitForCore waits up to five minutes for Core to answer the WebSocket.
func waitForCore(ctx context.Context) error {
	deadline := time.Now().Add(5 * time.Minute)
	for {
		c, err := hacore.Dial(ctx, "ws"+strings.TrimPrefix(instance, "http")+"/api/websocket", token())
		if err == nil {
			_ = c.Close()
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("core did not come back: %w", err)
		}
		time.Sleep(5 * time.Second)
	}
}

type appState struct {
	Version       string `json:"version"`
	VersionLatest string `json:"version_latest"`
	State         string `json:"state"`
	IngressURL    string `json:"ingress_url"`
}

func appInfo(ctx context.Context) (appState, error) {
	var info appState
	err := supervisor(ctx, http.MethodGet, "/addons/"+appSlug+"/info", nil, &info)
	return info, err
}

var ingressPath = regexp.MustCompile(`^/api/hassio_ingress/[A-Za-z0-9_-]+/$`)

type pageState struct {
	Version   string `json:"version"`
	RulesHash string `json:"rules_hash"`
}

// pageStatus reads the running binary's /api/v1/status through Ingress, as
// the sidebar page does: an Ingress session, then the page's token from
// its shell (internal/panel).
func pageStatus(ctx context.Context) (pageState, error) {
	var ps pageState
	info, err := appInfo(ctx)
	if err != nil {
		return ps, err
	}
	var sess struct {
		Session string `json:"session"`
	}
	if err := supervisor(ctx, http.MethodPost, "/ingress/session", nil, &sess); err != nil {
		return ps, err
	}
	// The Ingress path comes from the Supervisor; only its own form is
	// sent, to the test instance (supervisor/apps/app.py:856-861 @f5fedf8).
	if !ingressPath.MatchString(info.IngressURL) {
		return ps, fmt.Errorf("the Supervisor names the Ingress path %q, not of the form /api/hassio_ingress/<token>/", info.IngressURL)
	}
	base := instance + strings.TrimSuffix(info.IngressURL, "/")
	get := func(path, token string) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, http.NoBody)
		if err != nil {
			return nil, fmt.Errorf("request: %w", err)
		}
		req.AddCookie(&http.Cookie{Name: "ingress_session", Value: sess.Session}) //nolint:gosec // a client sends the cookie; its attributes are the server's
		if token != "" {
			req.Header.Set("X-Airlock-Token", token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("get %s: %w", path, err)
		}
		defer func() { _ = resp.Body.Close() }()
		b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("get %s: %s", path, resp.Status)
		}
		return b, nil
	}
	shell, err := get("/", "")
	if err != nil {
		return ps, err
	}
	m := regexp.MustCompile(`name="airlock-token" content="([^"]+)"`).FindSubmatch(shell)
	if m == nil {
		return ps, errors.New("the page's shell carries no token")
	}
	b, err := get("/api/v1/status", string(m[1]))
	if err != nil {
		return ps, err
	}
	if err := json.Unmarshal(b, &ps); err != nil {
		return ps, fmt.Errorf("decode the status: %w", err)
	}
	return ps, nil
}

// supervisor calls the Supervisor's API through Core's WebSocket command
// supervisor/api with the admin token (its endpoint, method, data and
// timeout: homeassistant/components/hassio/websocket_api.py:112-120
// @357c709e39a).
func supervisor(ctx context.Context, method, endpoint string, data, out any) error {
	c, err := hacore.Dial(ctx, "ws"+strings.TrimPrefix(instance, "http")+"/api/websocket", token())
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer func() { _ = c.Close() }()
	params := map[string]any{"endpoint": endpoint, "method": strings.ToLower(method), "timeout": 900}
	if data != nil {
		params["data"] = data
	}
	var raw json.RawMessage
	if err := c.Call(ctx, "supervisor/api", params, &raw); err != nil {
		return fmt.Errorf("%s %s: %w", method, endpoint, err)
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("decode %s: %w", endpoint, err)
		}
	}
	return nil
}

// download and upload go through Core's Supervisor proxy, which passes
// backups/<slug>/download and backups/new/upload
// to an administrator (homeassistant/components/hassio/http.py:52-55
// @357c709e39a).
func download(ctx context.Context, slug, dst string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, instance+"/api/hassio/backups/"+slug+"/download", http.NoBody)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("download B0: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download B0: %s", resp.Status)
	}
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600) //nolint:gosec // a file of the work directory
	if err != nil {
		return fmt.Errorf("create %s: %w", dst, err)
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		_ = f.Close()
		return fmt.Errorf("download B0: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close %s: %w", dst, err)
	}
	return nil
}

func upload(ctx context.Context, src string) (string, error) {
	f, err := os.Open(src) //nolint:gosec // a file of the work directory
	if err != nil {
		return "", fmt.Errorf("open %s: %w", src, err)
	}
	defer func() { _ = f.Close() }()
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	go func() {
		part, err := mw.CreateFormFile("file", filepath.Base(src))
		if err == nil {
			_, err = io.Copy(part, f)
		}
		if err == nil {
			err = mw.Close()
		}
		pw.CloseWithError(err)
	}()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, instance+"/api/hassio/backups/new/upload", pr)
	if err != nil {
		return "", fmt.Errorf("request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token())
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("upload: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var res struct {
		Result string `json:"result"`
		Data   struct {
			Slug string `json:"slug"`
		} `json:"data"`
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if err := json.Unmarshal(b, &res); err != nil || res.Result != "ok" || res.Data.Slug == "" {
		return "", fmt.Errorf("upload: %s %s", resp.Status, bytes.TrimSpace(b))
	}
	return res.Data.Slug, nil
}

func token() string {
	b, err := os.ReadFile(credFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "measure: the test instance's token:", err)
		os.Exit(1)
	}
	return strings.TrimSpace(string(b))
}

func loadState() (state, error) {
	var st state
	b, err := os.ReadFile(stateFile)
	if err != nil {
		return st, fmt.Errorf("no B0 recorded (run backup first): %w", err)
	}
	if err := json.Unmarshal(b, &st); err != nil {
		return st, fmt.Errorf("decode %s: %w", stateFile, err)
	}
	return st, nil
}

func saveState(st state) error {
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("encode the state: %w", err)
	}
	if err := os.WriteFile(stateFile, b, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", stateFile, err)
	}
	return nil
}

func output(ctx context.Context, name string, args ...string) (string, error) {
	b, err := exec.CommandContext(ctx, name, args...).Output() //nolint:gosec // the tool's own fixed commands: git and docker
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(b)), nil
}

func runCmd(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // the tool's own fixed commands: git and docker
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", name, args[0], err)
	}
	return nil
}
