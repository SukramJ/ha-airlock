// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"strings"
	"testing"
)

// hardware/info as Core answers it (components/hardware/websocket_api.py:25-43,
// models.py:31-59), with a serial number, a link with a path and query,
// and a key Core might add with an address in it.
const secretHardware = `{"hardware":[
 {"name":"Home Assistant Yellow","board":{"hassio_board_id":"yellow","manufacturer":"homeassistant","model":"yellow","revision":null,"serial":"sec-board"},
  "config_entries":["01JABCDEFGHJKMNPQRSTVWXYZ0"],"dongle":null,"url":"https://yellow.home-assistant.io/sec-path?sec-query"},
 {"name":"SkyConnect","board":null,"config_entries":[],"dongle":{"vid":"10C4","pid":"EA60","serial_number":"sec-serial",
  "manufacturer":"Nabu Casa","description":"SkyConnect v1.0"},"url":"http://192.168.1.20:8080","added":"sec-192.168.1.20"}]}`

// hardware_info leaves out a dongle's serial number, a link's path and
// query, and a key it does not know (ADR 0035, S2). The control: the
// board, the dongle's ids and the link's site leave.
func TestHardwareInfoBlanksASerialNumber(t *testing.T) {
	t.Parallel()
	out, core := runAnswered(t, "hardware_info", `{}`, secretHardware)
	if len(core.sent) != 1 || core.sent[0] != "hardware/info" {
		t.Fatalf("sent %v", core.sent)
	}
	if strings.Contains(out, "sec-") || strings.Contains(out, "192.168") {
		t.Fatalf("a secret left: %s", out)
	}
	for _, want := range []string{`"hassio_board_id":"yellow"`, `"vid":"10C4"`, `"pid":"EA60"`, `"url":"https://yellow.home-assistant.io"`, `"omitted":5`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s: %s", want, out)
		}
	}
}

// network as Core answers it (components/network/websocket.py:25-42,
// models.py:6-31).
const secretNetwork = `{"adapters":[
 {"name":"enx001122aabbcc","index":3,"enabled":false,"auto":false,"default":false,"ipv4":[],"ipv6":[]},
 {"name":"end0","index":2,"enabled":true,"auto":true,"default":true,
  "ipv4":[{"address":"sec-192.168.1.20","network_prefix":24}],
  "ipv6":[{"address":"sec-fe80::1","flowinfo":0,"scope_id":2,"network_prefix":64},{"address":"sec-2001:db8::1","flowinfo":0,"scope_id":0,"network_prefix":64}]}],
 "configured_adapters":["end0"],"added":"sec-x"}`

// network_info returns no address, only how many of each family an
// adapter holds (ADR 0035, S2). The control: the adapter's name, flags
// and counts leave.
func TestNetworkInfoBlanksEveryAddress(t *testing.T) {
	t.Parallel()
	out, core := runAnswered(t, "network_info", `{}`, secretNetwork)
	if len(core.sent) != 1 || core.sent[0] != "network" {
		t.Fatalf("sent %v", core.sent)
	}
	if strings.Contains(out, "sec-") || strings.Contains(out, "001122aabbcc") {
		t.Fatalf("a secret left: %s", out)
	}
	want := `{"adapters":[{"name":"enx…","index":3,"enabled":false,"auto":false,"default":false,"ipv4_addresses":0,"ipv6_addresses":0},{"name":"end0","index":2,"enabled":true,"auto":true,"default":true,"ipv4_addresses":1,"ipv6_addresses":2}],"configured_adapters":["end0"],"omitted":2}`
	if out != want {
		t.Fatalf("got %s, want %s", out, want)
	}
}
