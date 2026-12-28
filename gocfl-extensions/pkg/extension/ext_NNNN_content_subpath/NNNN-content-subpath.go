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

// Package ext_NNNN_content_subpath implementiert die OCFL-Erweiterung NNNN-content-subpath.
//
// Diese Erweiterung ermöglicht die Definition von Subpfaden innerhalb des Content-Bereichs.
package ext_NNNN_content_subpath

import (
	"embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"slices"

	"io/fs"
	"path/filepath"
	"strings"

	"emperror.dev/errors"
	"github.com/atsushinee/go-markdown-generator/doc"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	extensiontypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

const ContentSubPathName = "NNNN-content-subpath"

//go:embed NNNN-content-subpath.md
var ContentSubPathDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

func init() {
	extension.RegisterExtensionObject(ContentSubPathName, NewContentSubPath, GetContentSubPathParams, &ContentSubPathDoc)
}

func GetContentSubPathParams() ([]*extension.ExternalParam, error) {
	return []*extension.ExternalParam{
		{
			ExtensionName: ContentSubPathName,
			Functions:     []string{"extract"},
			Param:         "area",
			//File:          "area",
			Description: "subpath for extraction (default: 'content'). 'all' for complete extraction",
		},
	}, nil
}

func NewContentSubPath() (extensiontypes.Extension, error) {
	var config = &ContentSubPathConfig{
		Config: &extensiontypes.Config{ExtensionName: ContentSubPathName},
		Paths:  map[string]ContentSubPathEntry{},
	}
	sl := &ContentSubPath{
		ContentSubPathConfig: config,
	}
	return sl, nil
}

type ContentSubPathEntry struct {
	Path        string `json:"path"`
	Description string `json:"description"`
}

type ContentSubPathConfig struct {
	*extensiontypes.Config
	Paths map[string]ContentSubPathEntry `json:"subPath"`
}
type ContentSubPath struct {
	*ContentSubPathConfig
	area   string
	logger ocfllogger.OCFLLogger
}

func (sl *ContentSubPath) WithLogger(logger ocfllogger.OCFLLogger) extensiontypes.Extension {
	sl.logger = logger.With("extension", ContentSubPathName)
	return sl
}

func (sl *ContentSubPath) Load(data jsontext.Value, _ fs.FS) error {
	if err := json.Unmarshal(data, sl.ContentSubPathConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal ContentSubPathConfig '%s'", string(data))
	}
	if sl.Paths == nil {
		sl.Paths = map[string]ContentSubPathEntry{}
	}
	return nil
}

func (sl *ContentSubPath) Terminate() error {
	return nil
}

func (sl *ContentSubPath) GetMetadata(_ fs.FS, obj object.Object) (map[string]any, error) {
	result := map[string]any{"": sl.Paths}
	paths := map[string]string{}
	for name, val := range sl.Paths {
		valPath := strings.Trim(val.Path, "/")
		if valPath != "" {
			paths[valPath] = name
		}
	}

	inventory := obj.GetInventory()
	manifest := inventory.GetManifest()
	for digest, internal := range manifest.Iterate() {
		var subs []string
		for _, intString := range internal {
			parts := strings.SplitN(intString, "/", 4)
			if len(parts) != 4 {
				continue
			}
			if name, ok := paths[parts[2]]; ok {
				if !slices.Contains(subs, name) {
					subs = append(subs, name)
				}
			}

		}
		if len(subs) > 0 {
			result[digest] = subs
		}
	}
	return result, nil
}

func (sl *ContentSubPath) GetConfig() any {
	return sl.ContentSubPathConfig
}

func (sl *ContentSubPath) IsRegistered() bool {
	return false
}

func (sl *ContentSubPath) SetParams(params map[string]string) error {
	name := fmt.Sprintf("ext-%s-%s", ContentSubPathName, "area")
	sl.area, _ = params[name]
	if sl.area == "" {
		sl.area = "content"
	}
	return nil
}

func (sl *ContentSubPath) GetName() string { return ContentSubPathName }

func (sl *ContentSubPath) WriteConfig(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot open config.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, sl.ContentSubPathConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}

	return nil
}

func (sl *ContentSubPath) BuildObjectManifestPath(originalPath string, area string) (string, error) {
	if area == "" {
		area = sl.area
	}
	if area == "full" {
		return originalPath, nil
	}
	subpath, ok := sl.Paths[area]
	if !ok {
		return "", errors.Errorf("invalid area '%s'", area)
	}
	path := filepath.ToSlash(filepath.Join(subpath.Path, originalPath))
	return path, nil
}

func (sl *ContentSubPath) UpdateObjectBefore(object.VersionWriter) error {

	return nil
}
func (sl *ContentSubPath) UpdateObjectAfter(object object.VersionWriter) error {
	readme := doc.NewMarkDown()
	readme.WriteTitle("Description of folders", doc.LevelTitle).
		WriteLines(2)
	var row int
	for _, entry := range sl.Paths {
		readme.WriteTitle(entry.Path, doc.LevelNormal)
		readme.Write(entry.Description)
		readme.Write("\n\n")
		row++
	}

	//buf := bytes.NewBuffer([]byte(readme.String()))
	//if err := object.AddReader(io.NopCloser(buf), []string{"README.md"}, "", false, false); err != nil {
	if err := object.AddData([]byte(readme.String()), "README.md", true, "full", false, false); err != nil {
		return errors.Wrap(err, "cannot write 'README.md'")
	}
	return nil
}

func (sl *ContentSubPath) BuildObjectStatePath(originalPath string, area string) (string, error) {
	if area == "" {
		area = sl.area
	}
	if area == "full" {
		return originalPath, nil
	}
	subpath, ok := sl.Paths[area]
	if !ok {
		return "", errors.Errorf("invalid area '%s'", area)
	}
	path := filepath.ToSlash(filepath.Join(subpath.Path, originalPath))
	return path, nil
}

func (sl *ContentSubPath) BuildObjectExtractPath(originalPath string, area string) (string, error) {
	if area == "" {
		area = sl.area
	}
	if area == "full" {
		return originalPath, nil
	}
	subpath, ok := sl.Paths[area]
	if !ok {
		return "", errors.Errorf("invalid area '%s'", area)
	}
	originalPath = strings.TrimLeft(originalPath, "/")
	if !strings.HasPrefix(originalPath, subpath.Path) {
		return "", errors.Wrapf(object.ExtensionObjectExtractPathWrongAreaError, "'%s' does not belong to area '%s'", originalPath, area)
	}
	originalPath = strings.TrimLeft(strings.TrimPrefix(originalPath, subpath.Path), "/")
	return originalPath, nil
}

func (sl *ContentSubPath) GetAreaPath(area string) (string, error) {
	subpath, ok := sl.Paths[area]
	if !ok {
		return "", errors.Errorf("invalid area '%s'", sl.area)
	}
	return subpath.Path, nil
}

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (sl *ContentSubPath) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

// check interface satisfaction
var (
	_ extensiontypes.Extension             = &ContentSubPath{}
	_ extensiontypes.DefaultConfigProvider = &ContentSubPath{}
	_ object.ExtensionObjectContentPath    = &ContentSubPath{}
	_ object.ExtensionObjectChange         = &ContentSubPath{}
	_ object.ExtensionObjectStatePath      = &ContentSubPath{}
	_ object.ExtensionObjectExtractPath    = &ContentSubPath{}
	_ object.ExtensionArea                 = &ContentSubPath{}
	_ object.ExtensionMetadata             = &ContentSubPath{}
)
