// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import "io/fs"

// LoadBundle exposes loadBundle to the external tests: the hash and the
// names of the files it would serve.
func LoadBundle(fsys fs.FS) (hash string, names []string, err error) {
	b, err := loadBundle(fsys)
	if err != nil {
		return "", nil, err
	}
	return b.hash, b.names, nil
}
