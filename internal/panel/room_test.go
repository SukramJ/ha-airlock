// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/panel"
)

// The room the audit log takes and the room that is left are looked at, not
// waited for: past either bound there is a notice, said in the log once and
// again only after it had gone.
func TestTheRoomOfTheLogIsNoticedOnce(t *testing.T) {
	t.Parallel()
	const gib = int64(1) << 30
	var out bytes.Buffer
	log := &fakeAudit{segments: []audit.SegmentInfo{{Bytes: gib / 2}, {Bytes: gib / 2}}}
	free, freeErr := uint64(gib), error(nil)
	room := panel.NewRoom(log, func() (uint64, error) { return free, freeErr }, slog.New(slog.NewTextHandler(&out, nil)))
	look := func() string {
		room.Look(context.Background())
		notices := room.Notices()
		keys := make([]string, 0, len(notices))
		for _, n := range notices {
			keys = append(keys, string(n.Key)+" "+n.Params["mib"])
		}
		return strings.Join(keys, ", ")
	}
	if got := look(); got != "" || out.Len() != 0 {
		t.Fatalf("at the bounds: %q, logged %q", got, out.String())
	}
	log.segments[0].Bytes += 10 << 20
	free -= 1 << 20
	if got := look(); got != "notice.audit_size 1034, notice.disk_free 1023" {
		t.Fatalf("past the bounds: %q", got)
	}
	look()
	if n := strings.Count(out.String(), "level=WARN"); n != 2 {
		t.Fatalf("two looks logged %d warnings, want one per notice: %s", n, out.String())
	}
	// What cannot be measured is not called enough, nor short.
	freeErr = errors.ErrUnsupported
	if got := look(); got != "notice.audit_size 1034" {
		t.Fatalf("free space unknown: %q", got)
	}
	freeErr = nil
	look()
	if n := strings.Count(out.String(), "level=WARN"); n != 3 {
		t.Fatalf("a notice that came back is logged %d times: %s", n, out.String())
	}
}
