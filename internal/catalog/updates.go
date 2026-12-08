// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"

	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// The update of ADR 0019: installing the latest version of an App or of
// Core through Core's entity service update.install, a system action
// (decision 13) whose subject is the update entity (decision 5).
//
// Which updates (decision 7): an entity of the platform hassio on an
// App's device, or on Core's. The Supervisor's update, the OS's, and the
// update entity of any other integration are refused here, whatever the
// rules: the Supervisor replaces itself under the call, an OS update takes
// effect only at the next reboot of the host, and another integration's
// install is firmware or code the owner did not see.
//
// Backup and version (decision 9): no version is ever sent, and a backup
// is always asked for; both kinds of entity offer it
// (components/hassio/update.py:109-114, :429-433 @7cabde12812).

const (
	// coreModel and coreIdentifier name Core's device: the identifier
	// ("hassio", "core") (components/hassio/entity.py:214 @7cabde12812) and
	// the model (hassio/const.py:258), also measured on the test instance
	// (ADR 0019, M1).
	coreModel      = "Home Assistant Core"
	coreIdentifier = "core"
	// featureBackup is UpdateEntityFeature.BACKUP
	// (components/update/const.py:34-41 @7cabde12812).
	featureBackup = 8
)

// versionShape is a version said in the approval: Home Assistant's text,
// an App's version among it written by its author, so only the characters
// a version takes, bounded.
var versionShape = regexp.MustCompile(`^[0-9A-Za-z][-0-9A-Za-z.+_~]{0,63}$`)

// updateEntityShape is an update entity's id.
var updateEntityShape = regexp.MustCompile(`^update\.[a-z0-9_]{1,250}$`)

