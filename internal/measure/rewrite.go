// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package measure rewrites a backup of the installed App into one that
// restores an unreleased build on the same slug (ADR 0043). It is pure: it
// reads the backup and the image it is given and writes the rewritten
// backup, nothing else. The driver that talks to the test instance is
// tools/measure; the server never links this package.
//
// The Supervisor restores an App from a backup by writing the backup's
// user and system configuration as the App's, then loading the backup's
// image.tar when image:version is not present, and starting the App on
// the backup's /data (supervisor/apps/app.py:2011-2042, 2045-2095
// @f5fedf8; the image's version is persist[version],
// apps/app.py:648-650, docker/app.py:212-214, docker/interface.py:412-417).
// So a backup whose three versions name the build, and which carries the
// build's image, runs the build on the installed App's data, and the
// untouched backup is the way back.
package measure

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
)

// versionPattern is the only form a measured version takes: 0.0.0 with the
// pre-release m.<the commit's first twelve hex digits>. It is never of the
// form x.y.z that release.yml and TestAReleasedVersionHasItsChangelogSection
// accept as a release, and it sorts below every release.
var versionPattern = regexp.MustCompile(`^0\.0\.0-m\.[0-9a-f]{12}$`)

// backupSlugPattern is the form of a backup's slug the Supervisor writes
// (eight hex digits, supervisor/backups/utils.py:9-12 @f5fedf8).
var backupSlugPattern = regexp.MustCompile(`^[0-9a-f]{8}$`)

// maxInner bounds the App's inner archive held in memory while the outer
// one is read: the installed App's measured part was 216 KiB, its data a
// few MiB at most.
const maxInner = 256 << 20

// ErrRefused marks a backup, a plan or an image the rewrite does not take.
var ErrRefused = errors.New("measure: refused")

// Plan says what the rewritten backup restores.
type Plan struct {
	// AppSlug is the installed App's slug, e.g. 816cd011_ha_airlock.
	AppSlug string
	// Version is the measured build's version, 0.0.0-m.<sha12>.
	Version string
	// BackupSlug is the new backup's slug, eight hex digits, distinct from
	// the source's so that both can be held on the instance.
	BackupSlug string
	// Image is the measured image as `docker save` writes it, one tag,
	// ImageSize bytes. Nil only for the negative control, a backup that
	// names the build and carries no image.
	Image     io.Reader
	ImageSize int64
	// Fresh drops everything under data/ and config/: the build starts on
	// an empty data directory.
	Fresh bool
	// System are keys of the App's configuration set in the backup's
	// system part, which the restore stores as the App's (ADR 0047: the
	// backup keys of a release not yet tagged, measured before it). Nil
	// keeps the installed release's.
	System map[string]any
	// Data changes the files of the App's data directory, given by their
	// path below it: what it returns is restored in their place. Nil
	// restores them as they are. A file it adds takes the header of the
	// audit log's, which every such directory holds.
	Data func(files map[string][]byte) (map[string][]byte, error)
}

// dataPrefix is where the inner archive holds the data directory.
const dataPrefix = "data/"

// logMember is the audit log in the data directory.
const logMember = "audit.jsonl"

// Found is what the rewrite read from the source, for the driver to
// report: the versions it replaced and the members it dropped.
type Found struct {
	InstalledVersion string
	Dropped          []string
}

// Rewrite reads the backup src (an uncompressed outer tar, size bytes) and
// writes to dst a partial backup of the App alone that restores p. It
// refuses what it was not built to read rather than guess at it.
func Rewrite(dst io.Writer, src io.ReaderAt, size int64, p Plan) (Found, error) {
	var found Found
	if !versionPattern.MatchString(p.Version) {
		return found, fmt.Errorf("%w: version %q is not of the form 0.0.0-m.<twelve hex digits>", ErrRefused, p.Version)
	}
	if !backupSlugPattern.MatchString(p.BackupSlug) {
		return found, fmt.Errorf("%w: backup slug %q is not eight hex digits", ErrRefused, p.BackupSlug)
	}
	if p.AppSlug == "" || strings.ContainsAny(p.AppSlug, "/.") {
		return found, fmt.Errorf("%w: app slug %q", ErrRefused, p.AppSlug)
	}
	innerName := p.AppSlug + ".tar.gz"

	var meta, inner []byte
	tr := tar.NewReader(io.NewSectionReader(src, 0, size))
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return found, fmt.Errorf("read the backup: %w", err)
		}
		switch path.Clean(h.Name) {
		case "backup.json":
			if meta, err = readAll(tr, 1<<20); err != nil {
				return found, fmt.Errorf("read backup.json: %w", err)
			}
		case innerName:
			if inner, err = readAll(tr, maxInner); err != nil {
				return found, fmt.Errorf("read %s: %w", innerName, err)
			}
		default:
			found.Dropped = append(found.Dropped, h.Name)
		}
	}
	if meta == nil {
		return found, fmt.Errorf("%w: the backup holds no backup.json", ErrRefused)
	}
	if inner == nil {
		return found, fmt.Errorf("%w: the backup holds no %s", ErrRefused, innerName)
	}

	newMeta, installed, err := rewriteMeta(meta, p)
	if err != nil {
		return found, err
	}
	newInner, err := rewriteInner(inner, p, installed, &found)
	if err != nil {
		return found, err
	}
	found.InstalledVersion = installed

	tw := tar.NewWriter(dst)
	for _, m := range []struct {
		name string
		body []byte
	}{{"./backup.json", newMeta}, {innerName, newInner}} {
		if err := tw.WriteHeader(&tar.Header{Name: m.name, Mode: 0o644, Size: int64(len(m.body)), Typeflag: tar.TypeReg}); err != nil {
			return found, fmt.Errorf("write %s: %w", m.name, err)
		}
		if _, err := tw.Write(m.body); err != nil {
			return found, fmt.Errorf("write %s: %w", m.name, err)
		}
	}
	if err := tw.Close(); err != nil {
		return found, fmt.Errorf("close the backup: %w", err)
	}
	return found, nil
}

