// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"crypto/sha1" //nolint:gosec // git's blob id, compared, not trusted
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// flatTable writes reproduceTable as one line per state, value and
// attribute, sorted, so that a copy can be compared line by line.
func flatTable() []string {
	var out []string
	null := map[nullRule]string{nullCalls: "calls", nullSkips: "skips", nullOmits: "omits"}
	for domain, row := range reproduceTable {
		if len(row.states) == 0 && row.value == nil && len(row.attributes) == 0 {
			out = append(out, domain+" (forwards)")
		}
		for state, services := range row.states {
			out = append(out, domain+" state "+state+" -> "+strings.Join(services, " "))
		}
		if row.value != nil {
			line := domain + " every state -> " + row.value.service + " " + row.value.key
			if row.value.decimal {
				line += " decimal"
			}
			if row.value.digits {
				line += " digits"
			}
			if row.value.moment {
				line += " by its form"
			}
			out = append(out, line)
		}
		for name, a := range row.attributes {
			line := domain + " ." + name + " -> " + a.service + " " + a.key + " null " + null[a.null]
			if len(a.instead) > 0 {
				line += " instead " + strings.Join(a.instead, " ")
			}
			if a.answered {
				line += " answered"
			}
			if a.onOff {
				line += " on/off"
			}
			if a.unbounded {
				line += " unbounded"
			}
			out = append(out, line)
		}
	}
	slices.Sort(out)
	return out
}

// The table is a copy of Core's 25 reproduce platforms at 4bd327bcfb7,
// each line read in its file (reproduce.go cites them): one state, one
// attribute or one service left out would pass a scene entry to a
// service unread.
func TestSceneReproduceTableIsCores(t *testing.T) {
	t.Parallel()
	want := coreReproduce
	if got := flatTable(); !slices.Equal(got, want) {
		for _, line := range got {
			if !slices.Contains(want, line) {
				t.Errorf("not in Core's copy: %s", line)
			}
		}
		for _, line := range want {
			if !slices.Contains(got, line) {
				t.Errorf("missing from the table: %s", line)
			}
		}
	}
}

// coreReproduce is the copy TestSceneReproduceTableIsCores holds the
// table to.
var coreReproduce = []string{
	"alarm_control_panel state armed_away -> alarm_control_panel.alarm_arm_away",
	"alarm_control_panel state armed_custom_bypass -> alarm_control_panel.alarm_arm_custom_bypass",
	"alarm_control_panel state armed_home -> alarm_control_panel.alarm_arm_home",
	"alarm_control_panel state armed_night -> alarm_control_panel.alarm_arm_night",
	"alarm_control_panel state armed_vacation -> alarm_control_panel.alarm_arm_vacation",
	"alarm_control_panel state disarmed -> alarm_control_panel.alarm_disarm",
	"alarm_control_panel state triggered -> alarm_control_panel.alarm_trigger",
	"alert state off -> alert.turn_off",
	"alert state on -> alert.turn_on",
	"automation state off -> automation.turn_off",
	"automation state on -> automation.turn_on",
	"climate .fan_mode -> climate.set_fan_mode fan_mode null skips",
	"climate .humidity -> climate.set_humidity humidity null omits",
	"climate .preset_mode -> climate.set_preset_mode preset_mode null skips",
	"climate .swing_horizontal_mode -> climate.set_swing_horizontal_mode swing_horizontal_mode null skips",
	"climate .swing_mode -> climate.set_swing_mode swing_mode null skips",
	"climate .target_temp_high -> climate.set_temperature target_temp_high null skips",
	"climate .target_temp_low -> climate.set_temperature target_temp_low null skips",
	"climate .temperature -> climate.set_temperature temperature null skips",
	"climate state auto -> climate.set_hvac_mode",
	"climate state cool -> climate.set_hvac_mode",
	"climate state dry -> climate.set_hvac_mode",
	"climate state fan_only -> climate.set_hvac_mode",
	"climate state heat -> climate.set_hvac_mode",
	"climate state heat_cool -> climate.set_hvac_mode",
	"climate state off -> climate.set_hvac_mode",
	"counter every state -> counter.set_value value digits",
	"cover .current_position -> cover.set_cover_position position null skips instead cover.open_cover cover.close_cover",
	"cover .current_tilt_position -> cover.set_cover_tilt_position tilt_position null skips instead cover.open_cover_tilt cover.close_cover_tilt",
	"cover state closed -> cover.close_cover cover.set_cover_position cover.close_cover_tilt cover.set_cover_tilt_position",
	"cover state closing -> cover.close_cover cover.set_cover_position cover.close_cover_tilt cover.set_cover_tilt_position",
	"cover state open -> cover.open_cover cover.set_cover_position cover.open_cover_tilt cover.set_cover_tilt_position",
	"cover state opening -> cover.open_cover cover.set_cover_position cover.open_cover_tilt cover.set_cover_tilt_position",
	"fan .direction -> fan.set_direction direction null calls",
	"fan .oscillating -> fan.oscillate oscillating null calls",
	"fan .percentage -> fan.set_percentage percentage null skips",
	"fan .preset_mode -> fan.set_preset_mode preset_mode null skips",
	"fan state off -> fan.turn_off",
	"fan state on -> fan.turn_on",
	"group (forwards)",
	"humidifier .humidity -> humidifier.set_humidity humidity null calls",
	"humidifier .mode -> humidifier.set_mode mode null calls",
	"humidifier state off -> humidifier.turn_off",
	"humidifier state on -> humidifier.turn_on",
	"input_boolean state off -> input_boolean.turn_off",
	"input_boolean state on -> input_boolean.turn_on",
	"input_datetime every state -> input_datetime.set_datetime datetime by its form",
	"input_number every state -> input_number.set_value value decimal",
	"input_select .options -> input_select.set_options options null calls answered",
	"input_select every state -> input_select.select_option option",
	"input_text every state -> input_text.set_value value",
	"light .brightness -> light.turn_on brightness null skips",
	"light .color_temp_kelvin -> light.turn_on color_temp_kelvin null skips",
	"light .effect -> light.turn_on effect null skips",
	"light .hs_color -> light.turn_on hs_color null skips",
	"light .rgb_color -> light.turn_on rgb_color null skips",
	"light .rgbw_color -> light.turn_on rgbw_color null skips",
	"light .rgbww_color -> light.turn_on rgbww_color null skips",
	"light .xy_color -> light.turn_on xy_color null skips",
	"light state off -> light.turn_off",
	"light state on -> light.turn_on",
	"lock state locked -> lock.lock",
	"lock state locking -> lock.lock",
	"lock state open -> lock.open",
	"lock state opening -> lock.open",
	"lock state unlocked -> lock.unlock",
	"lock state unlocking -> lock.unlock",
	"media_player .is_volume_muted -> media_player.volume_mute is_volume_muted null calls",
	"media_player .media_content_id -> media_player.play_media media_content_id null calls",
	"media_player .media_content_type -> media_player.play_media media_content_type null calls",
	"media_player .sound_mode -> media_player.select_sound_mode sound_mode null calls",
	"media_player .source -> media_player.select_source source null calls",
	"media_player .volume_level -> media_player.volume_set volume_level null calls",
	"media_player state buffering -> media_player.turn_on media_player.media_play",
	"media_player state idle -> media_player.turn_on media_player.media_stop",
	"media_player state off -> media_player.turn_off",
	"media_player state on -> media_player.turn_on",
	"media_player state paused -> media_player.turn_on media_player.media_pause",
	"media_player state playing -> media_player.turn_on media_player.media_play",
	"number every state -> number.set_value value decimal",
	"remote state off -> remote.turn_off",
	"remote state on -> remote.turn_on",
	"select every state -> select.select_option option",
	"switch state off -> switch.turn_off",
	"switch state on -> switch.turn_on",
	"text every state -> text.set_value value",
	"timer .duration -> timer.start duration null calls",
	"timer state active -> timer.start",
	"timer state idle -> timer.cancel",
	"timer state paused -> timer.pause",
	"vacuum .fan_speed -> vacuum.set_fan_speed fan_speed null calls",
	"vacuum state cleaning -> vacuum.start",
	"vacuum state docked -> vacuum.return_to_base",
	"vacuum state idle -> vacuum.stop",
	"vacuum state paused -> vacuum.pause",
	"vacuum state returning -> vacuum.return_to_base",
	"water_heater .away_mode -> water_heater.set_away_mode away_mode null skips on/off",
	"water_heater .temperature -> water_heater.set_temperature temperature null skips unbounded",
	"water_heater state eco -> water_heater.set_operation_mode",
	"water_heater state electric -> water_heater.set_operation_mode",
	"water_heater state gas -> water_heater.set_operation_mode",
	"water_heater state heat_pump -> water_heater.set_operation_mode",
	"water_heater state high_demand -> water_heater.set_operation_mode",
	"water_heater state off -> water_heater.turn_off",
	"water_heater state on -> water_heater.turn_on",
	"water_heater state performance -> water_heater.set_operation_mode",
}

