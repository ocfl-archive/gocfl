package test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/validation"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfllogger"
	"github.com/rs/zerolog"
)

const fixtureRequiredEnv = "OCFL_FIXTURES_REQUIRED"

var errFixturesUnavailable = errors.New("fixture submodule is missing or empty; run git submodule update --init test/fixtures/ocfl")

type fixtureCategory string

const (
	fixtureCategoryGood fixtureCategory = "good"
	fixtureCategoryWarn fixtureCategory = "warn"
	fixtureCategoryBad  fixtureCategory = "bad"
)

type fixtureCategoryDefinition struct {
	category    fixtureCategory
	directories []string
}

var fixtureCategoryDefinitions = []fixtureCategoryDefinition{
	{category: fixtureCategoryGood, directories: []string{"good-objects", "objects"}},
	{category: fixtureCategoryWarn, directories: []string{"warn-objects", "good-warn"}},
	{category: fixtureCategoryBad, directories: []string{"bad-objects", "bad"}},
}

type ocflFixture struct {
	version  version.OCFLVersion
	category fixtureCategory
	name     string
	path     string
}

func TestOCFLFixturesValidation(t *testing.T) {
	skipFixturesInGitHubActions(t)
	required, err := requiredOCFLFixtures()
	if err != nil {
		t.Fatal(err)
	}

	fixtures, skip, err := resolveOCFLFixtures(fixtureRepositoryRoot(), required)
	if err != nil {
		if skip {
			t.Skip(err)
		}
		t.Fatal(err)
	}

	for _, fixture := range fixtures {
		fixture := fixture
		t.Run(fixture.version.String()+"/"+string(fixture.category)+"/"+fixture.name, func(t *testing.T) {
			runOCFLFixtureValidation(t, fixture)
		})
	}
}

func skipFixturesInGitHubActions(t *testing.T) {
	t.Helper()
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		t.Skip("OCFL fixture operations are not run in GitHub Actions")
	}
}

func TestOCFLFixturesAvailabilityPolicy(t *testing.T) {
	tests := []struct {
		name string
		root func(*testing.T) string
	}{
		{
			name: "missing",
			root: func(t *testing.T) string { return filepath.Join(t.TempDir(), "not-initialized") },
		},
		{
			name: "empty",
			root: func(t *testing.T) string { return t.TempDir() },
		},
		{
			name: "git-metadata-only",
			root: func(t *testing.T) string {
				root := t.TempDir()
				if err := os.WriteFile(filepath.Join(root, ".git"), []byte("gitdir: example\n"), 0600); err != nil {
					t.Fatal(err)
				}
				return root
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, required := range []bool{false, true} {
				t.Run(strconv.FormatBool(required), func(t *testing.T) {
					_, skip, err := resolveOCFLFixtures(test.root(t), required)
					if err == nil {
						t.Fatal("expected unavailable fixture data to be reported")
					}
					if skip == required {
						t.Fatalf("skip mode = %t, required mode = %t; expected skip only when fixtures are optional", skip, required)
					}
				})
			}
		})
	}
}

func TestOCFLFixturesDiagnosticPolicy(t *testing.T) {
	tests := []struct {
		name       string
		fixture    ocflFixture
		codes      []validation.ErrorCode
		wantErrors int
	}{
		{name: "good with warning", fixture: ocflFixture{category: fixtureCategoryGood}, codes: []validation.ErrorCode{"W001"}},
		{name: "good with error", fixture: ocflFixture{category: fixtureCategoryGood}, codes: []validation.ErrorCode{"E001"}, wantErrors: 1},
		{name: "warning with extra warnings", fixture: ocflFixture{category: fixtureCategoryWarn, name: "W001_W004_example"}, codes: []validation.ErrorCode{"W001", "W004", "W005"}},
		{name: "warning with error", fixture: ocflFixture{category: fixtureCategoryWarn, name: "W001_example"}, codes: []validation.ErrorCode{"W001", "E001"}, wantErrors: 1},
		{name: "bad with extra errors and warnings", fixture: ocflFixture{category: fixtureCategoryBad, name: "E001_E003_example"}, codes: []validation.ErrorCode{"E001", "E003", "E060", "W001"}},
		{name: "missing second code", fixture: ocflFixture{category: fixtureCategoryBad, name: "E001_E003_example"}, codes: []validation.ErrorCode{"E001", "E060"}, wantErrors: 1},
		{name: "no expected prefix", fixture: ocflFixture{category: fixtureCategoryBad, name: "unexpected"}, codes: []validation.ErrorCode{"E001"}, wantErrors: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var diagnostics []*validation.Error
			for _, code := range test.codes {
				diagnostics = append(diagnostics, &validation.Error{Code: code})
			}
			if failures := fixtureDiagnosticFailures(test.fixture, diagnostics); len(failures) != test.wantErrors {
				t.Fatalf("got failures %v; want %d", failures, test.wantErrors)
			}
		})
	}
}

