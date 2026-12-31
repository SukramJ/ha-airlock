// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"fmt"
)

// unchangedSince refuses a write over an object that is no longer what the
// plan read: Core's writes have no check of their own, and an edit made in
// between would be lost, also for the undo, whose record does not hold it.
// It reads the object again, directly before the write, and compares it
// with planned; read fails where the object is another one by now. Whatever
// it refuses, nothing was sent. The window between this read and Core's
// write stays open (ADR 0006, Known weaknesses).
func unchangedSince(ctx context.Context, core Core, what string, planned json.RawMessage,
	read func(ctx context.Context, core Core) (json.RawMessage, error),
) error {
	now, err := read(ctx, core)
	if err != nil {
		return &NotWritten{Err: err}
	}
	if !sameJSON(planned, now) {
		return &NotWritten{Err: fmt.Errorf("%s changed since it was read", what)}
	}
	return nil
}

// sameIdentity refuses the undo of a change whose object is another one by
// now, though it has the identifier: Home Assistant gives an entity id again
// once it is free. A change recorded without an identity is taken back by
// its identifier alone.
func sameIdentity(rec Recorded, present, object string) error {
	if rec.Identity != "" && rec.Identity != present {
		return gone("%s stands for another object than when it was changed", object)
	}
	return nil
}