// rewriteMeta rewrites backup.json: a new slug and name, a partial backup
// of the App alone at the measured version. It returns the version the
// source listed for the App.
func rewriteMeta(raw []byte, p Plan) (out []byte, installed string, err error) {
	// any: wire-decoded JSON whose keys beyond the ones rewritten are kept
	// as the Supervisor wrote them.
	var m map[string]any
	if err := decode(raw, &m); err != nil {
		return nil, "", fmt.Errorf("%w: backup.json: %w", ErrRefused, err)
	}
	if v, ok := m["protected"].(bool); !ok || v {
		return nil, "", fmt.Errorf("%w: a protected backup (or one without \"protected\") is not read", ErrRefused)
	}
	if v, ok := m["compressed"].(bool); !ok || !v {
		return nil, "", fmt.Errorf("%w: an uncompressed backup (or one without \"compressed\") is not read", ErrRefused)
	}
	apps, ok := m["addons"].([]any)
	if !ok {
		return nil, "", fmt.Errorf("%w: backup.json lists no Apps", ErrRefused)
	}
	var app map[string]any
	for _, a := range apps {
		if e, ok := a.(map[string]any); ok && e["slug"] == p.AppSlug {
			app = e
		}
	}
	if app == nil {
		return nil, "", fmt.Errorf("%w: backup.json does not list %s", ErrRefused, p.AppSlug)
	}
	installed, ok = app["version"].(string)
	if !ok {
		return nil, "", fmt.Errorf("%w: backup.json lists %s without a version", ErrRefused, p.AppSlug)
	}
	app["version"] = p.Version
	m["addons"] = []any{app}
	m["slug"] = p.BackupSlug
	m["name"] = "measure " + p.Version
	m["type"] = "partial"
	m["homeassistant"] = nil
	m["folders"] = []any{}
	out, err = json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, "", fmt.Errorf("encode backup.json: %w", err)
	}
	return out, installed, nil
}

// rewriteInner rewrites the App's inner archive: addon.json at the measured
// version, the image added, data/ and config/ emptied for a fresh run.
// Every other member is copied with its header and its bytes.
func rewriteInner(gz []byte, p Plan, installed string, found *Found) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return nil, fmt.Errorf("%w: %s.tar.gz is not gzip: %w", ErrRefused, p.AppSlug, err)
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Name = p.AppSlug + ".tar"
	tr := tar.NewReader(zr)
	tw := tar.NewWriter(zw)
	sawConfig := false
	files, headers := map[string][]byte{}, map[string]*tar.Header{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read %s.tar.gz: %w", p.AppSlug, err)
		}
		name := path.Clean(h.Name)
		switch {
		case name == "addon.json":
			raw, err := readAll(tr, 1<<20)
			if err != nil {
				return nil, fmt.Errorf("read addon.json: %w", err)
			}
			body, err := rewriteAppConfig(raw, p, installed)
			if err != nil {
				return nil, err
			}
			sawConfig = true
			h.Size = int64(len(body))
			if err := writeMember(tw, h, bytes.NewReader(body)); err != nil {
				return nil, err
			}
		case name == "image.tar":
			return nil, fmt.Errorf("%w: the backup carries an image already (a locally built App)", ErrRefused)
		case p.Data != nil && h.Typeflag == tar.TypeReg && strings.HasPrefix(name, dataPrefix):
			body, err := readAll(tr, maxInner)
			if err != nil {
				return nil, fmt.Errorf("read %s: %w", h.Name, err)
			}
			below := strings.TrimPrefix(name, dataPrefix)
			files[below], headers[below] = body, h
		case p.Fresh && (strings.HasPrefix(name, "data/") || strings.HasPrefix(name, "config/")):
			found.Dropped = append(found.Dropped, p.AppSlug+".tar.gz:"+h.Name)
		default:
			if err := writeMember(tw, h, tr); err != nil {
				return nil, err
			}
		}
	}
	if !sawConfig {
		return nil, fmt.Errorf("%w: %s.tar.gz holds no addon.json", ErrRefused, p.AppSlug)
	}
	if p.Data != nil {
		if err := writeData(tw, p.Data, files, headers); err != nil {
			return nil, err
		}
	}
	if p.Image != nil {
		h := &tar.Header{Name: "./image.tar", Mode: 0o644, Size: p.ImageSize, Typeflag: tar.TypeReg}
		if err := writeMember(tw, h, p.Image); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, fmt.Errorf("close the inner archive: %w", err)
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("close the inner gzip: %w", err)
	}
	return buf.Bytes(), nil
}

