// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hacore

import (
	"context"
	"time"
)

// DialWithin is Dial with another time for the connection and its
// authentication.
func DialWithin(ctx context.Context, url, token string, within time.Duration) (*Conn, error) {
	return dialWithin(ctx, nil, url, token, within)
}
