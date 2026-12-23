// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func sum(entry string) string {
	h := sha256.Sum256([]byte(entry))
	return hex.EncodeToString(h[:])
}

// hashOf is the hash a line of the file states.
func hashOf(raw string) string {
	var l struct {
		Hash string `json:"hash"`
	}
	_ = json.Unmarshal([]byte(raw), &l)
	return l.Hash
}

var (
	errOneBroken = errors.New("audit log is broken")
	errOneNewer  = errors.New("audit log was written by a newer ha-airlock")
)

// walkFormatOne reads a log as 0.105.0 to 0.113.0 do, which know format 1
// only (internal/audit/audit.go:488-540 and :1010-1040 @f30382c), without
// the pairing, which a line of format 2 ends there: the chain through
// every line, and "newer" for a line above format 1.
func walkFormatOne(lines []string) error {
	prev := strings.Repeat("0", 64)
	newer := false
	for i, raw := range lines {
		var l struct {
			Hash  string          `json:"hash"`
			Entry json.RawMessage `json:"entry"`
		}
		if json.Unmarshal([]byte(raw), &l) != nil || sum(string(l.Entry)) != l.Hash {
			return errOneBroken
		}
		var s struct {
			V    int    `json:"v"`
			Seq  uint64 `json:"seq"`
			Prev string `json:"prev"`
		}
		if json.Unmarshal(l.Entry, &s) != nil || s.Seq != uint64(i+1) || s.Prev != prev || s.V < 0 { //nolint:gosec // an index
			return errOneBroken
		}
		newer = newer || s.V > 1
		prev = l.Hash
	}
	if newer {
		return errOneNewer
	}
	return nil
}

// A server that reads format 1 only finds a closed first segment newer,
// not broken, and does not append to it (ADR 0037); the controls: a log
// never closed is its own, and a changed line of a closed one is broken.
func TestAClosedFirstSegmentIsNewerToFormatOne(t *testing.T) {
	t.Parallel()
	path := rotated(t)
	lines := readLines(t, path)
	if err := walkFormatOne(lines); !errors.Is(err, errOneNewer) {
		t.Errorf("a closed segment: %v, want newer", err)
	}
	if err := walkFormatOne(lines[:len(lines)-1]); err != nil {
		t.Errorf("without its closing line: %v, want none", err)
	}
	lines[0] = strings.Replace(lines[0], `"on"`, `"of"`, 1)
	if err := walkFormatOne(lines); !errors.Is(err, errOneBroken) {
		t.Errorf("with a changed line: %v, want broken", err)
	}
}
