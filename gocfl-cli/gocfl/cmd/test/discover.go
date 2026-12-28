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
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/validation"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
)

type categoryDefinition struct {
	category    Category
	directories []string
}

var categoryDefinitions = []categoryDefinition{
	{category: CategoryGood, directories: []string{"good-objects", "objects"}},
	{category: CategoryWarn, directories: []string{"warn-objects", "good-warn"}},
	{category: CategoryBad, directories: []string{"bad-objects", "bad"}},
}

var (
	folderErrorRegexp     = regexp.MustCompile(`^((?:[EW]\d{3}_)+)`)
	errorCodeRegexp       = regexp.MustCompile(`([EW]\d{3})`)
	fixtureVersionPattern = regexp.MustCompile(`^v([1-9][0-9]*)$`)
)

func DiscoverPlan(fsys fs.FS, root string) (*Plan, error) {
	entries, err := fs.ReadDir(fsys, root)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot read dir '%s'", root)
	}
	plan := &Plan{RootPath: root}

	availableDirs := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			availableDirs[entry.Name()] = true
		}
	}

	// Layout 1: fixture root containing version directories (e.g. 1.0, 1.1)
	var versionDirs []version.OCFLVersion
	for _, ocflVersion := range []version.OCFLVersion{version.V10, version.V11} {
		if availableDirs[ocflVersion.String()] {
			versionDirs = append(versionDirs, ocflVersion)
		}
	}
	if len(versionDirs) > 0 {
		for _, ocflVersion := range versionDirs {
			verPath := path.Join(root, ocflVersion.String())
			if err := discoverVersionFixtures(fsys, verPath, ocflVersion, plan); err != nil {
				return nil, err
			}
		}
		sortPlan(plan)
		return plan, nil
	}

	// Layout 2: single version directory containing category directories (good-objects, warn-objects, bad-objects, content)
	if isVersionFixtureDir(availableDirs) {
		ocflVersion := inferOCFLVersion(path.Base(root))
		if err := discoverVersionFixtures(fsys, root, ocflVersion, plan); err != nil {
			return nil, err
		}
		sortPlan(plan)
		return plan, nil
	}

	// Layout 2b: single wrapper directory (e.g. GitHub archive top-level folder like fixtures-1.1.1)
	if len(availableDirs) == 1 {
		for singleDir := range availableDirs {
			subRoot := path.Join(root, singleDir)
			subEntries, subErr := fs.ReadDir(fsys, subRoot)
			if subErr == nil {
				subDirs := make(map[string]bool, len(subEntries))
				for _, entry := range subEntries {
					if entry.IsDir() {
						subDirs[entry.Name()] = true
					}
				}
				if hasVersionDirs(subDirs) || isVersionFixtureDir(subDirs) {
					return DiscoverPlan(fsys, subRoot)
				}
			}
		}
	}

	// Layout 3: flat directory where each subdirectory is one OCFL object fixture
	baseCategory := inferCategoryFromDirName(path.Base(root))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		category := baseCategory
		if category == "" {
			category = inferCategoryFromFixtureName(name)
		}
		plan.Validation = append(plan.Validation, Fixture{
			Category: category,
			Name:     name,
			Path:     path.Join(root, name),
		})
	}
	sortPlan(plan)
	return plan, nil
}

func hasVersionDirs(dirs map[string]bool) bool {
	return dirs[version.V10.String()] || dirs[version.V11.String()]
}

func isVersionFixtureDir(dirs map[string]bool) bool {
	if dirs["content"] {
		return true
	}
	for _, def := range categoryDefinitions {
		for _, dirName := range def.directories {
			if dirs[dirName] {
				return true
			}
		}
	}
	return false
}

func inferOCFLVersion(dirName string) version.OCFLVersion {
	switch dirName {
	case version.V10.String():
		return version.V10
	case version.V11.String():
		return version.V11
	default:
		return version.Default
	}
}

func inferCategoryFromDirName(dirName string) Category {
	for _, def := range categoryDefinitions {
		for _, name := range def.directories {
			if dirName == name {
				return def.category
			}
		}
	}
	return ""
}

