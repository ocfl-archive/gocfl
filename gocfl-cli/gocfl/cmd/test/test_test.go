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
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/validation"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
)

func TestErrorsFromFolder(t *testing.T) {
	tests := []struct {
		folder   string
		expected []string
	}{
		{"E001_extra_dir_in_root", []string{"E001"}},
		{"E008_W036_no_versions_no_head", []string{"E008", "W036"}},
		{"W123_E456_something", []string{"W123", "E456"}},
		{"no_error_here", nil},
		{"E12_not_enough_digits", nil},
		{"X001_wrong_letter", nil},
		{"E001_W002_W003_many", []string{"E001", "W002", "W003"}},
	}

	for _, tt := range tests {
		t.Run(tt.folder, func(t *testing.T) {
			actual := ErrorsFromFolder(tt.folder)
			if !reflect.DeepEqual(actual, tt.expected) {
				t.Errorf("ErrorsFromFolder(%q) = %v, want %v", tt.folder, actual, tt.expected)
			}
		})
	}
}

func TestDiscoverPlan(t *testing.T) {
	t.Run("fixture root with versions and content", func(t *testing.T) {
		fsys := fstest.MapFS{
			"fixtures/README.md":                            {Data: []byte("readme")},
			"fixtures/1.0/good-objects/minimal/file":        {Data: []byte("ok")},
			"fixtures/1.1/good-objects/spec-ex-full/file":   {Data: []byte("ok")},
			"fixtures/1.1/warn-objects/W001_warn_case/file": {Data: []byte("warn")},
			"fixtures/1.1/bad-objects/E001_bad_case/file":   {Data: []byte("bad")},
			"fixtures/1.1/bad-objects/README.md":            {Data: []byte("ignore")},
			"fixtures/1.1/content/spec-ex-full/v1/a.txt":    {Data: []byte("v1")},
			"fixtures/1.1/content/spec-ex-full/v2/a.txt":    {Data: []byte("v2")},
			"fixtures/1.1/content/README.md":                {Data: []byte("ignore")},
		}

		plan, err := DiscoverPlan(fsys, "fixtures")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(plan.Validation) != 4 {
			t.Fatalf("validation count = %d, want 4", len(plan.Validation))
		}
		if len(plan.Content) != 1 {
			t.Fatalf("content count = %d, want 1", len(plan.Content))
		}
		if plan.Content[0].Version != version.V11 || plan.Content[0].Name != "spec-ex-full" {
			t.Fatalf("unexpected content fixture: %+v", plan.Content[0])
		}
		if !reflect.DeepEqual(plan.Content[0].Versions, []string{"v1", "v2"}) {
			t.Fatalf("content versions = %v, want [v1 v2]", plan.Content[0].Versions)
		}
	})

	t.Run("github wrapper directory", func(t *testing.T) {
		fsys := fstest.MapFS{
			"fixtures-1.1.1/README.md":                   {Data: []byte("readme")},
			"fixtures-1.1.1/1.0/good-objects/minimal/a":  {Data: []byte("ok")},
			"fixtures-1.1.1/1.1/bad-objects/E001_bad/a":  {Data: []byte("bad")},
			"fixtures-1.1.1/1.1/content/cf1/v1/file.txt": {Data: []byte("v1")},
		}

		plan, err := DiscoverPlan(fsys, ".")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(plan.Validation) != 2 || len(plan.Content) != 1 {
			t.Fatalf("got validation=%d content=%d, want 2 and 1", len(plan.Validation), len(plan.Content))
		}
		if plan.RootPath != "fixtures-1.1.1" {
			t.Fatalf("rootPath = %q, want %q", plan.RootPath, "fixtures-1.1.1")
		}
	})

	t.Run("single version folder", func(t *testing.T) {
		fsys := fstest.MapFS{
			"1.1/good-objects/minimal/file": {Data: []byte("ok")},
			"1.1/bad-objects/E001_bad/file": {Data: []byte("bad")},
			"1.1/content/cf1/v1/file.txt":   {Data: []byte("v1")},
		}

		plan, err := DiscoverPlan(fsys, "1.1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(plan.Validation) != 2 || len(plan.Content) != 1 {
			t.Fatalf("got validation=%d content=%d, want 2 and 1", len(plan.Validation), len(plan.Content))
		}
		if plan.Validation[0].Version != version.V11 {
			t.Fatalf("version = %q, want %q", plan.Validation[0].Version, version.V11)
		}
	})

	t.Run("flat object folder skips files", func(t *testing.T) {
		fsys := fstest.MapFS{
			"bad-objects/README.md":      {Data: []byte("ignore")},
			"bad-objects/E001_bad/file":  {Data: []byte("bad")},
			"bad-objects/W001_warn/file": {Data: []byte("warn")},
		}

		plan, err := DiscoverPlan(fsys, "bad-objects")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(plan.Validation) != 2 {
			t.Fatalf("validation count = %d, want 2", len(plan.Validation))
		}
		if plan.Validation[0].Category != CategoryBad {
			t.Fatalf("category = %q, want %q", plan.Validation[0].Category, CategoryBad)
		}
	})
}

