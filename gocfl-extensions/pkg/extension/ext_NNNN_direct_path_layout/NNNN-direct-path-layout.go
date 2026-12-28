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

package ext_NNNN_direct_path_layout

import (
	"embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io/fs"

	"emperror.dev/errors"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

const DirectPathLayoutName = "NNNN-direct-path-layout"
const DirectPathLayoutDescription = "direct path storage layout"

//go:embed NNNN-direct-path-layout.md
var DirectPathLayoutDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

func init() {
	extension.RegisterExtensionStorageRoot(DirectPathLayoutName, NewDirectPathLayout, nil, &DirectPathLayoutDoc)
}

type DirectPathLayoutConfig struct {
	*extension.Config
}

type DirectPathLayout struct {
	*DirectPathLayoutConfig
	logger ocfllogger.OCFLLogger
}

func NewDirectPathLayout() (extension.Extension, error) {
	var config = &DirectPathLayoutConfig{
		Config: &extension.Config{
			ExtensionName: DirectPathLayoutName,
		},
	}
	sl := &DirectPathLayout{
		DirectPathLayoutConfig: config,
	}
	return sl, nil
}

func (sl *DirectPathLayout) Load(data jsontext.Value, _ fs.FS) error {
	if err := json.Unmarshal(data, sl.DirectPathLayoutConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal DirectPathLayoutConfig '%s'", string(data))
	}
	return nil
}

func (sl *DirectPathLayout) GetConfig() any {
	return sl.DirectPathLayoutConfig
}

func (sl *DirectPathLayout) IsRegistered() bool {
	return false
}

func (sl *DirectPathLayout) WithLogger(logger ocfllogger.OCFLLogger) extension.Extension {
	sl.logger = logger.With("extension", DirectPathLayoutName)
	return sl
}

func (sl *DirectPathLayout) Terminate() error {
	return nil
}

func (sl *DirectPathLayout) SetParams(map[string]string) error {
	return nil
}

func (sl *DirectPathLayout) GetName() string { return DirectPathLayoutName }

func (sl *DirectPathLayout) GetConfigString() string {
	str, _ := json.Marshal(sl.DirectPathLayoutConfig, jsontext.WithIndent("  "))
	return string(str)
}

func (sl *DirectPathLayout) WriteLayout(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "ocfl_layout.json")
	if err != nil {
		return errors.Wrap(err, "cannot open ocfl_layout.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, struct {
		Extension   string `json:"extension"`
		Description string `json:"description"`
	}{
		Extension:   DirectPathLayoutName,
		Description: DirectPathLayoutDescription,
	}, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

func (sl *DirectPathLayout) WriteConfig(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot open config.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, sl.DirectPathLayoutConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

func (sl *DirectPathLayout) BuildStorageRootPath(_ storageroot.StorageRoot, id string) (string, error) {
	return id, nil
}

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (sl *DirectPathLayout) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

// check interface satisfaction
var (
	_ extension.Extension                  = &DirectPathLayout{}
	_ extension.DefaultConfigProvider      = &DirectPathLayout{}
	_ storageroot.ExtensionStorageRootPath = &DirectPathLayout{}
)
