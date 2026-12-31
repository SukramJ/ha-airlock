// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package changes is the journal of configuration changes: for each one,
// what was there before and what was there after. A change is recorded
// before it is written to Home Assistant, and an undo restores from here,
// so the states are kept as they are, unredacted. The journal knows neither
// tools nor Home Assistant.
package changes

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/SukramJ/ha-airlock/internal/datafile"
)

// Keep is how many changes the journal holds beside deletions. The oldest
// go first, except the change that stands of an object that acts, the
// KeepHistory before it, which stand again one by one as the newer ones are
// undone, and the object's first. Deletions that were made and not undone
// have KeepDeletions places of their own: what they removed is only here,
// and other changes must not push it out. They too go in their turn, and the
// older changes of the object go with its deletion, because nothing can make
// them stand again. The changes of the newest work session are kept whole:
// an administrator has yet to review them, or no other session was opened
// since.
const (
	Keep          = 200
	KeepDeletions = 100
	KeepHistory   = 10
)

var (
	// ErrUnknown reports a change the journal does not hold.
	ErrUnknown = errors.New("changes: no such change")
	// ErrUndone reports a change that was undone already.
	ErrUndone = errors.New("changes: the change was undone already")
	// ErrForgotten reports a change an administrator forgot already.
	ErrForgotten = errors.New("changes: the change was forgotten already")
	// ErrNotStanding reports a change that is not its object's standing
	// change: one that failed, a deletion, or one a newer made change of
	// its object stands over. Only the standing change is forgotten, and
	// with it the object.
	ErrNotStanding = errors.New("changes: the change is not its object's standing change")
	// ErrWriting reports a change whose write is still running: recorded,
	// not yet settled. Home Assistant may store it a moment later, so its
	// object is not forgotten.
	ErrWriting = errors.New("changes: a write of the object is still running")
	// ErrEmpty reports a change with neither a state before nor one after.
	ErrEmpty = errors.New("changes: a change needs a state before or a state after")
)

// Undo says who took a change back, and when. By is the administrator's
// Home Assistant user id; ByName the name Home Assistant showed for them
// then, empty in an undo recorded before names were. Intent is the
// sequence number of the audit log's record that announced the undo or
// the forget before it was made (ADR 0012), zero in a mark made before
// they were announced. Left is the object as Home Assistant held it once
// the undo had run, read back: an undo need not restore the state before
// byte for byte, as the undo of a dashboard's first save leaves an empty
// configuration where there was none. Absent where it could not be read,
// for a forget, and in an undo recorded before it was kept.
type Undo struct {
	By     string          `json:"by"`
	ByName string          `json:"by_name,omitempty"`
	Time   time.Time       `json:"time"`
	Intent uint64          `json:"intent,omitempty"`
	Left   json.RawMessage `json:"left,omitempty"`
}

// Admin is the administrator who takes a change back: the Home Assistant
// user id, and the name Home Assistant shows for them, which may be empty.
type Admin struct {
	ID, Name string
}