// The 25 reproduce files of Core are the ones the table was read from:
// their git blob ids at the pin are in testdata/core-reproduce.pin, and a
// changed file, or a 26th, fails here when HA_CORE_DIR names a checkout
// of Core (the pin bump reads them anew). The entity platforms without
// the file are the table's unreproduced. CI has no checkout: skipped.
func TestCoreReproduceFilesAreThePinned(t *testing.T) {
	t.Parallel()
	dir := os.Getenv("HA_CORE_DIR")
	if dir == "" {
		t.Skip("HA_CORE_DIR names no checkout of Home Assistant Core")
	}
	pinned, err := os.ReadFile(filepath.Join("testdata", "core-reproduce.pin"))
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "homeassistant", "components", "*", "reproduce_state.py"))
	if err != nil {
		t.Fatal(err)
	}
	lines := make([]string, 0, len(files))
	domains := make([]string, 0, len(files))
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		domain := filepath.Base(filepath.Dir(f))
		domains = append(domains, domain)
		lines = append(lines, blobID(raw)+" "+domain)
	}
	slices.Sort(lines)
	if got := strings.Join(lines, "\n") + "\n"; got != string(pinned) {
		t.Errorf("Core's reproduce files differ from the pin; read the changed ones and update the table and the pin:\n%s", got)
	}
	slices.Sort(domains)
	tabled := make([]string, 0, len(reproduceTable))
	for domain := range reproduceTable {
		tabled = append(tabled, domain)
	}
	slices.Sort(tabled)
	if !slices.Equal(domains, tabled) {
		t.Errorf("Core's reproduce domains %v, the table's %v", domains, tabled)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "homeassistant", "generated", "entity_platforms.py"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`(?m)^\s+[A-Z_]+ = "([a-z_]+)"$`).FindAllStringSubmatch(string(raw), -1) {
		platform := m[1]
		if _, ok := reproduceTable[platform]; ok || platform == "scene" {
			continue
		}
		if !slices.Contains(unreproduced, platform) {
			t.Errorf("the entity platform %s has no reproduce file and is not in unreproduced", platform)
		}
	}
}

// blobID is git's id of a blob of raw.
func blobID(raw []byte) string {
	h := sha1.New() //nolint:gosec // git's blob id
	fmt.Fprintf(h, "blob %s\x00", strconv.Itoa(len(raw)))
	h.Write(raw)
	return hex.EncodeToString(h.Sum(nil))
}
