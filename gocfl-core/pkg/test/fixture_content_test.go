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
	"os"
	"path"
	"regexp"
	"sort"
	"strconv"
	"testing"
	"testing/fstest"

	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
)

var fixtureVersionPattern = regexp.MustCompile(`^v([1-9][0-9]*)$`)

type contentFixture struct {
	version  version.OCFLVersion
	name     string
	path     string
	versions []string
}

func TestOCFLFixturesContent(t *testing.T) {
	required := fixtureOperationsRequired(t)
	_, skip, err := resolveOCFLFixtures(fixtureRepositoryRoot(), required)
	if err != nil {
		if skip {
			t.Skip(err)
		}
		t.Fatal(err)
	}

	fixtures, err := discoverContentFixtures(os.DirFS(fixtureRepositoryRoot()))
	if err != nil {
		t.Fatal(err)
	}
	for _, fixture := range fixtures {
		fixture := fixture
		t.Run(fixture.version.String()+"/content/"+fixture.name, func(t *testing.T) {
			t.Run("create-and-extract", func(t *testing.T) {
				runContentFixture(t, fixture)
			})
			t.Run("reference-extract", func(t *testing.T) {
				runReferenceFixture(t, fixture)
			})
		})
	}
}

func discoverContentFixtures(fsys fs.FS) ([]contentFixture, error) {
	var fixtures []contentFixture
	for _, ocflVersion := range []version.OCFLVersion{version.V10, version.V11} {
		contentPath := path.Join(ocflVersion.String(), "content")
		entries, err := fs.ReadDir(fsys, contentPath)
		if err != nil {
			return nil, fmt.Errorf("OCFL %s phase=discovery: cannot read %s: %w", ocflVersion, contentPath, err)
		}
		count := 0
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			fixturePath := path.Join(contentPath, entry.Name())
			versionDirs, err := fs.ReadDir(fsys, fixturePath)
			if err != nil {
				return nil, fmt.Errorf("OCFL %s fixture %s phase=discovery: %w", ocflVersion, fixturePath, err)
			}
			versions, err := contentFixtureVersions(versionDirs)
			if err != nil {
				return nil, fmt.Errorf("OCFL %s fixture %s phase=discovery: %w", ocflVersion, fixturePath, err)
			}
			fixtures = append(fixtures, contentFixture{version: ocflVersion, name: entry.Name(), path: fixturePath, versions: versions})
			count++
		}
		if count == 0 {
			return nil, fmt.Errorf("OCFL %s fixture directory %s is empty", ocflVersion, contentPath)
		}
	}
	return fixtures, nil
}

func contentFixtureVersions(entries []fs.DirEntry) ([]string, error) {
	type numberedVersion struct {
		name   string
		number int
	}
	var numbered []numberedVersion
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		match := fixtureVersionPattern.FindStringSubmatch(entry.Name())
		if match == nil {
			continue
		}
		number, err := strconv.Atoi(match[1])
		if err != nil {
			return nil, fmt.Errorf("invalid version %q: %w", entry.Name(), err)
		}
		numbered = append(numbered, numberedVersion{name: entry.Name(), number: number})
	}
	if len(numbered) == 0 {
		return nil, fmt.Errorf("no vN version directories found")
	}
	sort.Slice(numbered, func(i, j int) bool { return numbered[i].number < numbered[j].number })
	versions := make([]string, len(numbered))
	for i, version := range numbered {
		if version.number != i+1 {
			return nil, fmt.Errorf("version sequence must start at v1 and be continuous: found %s at position %d", version.name, i+1)
		}
		versions[i] = version.name
	}
	return versions, nil
}