func runOCFLFixtureValidation(t *testing.T, fixture ocflFixture) {
	t.Helper()

	fixtureFS := os.DirFS(fixtureRepositoryRoot())
	objectFS, err := fs.Sub(fixtureFS, fixture.path)
	if err != nil {
		t.Fatalf("OCFL %s fixture %s phase=filesystem: %v", fixture.version, fixture.path, err)
	}

	baseLogger := zerolog.New(zerolog.Nop())
	logger := ocfl.NewOCFLLogger(t.Context(), &baseLogger, nil, fixture.version, nil)
	obj, loadErr := ocfl.LoadObject(t.Context(), objectFS, nil, logger)
	diagnostics := collectFixtureDiagnostics(t, fixture, "load", logger)
	if loadErr != nil {
		t.Logf("OCFL %s fixture %s phase=load operation error: %v", fixture.version, fixture.path, loadErr)
		if fixture.category != fixtureCategoryBad {
			t.Errorf("OCFL %s fixture %s phase=load: unexpected load error: %v", fixture.version, fixture.path, loadErr)
		}
	}
	if obj == nil && loadErr == nil {
		t.Errorf("OCFL %s fixture %s phase=load: LoadObject returned no object and no error", fixture.version, fixture.path)
	}

	if obj != nil && loadErr == nil {
		validator := obj.GetValidator()
		if validateErr := validator.Validate(); validateErr != nil {
			t.Errorf("OCFL %s fixture %s phase=validate operation error: %v", fixture.version, fixture.path, validateErr)
		}
		diagnostics = append(diagnostics, collectFixtureDiagnostics(t, fixture, "validate", logger)...)
		if closeErr := validator.Close(); closeErr != nil {
			t.Errorf("OCFL %s fixture %s phase=validator-close operation error: %v", fixture.version, fixture.path, closeErr)
		}
	}
	if obj != nil {
		if closeErr := obj.Close(); closeErr != nil {
			t.Errorf("OCFL %s fixture %s phase=object-close operation error: %v", fixture.version, fixture.path, closeErr)
		}
	}

	diagnostics = append(diagnostics, collectFixtureDiagnostics(t, fixture, "close", logger)...)
	for _, failure := range fixtureDiagnosticFailures(fixture, diagnostics) {
		t.Errorf("OCFL %s fixture %s: %s", fixture.version, fixture.path, failure)
	}
}

func collectFixtureDiagnostics(t *testing.T, fixture ocflFixture, phase string, logger ocfllogger.OCFLLogger) []*validation.Error {
	t.Helper()
	diagnostics := append([]*validation.Error(nil), logger.ValidationErrors()...)
	for _, diagnostic := range diagnostics {
		if diagnostic != nil {
			t.Logf("OCFL %s fixture %s phase=%s code=%s detail=%s", fixture.version, fixture.path, phase, diagnostic.Code, diagnostic.Error())
		}
	}
	logger.ClearValidationErrors()
	return diagnostics
}

func fixtureDiagnosticFailures(fixture ocflFixture, diagnostics []*validation.Error) []string {
	var failures []string
	actualCodes := make(map[validation.ErrorCode]bool, len(diagnostics))
	var errorsFound bool
	for _, diagnostic := range diagnostics {
		if diagnostic == nil {
			continue
		}
		actualCodes[diagnostic.Code] = true
		if strings.HasPrefix(string(diagnostic.Code), "E") {
			errorsFound = true
		}
	}

	switch fixture.category {
	case fixtureCategoryGood:
		if errorsFound {
			failures = append(failures, "valid object reported OCFL error diagnostics")
		}
	case fixtureCategoryWarn:
		if errorsFound {
			failures = append(failures, "warning fixture reported OCFL error diagnostics")
		}
		failures = append(failures, missingExpectedFixtureCodes(fixture.name, 'W', actualCodes)...)
	case fixtureCategoryBad:
		failures = append(failures, missingExpectedFixtureCodes(fixture.name, 'E', actualCodes)...)
	}
	return failures
}

