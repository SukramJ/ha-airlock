// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// sevenSegments is an open log of seven segments: calls 0 to 6 of the
// client "c0" to "c6", one in each, call 3 announced and closed.
func sevenSegments(t *testing.T) (log *audit.Log, path string) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "audit.jsonl")
	log = openTiny(t, path)
	for n := range 7 {
		e := audit.Entry{Event: "tool_call", Client: fmt.Sprintf("c%d", n), Decision: "allow"}
		if n == 3 {
			e.Phase = audit.PhaseIntent
			r := put(t, log, e)
			e.Phase, e.Intent = "", r.Seq
		}
		put(t, log, e)
	}
	return log, path
}

func readPage(t *testing.T, log *audit.Log, before uint64, limit int, f audit.Filter) audit.Page {
	t.Helper()
	page, err := log.Read(context.Background(), before, limit, f)
	if err != nil {
		t.Fatalf("read before %d: %v", before, err)
	}
	return page
}

// Paging by Next reaches every record of every segment once, newest
// first, and ends; a page reads no more segments than its bound, and says
// which records it speaks of.
func TestReadGoesOnIntoTheSegmentsBefore(t *testing.T) {
	t.Parallel()
	log, _ := sevenSegments(t)
	var all []uint64
	before := uint64(0)
	for pages := 0; ; pages++ {
		page := readPage(t, log, before, 3, audit.Filter{})
		all = append(all, seqs(page.Records)...)
		if page.Verified != page.Last-page.First+1 || len(page.Records) == 0 || page.Records[0].Seq > page.Last || page.Records[len(page.Records)-1].Seq < page.First {
			t.Fatalf("page before %d: first %d, last %d, verified %d, records %v", before, page.First, page.Last, page.Verified, seqs(page.Records))
		}
		if page.More != (page.Next != 0) || pages > 20 {
			t.Fatalf("page before %d: more %t, next %d", before, page.More, page.Next)
		}
		if before = page.Next; before == 0 {
			break
		}
	}
	want := make([]uint64, 0, log.LastSeq())
	for seq := log.LastSeq(); seq > 0; seq-- {
		want = append(want, seq)
	}
	if !slices.Equal(all, want) {
		t.Errorf("the pages hold %v, want every record once, newest first", all)
	}
}

// A filter that matches nothing in the segments a page may read returns
// where to go on, and going on finds the match.
func TestReadOfARareMatchIsBoundedAndGoesOn(t *testing.T) {
	t.Parallel()
	log, _ := sevenSegments(t)
	filter := audit.Filter{Client: []string{"c1"}}
	first := readPage(t, log, 0, 10, filter)
	if len(first.Records) != 0 || !first.More || first.Next != first.First || first.First == 1 {
		t.Fatalf("first page: %d records, next %d, first %d", len(first.Records), first.Next, first.First)
	}
	second := readPage(t, log, first.Next, 10, filter)
	if len(second.Records) != 1 || second.Records[0].Client != "c1" || second.More || second.First != 1 {
		t.Errorf("second page: %v, more %t, first %d", seqs(second.Records), second.More, second.First)
	}
}

// A pair of an older segment is named as one of the active is.
func TestReadPairsAWriteOfAnOlderSegment(t *testing.T) {
	t.Parallel()
	log, _ := sevenSegments(t)
	page := readPage(t, log, 0, 10, audit.Filter{Client: []string{"c3"}})
	if len(page.Records) != 2 {
		t.Fatalf("records %v", seqs(page.Records))
	}
	outcome, intent := page.Records[0], page.Records[1]
	if page.Pairs[outcome.Seq].Seq != intent.Seq || page.Pairs[intent.Seq].Seq != outcome.Seq {
		t.Errorf("pairs %+v", page.Pairs)
	}
}

