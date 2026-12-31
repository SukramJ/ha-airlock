// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/SukramJ/ha-airlock/internal/redact"
)

// issue is one repair issue in the fields Core gives it
// (components/repairs/websocket_api.py:101-116 @7cabde12812). Only these
// leave: a field Core adds later is dropped, not passed on unread.
type issue struct {
	BreaksInHAVersion       *string                    `json:"breaks_in_ha_version"`
	Created                 string                     `json:"created"`
	DismissedVersion        *string                    `json:"dismissed_version"`
	Ignored                 bool                       `json:"ignored"`
	Domain                  string                     `json:"domain"`
	IsFixable               bool                       `json:"is_fixable"`
	IssueDomain             *string                    `json:"issue_domain"`
	IssueID                 string                     `json:"issue_id"`
	LearnMoreURL            *string                    `json:"learn_more_url"`
	Severity                string                     `json:"severity"`
	TranslationKey          *string                    `json:"translation_key"`
	TranslationPlaceholders map[string]json.RawMessage `json:"translation_placeholders"`
}

// issueName is what an issue's id and its translation key are written as,
// an entity's id among them. Core takes any string an integration gives
// (helpers/issue_registry.py:663-667 @cdb49efc161): the sql integration puts
// the rendered query into the id (components/sql/util.py:149, :169),
// others a path or a serial number.
var issueName = regexp.MustCompile(`^[a-z0-9_.-]{1,128}$`)

// namesOnly replaces each of the names that is written as none, and returns
// how many it replaced.
func namesOnly(names ...*string) (redactions int) {
	for _, name := range names {
		if name != nil && !issueName.MatchString(*name) {
			*name = redact.Mark
			redactions++
		}
	}
	return redactions
}

// listIssues reads the repair issues, keeps an issue's id and key where they
// are names and of its link the site, and cleans the placeholders with
// redact.LogText: an automation that fails validation raises an issue whose
// placeholder "error" is the humanized validation error
// (components/automation/entity.py:224-236), which quotes the value
// (helpers/validation_errors.py:299 @7cabde12812), as its log line does.
func listIssues(ctx context.Context, core Core) (json.RawMessage, error) {
	var answer struct {
		Issues []issue `json:"issues"`
	}
	if err := core.Call(ctx, "repairs/list_issues", nil, &answer); err != nil {
		return nil, fmt.Errorf("repairs/list_issues: %w", err)
	}
	if answer.Issues == nil {
		answer.Issues = []issue{}
	}
	redactions := 0
	for i := range answer.Issues {
		redactions += namesOnly(&answer.Issues[i].IssueID, answer.Issues[i].TranslationKey)
		answer.Issues[i].LearnMoreURL = siteOnly(answer.Issues[i].LearnMoreURL, &redactions)
		placeholders := answer.Issues[i].TranslationPlaceholders
		for key, raw := range placeholders {
			var text string
			if err := json.Unmarshal(raw, &text); err != nil {
				// Core declares the placeholders as text; anything
				// else is not passed on unread.
				placeholders[key] = json.RawMessage(`"` + redact.Mark + `"`)
				redactions++
				continue
			}
			clean, n := redact.LogText("", text)
			redactions += n
			b, err := json.Marshal(clean)
			if err != nil {
				return nil, fmt.Errorf("encode placeholder: %w", err)
			}
			placeholders[key] = b
		}
	}
	out, err := json.Marshal(struct {
		Issues     []issue `json:"issues"`
		Redactions int     `json:"redactions"`
	}{answer.Issues, redactions})
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return out, nil
}
