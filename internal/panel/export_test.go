// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"encoding/json"
	"io/fs"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// LoadBundle exposes loadBundle to the external tests: the hash and the
// names of the files it would serve.
func LoadBundle(fsys fs.FS) (hash string, names []string, err error) {
	b, err := loadBundle(fsys)
	if err != nil {
		return "", nil, err
	}
	return b.hash, b.names, nil
}

// LoosensChange exposes loosensChange to the external tests.
func LoosensChange(before, after rules.Rule) bool { return loosensChange(before, after) }

// DiffLoosens exposes whether diffRules finds a loosening.
func DiffLoosens(base, draft []rules.Rule) bool {
	_, loosens := diffRules(base, draft)
	return loosens
}

// NameOf exposes nameOf to the external tests.
func NameOf(kind string, state json.RawMessage) (string, bool) { return nameOf(kind, state) }
