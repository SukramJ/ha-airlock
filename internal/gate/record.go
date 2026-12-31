// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"unicode/utf8"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/redact"
)

// The bounds of a call's own record (ADR 0052). They hold for the encoded
// form, in which one character can take six bytes: it is what fills the disk.
const (
	// maxResult bounds the result of an outcome. A result can carry Home
	// Assistant's error text, and one message of Home Assistant may be far
	// larger than a line of the log: an outcome that could not be appended
	// would leave its intent open.
	maxResult = 64 << 10
	// maxUnannounced bounds the result of a call that announced no write: a
	// refusal, whose text can quote what the client sent, or a read.
	maxUnannounced = 4 << 10
	// maxArguments bounds the arguments. A write's stand whole on its
	// intent, and an administrator approved them; what is left are reads,
	// which need less, and refusals, with which a client could otherwise
	// fill the disk within its allowance.
	maxArguments = 16 << 10
	// maxToolName bounds the name of a tool that does not exist, maxClient
	// the client's own id.
	maxToolName, maxClient = 128, 512
)

// recordedTool is the name of the tool a client called as the records hold
// it: any text where there is no such tool.
func (g *Gate) recordedTool(name string) string {
	if _, ok := g.tools[name]; ok {
		return name
	}
	clean, _ := redact.String(name)
	return identified(clean, maxToolName)
}

// fit cuts what a call's own record holds to its bounds, directly before it
// is appended.
func fit(entry *audit.Entry) {
	limit := maxUnannounced
	if entry.Intent != 0 {
		limit = maxResult
	}
	entry.Result = cutTo(entry.Result, limit)
	entry.Arguments = shortened(entry.Arguments)
}

// bounded cuts a result to maxResult bytes.
func bounded(result string) string { return cutTo(result, maxResult) }

// cutTo cuts a text to limit bytes of its encoded form, at a character, and
// says so.
func cutTo(text string, limit int) string {
	const marker = " … (cut)"
	if encodedSize(text) <= limit {
		return text
	}
	return beginning(text, limit-len(marker)) + marker
}

// identified is a name of no more than limit bytes, or the beginning of a
// longer one with its size and hash, by which two of them can be told apart.
func identified(name string, limit int) string {
	if encodedSize(name) <= limit {
		return name
	}
	sum := sha256.Sum256([]byte(name))
	return fmt.Sprintf("%s… (%d bytes, sha256 %s)", beginning(name, limit), len(name), hex.EncodeToString(sum[:]))
}

// beginning is the longest beginning of a text whose encoded form takes no
// more than limit bytes.
func beginning(text string, limit int) string {
	most := min(len(text), limit)
	cut := sort.Search(most, func(n int) bool { return encodedSize(text[:n+1]) > limit })
	for cut > 0 && cut < len(text) && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut]
}

// encodedSize is how many bytes a text takes in a line of the log, without
// its quotation marks.
func encodedSize(text string) int {
	encoded, err := json.Marshal(text)
	if err != nil {
		return len(text)
	}
	return len(encoded) - 2
}

// omitted stands for arguments past maxArguments: their size and their
// SHA-256, after what is secret in them was taken out.
type omitted struct {
	Bytes  int    `json:"omitted_bytes"`
	SHA256 string `json:"sha256"`
}

// shortened replaces arguments past maxArguments by omitted.
func shortened(args json.RawMessage) json.RawMessage {
	if encoded, err := json.Marshal(args); err == nil && len(encoded) <= maxArguments {
		return args
	}
	sum := sha256.Sum256(args)
	short, err := json.Marshal(omitted{Bytes: len(args), SHA256: hex.EncodeToString(sum[:])})
	if err != nil {
		return nil
	}
	return short
}