func TestOCFLFixturesContentVersionOrder(t *testing.T) {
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

func runContentFixture(t *testing.T, fixture contentFixture) {
	t.Helper()
	env := SetupTestEnv(t, fixture.version)
	t.Cleanup(func() {
		if err := env.Closer.Close(); err != nil {
			t.Errorf("OCFL %s fixture %s phase=storage-close: %v", fixture.version, fixture.path, err)
		}
	})
	objectID := "fixture-" + fixture.name
	obj, _ := CreateTestObject(t, env, objectID, fixture.version)
	t.Cleanup(func() {
		if err := obj.Close(); err != nil {
			t.Errorf("OCFL %s fixture %s phase=object-close: %v", fixture.version, fixture.path, err)
		}
	})
	fixtureInfo := ocflFixture{version: fixture.version, path: fixture.path}
	collectFixtureDiagnostics(t, fixtureInfo, "initialize", env.OCFLLogger)
	fixtureFS := os.DirFS(fixtureRepositoryRoot())
	for _, versionName := range fixture.versions {
		versionPath := path.Join(fixture.path, versionName)
		source, err := fs.Sub(fixtureFS, versionPath)
		if err != nil {
			t.Fatalf("OCFL %s fixture %s phase=%s/source: %v", fixture.version, fixture.path, versionName, err)
		}
		writer, err := obj.StartUpdate("fixture "+versionName, "gocfl fixtures", "mailto:fixtures@example.org", true)
		if err != nil {
			collectFixtureDiagnostics(t, fixtureInfo, versionName+"/start-update", env.OCFLLogger)
			t.Fatalf("OCFL %s fixture %s phase=%s/start-update: %v", fixture.version, fixture.path, versionName, err)
		}
		addErr := writer.AddFolder(source, false, "")
		collectFixtureDiagnostics(t, fixtureInfo, versionName+"/add-folder", env.OCFLLogger)
		closeErr := writer.Close()
		collectFixtureDiagnostics(t, fixtureInfo, versionName+"/update-close", env.OCFLLogger)
		if addErr != nil {
			t.Errorf("OCFL %s fixture %s phase=%s/add-folder: %v", fixture.version, fixture.path, versionName, addErr)
		}
		if closeErr != nil {
			t.Errorf("OCFL %s fixture %s phase=%s/update-close: %v", fixture.version, fixture.path, versionName, closeErr)
		}
		if addErr != nil || closeErr != nil {
			return
		}
	}

	objectFolder, err := env.StorageRoot.IdToFolder(objectID)
	if err != nil {
		t.Fatalf("OCFL %s fixture %s phase=reload/path: %v", fixture.version, fixture.path, err)
	}
	objectFS, err := fs.Sub(env.ReadSRFS, objectFolder)
	if err != nil {
		t.Fatalf("OCFL %s fixture %s phase=reload/filesystem: %v", fixture.version, fixture.path, err)
	}
	loaded, err := ocfl.LoadObject(t.Context(), objectFS, nil, env.OCFLLogger)
	collectFixtureDiagnostics(t, fixtureInfo, "reload", env.OCFLLogger)
	if err != nil {
		t.Fatalf("OCFL %s fixture %s phase=reload: %v", fixture.version, fixture.path, err)
	}
	t.Cleanup(func() {
		if err := loaded.Close(); err != nil {
			t.Errorf("OCFL %s fixture %s phase=loaded-object-close: %v", fixture.version, fixture.path, err)
		}
	})
	for _, versionName := range fixture.versions {
		extractFixtureVersion(t, env, loaded, fixtureInfo, versionName)
	}
}

func runReferenceFixture(t *testing.T, fixture contentFixture) {
	t.Helper()
	// The upstream README documents cf1 -> of1 and equal-name mappings.
	objectName := fixture.name
	if fixture.name == "cf1" {
		objectName = "of1"
	}
	root := fixtureRepositoryRoot()
	fixtureFS := os.DirFS(root)
	var objectPath string
	for _, dir := range []string{"good-objects", "objects"} {
		candidate := path.Join(fixture.version.String(), dir, objectName)
		if info, err := fs.Stat(fixtureFS, candidate); err == nil && info.IsDir() {
			objectPath = candidate
			break
		} else if err != nil && !os.IsNotExist(err) {
			t.Fatalf("OCFL %s fixture %s phase=reference-discovery: %v", fixture.version, fixture.path, err)
		}
	}
	if objectPath == "" {
		t.Logf("OCFL %s fixture %s phase=reference-discovery: no reference object %q in pinned revision", fixture.version, fixture.path, objectName)
		return
	}
	env := SetupTestEnv(t, fixture.version)
	t.Cleanup(func() {
		if err := env.Closer.Close(); err != nil {
			t.Errorf("OCFL %s fixture %s phase=storage-close: %v", fixture.version, objectPath, err)
		}
	})
	objectFS, err := fs.Sub(fixtureFS, objectPath)
	if err != nil {
		t.Fatalf("OCFL %s fixture %s phase=reference-filesystem: %v", fixture.version, objectPath, err)
	}
	fixtureInfo := ocflFixture{version: fixture.version, path: objectPath}
	obj, err := ocfl.LoadObject(t.Context(), objectFS, nil, env.OCFLLogger)
	collectFixtureDiagnostics(t, fixtureInfo, "reference-load", env.OCFLLogger)
	if err != nil {
		t.Fatalf("OCFL %s fixture %s phase=reference-load: %v", fixture.version, objectPath, err)
	}
	t.Cleanup(func() {
		if err := obj.Close(); err != nil {
			t.Errorf("OCFL %s fixture %s phase=reference-close: %v", fixture.version, objectPath, err)
		}
	})
	for versionNumber := range obj.GetInventory().GetVersions().GetVersionNumbers() {
		extractFixtureVersion(t, env, obj, fixtureInfo, versionNumber.String())
	}
}

func extractFixtureVersion(t *testing.T, env *TestEnv, obj object.Object, fixture ocflFixture, versionName string) {
	t.Helper()
	t.Run("extract-"+versionName, func(t *testing.T) {
		dest, closer, err := appendfs.Sub(appendfs.FS(env.DestFS), "vfs:/testmem/extract/"+versionName)
		if err != nil {
			t.Fatalf("OCFL %s fixture %s phase=%s/extract-filesystem: %v", fixture.version, fixture.path, versionName, err)
		}
		t.Cleanup(func() {
			if err := closer.Close(); err != nil {
				t.Errorf("OCFL %s fixture %s phase=%s/extract-filesystem-close: %v", fixture.version, fixture.path, versionName, err)
			}
		})
		extractor := obj.GetExtractor().WithDestFS(dest)
		err = extractor.Extract(inventory.NewVersionNumber().WithString(versionName), false, "")
		collectFixtureDiagnostics(t, fixture, versionName+"/extract", env.OCFLLogger)
		closeErr := extractor.Close()
		if err != nil {
			t.Errorf("OCFL %s fixture %s phase=%s/extract: %v", fixture.version, fixture.path, versionName, err)
		}
		if closeErr != nil {
			t.Errorf("OCFL %s fixture %s phase=%s/extractor-close: %v", fixture.version, fixture.path, versionName, closeErr)
		}
	})
}