// Change is one configuration change.
type Change struct {
	// ID names the change in the journal. Record sets it.
	ID string `json:"id"`
	// Time is when the change was recorded. Record sets it.
	Time   time.Time `json:"time"`
	Client string    `json:"client"`
	Tool   string    `json:"tool"`
	// Kind is the kind of object, Object its identifier in Home Assistant.
	Kind   string `json:"kind"`
	Object string `json:"object"`
	// Key is what Home Assistant files the object under where that is not
	// its entity: a scene's or a script's key in its editor. It is on
	// record before the write, so that a creation whose entity never
	// appears, or whose state could not be read back, is still undone by
	// it. A helper's id, which Home Assistant chooses, is recorded only for
	// a creation whose entity has not appeared. Empty for every other kind,
	// and in entries written before it.
	Key string `json:"key,omitempty"`
	// Identity is what Home Assistant never gives another object, where the
	// Object can be given again: the id of an entity's registry entry, and
	// for a helper also the id it is stored under. The undo of an update
	// compares it. Empty for every other change, and in entries written
	// before it, which are taken back by their Object alone.
	Identity string `json:"identity,omitempty"`
	// Before is the object as it was; absent for a creation. After is the
	// object as the change leaves it; absent for a deletion.
	Before json.RawMessage `json:"before,omitempty"`
	After  json.RawMessage `json:"after,omitempty"`
	// Left is the object as Home Assistant held it after the write, read
	// back. It differs from After where Home Assistant fills in a default
	// or stores a value in another form. Absent if it was not read.
	Left json.RawMessage `json:"left,omitempty"`
	// Attached is what Home Assistant kept beside an object a deletion
	// removed, as read before it: what its undo compares against. Absent
	// for every other change.
	Attached json.RawMessage `json:"attached,omitempty"`
	// Failed says why the write did not happen, if it did not. The change
	// stays in the journal: it was approved and attempted.
	Failed string `json:"failed,omitempty"`
	// Unconfirmed says why a write Home Assistant accepted could not be
	// confirmed, such as a creation whose entity has not appeared. The
	// change was made and can be undone.
	Unconfirmed string `json:"unconfirmed,omitempty"`
	// Restored says that Home Assistant gave a creation the registry
	// entry of a deleted entity back, which the approval never showed, and
	// why it could not be taken back. The change was made and can be
	// undone.
	Restored string `json:"restored,omitempty"`
	// Undone is set once an administrator took the change back.
	Undone *Undo `json:"undone,omitempty"`
	// Forgotten is set once an administrator forgot the object, which
	// Home Assistant no longer held: the change no longer stands, is cut
	// like any other and is not undone. It says who and when.
	Forgotten *Undo `json:"forgotten,omitempty"`
	// Acts says that the object is configuration that acts, such as an
	// automation. The journal does not cut such a change while it is made
	// and not undone: what it wrote runs, or runs again after an undo of a
	// newer change, and the page flags it against the rules of today.
	// False in entries written before it.
	Acts bool `json:"acts,omitempty"`
	// Intent is the sequence number of the audit record that announced the
	// change before it was made (ADR 0012): the change and the call that
	// made it are found from each other. Zero in entries written before it.
	Intent uint64 `json:"intent,omitempty"`
	// Session is the work session the change was made in (ADR 0057), empty
	// for a change with an approval of its own.
	Session string `json:"session,omitempty"`
	// Cut is what the journal let go up to this change. Record sets it, and
	// only the newest change holds it (LetGo).
	Cut *Cut `json:"cut,omitempty"`
}

// Cut counts the changes the journal let go, for want of room, that had been
// made and were neither undone nor forgotten: they can no longer be taken
// back. Last is when the last of them went.
type Cut struct {
	Count int       `json:"count"`
	Last  time.Time `json:"last"`
}

// LetGo is what the journal that holds list has let go, nil for nothing.
// The order of list does not matter.
func LetGo(list []Change) *Cut {
	for i := range list {
		if list[i].Cut != nil {
			cut := *list[i].Cut
			return &cut
		}
	}
	return nil
}

// Of names the object a change is about, for grouping the changes of one
// object: its kind and its key, or its identifier where the change holds no
// key.
func (c *Change) Of() string {
	if c.Key != "" {
		return c.Kind + "\x00key\x00" + c.Key
	}
	return c.Kind + "\x00object\x00" + c.Object
}

// Standing returns, of the changes the function acts selects, the standing
// change of each object (Of): its newest change that was made and is
// neither undone nor forgotten. An object whose every change failed, was
// undone or was forgotten has none. list
// is oldest first, as the journal holds it; the result keeps its order.
func Standing(list []Change, acts func(*Change) bool) []Change {
	newest := map[string]int{}
	for i := range list {
		c := &list[i]
		if !acts(c) || c.Failed != "" || c.Undone != nil || c.Forgotten != nil {
			continue
		}
		newest[c.Of()] = i
	}
	var out []Change
	for i := range list {
		if at, ok := newest[list[i].Of()]; ok && at == i {
			out = append(out, clone(&list[i]))
		}
	}
	return out
}

