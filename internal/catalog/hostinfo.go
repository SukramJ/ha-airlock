// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"regexp"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// The host's hardware and network are read through Core's own commands,
// never the Supervisor: Core's Supervisor view passes none of the
// Supervisor's hardware, network or resolution paths
// (components/hassio/http.py:52-67, 401 at :156-158 at core 4bd327bcfb7),
// and every tool reaches Home Assistant under one identity through one
// connection (ADR 0035, O3). Of the resolution centre only what Core files
// as a repair reaches repairs_list_issues: the unhealthy and unsupported
// reasons (components/hassio/coordinator.py:349-381) and the issues whose
// key is in ISSUE_KEYS_FOR_REPAIRS (:150-165, filed at :384-442).
// Both answers are rebuilt from typed keys: what names the device or the
// home on a network, a serial number and every address, is left out.

var (
	// adapterShape is a network adapter's name, as the kernel names it
	// (components/network/util.py:109).
	adapterShape = regexp.MustCompile(`^[A-Za-z0-9_.:@-]{1,64}$`)
	// hardwareAddress is a run of twelve hex digits in an adapter's name:
	// a name can be made of the adapter's hardware address, as
	// "enx001122334455" (unverified on Home Assistant OS).
	hardwareAddress = regexp.MustCompile(`[0-9A-Fa-f]{12,}`)
	// siteShape is a URL's host, a name and an optional port.
	siteShape = regexp.MustCompile(`^[a-z0-9-]{1,63}(?:\.[a-z0-9-]{1,63}){0,8}(?::\d{1,5})?$`)
)

// hardwareItem is one piece of hardware as it leaves
// (components/hardware/models.py:30-59).
type hardwareItem struct {
	Name          *string         `json:"name"`
	Board         *hardwareBoard  `json:"board"`
	ConfigEntries []string        `json:"config_entries"`
	Dongle        *hardwareDongle `json:"dongle"`
	URL           *string         `json:"url"`
}

// hardwareBoard is a board (models.py:30-37).
type hardwareBoard struct {
	HassioBoardID *string `json:"hassio_board_id"`
	Manufacturer  *string `json:"manufacturer"`
	Model         *string `json:"model"`
	Revision      *string `json:"revision"`
}

// hardwareDongle is a USB dongle without its serial number
// (models.py:40-48).
type hardwareDongle struct {
	VID          *string `json:"vid"`
	PID          *string `json:"pid"`
	Manufacturer *string `json:"manufacturer"`
	Description  *string `json:"description"`
}

// shortWord keeps a word of the shape of diagTextShape and counts one
// that is not.
func shortWord(s *string, omitted *int) *string {
	if s == nil || diagTextShape.MatchString(*s) {
		return s
	}
	*omitted++
	return nil
}

// siteOnly keeps of a URL its scheme and host; user, path and query are
// left out and counted.
func siteOnly(s *string, omitted *int) *string {
	if s == nil {
		return nil
	}
	u, err := url.Parse(*s)
	// A host of an address says where the device is on the network.
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || !siteShape.MatchString(u.Host) || net.ParseIP(u.Hostname()) != nil {
		*omitted++
		return nil
	}
	if u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		*omitted++
	}
	site := u.Scheme + "://" + u.Host
	return &site
}

// rebuildHardware makes what leaves of hardware/info.
func rebuildHardware(raw []map[string]json.RawMessage) (json.RawMessage, error) {
	omitted := 0
	items := make([]hardwareItem, 0, len(raw))
	for _, r := range raw {
		for key := range r {
			switch key {
			case "name", "board", "config_entries", "dongle", "url":
			default:
				omitted++
			}
		}
		var in struct {
			Name          *string          `json:"name"`
			Board         *hardwareBoard   `json:"board"`
			ConfigEntries []string         `json:"config_entries"`
			Dongle        *json.RawMessage `json:"dongle"`
			URL           *string          `json:"url"`
		}
		whole, err := json.Marshal(r)
		if err != nil {
			return nil, fmt.Errorf("encode hardware: %w", err)
		}
		if err := json.Unmarshal(whole, &in); err != nil {
			return nil, fmt.Errorf("decode hardware: %w", err)
		}
		item := hardwareItem{Name: shortWord(in.Name, &omitted), URL: siteOnly(in.URL, &omitted)}
		if b := in.Board; b != nil {
			var keys map[string]json.RawMessage
			if json.Unmarshal(r["board"], &keys) == nil {
				for key := range keys {
					switch key {
					case "hassio_board_id", "manufacturer", "model", "revision":
					default:
						omitted++
					}
				}
			}
			item.Board = &hardwareBoard{
				HassioBoardID: shortWord(b.HassioBoardID, &omitted), Manufacturer: shortWord(b.Manufacturer, &omitted),
				Model: shortWord(b.Model, &omitted), Revision: shortWord(b.Revision, &omitted),
			}
		}
		for _, id := range in.ConfigEntries {
			if entryIDShape.MatchString(id) {
				item.ConfigEntries = append(item.ConfigEntries, id)
			} else {
				omitted++
			}
		}
		if in.Dongle != nil && string(*in.Dongle) != "null" {
			var d map[string]json.RawMessage
			if err := json.Unmarshal(*in.Dongle, &d); err != nil {
				return nil, fmt.Errorf("decode dongle: %w", err)
			}
			var dongle hardwareDongle
			if err := json.Unmarshal(*in.Dongle, &dongle); err != nil {
				return nil, fmt.Errorf("decode dongle: %w", err)
			}
			for key := range d {
				switch key {
				case "vid", "pid", "manufacturer", "description":
				default:
					// serial_number (models.py:46) and any key Core adds.
					omitted++
				}
			}
			item.Dongle = &hardwareDongle{
				VID: shortWord(dongle.VID, &omitted), PID: shortWord(dongle.PID, &omitted),
				Manufacturer: shortWord(dongle.Manufacturer, &omitted), Description: shortWord(dongle.Description, &omitted),
			}
		}
		items = append(items, item)
	}
	return encodeResult(struct {
		Hardware []hardwareItem `json:"hardware"`
		Omitted  int            `json:"omitted"`
	}{items, omitted})
}

