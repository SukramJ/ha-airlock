// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package resolve

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Apps lists the installed Apps by slug and name, sorted by name, without
// the one whose slug is own. An App is the device of the App model with the
// identifier ("hassio", slug), as Registries places it; its name is the
// owner's for the device, else the App's.
func Apps(ctx context.Context, core Core, own string) ([]Name, error) {
	var devices []struct {
		Identifiers [][]json.RawMessage `json:"identifiers"`
		Model       *string             `json:"model"`
		Name        *string             `json:"name"`
		NameByUser  *string             `json:"name_by_user"`
	}
	if err := core.Call(ctx, "config/device_registry/list", nil, &devices); err != nil {
		return nil, fmt.Errorf("config/device_registry/list: %w", err)
	}
	var out []Name
	for i := range devices {
		d := &devices[i]
		if d.Model == nil || *d.Model != appModel {
			continue
		}
		app := Name{}
		for _, ident := range d.Identifiers {
			var domain, slug string
			if len(ident) == 2 && json.Unmarshal(ident[0], &domain) == nil && domain == "hassio" && json.Unmarshal(ident[1], &slug) == nil {
				app.ID = slug
			}
		}
		if app.ID == "" || app.ID == own {
			continue
		}
		switch {
		case d.NameByUser != nil && *d.NameByUser != "":
			app.Name = *d.NameByUser
		case d.Name != nil:
			app.Name = *d.Name
		}
		out = append(out, app)
	}
	slices.SortFunc(out, func(a, b Name) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.ID, b.ID))
	})
	return out, nil
}