// Held returns the state the change left behind: the one read back from
// Home Assistant if there is one, otherwise the one that was asked for.
func (c *Change) Held() json.RawMessage {
	if len(c.Left) != 0 {
		return c.Left
	}
	return c.After
}

// Journal holds the changes and keeps them in one file. It is safe for
// concurrent use.
type Journal struct {
	path string
	now  func() time.Time

	mu      sync.Mutex
	changes []Change // oldest first
	// writing holds the changes recorded by this process and not yet
	// settled or unconfirmed: their write may still land in Home
	// Assistant. Not on disk: after a restart no write of this process
	// runs.
	writing map[string]bool
}

// Open reads the journal at path. A file that does not exist is an empty
// journal.
func Open(path string, now func() time.Time) (*Journal, error) {
	j := &Journal{path: path, now: now, writing: map[string]bool{}}
	// Leftovers of a killed write. Safe to remove: Open runs under the data
	// directory's lock (ADR 0014), so no other process is writing them.
	if err := datafile.Sweep(path, ".changes-*"); err != nil {
		return nil, fmt.Errorf("changes: remove leftover temp files: %w", err)
	}
	data, err := os.ReadFile(path) //nolint:gosec // the path is the operator's configuration, not client input
	if errors.Is(err, os.ErrNotExist) {
		return j, nil
	}
	if err != nil {
		return nil, fmt.Errorf("changes: read the journal: %w", err)
	}
	if err := json.Unmarshal(data, &j.changes); err != nil {
		return nil, fmt.Errorf("changes: read the journal: %w", err)
	}
	return j, nil
}

// Record adds a change and returns it with its ID and time. The change is
// on disk when Record returns; if it cannot be written, the journal is as
// it was and the caller must not make the change.
func (j *Journal) Record(ctx context.Context, c Change) (Change, error) { //nolint:gocritic // a change is passed and returned as a value: the journal's copy is its own
	if err := ctx.Err(); err != nil {
		return Change{}, fmt.Errorf("changes: record: %w", err)
	}
	if len(c.Before) == 0 && len(c.After) == 0 {
		return Change{}, ErrEmpty
	}
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return Change{}, fmt.Errorf("changes: record: %w", err)
	}
	c.ID, c.Time, c.Undone, c.Forgotten = hex.EncodeToString(id), j.now().UTC(), nil, nil
	c.Before, c.After, c.Attached = bytes.Clone(c.Before), bytes.Clone(c.After), bytes.Clone(c.Attached)

	j.mu.Lock()
	defer j.mu.Unlock()
	c.Cut = nil
	next, gone := cut(append(append([]Change{}, j.changes...), c))
	before := LetGo(j.changes)
	for i := range next {
		next[i].Cut = nil
	}
	if gone > 0 {
		before = &Cut{Count: gone + before.count(), Last: c.Time}
	}
	next[len(next)-1].Cut = before
	c.Cut = before
	if err := j.save(next); err != nil {
		return Change{}, err
	}
	j.changes = next
	j.writing[c.ID] = true
	return clone(&c), nil
}

// List returns the changes, newest first.
func (j *Journal) List() []Change {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]Change, 0, len(j.changes))
	for i := len(j.changes) - 1; i >= 0; i-- {
		out = append(out, clone(&j.changes[i]))
	}
	return out
}

// Unconfirm notes why a write that was made could not be confirmed, and
// the key Home Assistant filed the object under where the change was
// recorded without one, such as a new helper's id.
func (j *Journal) Unconfirm(ctx context.Context, id, reason, key string) error {
	return j.note(ctx, "unconfirm", id, func(c *Change) {
		delete(j.writing, id)
		c.Unconfirmed = reason
		if c.Key == "" {
			c.Key = key
		}
	})
}

