// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package provision

import "time"

// Within returns the configuration with another time for the creation of
// the user.
func (c Config) Within(d time.Duration) Config {
	c.timeout = d
	return c
}
