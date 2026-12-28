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

// Package ext_0002_flat_direct_storage_layout implementiert die OCFL-Erweiterung 0002-flat-direct-storage-layout.
//
// Diese Erweiterung bietet ein eins-zu-eins Mapping ohne Änderungen für das Speicherlayout.
package ext_0002_flat_direct_storage_layout

import (
	"embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"io/fs"

	"emperror.dev/errors"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

const StorageLayoutFlatDirectName = "0002-flat-direct-storage-layout"
const StorageLayoutFlatDirectDescription = "one to one mapping without changes"

//go:embed 0002-flat-direct-storage-layout.md
var StorageLayoutFlatDirectDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

func init() {
	extension.RegisterExtensionStorageRoot(StorageLayoutFlatDirectName, NewStorageLayoutFlatDirect, nil, &StorageLayoutFlatDirectDoc)
}

func NewStorageLayoutFlatDirect() (extension.Extension, error) {
	var config = &StorageLayoutFlatDirectConfig{
		Config: &extension.Config{
			ExtensionName: StorageLayoutFlatDirectName,
		},
	}
	sl := &StorageLayoutFlatDirect{
		StorageLayoutFlatDirectConfig: config,
	}
	return sl, nil
}

type StorageLayoutFlatDirectConfig struct {
	*extension.Config
}
type StorageLayoutFlatDirect struct {
	*StorageLayoutFlatDirectConfig
	logger ocfllogger.OCFLLogger
}

func (sl *StorageLayoutFlatDirect) WithLogger(logger ocfllogger.OCFLLogger) extension.Extension {
	sl.logger = logger.With("extension", StorageLayoutFlatDirectName)
	return sl
}

func (sl *StorageLayoutFlatDirect) Load(data jsontext.Value, _ fs.FS) error {
	if err := json.Unmarshal(data, sl.StorageLayoutFlatDirectConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal StorageLayoutFlatDirectConfig '%s'", string(data))
	}
	return nil
}

func (sl *StorageLayoutFlatDirect) Terminate() error {
	return nil
}

func (sl *StorageLayoutFlatDirect) GetConfig() any {
	return sl.StorageLayoutFlatDirectConfig
}

func (sl *StorageLayoutFlatDirect) IsRegistered() bool {
	return true
}

func (sl *StorageLayoutFlatDirect) Stat(_ io.Writer, _ []object.StatInfo) error {
	return nil
}

func (sl *StorageLayoutFlatDirect) SetParams(map[string]string) error {
	return nil
}

func (sl *StorageLayoutFlatDirect) GetName() string { return StorageLayoutFlatDirectName }

func (sl *StorageLayoutFlatDirect) WriteConfig(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot open config.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, sl.StorageLayoutFlatDirectConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

func (sl *StorageLayoutFlatDirect) WriteLayout(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "ocfl_layout.json")
	if err != nil {
		return errors.Wrap(err, "cannot open ocfl_layout.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, struct {
		Extension   string `json:"extension"`
		Description string `json:"description"`
	}{
		Extension:   StorageLayoutFlatDirectName,
		Description: StorageLayoutFlatDirectDescription,
	}, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

func (sl *StorageLayoutFlatDirect) BuildStorageRootPath(_ storageroot.StorageRoot, id string) (string, error) {
	return id, nil
}

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (sl *StorageLayoutFlatDirect) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

// check interface satisfaction
var (
	_ extension.Extension                  = &StorageLayoutFlatDirect{}
	_ extension.DefaultConfigProvider      = &StorageLayoutFlatDirect{}
	_ storageroot.ExtensionStorageRootPath = &StorageLayoutFlatDirect{}
)