// UnconfirmUnknown notes as unconfirmed, with reason, every change whose
// intent is among intents, the audit log's intents closed as unknown, and
// that is neither failed, nor unconfirmed, nor undone or forgotten: its
// write was announced and its outcome never recorded, so it may have been
// made, and it stays standing and undoable (ADR 0016, decision 9). It
// returns the ids noted. Run at start, it is idempotent: a change noted
// once is unconfirmed and skipped.
func (j *Journal) UnconfirmUnknown(ctx context.Context, intents []uint64, reason string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("changes: unconfirm unknown: %w", err)
	}
	closed := make(map[uint64]bool, len(intents))
	for _, seq := range intents {
		closed[seq] = true
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	next := append([]Change{}, j.changes...)
	var noted []string
	for i := range next {
		c := &next[i]
		if c.Intent == 0 || !closed[c.Intent] || c.Failed != "" || c.Unconfirmed != "" || c.Undone != nil || c.Forgotten != nil {
			continue
		}
		c.Unconfirmed = reason
		noted = append(noted, c.ID)
	}
	if len(noted) == 0 {
		return nil, nil
	}
	if err := j.save(next); err != nil {
		return nil, err
	}
	j.changes = next
	return noted, nil
}

// ForgetIntents lets go of every audit record number the journal holds.
// It is for an audit log begun anew, whose numbers start at one again: a
// number kept would name another record, and UnconfirmUnknown would note a
// change for a write that is not its own. What the earlier log said of the
// changes stays as it was noted.
func (j *Journal) ForgetIntents(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("changes: forget intents: %w", err)
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	next := append([]Change{}, j.changes...)
	held := false
	for i := range next {
		c := &next[i]
		held = held || c.Intent != 0
		c.Intent = 0
		for _, mark := range []**Undo{&c.Undone, &c.Forgotten} {
			if *mark == nil || (*mark).Intent == 0 {
				continue
			}
			held = true
			undo := **mark
			undo.Intent = 0
			*mark = &undo
		}
	}
	if !held {
		return nil
	}
	if err := j.save(next); err != nil {
		return err
	}
	j.changes = next
	return nil
}

// MarkRestored notes that Home Assistant gave a creation a deleted entry
// back and why the creation could not be taken back.
func (j *Journal) MarkRestored(ctx context.Context, id, reason string) error {
	return j.note(ctx, "mark restored", id, func(c *Change) { c.Restored = reason })
}

// note changes one recorded change by set; like Record, it has happened
// only if it is on disk.
func (j *Journal) note(ctx context.Context, what, id string, set func(*Change)) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("changes: %s: %w", what, err)
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	next := append([]Change{}, j.changes...)
	for i := range next {
		if next[i].ID != id {
			continue
		}
		set(&next[i])
		if err := j.save(next); err != nil {
			return err
		}
		j.changes = next
		return nil
	}
	return ErrUnknown
}

// Get returns one change.
func (j *Journal) Get(id string) (Change, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for i := range j.changes {
		if j.changes[i].ID == id {
			return clone(&j.changes[i]), true
		}
	}
	return Change{}, false
}

// Settle notes how the write of a recorded change ended: the identifier of
// the object, which a creation learns only then, the state read back after
// it, or why it failed.
func (j *Journal) Settle(ctx context.Context, id, object, failed string, left json.RawMessage) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("changes: settle: %w", err)
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	// The write is over, whether or not its outcome reaches the disk.
	delete(j.writing, id)
	next := append([]Change{}, j.changes...)
	for i := range next {
		if next[i].ID != id {
			continue
		}
		if object != "" {
			next[i].Object = object
		}
		next[i].Failed = failed
		if len(left) != 0 {
			next[i].Left = append(json.RawMessage(nil), left...)
		}
		if err := j.save(next); err != nil {
			return err
		}
		j.changes = next
		return nil
	}
	return ErrUnknown
}

// MarkUndone notes that an administrator took the change back, under the
// audit log's record intent that announced it, and what the undo left as
// read back from Home Assistant, nil where it was not read. Like Record,
// it has happened only if it is on disk.
func (j *Journal) MarkUndone(ctx context.Context, id string, by Admin, intent uint64, left json.RawMessage) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("changes: mark undone: %w", err)
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	next := append([]Change{}, j.changes...)
	for i := range next {
		if next[i].ID != id {
			continue
		}
		if next[i].Undone != nil {
			return ErrUndone
		}
		next[i].Undone = &Undo{By: by.ID, ByName: by.Name, Time: j.now().UTC(), Intent: intent, Left: bytes.Clone(left)}
		if err := j.save(next); err != nil {
			return err
		}
		j.changes = next
		return nil
	}
	return ErrUnknown
}

