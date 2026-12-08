// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

//go:build linux

package hafiles_test

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/hafiles"
)

// A secrets.yaml that is a link makes its target hold the secrets under
// the target's own name: every read is refused, the target's included.
// One that is no regular file is not opened, so it cannot block the
// search. The control is the same tree with a plain secrets.yaml.
func TestASecretsFileThatIsALinkOrNoFileStopsEveryRead(t *testing.T) {
	t.Parallel()
	dir, root := tree(t, map[string]string{"priv/creds.yaml": "mqtt_pw: hunter2\n", "configuration.yaml": "a: 1\n"})
	if _, err := root.Read(t.Context(), "priv/creds.yaml"); err != nil {
		t.Fatalf("the control is not read: %v", err)
	}
	if err := os.Symlink("priv/creds.yaml", filepath.Join(dir, "secrets.yaml")); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"priv/creds.yaml", "configuration.yaml"} {
		_, err := root.Read(t.Context(), p)
		refusedFor(t, err, hafiles.ReasonSecretsKind)
	}
	fifoDir, fifoRoot := tree(t, map[string]string{"configuration.yaml": "a: 1\n"})
	if err := syscall.Mkfifo(filepath.Join(fifoDir, "secrets.yaml"), 0o644); err != nil {
		t.Skipf("no FIFO here: %v", err)
	}
	_, err := fifoRoot.Read(t.Context(), "configuration.yaml")
	refusedFor(t, err, hafiles.ReasonSecretsKind)
}
