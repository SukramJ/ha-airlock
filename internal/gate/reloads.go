// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

const (
	// reloadWithin is how long a reload Core began for one write is taken to
	// be possibly still under way: past it, an event is of a later one.
	reloadWithin = time.Minute
	// reloadWait is how long a run of a scene just stored waits for Core to
	// load it, before it is taken as not loaded.
	reloadWait = 2 * time.Second
)

// sceneReloads are the scenes ha-airlock stored that Core has not been heard
// to load since (ADR 0031). Core answers a save once the file is written
// and reloads in a task of its own (helpers/config_editor.py:103-113,
// components/scene/config.py:74-79), which fires scene_reloaded when it has
// loaded and nothing when it failed (components/homeassistant/scene.py:
// 183-214 @cdb49efc161). Until then a scene's file is not what runs.
//
// An event says nothing of which save it follows. Every save starts one
// reload, so a scene is loaded once as many events came as reloads could be
// under way when it was stored, its own included.
type sceneReloads struct {
	now func() time.Time

	mu sync.Mutex
	// stored are the scenes not loaded yet, by the editor's key.
	stored map[string]storedScene
	// begun are the times of the saves whose reload was not heard to end.
	begun []time.Time
	// heard is closed, and made anew, at every event.
	heard chan struct{}
}

type storedScene struct {
	at time.Time
	// events is how many events are still to come.
	events int
}

func newSceneReloads(now func() time.Time) *sceneReloads {
	return &sceneReloads{now: now, stored: map[string]storedScene{}, heard: make(chan struct{})}
}

// storing notes that the scene is about to be stored under the key. The
// returned function takes that back, for a save Core refused.
func (r *sceneReloads) storing(key string) (refused func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	r.forget(now)
	before, was := r.stored[key]
	r.begun = append(r.begun, now)
	r.stored[key] = storedScene{at: now, events: len(r.begun)}
	return func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if i := slices.Index(r.begun, now); i >= 0 {
			r.begun = slices.Delete(r.begun, i, i+1)
		}
		delete(r.stored, key)
		if was {
			r.stored[key] = before
		}
	}
}

// forget drops the reloads begun too long ago to be under way: they failed.
func (r *sceneReloads) forget(now time.Time) {
	r.begun = slices.DeleteFunc(r.begun, func(at time.Time) bool { return now.Sub(at) >= reloadWithin })
}

// reloaded notes that Core loaded its scenes.
func (r *sceneReloads) reloaded() {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	r.forget(now)
	if len(r.begun) > 0 {
		r.begun = r.begun[1:]
	}
	for key, s := range r.stored {
		s.events--
		if s.events <= 0 || now.Sub(s.at) >= reloadWithin {
			delete(r.stored, key)
			continue
		}
		r.stored[key] = s
	}
	close(r.heard)
	r.heard = make(chan struct{})
}

// pending are the keys of the scenes not loaded yet, and what is closed at
// the next event.
func (r *sceneReloads) pending() (keys []string, heard <-chan struct{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for key := range r.stored {
		keys = append(keys, key)
	}
	return keys, r.heard
}

// ScenesReloaded tells the gate that Home Assistant reloaded its scenes: the
// event scene_reloaded came.
func (g *Gate) ScenesReloaded() { g.scenes.reloaded() }

// loadedFacts reads what the tool Reads (readFacts). Where that is a run of,
// or through, a scene ha-airlock stored and Core has not loaded since, it
// waits a moment for the event and reads again; without the event the run is
// not read whole, for what was read is not what would run (ADR 0031).
func (g *Gate) loadedFacts(ctx context.Context, core catalog.Core, tool *catalog.Tool, named []string) (catalog.Facts, error) {
	timer := time.NewTimer(reloadWait)
	defer timer.Stop()
	for {
		// Before the read: a scene loaded while it went on is read again.
		keys, heard := g.scenes.pending()
		facts, err := readFacts(ctx, core, tool.Reads, named)
		if err != nil || facts.Content == nil {
			return facts, err
		}
		id, err := unloaded(ctx, core, facts.Content, keys)
		if err != nil || id == "" {
			return facts, err
		}
		select {
		case <-heard:
			continue
		case <-timer.C:
		case <-ctx.Done():
		}
		if facts.Content.Unread == "" {
			facts.Content.Unread = "Home Assistant has not loaded " + id + " again since ha-airlock stored it"
		}
		return facts, nil
	}
}

// unloaded is the first scene of the run that is stored under one of the
// keys, those not loaded; empty where there is none.
func unloaded(ctx context.Context, core catalog.Core, fact *catalog.ContentFact, keys []string) (string, error) {
	runs := []string{fact.Entity}
	for _, c := range fact.Called {
		runs = append(runs, c.Entity)
	}
	runs = slices.DeleteFunc(runs, func(id string) bool { return !strings.HasPrefix(id, "scene.") })
	if len(runs) == 0 || len(keys) == 0 {
		return "", nil
	}
	entities, err := editorEntities(ctx, core)
	if err != nil {
		return "", err
	}
	for _, key := range keys {
		if id := entities[editorKey{"scene", scenePlatform, key}]; slices.Contains(runs, id) {
			return id, nil
		}
	}
	return "", nil
}