// Forget notes that an administrator forgot the object of the change id,
// under the audit log's record intent that announced it, its standing
// change: that change and every older change of its object
// that was made and is neither undone nor forgotten. It returns their ids,
// newest first. Whether Home Assistant still holds the object is the
// caller's to decide; the journal refuses only what it can tell alone (a
// change not standing, or one whose write still runs: ErrWriting), and
// under its lock, so that a change recorded in between is never forgotten
// unseen. Like Record, it has happened only if it is on disk.
func (j *Journal) Forget(ctx context.Context, id string, by Admin, intent uint64) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("changes: forget: %w", err)
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	at := slices.IndexFunc(j.changes, func(c Change) bool { return c.ID == id })
	if at < 0 {
		return nil, ErrUnknown
	}
	c := &j.changes[at]
	switch {
	case c.Undone != nil:
		return nil, ErrUndone
	case c.Forgotten != nil:
		return nil, ErrForgotten
	case c.Failed != "" || c.Deletion():
		return nil, ErrNotStanding
	}
	made := func(o *Change) bool { return o.Failed == "" && o.Undone == nil && o.Forgotten == nil }
	for i := at + 1; i < len(j.changes); i++ {
		if o := &j.changes[i]; o.Of() == c.Of() && made(o) {
			return nil, ErrNotStanding
		}
	}
	for i := at; i >= 0; i-- {
		if o := &j.changes[i]; o.Of() == c.Of() && made(o) && j.writing[o.ID] {
			return nil, ErrWriting
		}
	}
	next := append([]Change{}, j.changes...)
	mark := Undo{By: by.ID, ByName: by.Name, Time: j.now().UTC(), Intent: intent}
	var ids []string
	for i := at; i >= 0; i-- {
		if o := &next[i]; o.Of() == c.Of() && made(o) {
			forgotten := mark
			o.Forgotten = &forgotten
			ids = append(ids, o.ID)
		}
	}
	if err := j.save(next); err != nil {
		return nil, err
	}
	j.changes = next
	return ids, nil
}

// save replaces the file with the given changes: written beside it, synced,
// then renamed over it, so that a crash leaves the old journal or the new
// one. Called with the lock held.
func (j *Journal) save(changes []Change) error {
	data, err := json.Marshal(changes)
	if err != nil {
		return fmt.Errorf("changes: write the journal: %w", err)
	}
	if err := datafile.Write(j.path, ".changes-*", data); err != nil {
		return fmt.Errorf("changes: write the journal: %w", err)
	}
	return nil
}

// Deletion says that the change removed its object: it has a state
// before and none after.
func (c *Change) Deletion() bool { return len(c.Before) != 0 && len(c.After) == 0 }

// count is how many changes c counts, none without it.
func (c *Cut) count() int {
	if c == nil {
		return 0
	}
	return c.Count
}

// made says that the change was made and is neither undone nor forgotten.
func (c *Change) made() bool { return c.Failed == "" && c.Undone == nil && c.Forgotten == nil }

