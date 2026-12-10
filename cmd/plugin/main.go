// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The semrel Authors

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	plugin "github.com/SemRels/analyzer-conventional/internal/plugin"
)

func main() {
	os.Exit(run(os.Stdout, os.Stderr, os.Getenv))
}

func run(stdout, stderr io.Writer, getenv func(string) string) int {
	dryRun := getenv("SEMREL_DRY_RUN") == "true"
	if dryRun {
		_, _ = fmt.Fprintf(stderr, "plugin_schema_version=%d\n", plugin.PluginSchemaVersion)
	}

	raw := getenv("SEMREL_COMMITS")

	var commits []string
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &commits); err != nil {
			_, _ = fmt.Fprintln(stderr, "analyzer-conventional: invalid SEMREL_COMMITS JSON:", err)
			return 1
		}
	}

	result := plugin.New().Analyze(commits)
	result.PluginSchemaVersion = plugin.PluginSchemaVersion

	if dryRun {
		_, _ = fmt.Fprintf(stderr, "[dry-run] analyzer-conventional: decision=%s (%s)\n", result.Bump, result.Reason)
	}

	if err := json.NewEncoder(stdout).Encode(result); err != nil {
		_, _ = fmt.Fprintln(stderr, "analyzer-conventional:", err)
		return 1
	}

	return 0
}
