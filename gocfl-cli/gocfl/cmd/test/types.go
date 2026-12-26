package test

import (
	"fmt"
	"time"

	"github.com/ocfl-archive/gocfl/gocfl-core/v3/pkg/ocfl/version"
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
