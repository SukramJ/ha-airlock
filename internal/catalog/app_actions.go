// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// The App actions of ADR 0019: starting, stopping and restarting one App
// through Core's services hassio.app_start, app_stop and app_restart,
// which take the data {app: slug} and nothing else
// (components/hassio/services.py:97-99, :212-233 @7cabde12812). Each is a
// system action (decision 13): the subject is the App by its slug
// (decision 5), every call waits for an approval, and ha-airlock's own App
// is refused before the rules (decision 6).

// appSlugShape is the slug Core's service schema admits
// (components/hassio/services.py:77, :97-99 @7cabde12812), bounded.
var appSlugShape = regexp.MustCompile(`^[-_.A-Za-z0-9]{1,128}$`)

// selfWord is the word by which the Supervisor names the App that asks
// (supervisor/api/apps.py:172-176 @0097bc7). Core's pattern admits it; the
// tool refuses it by shape, and the gate refuses it as the own App.
const selfWord = "self"

// appAction is one of the three App services.
type appAction struct {
	name, service, title string
	form                 phrase.Form
	// description says what the tool does, before the words all three share.
	description string
}

func appActionTools() []Tool {
	actions := []appAction{
		{
			name: "app_start", service: "app_start", title: "Start an App", form: phrase.StartApp,
			description: "Starts one App (add-on) of the Supervisor, named by its slug as app_list gives it. " +
				"The Supervisor writes the App's stored options before it starts the container and refuses a start " +
				"over options that are no longer valid.",
		},
		{
			name: "app_stop", service: "app_stop", title: "Stop an App", form: phrase.StopApp,
			description: "Stops one App (add-on) of the Supervisor, named by its slug as app_list gives it. " +
				"What the App serves stops with it, until it is started again; an App set to start on boot starts " +
				"again when the host restarts.",
		},
		{
			name: "app_restart", service: "app_restart", title: "Restart an App", form: phrase.RestartApp,
			description: "Restarts one App (add-on) of the Supervisor, named by its slug as app_list gives it. " +
				"What the App serves is gone until it is back.",
		},
	}
	tools := make([]Tool, 0, len(actions))
	for _, a := range actions {
		tools = append(tools, appActionTool(a))
	}
	return tools
}

func appActionTool(a appAction) Tool {
	return Tool{
		Name:  a.name,
		Title: a.title,
		Description: a.description + " Home Assistant answers once the Supervisor has done it; an App that " +
			"takes longer than the tool's time ends with its outcome unknown, and app_list shows the App's state " +
			"where its running sensor is enabled. ha-airlock's own App is refused. Every call waits for an " +
			"administrator's approval, unless a work session covers it, and cannot be undone.",
		Tier:      R3,
		InSession: true,
		Class:     rules.SystemApp,
		Subjects: Subjects{Source: SourceNamed, Of: rules.TargetApp, Named: func(args json.RawMessage) ([]string, error) {
			slug, err := appSlugOf(args)
			if err != nil {
				return nil, err
			}
			return []string{slug}, nil
		}},
		Endpoints: []Endpoint{Service("hassio", a.service)},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "app": {"type": "string", "pattern": "^[-_.A-Za-z0-9]{1,128}$", "description": "The App's slug, as app_list gives it."}
  },
  "required": ["app"],
  "additionalProperties": false
}`),
		Act: func(args json.RawMessage, _ Facts) (Action, error) {
			slug, err := appSlugOf(args)
			if err != nil {
				return Action{}, err
			}
			return Action{Sentence: phrase.Sentence{Form: a.form, Object: slug}, Entities: []string{slug}}, nil
		},
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			return runAppAction(ctx, core, a, args)
		},
	}
}

// appSlugOf reads the one argument of an App action: a slug of the shape
// Core admits, never the word that names the App that asks.
func appSlugOf(args json.RawMessage) (string, error) {
	var in struct {
		App string `json:"app"`
	}
	if err := decodeArgs(args, &in); err != nil {
		return "", err
	}
	if !appSlugShape.MatchString(in.App) {
		return "", errors.New("app must be an App's slug: letters, digits, '-', '_' and '.'")
	}
	if strings.EqualFold(in.App, selfWord) {
		return "", errors.New("app must be an App's slug, not self")
	}
	return in.App, nil
}

func runAppAction(ctx context.Context, core Core, a appAction, args json.RawMessage) (json.RawMessage, error) {
	slug, err := appSlugOf(args)
	if err != nil {
		return nil, err
	}
	params := struct {
		Domain      string            `json:"domain"`
		Service     string            `json:"service"`
		ServiceData map[string]string `json:"service_data"`
	}{Domain: "hassio", Service: a.service, ServiceData: map[string]string{"app": slug}}
	// Core's handler awaits the Supervisor and answers once it is done
	// (components/hassio/services.py:218-228 @7cabde12812).
	var answer json.RawMessage
	if err := core.Call(ctx, "call_service", params, &answer); err != nil {
		// Core's refusal carries the Supervisor's message
		// (services.py:225-228). For a start that message can quote the
		// App's options, a password among them: the Supervisor writes the
		// options first and its refusal of invalid ones holds voluptuous'
		// account of the values (supervisor/apps/app.py:1131-1150,
		// exceptions.py:1030 @0097bc7). The client is told the code; the
		// reason is in the Supervisor's log.
		var refused *hacore.CommandError
		if errors.As(err, &refused) {
			return nil, fmt.Errorf("call_service hassio.%s: Home Assistant refused it (%s); the Supervisor's log says why",
				a.service, refused.Code)
		}
		return nil, fmt.Errorf("call_service hassio.%s: %w", a.service, err)
	}
	return json.Marshal(struct {
		App  string `json:"app"`
		Done string `json:"done"`
	}{App: slug, Done: strings.TrimPrefix(a.service, "app_")})
}
