// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Command ha-airlock-secrets searches the folder it runs in for a
// secrets.yaml that includes other files and answers with one word
// (ADR 0021). The server runs it before every file read. It takes no
// argument and no input, opens no connection, and is the only program in
// the image that the App's AppArmor profile lets read a secrets.yaml: the
// server that faces the network cannot (ADR 0020, decision 4).
package main

import (
	"context"
	"os"

	"github.com/SukramJ/ha-airlock/internal/hafiles"
)

func main() {
	if _, err := os.Stdout.WriteString(hafiles.Answer(context.Background(), ".")); err != nil {
		os.Exit(1)
	}
}
