// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package watch

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/SukramJ/ha-airlock/internal/datafile"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// maxFile bounds the baseline file the watcher reads. An installation of
// ten thousand entities keeps a few megabytes; a longer file was not
// written by the watcher.
const maxFile = 64 << 20

// fileVersion is the shape of the baseline file. A file of another shape
// is unreadable, never taken for an empty baseline.
const fileVersion = 1

// baselineTemp names the temp file a write of the baseline goes through,
// and what Open sweeps after a killed write.
const baselineTemp = ".registry-baseline-*"

// record is what the baseline holds of one entity: what a selector reads
// of it and what deciding a call that names it reads besides, and the id
// of its registry entry.
type record struct {
	EntryID        string   `json:"entry_id,omitempty"`
	InRegistry     bool     `json:"in_registry,omitempty"`
	Devices        []string `json:"devices,omitempty"`
	Area           string   `json:"area,omitempty"`
	Floor          string   `json:"floor,omitempty"`
	Labels         []string `json:"labels,omitempty"`
	DeviceClass    string   `json:"device_class,omitempty"`
	RegistryClass  string   `json:"registry_class,omitempty"`
	Integration    string   `json:"integration,omitempty"`
	EntityCategory string   `json:"entity_category,omitempty"`
	// GuardedDevice, GuardedWrap and Password put the entity under the
	// lock minimum (ADR 0033, ADR 0050), as RegistryClass can: a change of
	// one changes what the gate decides.
	GuardedDevice bool `json:"guarded_device,omitempty"`
	GuardedWrap   bool `json:"guarded_wrap,omitempty"`
	Password      bool `json:"password,omitempty"`
	Forwards      bool `json:"forwards,omitempty"`
	OwnApp        bool `json:"own_app,omitempty"`
	// Members are what controlling a group acts on, sorted by entity id,
	// and Unread why they could not all be read (ADR 0058).
	Members []member `json:"members,omitempty"`
	Unread  string   `json:"unread,omitempty"`
}

// member is one member of a group as the baseline holds it.
type member struct {
	ID string `json:"id"`
	record
}

// recordOf reads the entity's record from a snapshot read for it.
func recordOf(snap *resolve.Snapshot, id string) (record, error) {
	t, err := snap.Entity(id)
	if err != nil {
		return record{}, err
	}
	h := gate.HeldOf(snap, t)
	r := heldRecord(h)
	r.EntryID, r.Unread = snap.EntryID(id), h.Unread
	for i := range h.Members {
		r.Members = append(r.Members, member{ID: h.Members[i].Target.ID, record: heldRecord(h.Members[i])})
	}
	return r, nil
}

// heldRecord is one entity as the gate decides it, without its members.
func heldRecord(h gate.Held) record {
	t := h.Target
	return record{
		InRegistry: t.InRegistry, Devices: t.Devices, Area: t.Area, Floor: t.Floor,
		Labels: t.Labels, DeviceClass: t.DeviceClass, Integration: t.Integration, EntityCategory: t.EntityCategory,
		RegistryClass: t.RegistryClass, GuardedDevice: t.GuardedDevice, GuardedWrap: t.GuardedWrap, Password: t.Password, Forwards: h.Forwards, OwnApp: h.OwnApp,
	}
}

// held is the record as the gate decides it, for the entity id.
func (r *record) held(id string) gate.Held {
	h := gate.Held{
		Target: rules.Target{
			Kind: rules.TargetEntity, ID: id, InRegistry: r.InRegistry, Devices: r.Devices, Area: r.Area, Floor: r.Floor,
			Labels: r.Labels, DeviceClass: r.DeviceClass, Integration: r.Integration, EntityCategory: r.EntityCategory,
			RegistryClass: r.RegistryClass, GuardedDevice: r.GuardedDevice, GuardedWrap: r.GuardedWrap, Password: r.Password,
		},
		Forwards: r.Forwards, OwnApp: r.OwnApp, Unread: r.Unread,
	}
	for i := range r.Members {
		h.Members = append(h.Members, r.Members[i].held(r.Members[i].ID))
	}
	return h
}

// hash identifies the entity as the record holds it: the same entity in
// the same place has the same hash. An acknowledgment is bound to it.
func (r *record) hash(id string) string {
	// A record is strings, booleans and lists of them: it always
	// encodes.
	data, _ := json.Marshal(struct {
		ID string `json:"id"`
		*record
	}{id, r})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// before is what an entity was as the baseline holds it, for Opened: nil
// where there is none, and nil where the baseline's registry entry is not
// the entity's now — another entry, or none — a new object under an old
// entity id. An entity that had no entry and has one now is the same
// object, registered since.
func before(id string, base map[string]record, now *record) *gate.Held {
	b, ok := base[id]
	if !ok || (b.EntryID != "" && b.EntryID != now.EntryID) {
		return nil
	}
	h := b.held(id)
	return &h
}

// file is the baseline file.
type file struct {
	Version int `json:"version"`
	// Since is when the baseline was taken whole: changes are watched
	// from then on.
	Since    time.Time         `json:"since"`
	Entities map[string]record `json:"entities"`
	// Noted holds, for each entity a pass found opened, the hash it was
	// recorded under in the audit log, so that it is recorded once.
	Noted map[string]string `json:"noted,omitempty"`
}

// load reads the baseline file. A missing file is (nil, nil); one that
// cannot be read or is not of this version is an error, never an empty
// baseline.
func load(path string) (*file, error) {
	f, err := os.Open(path) //nolint:gosec // a fixed file in the App's data directory
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open the baseline: %w", err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err != nil {
		return nil, fmt.Errorf("read the baseline: %w", err)
	}
	if len(data) > maxFile {
		return nil, fmt.Errorf("the baseline is longer than %d bytes", maxFile)
	}
	var out file
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("decode the baseline: %w", err)
	}
	if out.Version != fileVersion {
		return nil, fmt.Errorf("the baseline is of version %d, not %d", out.Version, fileVersion)
	}
	if out.Entities == nil || out.Since.IsZero() {
		return nil, errors.New("the baseline holds no entities or no time it was taken")
	}
	if out.Noted == nil {
		out.Noted = map[string]string{}
	}
	return &out, nil
}

// save replaces the baseline file: written beside it, synced, then renamed
// over it, so that a crash leaves the old file or the new one.
func save(path string, f *file) error {
	data, err := json.Marshal(f)
	if err != nil {
		return fmt.Errorf("encode the baseline: %w", err)
	}
	if err := datafile.Write(path, baselineTemp, append(data, '\n')); err != nil {
		return fmt.Errorf("write the baseline: %w", err)
	}
	return nil
}