// cut drops the oldest changes beyond the journal's places, and says how
// many of those it dropped had been made and not taken back. Deletions that
// were made have places of their own (KeepDeletions), all other changes
// share Keep.
//
// It does not drop what kept names. Nor does it drop the last change, the one
// just recorded: Record returns it, and the write that follows must be
// undoable. Nor one of the newest work session, nor a deletion of an object
// that session changed, without which its change would seem to stand:
// whatever else fills the journal, the review shows every change the session
// made (ADR 0057, decision 8), and the next session opens only after that.
// A deletion that goes takes the older changes of its object with it: it can
// no longer be undone, so they can never stand again. More than the places
// remain where nothing else can go.
func cut(list []Change) (left []Change, gone int) {
	deletion := func(c *Change) bool { return c.Deletion() && c.made() }
	over, overDeletions := -Keep, -KeepDeletions
	for i := range list {
		if deletion(&list[i]) {
			overDeletions++
		} else {
			over++
		}
	}
	if over <= 0 && overDeletions <= 0 {
		return list, 0
	}
	session := newestSession(list)
	reviewed := func(c *Change) bool { return session != "" && c.Session == session }
	touched := map[string]bool{}
	for i := range list {
		if reviewed(&list[i]) {
			touched[list[i].Of()] = true
		}
	}
	acting := kept(list, reviewed)
	dropped := make([]bool, len(list))
	for i := range list {
		c := &list[i]
		of := &over
		if deletion(c) {
			of = &overDeletions
		}
		if *of > 0 && i != len(list)-1 && !reviewed(c) && !acting[i] && (!c.Deletion() || !touched[c.Of()]) {
			*of--
			dropped[i] = true
		}
	}
	for i := range list {
		c := &list[i]
		if !dropped[i] || !c.Deletion() || c.Failed != "" || c.Undone != nil {
			continue
		}
		for j := range i {
			if list[j].Of() == c.Of() {
				dropped[j] = true
			}
		}
	}
	left = make([]Change, 0, len(list))
	for i := range list {
		switch {
		case !dropped[i]:
			left = append(left, list[i])
		case list[i].made():
			gone++
		}
	}
	return left, gone
}

// kept says which changes stay because they act: of each object the change
// that stands, since the flag of what it wrote must not disappear while it
// runs; the KeepHistory before it, in a row, since each stands again once
// the ones after it are undone; and its first, so that the object is still
// known as ha-airlock's when all of those are undone. The changes of the
// newest work session, which stay anyway, are not counted: with all of them
// undone, the change before the session stands again. An unconfirmed deletion
// may not have landed, so the object may run: it is kept like a write.
func kept(list []Change, reviewed func(*Change) bool) []bool {
	out := make([]bool, len(list))
	seen, first := map[string]int{}, map[string]int{}
	for i := len(list) - 1; i >= 0; i-- {
		c := &list[i]
		if !c.Acts || !c.made() || reviewed(c) || (c.Deletion() && c.Unconfirmed == "") {
			continue
		}
		of := c.Of()
		out[i] = seen[of] <= KeepHistory
		seen[of]++
		first[of] = i
	}
	for _, i := range first {
		out[i] = true
	}
	return out
}

// newestSession is the work session of the newest change made in one, empty
// without any.
func newestSession(list []Change) string {
	for i := len(list) - 1; i >= 0; i-- {
		if list[i].Session != "" {
			return list[i].Session
		}
	}
	return ""
}

func clone(c *Change) Change {
	out := *c
	out.Before, out.After, out.Left, out.Attached = bytes.Clone(c.Before), bytes.Clone(c.After), bytes.Clone(c.Left), bytes.Clone(c.Attached)
	if c.Undone != nil {
		undone := *c.Undone
		undone.Left = bytes.Clone(c.Undone.Left)
		out.Undone = &undone
	}
	if c.Forgotten != nil {
		forgotten := *c.Forgotten
		out.Forgotten = &forgotten
	}
	if c.Cut != nil {
		let := *c.Cut
		out.Cut = &let
	}
	return out
}

// Absent is the hash of a state that is not there: the state before a
// creation, the state after a deletion.
const Absent = "absent"

// Hash identifies a state. States that are the same JSON value have the
// same hash whatever the order of their object keys or their spacing; any
// other difference gives another hash.
func Hash(state json.RawMessage) (string, error) {
	if len(bytes.TrimSpace(state)) == 0 {
		return Absent, nil
	}
	dec := json.NewDecoder(bytes.NewReader(state))
	// Numbers keep their digits: 1 and 1.0 are different states.
	dec.UseNumber()
	var value any // any: arbitrary JSON, decoded only to be encoded again
	if err := dec.Decode(&value); err != nil {
		return "", fmt.Errorf("changes: the state is not JSON: %w", err)
	}
	if dec.More() {
		return "", errors.New("changes: the state is more than one JSON value")
	}
	// encoding/json writes object keys sorted.
	canonical, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("changes: encode the state: %w", err)
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}