func missingExpectedFixtureCodes(name string, severity byte, actual map[validation.ErrorCode]bool) []string {
	var failures []string
	expected := expectedFixtureCodes(name, severity)
	if len(expected) == 0 {
		return []string{fmt.Sprintf("no expected %c-code prefix found in fixture name", severity)}
	}
	for _, code := range expected {
		if !actual[code] {
			failures = append(failures, fmt.Sprintf("missing expected diagnostic code %s", code))
		}
	}
	return failures
}

func expectedFixtureCodes(name string, severity byte) []validation.ErrorCode {
	var codes []validation.ErrorCode
	for _, part := range strings.Split(name, "_") {
		if len(part) != 4 || part[0] != severity || part[1] < '0' || part[1] > '9' || part[2] < '0' || part[2] > '9' || part[3] < '0' || part[3] > '9' {
			break
		}
		codes = append(codes, validation.ErrorCode(part))
	}
	return codes
}

func fixtureRepositoryRoot() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	root, err := filepath.Abs(filepath.Join(filepath.Dir(filename), "..", "..", "test", "fixtures", "ocfl"))
	if err != nil {
		return ""
	}
	return root
}

func requiredOCFLFixtures() (bool, error) {
	value, exists := os.LookupEnv(fixtureRequiredEnv)
	if !exists || strings.TrimSpace(value) == "" {
		return false, nil
	}
	required, err := strconv.ParseBool(strings.TrimSpace(value))
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean value: %w", fixtureRequiredEnv, err)
	}
	return required, nil
}

func resolveOCFLFixtures(root string, required bool) ([]ocflFixture, bool, error) {
	fixtures, err := discoverOCFLFixtures(root)
	if err == nil {
		return fixtures, false, nil
	}
	if required {
		return nil, false, fmt.Errorf("OCFL fixtures are required but unavailable: %w", err)
	}
	if !errors.Is(err, errFixturesUnavailable) {
		return nil, false, fmt.Errorf("cannot discover OCFL fixtures: %w", err)
	}
	return nil, true, fmt.Errorf("OCFL fixture tests skipped: %w", err)
}

func discoverOCFLFixtures(root string) ([]ocflFixture, error) {
	info, err := os.Stat(root)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%w: %q", errFixturesUnavailable, root)
		}
		return nil, fmt.Errorf("cannot access fixture directory %q: %w", root, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("fixture path %q is not a directory", root)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("cannot read fixture directory %q: %w", root, err)
	}
	if len(entries) == 0 || (len(entries) == 1 && entries[0].Name() == ".git") {
		return nil, fmt.Errorf("%w: %q", errFixturesUnavailable, root)
	}

	fixtureFS := os.DirFS(root)
	var fixtures []ocflFixture
	for _, ocflVersion := range []version.OCFLVersion{version.V10, version.V11} {
		versionPath := ocflVersion.String()
		versionEntries, err := fs.ReadDir(fixtureFS, versionPath)
		if err != nil {
			return nil, fmt.Errorf("cannot read fixture version directory %q: %w", versionPath, err)
		}
		availableDirs := make(map[string]bool, len(versionEntries))
		for _, entry := range versionEntries {
			if entry.IsDir() {
				availableDirs[entry.Name()] = true
			}
		}

		for _, definition := range fixtureCategoryDefinitions {
			foundDirectory := false
			categoryFixtureCount := 0
			for _, directory := range definition.directories {
				if !availableDirs[directory] {
					continue
				}
				foundDirectory = true
				categoryPath := path.Join(versionPath, directory)
				entries, err := fs.ReadDir(fixtureFS, categoryPath)
				if err != nil {
					return nil, fmt.Errorf("cannot read fixture category %q: %w", categoryPath, err)
				}
				for _, entry := range entries {
					if !entry.IsDir() {
						continue
					}
					categoryFixtureCount++
					fixtures = append(fixtures, ocflFixture{
						version:  ocflVersion,
						category: definition.category,
						name:     entry.Name(),
						path:     path.Join(categoryPath, entry.Name()),
					})
				}
			}
			if !foundDirectory {
				return nil, fmt.Errorf("fixture category %q is missing for OCFL %s", definition.category, ocflVersion)
			}
			if categoryFixtureCount == 0 {
				return nil, fmt.Errorf("fixture category %q is empty for OCFL %s", definition.category, ocflVersion)
			}
		}
	}

	sort.Slice(fixtures, func(i, j int) bool {
		if fixtures[i].version != fixtures[j].version {
			return fixtures[i].version < fixtures[j].version
		}
		if fixtures[i].category != fixtures[j].category {
			return fixtures[i].category < fixtures[j].category
		}
		return fixtures[i].name < fixtures[j].name
	})
	return fixtures, nil
}
