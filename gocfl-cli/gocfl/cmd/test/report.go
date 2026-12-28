// Copyright 2022-2026 University Library Basel
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package test

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"emperror.dev/errors"
)

func WriteMarkdownReport(reportPath string, meta ReportMeta, results []Result, passed, failed, skipped int) error {
	content := FormatMarkdownReport(meta, results, passed, failed, skipped)
	if dir := filepath.Dir(reportPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return errors.Wrapf(err, "cannot create report directory '%s'", dir)
		}
	}
	if err := os.WriteFile(reportPath, []byte(content), 0o644); err != nil {
		return errors.Wrapf(err, "cannot write report file '%s'", reportPath)
	}
	return nil
}

func FormatMarkdownReport(meta ReportMeta, results []Result, passed, failed, skipped int) string {
	var b strings.Builder
	overall := "PASS"
	if failed > 0 {
		overall = "FAIL"
	}

	b.WriteString("# OCFL Fixture Test Report\n\n")
	b.WriteString("## Overview\n\n")
	b.WriteString("| Property | Value |\n")
	b.WriteString("| --- | --- |\n")
	fmt.Fprintf(&b, "| Overall status | **%s** |\n", overall)
	fmt.Fprintf(&b, "| Generated (UTC) | `%s` |\n", meta.GeneratedAt.Format(time.RFC3339))
	fmt.Fprintf(&b, "| Source | `%s` |\n", escapeMarkdownCell(meta.Source))
	fmt.Fprintf(&b, "| Source type | `%s` |\n", meta.SourceType)
	fmt.Fprintf(&b, "| Platform | `%s` |\n", meta.Platform)
	fmt.Fprintf(&b, "| Go version | `%s` |\n", meta.GoVersion)
	contentMode := "enabled"
	if meta.SkipContent {
		contentMode = "skipped"
	}
	fmt.Fprintf(&b, "| Content tests | %s |\n", contentMode)
	if meta.Filter != "" {
		fmt.Fprintf(&b, "| Filter | `%s` |\n", escapeMarkdownCell(meta.Filter))
	}
	b.WriteString("\n")

	if meta.WindowsWarn {
		b.WriteString("> **Note:** Tests ran against a local Windows directory. If fixtures were checked out with Git `core.autocrlf=true`, text file checksum mismatches may occur. For byte-exact reference runs, use Linux/WSL with `core.autocrlf=false` or a GitHub `.zip` archive.\n\n")
	}

	b.WriteString("## Summary\n\n")
	b.WriteString("| Total | Passed | Failed | Skipped |\n")
	b.WriteString("| ---: | ---: | ---: | ---: |\n")
	fmt.Fprintf(&b, "| %d | %d | %d | %d |\n\n", passed+failed+skipped, passed, failed, skipped)

	type groupCounts struct {
		key     string
		passed  int
		failed  int
		skipped int
	}
	groupMap := make(map[string]*groupCounts)
	var groupOrder []string
	for _, r := range results {
		key := r.Kind
		if r.Kind == "validation" {
			if r.Version != "" {
				key = fmt.Sprintf("validation (%s/%s)", r.Version, r.Category)
			} else {
				key = fmt.Sprintf("validation (%s)", r.Category)
			}
		} else if r.Version != "" {
			key = fmt.Sprintf("%s (%s)", r.Kind, r.Version)
		}
		gc, ok := groupMap[key]
		if !ok {
			gc = &groupCounts{key: key}
			groupMap[key] = gc
			groupOrder = append(groupOrder, key)
		}
		switch r.Status {
		case "PASS":
			gc.passed++
		case "FAIL":
			gc.failed++
		case "SKIP":
			gc.skipped++
		}
	}
	if len(groupOrder) > 0 {
		sort.Strings(groupOrder)
		b.WriteString("### Breakdown by Suite\n\n")
		b.WriteString("| Suite | Passed | Failed | Skipped |\n")
		b.WriteString("| --- | ---: | ---: | ---: |\n")
		for _, key := range groupOrder {
			gc := groupMap[key]
			fmt.Fprintf(&b, "| %s | %d | %d | %d |\n", escapeMarkdownCell(gc.key), gc.passed, gc.failed, gc.skipped)
		}
		b.WriteString("\n")
	}

	var failures []Result
	for _, r := range results {
		if r.Status == "FAIL" {
			failures = append(failures, r)
		}
	}
	if len(failures) > 0 {
		b.WriteString("## Failures\n\n")
		b.WriteString("| Type | Fixture | Diagnostics | Details |\n")
		b.WriteString("| --- | --- | --- | --- |\n")
		for _, f := range failures {
			fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s |\n", f.Kind, escapeMarkdownCell(f.Label), formatDiagnosticsCell(f.Diagnostics), escapeMarkdownCell(f.Detail))
		}
		b.WriteString("\n")
	}

	b.WriteString("## Detailed Results\n\n")
	b.WriteString("| Status | Type | Fixture | Diagnostics | Details |\n")
	b.WriteString("| --- | --- | --- | --- | --- |\n")
	for _, r := range results {
		detail := escapeMarkdownCell(r.Detail)
		fmt.Fprintf(&b, "| %s | `%s` | `%s` | %s | %s |\n", r.Status, r.Kind, escapeMarkdownCell(r.Label), formatDiagnosticsCell(r.Diagnostics), detail)
	}
	b.WriteString("\n")

	return b.String()
}

func formatDiagnosticsCell(codes []string) string {
	if len(codes) == 0 {
		return ""
	}
	formatted := make([]string, 0, len(codes))
	for _, code := range codes {
		code = escapeMarkdownCell(code)
		if code == "" {
			continue
		}
		formatted = append(formatted, "`"+code+"`")
	}
	return strings.Join(formatted, ", ")
}

func escapeMarkdownCell(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "|", "\\|")
	return strings.TrimSpace(s)
}
