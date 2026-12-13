// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// credentialInFile is a credential in the configuration folder's
// configuration.yaml, under a sensitive key.
const credentialInFile = "mqtt-hunter2-file"

// readFiles lets the local profile read Home Assistant's configuration
// files.
const readFiles = `{"id":"read-files","name":"Read files","enabled":true,"clients":{"profile":"local"},"subject":{"all":true},` +
	`"except":{},"classes":["files"],"effect":"allow"}`

// haConfigFolder is a configuration folder as Home Assistant keeps one:
// configuration.yaml with a credential, and secrets.yaml.
func haConfigFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{
		"configuration.yaml": "mqtt:\n  broker: core-mosquitto\n  password: " + credentialInFile + "\n  username: !secret mqtt_user\n",
		"secrets.yaml":       "mqtt_user: " + credentialInFile + "\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// G9: a file read served as main builds the server is decided by the
// rules, leaves redacted, and is recorded with the hash of the bytes read
// and none of their content. The controls: without the rule the same call
// is refused, and the floor refuses secrets.yaml with the rule.
func TestServedFileReadIsDecidedRedactedAndAudited(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	accessToken := r.authorize(t, "local")
	args := map[string]any{"path": "configuration.yaml"}

	r.setRules(t, readEverything)
	text, isError := r.callToolWith(t, accessToken, "config_file_read", args)
	if decision, _, _ := r.lastRecord(t, "config_file_read"); !isError || decision != "deny" || strings.Contains(text, "broker") {
		t.Fatalf("read without a rule for files: decision %q, %s", decision, text)
	}

	r.setRules(t, readEverything, readFiles)
	text, isError = r.callToolWith(t, accessToken, "config_file_read", args)
	if isError || !strings.Contains(text, "core-mosquitto") || !strings.Contains(text, "password: [redacted]") ||
		!strings.Contains(text, "!secret mqtt_user") || strings.Contains(text, credentialInFile) {
		t.Fatalf("read: error %t: %s", isError, text)
	}
	decision, _, result := r.lastRecord(t, "config_file_read")
	if files := r.lastFiles(t, "config_file_read"); decision != "allow" || len(files) != 1 || files[0].Op != "read" ||
		files[0].Path != "configuration.yaml" || len(files[0].SHA256) != 64 || files[0].Bytes == 0 {
		t.Fatalf("recorded %q: %s, files %+v", decision, result, files)
	}
	if log := r.auditText(t); strings.Contains(log, credentialInFile) || strings.Contains(log, "core-mosquitto") {
		t.Fatal("the audit log holds the file's content")
	}

	text, isError = r.callToolWith(t, accessToken, "config_file_read", map[string]any{"path": "secrets.yaml"})
	if !isError || strings.Contains(text, credentialInFile) || !strings.Contains(text, "never read") {
		t.Fatalf("secrets.yaml: error %t: %s", isError, text)
	}
	text, isError = r.callToolWith(t, accessToken, "config_file_list", nil)
	if isError || !strings.Contains(text, "configuration.yaml") || strings.Contains(text, "secrets.yaml") || !strings.Contains(text, `"hidden":1`) {
		t.Fatalf("list: error %t: %s", isError, text)
	}
}

// G7: a server whose configuration folder is not mounted starts, says so,
// and every file tool refuses; it reads no other folder in its place. The
// control is the same call in a server with the folder, above.
func TestAFileToolWithoutTheMountRefuses(t *testing.T) {
	t.Parallel()
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) {
		env.haConfigDir = filepath.Join(t.TempDir(), "not-mounted")
	})
	accessToken := r.authorize(t, "local")
	r.setRules(t, readFiles)
	for _, call := range []struct {
		tool string
		args map[string]any
	}{{"config_file_read", map[string]any{"path": "configuration.yaml"}}, {"config_file_list", nil}} {
		text, isError := r.callToolWith(t, accessToken, call.tool, call.args)
		if !isError || !strings.Contains(text, "not mounted") {
			t.Errorf("%s: error %t: %s", call.tool, isError, text)
		}
	}
	if !strings.Contains(r.log.String(), "configuration folder is not mounted") {
		t.Fatal("the start-up does not say the folder is not mounted")
	}
}

// filesForEveryClient lets every client of every profile read files: no
// rule keeps a remote client out.
const filesForEveryClient = `{"id":"files-all","name":"Files for all","enabled":true,"clients":{},"subject":{"all":true},` +
	`"except":{},"classes":["files"],"effect":"allow"}`

// A remote client is refused a file read before the rules, as main builds
// the server, though a rule allows it to every client; the control is a
// local client under the same rule, which reads.
func TestServedFileReadIsClosedToARemoteClientWhateverTheRules(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.setRules(t, filesForEveryClient)
	args := map[string]any{"path": "configuration.yaml"}
	text, isError := r.callToolWith(t, r.authorize(t, rules.ProfileRemote), "config_file_read", args)
	if !isError || strings.Contains(text, "core-mosquitto") {
		t.Fatalf("remote: error %t: %s", isError, text)
	}
	if decision, _, result := r.lastRecord(t, "config_file_read"); decision != "remote_profile" || result != "refused: a read of configuration files" {
		t.Fatalf("remote recorded %q, %q", decision, result)
	}
	if text, isError := r.callToolWith(t, r.authorize(t, rules.ProfileLocal), "config_file_read", args); isError || !strings.Contains(text, "core-mosquitto") {
		t.Fatalf("control: the local client does not read: %s", text)
	}
}

// lastFiles returns what the last recorded call of tool listed and read.
func (r *running) lastFiles(t *testing.T, tool string) []audit.FileAccess {
	t.Helper()
	var files []audit.FileAccess
	for line := range strings.Lines(r.auditText(t)) {
		var rec struct{ Entry audit.Entry }
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		if rec.Entry.Event == "tool_call" && rec.Entry.Tool == tool {
			files = rec.Entry.Files
		}
	}
	return files
}