func TestFixtureDiagnosticFailures(t *testing.T) {
	tests := []struct {
		name       string
		fixture    Fixture
		codes      []validation.ErrorCode
		wantErrors int
	}{
		{name: "good with warning", fixture: Fixture{Category: CategoryGood}, codes: []validation.ErrorCode{"W001"}},
		{name: "good with error", fixture: Fixture{Category: CategoryGood}, codes: []validation.ErrorCode{"E001"}, wantErrors: 1},
		{name: "warning with extra warnings", fixture: Fixture{Category: CategoryWarn, Name: "W001_W004_example"}, codes: []validation.ErrorCode{"W001", "W004", "W005"}},
		{name: "warning with error", fixture: Fixture{Category: CategoryWarn, Name: "W001_example"}, codes: []validation.ErrorCode{"W001", "E001"}, wantErrors: 1},
		{name: "bad with extra errors and warnings", fixture: Fixture{Category: CategoryBad, Name: "E001_E003_example"}, codes: []validation.ErrorCode{"E001", "E003", "E060", "W001"}},
		{name: "missing second code", fixture: Fixture{Category: CategoryBad, Name: "E001_E003_example"}, codes: []validation.ErrorCode{"E001", "E060"}, wantErrors: 1},
		{name: "case-only digest fixture requires E050", fixture: Fixture{Category: CategoryBad, Name: "E050_manifest_digest_wrong_case"}, codes: []validation.ErrorCode{"E050"}},
		{name: "case-only digest fixture fails without E050", fixture: Fixture{Category: CategoryBad, Name: "E050_manifest_digest_wrong_case"}, wantErrors: 1},
		{name: "main warn fixture W007_spec-ex-diff-paths", fixture: Fixture{Category: CategoryWarn, Name: "W007_spec-ex-diff-paths"}, codes: []validation.ErrorCode{"W007"}},
		{name: "main warn fixture W009_spec-ex-minimal", fixture: Fixture{Category: CategoryWarn, Name: "W009_spec-ex-minimal"}, codes: []validation.ErrorCode{"W009"}},
		{name: "no expected prefix", fixture: Fixture{Category: CategoryBad, Name: "unexpected"}, codes: []validation.ErrorCode{"E001"}, wantErrors: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var diagnostics []*validation.Error
			for _, code := range test.codes {
				diagnostics = append(diagnostics, &validation.Error{Code: code})
			}
			if failures := FixtureDiagnosticFailures(test.fixture, diagnostics); len(failures) != test.wantErrors {
				t.Fatalf("got failures %v; want %d", failures, test.wantErrors)
			}
		})
	}
}

func TestContentFixtureVersions(t *testing.T) {
	fsys := fstest.MapFS{}
	for i := 1; i <= 12; i++ {
		fsys[fmt.Sprintf("v%d/file", i)] = &fstest.MapFile{Data: []byte("fixture")}
	}
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatal(err)
	}
	versions, err := contentFixtureVersions(entries)
	if err != nil {
		t.Fatal(err)
	}
	for i, versionName := range versions {
		if want := fmt.Sprintf("v%d", i+1); versionName != want {
			t.Fatalf("version %d = %s; want %s", i, versionName, want)
		}
	}
	delete(fsys, "v2/file")
	entries, err = fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := contentFixtureVersions(entries); err == nil {
		t.Fatal("expected missing v2 to be reported")
	}
}

func TestIsHTTPURL(t *testing.T) {
	tests := []struct {
		raw  string
		want bool
	}{
		{"https://github.com/OCFL/fixtures/archive/refs/tags/1.1.1.zip", true},
		{"http://example.com/fixtures.zip", true},
		{"./tests/fixtures", false},
		{`D:\go\dev\fixtures.zip`, false},
		{"ftp://example.com/fixtures.zip", false},
		{"https://", false},
	}
	for _, tt := range tests {
		if got := IsHTTPURL(tt.raw); got != tt.want {
			t.Errorf("IsHTTPURL(%q) = %v, want %v", tt.raw, got, tt.want)
		}
	}
}

func TestDiagnosticCodes(t *testing.T) {
	diagnostics := []*validation.Error{
		nil,
		{Code: "W004"},
		{Code: "E003"},
		{Code: "W004"},
		{Code: " "},
		{Code: "E001"},
	}
	want := []string{"E001", "E003", "W004"}
	got := diagnosticCodes(diagnostics)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("diagnosticCodes() = %v, want %v", got, want)
	}
}

func TestFormatMarkdownReport(t *testing.T) {
	meta := ReportMeta{
		GeneratedAt: time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC),
		Source:      "https://github.com/OCFL/fixtures/archive/refs/tags/1.1.1.zip",
		SourceType:  "url-zip",
		Platform:    "windows/amd64",
		GoVersion:   "go1.27.4",
		SkipContent: false,
	}
	results := []Result{
		{Kind: "validation", Version: version.V11, Category: CategoryGood, Name: "minimal", Label: "1.1/good/minimal", Status: "PASS", Diagnostics: []string{"W004"}},
		{Kind: "validation", Version: version.V11, Category: CategoryBad, Name: "E001_bad", Label: "1.1/bad/E001_bad", Status: "FAIL", Diagnostics: []string{"E003", "W001"}, Detail: "missing E001 | line1\nline2"},
		{Kind: "content/create-and-extract", Version: version.V11, Category: Category("content"), Name: "cf1", Label: "1.1/content/cf1", Status: "SKIP", Detail: "filtered out"},
	}

	report := FormatMarkdownReport(meta, results, 1, 1, 1)
	for _, want := range []string{
		"# OCFL Fixture Test Report",
		"## Overview",
		"| Overall status | **FAIL** |",
		"| Source type | `url-zip` |",
		"## Summary",
		"| 3 | 1 | 1 | 1 |",
		"### Breakdown by Suite",
		"## Failures",
		"| Type | Fixture | Diagnostics | Details |",
		"| `validation` | `1.1/bad/E001_bad` | `E003`, `W001` | missing E001 \\| line1 line2 |",
		"## Detailed Results",
		"| Status | Type | Fixture | Diagnostics | Details |",
		"| PASS | `validation` | `1.1/good/minimal` | `W004` |  |",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report missing %q:\n%s", want, report)
		}
	}
}