func inferCategoryFromFixtureName(name string) Category {
	if len(expectedFixtureCodes(name, 'E')) > 0 {
		return CategoryBad
	}
	if len(expectedFixtureCodes(name, 'W')) > 0 {
		return CategoryWarn
	}
	return CategoryGood
}

func discoverVersionFixtures(fsys fs.FS, verPath string, ocflVersion version.OCFLVersion, plan *Plan) error {
	entries, err := fs.ReadDir(fsys, verPath)
	if err != nil {
		return errors.Wrapf(err, "cannot read version dir '%s'", verPath)
	}
	availableDirs := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			availableDirs[entry.Name()] = true
		}
	}

	for _, def := range categoryDefinitions {
		for _, directory := range def.directories {
			if !availableDirs[directory] {
				continue
			}
			categoryPath := path.Join(verPath, directory)
			catEntries, err := fs.ReadDir(fsys, categoryPath)
			if err != nil {
				return errors.Wrapf(err, "cannot read category dir '%s'", categoryPath)
			}
			for _, entry := range catEntries {
				if !entry.IsDir() {
					continue
				}
				plan.Validation = append(plan.Validation, Fixture{
					Version:  ocflVersion,
					Category: def.category,
					Name:     entry.Name(),
					Path:     path.Join(categoryPath, entry.Name()),
				})
			}
		}
	}

	if availableDirs["content"] {
		contentPath := path.Join(verPath, "content")
		contentEntries, err := fs.ReadDir(fsys, contentPath)
		if err != nil {
			return errors.Wrapf(err, "cannot read content dir '%s'", contentPath)
		}
		for _, entry := range contentEntries {
			if !entry.IsDir() {
				continue
			}
			fixturePath := path.Join(contentPath, entry.Name())
			versionEntries, err := fs.ReadDir(fsys, fixturePath)
			if err != nil {
				return errors.Wrapf(err, "cannot read content fixture '%s'", fixturePath)
			}
			versions, err := contentFixtureVersions(versionEntries)
			if err != nil {
				return errors.Wrapf(err, "invalid content fixture '%s'", fixturePath)
			}
			plan.Content = append(plan.Content, ContentFixture{
				Version:  ocflVersion,
				Name:     entry.Name(),
				Path:     fixturePath,
				Versions: versions,
				RootPath: verPath,
			})
		}
	}

	return nil
}

func sortPlan(plan *Plan) {
	sort.Slice(plan.Validation, func(i, j int) bool {
		if plan.Validation[i].Version != plan.Validation[j].Version {
			return plan.Validation[i].Version < plan.Validation[j].Version
		}
		if plan.Validation[i].Category != plan.Validation[j].Category {
			return plan.Validation[i].Category < plan.Validation[j].Category
		}
		return plan.Validation[i].Name < plan.Validation[j].Name
	})
	sort.Slice(plan.Content, func(i, j int) bool {
		if plan.Content[i].Version != plan.Content[j].Version {
			return plan.Content[i].Version < plan.Content[j].Version
		}
		return plan.Content[i].Name < plan.Content[j].Name
	})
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
			return nil, errors.Wrapf(err, "invalid version '%s'", entry.Name())
		}
		numbered = append(numbered, numberedVersion{name: entry.Name(), number: number})
	}
	if len(numbered) == 0 {
		return nil, errors.New("no vN version directories found")
	}
	sort.Slice(numbered, func(i, j int) bool { return numbered[i].number < numbered[j].number })
	versions := make([]string, len(numbered))
	for i, ver := range numbered {
		if ver.number != i+1 {
			return nil, errors.Errorf("version sequence must start at v1 and be continuous: found %s at position %d", ver.name, i+1)
		}
		versions[i] = ver.name
	}
	return versions, nil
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

func ErrorsFromFolder(folder string) []string {
	matches := folderErrorRegexp.FindStringSubmatch(folder)
	if len(matches) < 2 {
		return nil
	}
	return errorCodeRegexp.FindAllString(matches[1], -1)
}
