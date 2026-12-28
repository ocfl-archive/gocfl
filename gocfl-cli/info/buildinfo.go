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

package info

import (
	"fmt"
	"runtime/debug"
	"strings"
	"time"
)

var VCSRevision string
var VCSTime time.Time
var VCSModified bool
var MainPath string
var MainVersion string
var GoVersion string
var Version string

// ModuleInfo describes a Go module dependency and an optional replacement.
type ModuleInfo struct {
	Path    string
	Version string
	Replace *ModuleInfo
}

func init() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}
	MainPath = info.Main.Path
	MainVersion = info.Main.Version
	GoVersion = info.GoVersion
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			VCSRevision = setting.Value
		case "vcs.time":
			if t, err := time.Parse(time.RFC3339, setting.Value); err == nil {
				VCSTime = t
			}
		case "vcs.modified":
			VCSModified = setting.Value == "true"
		}
	}
	var parts []string
	if MainVersion != "" {
		parts = append(parts, MainVersion)
	}
	if VCSRevision != "" {
		parts = append(parts, VCSRevision)
	}
	if !VCSTime.IsZero() {
		parts = append(parts, fmt.Sprintf("(%s)", VCSTime.Format(time.RFC3339)))
	}
	if GoVersion != "" {
		parts = append(parts, GoVersion)
	}
	Version = strings.Join(parts, " ")
}

type parsedGoMod struct {
	ModulePath string
	GoVersion  string
	Direct     []ModuleInfo
}

func parseGoMod(goMod []byte) parsedGoMod {
	var res parsedGoMod
	inRequireBlock := false

	for _, rawLine := range strings.Split(string(goMod), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		code, comment, hasComment := strings.Cut(line, "//")
		code = strings.TrimSpace(code)
		isIndirect := hasComment && strings.Contains(comment, "indirect")

		if inRequireBlock {
			if strings.HasPrefix(code, ")") {
				inRequireBlock = false
				continue
			}
			if isIndirect {
				continue
			}
			if mod, ok := parseRequireSpec(code); ok {
				res.Direct = append(res.Direct, mod)
			}
			continue
		}

		fields := strings.Fields(code)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "module":
			if len(fields) >= 2 && res.ModulePath == "" {
				res.ModulePath = strings.Trim(fields[1], `"`)
			}
		case "go":
			if len(fields) >= 2 && res.GoVersion == "" {
				res.GoVersion = fields[1]
			}
		case "require":
			if len(fields) >= 2 && strings.HasPrefix(fields[1], "(") {
				inRequireBlock = true
				continue
			}
			if isIndirect || len(fields) < 3 {
				continue
			}
			res.Direct = append(res.Direct, ModuleInfo{
				Path:    strings.Trim(fields[1], `"`),
				Version: fields[2],
			})
		}
	}

	return res
}

func parseRequireSpec(spec string) (ModuleInfo, bool) {
	fields := strings.Fields(spec)
	if len(fields) < 2 {
		return ModuleInfo{}, false
	}
	return ModuleInfo{
		Path:    strings.Trim(fields[0], `"`),
		Version: fields[1],
	}, true
}

// ParseDirectRequires extracts direct (non-indirect) require entries from go.mod content.
func ParseDirectRequires(goMod []byte) []ModuleInfo {
	return parseGoMod(goMod).Direct
}

// DirectModules returns the direct modules listed in goMod, enriched with actual
// resolved versions and replace information from buildInfo when available.
func DirectModules(goMod []byte, buildInfo *debug.BuildInfo) []ModuleInfo {
	direct := ParseDirectRequires(goMod)
	if buildInfo == nil || len(buildInfo.Deps) == 0 {
		return direct
	}

	deps := make(map[string]*debug.Module, len(buildInfo.Deps))
	for _, dep := range buildInfo.Deps {
		if dep != nil {
			deps[dep.Path] = dep
		}
	}

	for i := range direct {
		dep, ok := deps[direct[i].Path]
		if !ok {
			continue
		}
		if dep.Version != "" {
			direct[i].Version = dep.Version
		}
		if dep.Replace != nil {
			direct[i].Replace = &ModuleInfo{
				Path:    dep.Replace.Path,
				Version: dep.Replace.Version,
			}
		}
	}
	return direct
}

// FormatVersionInfo formats build version details and directly used modules
// in a go.mod-like format using debug.ReadBuildInfo().
func FormatVersionInfo(goMod []byte) string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return FormatVersionInfoFromBuildInfo(goMod, nil)
	}
	return FormatVersionInfoFromBuildInfo(goMod, bi)
}

// FormatVersionInfoFromBuildInfo formats build version details and directly used
// modules in a go.mod-like format using the provided buildInfo.
func FormatVersionInfoFromBuildInfo(goMod []byte, buildInfo *debug.BuildInfo) string {
	parsed := parseGoMod(goMod)
	direct := DirectModules(goMod, buildInfo)

	mainPath := parsed.ModulePath
	mainVersion := ""
	goVer := parsed.GoVersion
	var revision, vcsTime, vcsModified string

	if buildInfo != nil {
		if buildInfo.Main.Path != "" {
			mainPath = buildInfo.Main.Path
		}
		mainVersion = buildInfo.Main.Version
		if buildInfo.GoVersion != "" {
			goVer = buildInfo.GoVersion
		}
		for _, setting := range buildInfo.Settings {
			switch setting.Key {
			case "vcs.revision":
				revision = setting.Value
			case "vcs.time":
				vcsTime = setting.Value
			case "vcs.modified":
				vcsModified = setting.Value
			}
		}
	}

	var b strings.Builder
	if mainPath != "" {
		if mainVersion != "" {
			fmt.Fprintf(&b, "module %s %s\n", mainPath, mainVersion)
		} else {
			fmt.Fprintf(&b, "module %s\n", mainPath)
		}
	}
	if goVer != "" {
		fmt.Fprintf(&b, "go %s\n", goVer)
	}
	if revision != "" {
		fmt.Fprintf(&b, "vcs.revision %s\n", revision)
	}
	if vcsTime != "" {
		fmt.Fprintf(&b, "vcs.time %s\n", vcsTime)
	}
	if vcsModified != "" {
		fmt.Fprintf(&b, "vcs.modified %s\n", vcsModified)
	}

	if len(direct) > 0 {
		b.WriteString("\nrequire (\n")
		for _, mod := range direct {
			fmt.Fprintf(&b, "\t%s %s", mod.Path, mod.Version)
			if mod.Replace != nil {
				b.WriteString(" => ")
				b.WriteString(mod.Replace.Path)
				if mod.Replace.Version != "" {
					b.WriteByte(' ')
					b.WriteString(mod.Replace.Version)
				}
			}
			b.WriteByte('\n')
		}
		b.WriteString(")\n")
	}

	return b.String()
}
