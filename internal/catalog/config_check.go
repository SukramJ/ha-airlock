// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// checkConfigPath is Core's check of the configuration on disk: an
// administrator's POST without a body (components/config/core.py:27-47
// @7cabde12812), as the frontend sends it (src/data/core.ts:39-40, the
// answer's shape :19-23 @b92b7af).
const checkConfigPath = "/api/config/core/check_config"

// configCheck runs Core's check of the configuration files (ADR 0020,
// decision 10). It writes nothing, but it is not free of effect: Core loads
// every integration the files name to check it, and installs what such an
// integration requires and is missing, as the button in Home Assistant's
// developer tools does. The description says so, so that the owner reads
// it beside the rule that allows it.
func configCheck() Tool {
	return Tool{
		Name:  "config_check",
		Title: "Check the configuration",
		Description: "Runs Home Assistant's check of its configuration files, as the button in its developer " +
			"tools does, and returns whether they are valid, with Core's errors and warnings. Each message keeps " +
			"where the error stands (the integration, the file, the line, the path of keys); what it quotes of " +
			"the configuration is replaced, so read the file at that line with config_file_read. It writes no " +
			"file, but Core loads every integration the files name to check it and installs what such an " +
			"integration requires and is missing.",
		Tier:  R0,
		Class: rules.Diagnose, Subjects: Subjects{Source: SourceNone},
		Endpoints:   []Endpoint{REST(http.MethodPost, checkConfigPath)},
		InputSchema: json.RawMessage(`{"type": "object", "properties": {}, "additionalProperties": false}`),
		Cleans:      true,
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			if err := decodeArgs(args, &struct{}{}); err != nil {
				return nil, err
			}
			var answer struct {
				Result   string  `json:"result"`
				Errors   *string `json:"errors"`
				Warnings *string `json:"warnings"`
			}
			if err := core.Do(ctx, http.MethodPost, checkConfigPath, "", nil, &answer); err != nil {
				return nil, fmt.Errorf("check_config: %w", err)
			}
			if answer.Result != "valid" && answer.Result != "invalid" {
				return nil, fmt.Errorf("check_config: Core answered the result %q", answer.Result)
			}
			out := checkResult{Result: answer.Result}
			out.Errors, out.Redactions = checkMessages(answer.Errors, 0)
			out.Warnings, out.Redactions = checkMessages(answer.Warnings, out.Redactions)
			return json.Marshal(out)
		},
	}
}

// checkResult is what config_check returns: Core's answer with its messages
// rebuilt by redact.CheckConfig, and how many parts of them were replaced.
type checkResult struct {
	Result     string  `json:"result"`
	Errors     *string `json:"errors"`
	Warnings   *string `json:"warnings"`
	Redactions int     `json:"redactions"`
}

// checkMessages rebuilds Core's messages, if there are any, and adds the
// parts it replaced to count.
func checkMessages(messages *string, count int) (clean *string, total int) {
	if messages == nil {
		return nil, count
	}
	rebuilt, n := redact.CheckConfig(*messages)
	return &rebuilt, count + n
}