// hardwareInfo reads what Core's hardware platforms state.
func hardwareInfo() Tool {
	return Tool{
		Name:  "hardware_info",
		Title: "Read the hardware",
		Description: "Returns the hardware Home Assistant's hardware platforms state: the board (maker, model, " +
			"revision), USB dongles (vendor and product id, maker, description) and the config entries that " +
			"use them. A serial number and a link's path are left out and counted in omitted. Empty where no " +
			"platform states hardware." + localOnlyNote,
		Tier: R0, LocalOnly: true,
		Class: rules.Diagnose, Subjects: Subjects{Source: SourceNone},
		Endpoints: []Endpoint{Command("hardware/info")},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			if err := decodeArgs(args, &struct{}{}); err != nil {
				return nil, err
			}
			// components/hardware/websocket_api.py:25-43.
			var answer struct {
				Hardware []map[string]json.RawMessage `json:"hardware"`
			}
			if err := core.Call(ctx, "hardware/info", nil, &answer); err != nil {
				return nil, fmt.Errorf("hardware/info: %w", err)
			}
			return rebuildHardware(answer.Hardware)
		},
	}
}

// networkAdapter is an adapter as it leaves: its name and flags, and how
// many addresses of each family it holds (components/network/models.py:22-31).
type networkAdapter struct {
	Name    string `json:"name"`
	Index   *int   `json:"index"`
	Enabled bool   `json:"enabled"`
	Auto    bool   `json:"auto"`
	Default bool   `json:"default"`
	IPv4    int    `json:"ipv4_addresses"`
	IPv6    int    `json:"ipv6_addresses"`
}

// rebuildNetwork makes what leaves of network.
func rebuildNetwork(raw json.RawMessage) (json.RawMessage, error) {
	var in struct {
		Adapters []struct {
			Name    string            `json:"name"`
			Index   *int              `json:"index"`
			Enabled bool              `json:"enabled"`
			Auto    bool              `json:"auto"`
			Default bool              `json:"default"`
			IPv4    []json.RawMessage `json:"ipv4"`
			IPv6    []json.RawMessage `json:"ipv6"`
		} `json:"adapters"`
		ConfiguredAdapters []string `json:"configured_adapters"`
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, fmt.Errorf("decode network: %w", err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		return nil, fmt.Errorf("decode network: %w", err)
	}
	omitted := 0
	for key := range keys {
		if key != "adapters" && key != "configured_adapters" {
			omitted++
		}
	}
	adapters := make([]networkAdapter, 0, len(in.Adapters))
	for _, a := range in.Adapters {
		if !adapterShape.MatchString(a.Name) {
			omitted++
			continue
		}
		name := hardwareAddress.ReplaceAllString(a.Name, "…")
		if name != a.Name {
			omitted++
		}
		adapters = append(adapters, networkAdapter{
			Name: name, Index: a.Index, Enabled: a.Enabled, Auto: a.Auto, Default: a.Default,
			IPv4: len(a.IPv4), IPv6: len(a.IPv6),
		})
	}
	configured := []string{}
	for _, name := range in.ConfiguredAdapters {
		if adapterShape.MatchString(name) {
			configured = append(configured, hardwareAddress.ReplaceAllString(name, "…"))
		} else {
			omitted++
		}
	}
	return encodeResult(struct {
		Adapters           []networkAdapter `json:"adapters"`
		ConfiguredAdapters []string         `json:"configured_adapters"`
		Omitted            int              `json:"omitted"`
	}{adapters, configured, omitted})
}

// networkInfo reads Core's network adapters.
func networkInfo() Tool {
	return Tool{
		Name:  "network_info",
		Title: "Read the network adapters",
		Description: "Returns Home Assistant's network adapters: each one's name, whether it is enabled, chosen " +
			"automatically and the default, and how many IPv4 and IPv6 addresses it holds; and the adapters " +
			"configured. No address is returned." + localOnlyNote,
		Tier: R0, LocalOnly: true,
		Class: rules.Diagnose, Subjects: Subjects{Source: SourceNone},
		Endpoints: []Endpoint{Command("network")},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			if err := decodeArgs(args, &struct{}{}); err != nil {
				return nil, err
			}
			// Admin only (components/network/websocket.py:25-42).
			var answer json.RawMessage
			if err := core.Call(ctx, "network", nil, &answer); err != nil {
				return nil, fmt.Errorf("network: %w", err)
			}
			return rebuildNetwork(answer)
		},
	}
}