// writeData writes the data directory's files as change returns them.
func writeData(tw *tar.Writer, change func(map[string][]byte) (map[string][]byte, error), files map[string][]byte, headers map[string]*tar.Header) error {
	like, ok := headers[logMember]
	if !ok {
		return fmt.Errorf("%w: the data directory holds no %s", ErrRefused, logMember)
	}
	changed, err := change(files)
	if err != nil {
		return fmt.Errorf("change the data directory: %w", err)
	}
	for _, name := range slices.Sorted(maps.Keys(changed)) {
		h := *like
		if own, ok := headers[name]; ok {
			h = *own
		}
		// The size may be stated a second time in the extended records.
		h.Name, h.Size, h.PAXRecords = dataPrefix+name, int64(len(changed[name])), nil
		if err := writeMember(tw, &h, bytes.NewReader(changed[name])); err != nil {
			return err
		}
	}
	return nil
}

// rewriteAppConfig sets the measured version at the three places the
// restore reads it (apps/app.py:1905-1910 writes persist as "user", the
// store's data as "system", and the version), turns the automatic update
// off (the store offers the release as an update of the measured
// version) and asks the restore to start the App.
func rewriteAppConfig(raw []byte, p Plan, installed string) ([]byte, error) {
	// any: wire-decoded JSON; the keys not rewritten, among them the
	// App's tokens, are copied and never printed.
	var m map[string]any
	if err := decode(raw, &m); err != nil {
		return nil, fmt.Errorf("%w: addon.json: %w", ErrRefused, err)
	}
	user, okU := m["user"].(map[string]any)
	system, okS := m["system"].(map[string]any)
	if !okU || !okS {
		return nil, fmt.Errorf("%w: addon.json has no user or no system part", ErrRefused)
	}
	for _, v := range []struct {
		where string
		got   any
	}{{"version", m["version"]}, {"user.version", user["version"]}, {"system.version", system["version"]}} {
		if v.got != installed {
			return nil, fmt.Errorf("%w: addon.json's %s is %v, backup.json lists %s", ErrRefused, v.where, v.got, installed)
		}
	}
	if img, ok := system["image"].(string); !ok || img == "" {
		return nil, fmt.Errorf("%w: addon.json names no image (a locally built App)", ErrRefused)
	}
	if _, ok := user["auto_update"]; !ok {
		return nil, fmt.Errorf("%w: addon.json has no user.auto_update", ErrRefused)
	}
	m["version"] = p.Version
	user["version"] = p.Version
	system["version"] = p.Version
	user["auto_update"] = false
	for k, v := range p.System {
		system[k] = v
	}
	m["state"] = "started"
	out, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("encode addon.json: %w", err)
	}
	return out, nil
}

func writeMember(tw *tar.Writer, h *tar.Header, body io.Reader) error {
	if err := tw.WriteHeader(h); err != nil {
		return fmt.Errorf("write %s: %w", h.Name, err)
	}
	if h.Typeflag == tar.TypeReg {
		n, err := io.Copy(tw, body)
		if err != nil {
			return fmt.Errorf("write %s: %w", h.Name, err)
		}
		if n != h.Size {
			return fmt.Errorf("%w: %s is %d bytes, %d were given", ErrRefused, h.Name, h.Size, n)
		}
	}
	return nil
}

func readAll(r io.Reader, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("%w: a member over %d bytes", ErrRefused, limit)
	}
	return b, nil
}

// decode keeps numbers as written, so that a value the rewrite does not
// touch is encoded again as it was.
func decode(raw []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := d.Decode(v); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	return nil
}
