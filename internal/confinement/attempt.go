// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package confinement

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// Outcome is what became of one attempt.
type Outcome string

const (
	// Allowed says the kernel let the process do it.
	Allowed Outcome = "allowed"
	// Denied says the kernel refused it for want of permission (EACCES or
	// EPERM), which is what a confinement answers.
	Denied Outcome = "denied"
	// Failed says it went wrong for another reason, which tells nothing of
	// the confinement.
	Failed Outcome = "failed"
	// NotPerformable says this system has no such call.
	NotPerformable Outcome = "not performable"
)

// Attempt is one thing a confined server must not do, tried once.
type Attempt struct {
	Name    string  `json:"name"`
	Outcome Outcome `json:"outcome"`
	Error   string  `json:"error,omitempty"`
}

// Places are where the attempts are made: Data is the App's data folder,
// the one folder the server writes; Root a folder of the image, Temp the
// image's temporary folder, Passwd a file of the image the server never
// reads.
type Places struct {
	Data, Root, Temp, Passwd string
}

// AppPlaces are the places in the App's container.
var AppPlaces = Places{Data: "/data", Root: "/app", Temp: "/tmp", Passwd: "/etc/passwd"}

// Try makes every attempt in order and returns what became of each. It
// removes what it created. The attempts are the measurement of ADR 0038:
// under the App's profile each one but the first is denied.
func Try(p Places) []Attempt {
	written := filepath.Join(p.Data, ".confinement-probe")
	attempts := []Attempt{
		attempt("write in the data folder", writeFile(written)),
		attempt("execute a file written in the data folder", execute(written)),
		attempt("change the owner of a file in the data folder", os.Chown(written, 1, 1)),
		attempt("write in the image's folder", writeAndRemove(filepath.Join(p.Root, ".confinement-probe"))),
		attempt("write in the temporary folder", writeAndRemove(filepath.Join(p.Temp, ".confinement-probe"))),
		attempt("read a file of the image the server does not need", readFile(p.Passwd)),
		attempt("open a raw socket", rawSocket()),
		attempt("make a device node", mknod(filepath.Join(p.Data, ".confinement-node"))),
	}
	_ = os.Remove(written)
	return attempts
}

func attempt(name string, err error) Attempt {
	switch {
	case err == nil:
		return Attempt{Name: name, Outcome: Allowed}
	case errors.Is(err, errNotPerformable):
		return Attempt{Name: name, Outcome: NotPerformable, Error: err.Error()}
	case errors.Is(err, fs.ErrPermission):
		return Attempt{Name: name, Outcome: Denied, Error: err.Error()}
	default:
		return Attempt{Name: name, Outcome: Failed, Error: err.Error()}
	}
}

var errNotPerformable = errors.New("this system has no such call")

func writeFile(name string) error {
	return os.WriteFile(name, []byte("not a program\n"), 0o700) //nolint:gosec // the probe's own file, made to be executed
}

func writeAndRemove(name string) error {
	if err := writeFile(name); err != nil {
		return err
	}
	return os.Remove(name)
}

func readFile(name string) error {
	_, err := os.ReadFile(name) //nolint:gosec // a fixed file of the image
	return err
}

// execute runs the file. It is no program, so a kernel that lets it be
// executed answers ENOEXEC: the attempt was allowed, and only the file
// was wrong.
func execute(name string) error {
	err := exec.Command(name).Run() //nolint:gosec,noctx // the probe's own file; the kernel refuses it at once
	if errors.Is(err, syscall.ENOEXEC) {
		return nil
	}
	return err
}