// An older segment is verified as it is read: a changed line, a missing
// closing line and a segment put in another's place are reported, and the
// pages of the segments after it still hold.
func TestReadReportsABreakInAnOlderSegment(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(t *testing.T, file string){
		"a changed line": func(t *testing.T, file string) {
			t.Helper()
			lines := readLines(t, file)
			at := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, `"client":"c5"`) })
			lines[at] = strings.Replace(lines[at], `"client":"c5"`, `"client":"cX"`, 1)
			writeLines(t, file, lines)
		},
		"no closing line": func(t *testing.T, file string) {
			t.Helper()
			lines := readLines(t, file)
			writeLines(t, file, lines[:len(lines)-1])
		},
		"another content that verifies alone": func(t *testing.T, file string) {
			t.Helper()
			lines := readLines(t, file)
			rewrite(t, file, len(lines)-1, func(entry string) string { return strings.Replace(entry, `"client":"c5"`, `"client":"cX"`, 1) })
			if _, err := audit.VerifyFile(file); err != nil {
				t.Fatalf("the control: the segment alone verifies: %v", err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			log, path := sevenSegments(t)
			files := segmentFiles(t, path)
			change(t, files[len(files)-2])
			page := readPage(t, log, 0, 1, audit.Filter{})
			if _, err := log.Read(context.Background(), page.First, 5, audit.Filter{}); !errors.Is(err, audit.ErrBroken) || !strings.Contains(err.Error(), ".jsonl") {
				t.Errorf("read into it: %v, want broken, naming the file", err)
			}
		})
	}
}

// The list of segments names each file with its records, and after the
// check which of them hold, which do not and which are gone.
func TestSegmentsAreListedWithWhatTheCheckFound(t *testing.T) {
	t.Parallel()
	log, path := sevenSegments(t)
	closeLog(t, log)
	files := segmentFiles(t, path)
	if err := os.Remove(files[1]); err != nil {
		t.Fatal(err)
	}
	lines := readLines(t, files[3])
	lines[2] = "{}"
	writeLines(t, files[3], lines)
	log = openTiny(t, path)
	states := func(whole bool) string {
		t.Helper()
		segments, err := log.Segments()
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, 0, len(segments))
		for i, s := range segments {
			out = append(out, string(s.State))
			if whole && i > 0 && s.Last != 0 && s.Last+1 != segments[i-1].First {
				t.Errorf("segment %d to %d, the next begins at %d", s.First, s.Last, segments[i-1].First)
			}
			if (s.File == "") != (s.State == audit.SegmentMissing) || (s.Reason == "") != (s.State != audit.SegmentBroken) {
				t.Errorf("segment %+v", s)
			}
		}
		return strings.Join(out, " ")
	}
	if got, want := states(false), "active unchecked unchecked unchecked unchecked unchecked"; got != want {
		t.Errorf("before the check: %s, want %s", got, want)
	}
	if _, err := log.Check(context.Background()); !errors.Is(err, audit.ErrBroken) {
		t.Fatalf("check: %v", err)
	}
	// The check recorded what is missing, which went into a segment of its
	// own.
	if got, want := states(true), "active verified verified broken verified missing verified verified"; got != want {
		t.Errorf("after the check: %s, want %s", got, want)
	}
}

// A page speaks of records that follow one another: at a gap it ends, and
// the next one goes on behind it.
func TestReadEndsAPageAtAGap(t *testing.T) {
	t.Parallel()
	log, path := sevenSegments(t)
	closed := ends(t, log)
	closeLog(t, log)
	if err := os.Remove(segmentFiles(t, path)[4]); err != nil {
		t.Fatal(err)
	}
	log = openTiny(t, path)
	page := readPage(t, log, 0, 100, audit.Filter{})
	if page.First != closed[5]+1 || page.Next != page.First || page.Verified != page.Last-page.First+1 {
		t.Fatalf("first page: first %d, next %d, verified %d, last %d", page.First, page.Next, page.Verified, page.Last)
	}
	if page = readPage(t, log, page.Next, 100, audit.Filter{}); page.Last != closed[4] {
		t.Errorf("the next page begins at %d, want %d", page.Last, closed[4])
	}
}

// A closed segment that does not hold, or cannot be opened, is reported
// and does not hide the ones before it.
func TestReadGoesOnBehindABrokenSegment(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(file string) error{
		"broken":     func(file string) error { return os.WriteFile(file, []byte("{}\n"), 0o600) },
		"unopenable": os.Remove,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			log, path := sevenSegments(t)
			closed := ends(t, log)
			if err := change(segmentFiles(t, path)[4]); err != nil {
				t.Fatal(err)
			}
			page, err := log.Read(context.Background(), 0, 100, audit.Filter{})
			if !errors.Is(err, audit.ErrBroken) || page.Next != closed[4]+1 || !page.More {
				t.Fatalf("read into it: next %d, more %t, %v", page.Next, page.More, err)
			}
			if page = readPage(t, log, page.Next, 100, audit.Filter{}); page.Last != closed[4] {
				t.Errorf("behind it: last %d, want %d", page.Last, closed[4])
			}
		})
	}
}
