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
	"time"

	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
)

type Category string

const (
	CategoryGood Category = "good"
	CategoryWarn Category = "warn"
	CategoryBad  Category = "bad"
)

type Fixture struct {
	Version  version.OCFLVersion
	Category Category
	Name     string
	Path     string
}

type ContentFixture struct {
	Version  version.OCFLVersion
	Name     string
	Path     string
	Versions []string
	RootPath string
}

type Plan struct {
	RootPath   string
	Validation []Fixture
	Content    []ContentFixture
}

type Result struct {
	Kind        string
	Version     version.OCFLVersion
	Category    Category
	Name        string
	Label       string
	Status      string
	Diagnostics []string
	Detail      string
}

type ReportMeta struct {
	GeneratedAt time.Time
	Source      string
	SourceType  string
	Platform    string
	GoVersion   string
	Filter      string
	SkipContent bool
	WindowsWarn bool
}

func FormatLabel(fixture Fixture) string {
	if fixture.Version != "" {
		return fmt.Sprintf("%s/%s/%s", fixture.Version, fixture.Category, fixture.Name)
	}
	return fmt.Sprintf("%s/%s", fixture.Category, fixture.Name)
}