func updateInstall() Tool {
	return Tool{
		Name:  "update_install",
		Title: "Install an update",
		Description: "Installs the latest version of one App (add-on) or of Home Assistant Core, named by its update " +
			"entity as update_list gives it. Home Assistant makes a backup first: of the App alone, after which it " +
			"deletes the App's older update backups beyond the number it keeps; for Core, with the settings stored " +
			"in Home Assistant where they are set. No version can be chosen: the Supervisor installs its latest, and " +
			"an approval names the versions as Home Assistant last read them. The Supervisor's and the operating system's updates, and every " +
			"other integration's, are refused, and so is an entity without an update available. An App's update " +
			"answers once it is installed; one that takes longer than the tool's time, and every update of Core, " +
			"ends with its outcome unknown, and update_list shows what is installed. ha-airlock's own App is " +
			"refused. Every call waits for an administrator's approval and cannot be undone.",
		Tier:  R3,
		Class: rules.SystemUpdate,
		Subjects: Subjects{Source: SourceNamed, Of: rules.TargetEntity, Named: func(args json.RawMessage) ([]string, error) {
			id, err := updateEntityOf(args)
			if err != nil {
				return nil, err
			}
			return []string{id}, nil
		}},
		Endpoints: []Endpoint{Service("update", "install")},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "entity_id": {"type": "string", "pattern": "^update\\.[a-z0-9_]{1,250}$", "description": "The update entity, as update_list gives it."}
  },
  "required": ["entity_id"],
  "additionalProperties": false
}`),
		Reads: Update,
		Act: func(args json.RawMessage, facts Facts) (Action, error) {
			id, err := updateEntityOf(args)
			if err != nil {
				return Action{}, err
			}
			sentence, err := installSentence(id, facts.Update)
			if err != nil {
				return Action{}, err
			}
			return Action{Sentence: sentence, Entities: []string{id}}, nil
		},
		Handler: runInstall,
	}
}

// updateEntityOf reads the one argument of update_install.
func updateEntityOf(args json.RawMessage) (string, error) {
	var in struct {
		EntityID string `json:"entity_id"`
	}
	if err := decodeArgs(args, &in); err != nil {
		return "", err
	}
	if !updateEntityShape.MatchString(in.EntityID) {
		return "", errors.New("entity_id must be an update entity")
	}
	return in.EntityID, nil
}

// installSentence states the install of the update the gate read, or
// refuses one this tool does not install.
func installSentence(id string, u *UpdateFact) (phrase.Sentence, error) {
	if u == nil || u.Entity != id {
		return phrase.Sentence{}, errors.New("the update entity was not read")
	}
	if u.Platform != "hassio" {
		return phrase.Sentence{}, fmt.Errorf("%s is not an update of the Supervisor's integration: only an App's or Core's update is installed", id)
	}
	var form phrase.Form
	slug := ""
	switch {
	case u.Model == appModel && u.HassioID != "":
		form, slug = phrase.UpdateApp, u.HassioID
		if !appSlugShape.MatchString(slug) {
			return phrase.Sentence{}, fmt.Errorf("%s lies on an App whose slug is not one Core admits", id)
		}
	case u.Model == coreModel && u.HassioID == coreIdentifier:
		form = phrase.UpdateCore
	default:
		return phrase.Sentence{}, fmt.Errorf("%s is neither an App's nor Core's update: the Supervisor and the operating system are not updated here", id)
	}
	// Core installs wherever the two versions differ, an older latest
	// version too (components/update/services.py:24-33 @7cabde12812): the
	// operating system's entity on the test instance, installed
	// 19.0.dev20261022 and latest 18.5.rc1, state off, was installed by it
	// (ADR 0019, M3). Here only the state Core sets where the latest
	// version is newer and not skipped (components/update/entity.py:322-355)
	// counts as an update available. Core sets it where the latest version
	// is newer, and also wherever two versions it cannot compare differ
	// (entity.py:333-337): the approval names both, so the owner sees an
	// older one.
	if u.State != "on" {
		return phrase.Sentence{}, fmt.Errorf("%s has no update available", id)
	}
	if u.InProgress {
		return phrase.Sentence{}, fmt.Errorf("%s is already installing", id)
	}
	if u.Features&featureBackup == 0 {
		return phrase.Sentence{}, fmt.Errorf("%s offers no backup before its update", id)
	}
	if !versionShape.MatchString(u.Installed) || !versionShape.MatchString(u.Latest) {
		return phrase.Sentence{}, fmt.Errorf("%s carries a version that cannot be stated", id)
	}
	return phrase.Sentence{Form: form, Object: slug, From: u.Installed, To: u.Latest}, nil
}

func runInstall(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	id, err := updateEntityOf(args)
	if err != nil {
		return nil, err
	}
	params := struct {
		Domain      string              `json:"domain"`
		Service     string              `json:"service"`
		Target      map[string][]string `json:"target"`
		ServiceData map[string]bool     `json:"service_data"`
	}{Domain: "update", Service: "install", Target: map[string][]string{"entity_id": {id}}, ServiceData: map[string]bool{"backup": true}}
	// call_service answers once the service has run
	// (components/websocket_api/commands.py:366 @7cabde12812): for an App
	// after its backup and install, measured at about 15 s; Core closes the
	// connection when it stops for its update and answers nothing (ADR
	// 0019, M2, M3). Core carries an install on when the caller's
	// connection is gone (M2), so an answer the tool's time cuts short is
	// an outcome unknown (ADR 0016), never a failure.
	var answer json.RawMessage
	if err := core.Call(ctx, "call_service", params, &answer); err != nil {
		// Core's refusal of an App's update carries the Supervisor's
		// message (components/hassio/update_helper.py), whose text this
		// server has not read: as for the App actions, the client is told
		// the code, and the reason is in Home Assistant's log.
		var refused *hacore.CommandError
		if errors.As(err, &refused) {
			return nil, fmt.Errorf("call_service update.install: Home Assistant refused it (%s); its log says why", refused.Code)
		}
		return nil, fmt.Errorf("call_service update.install: %w", err)
	}
	return json.Marshal(struct {
		EntityID string `json:"entity_id"`
		Done     string `json:"done"`
	}{EntityID: id, Done: "installed"})
}
