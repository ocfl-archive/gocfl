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

// Package ext_initial implements the OCFL "initial" extension.
// This extension allows indication that the semantics of a particular extension takes precedence over all other extensions.
package ext_initial

import (
	"embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io/fs"

	"emperror.dev/errors"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

// InitialName is the unique name of the extension.
const InitialName = "initial"

// InitialDoc contains the documentation for the extension.
//
//go:embed initial.md
var InitialDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

// GetInitialParams returns the external parameters supported by this extension.
func GetInitialParams() ([]*extension.ExternalParam, error) {
	return []*extension.ExternalParam{}, nil
}

func init() {
	extension.RegisterExtensionStorageRoot(InitialName, NewInitial, GetInitialParams, &InitialDoc)
	extension.RegisterExtensionObject(InitialName, NewInitial, GetInitialParams, &InitialDoc)
}

// NewInitial creates a new instance of the Initial extension with default configuration.
func NewInitial() (extension.Extension, error) {
	var config = &InitialConfig{
		Config: &extension.Config{
			ExtensionName: InitialName,
		},
		Extension: extension.DefaultExtensionManagerName,
	}
	sl := &Initial{
		InitialConfig: config,
	}
	return sl, nil
}

// InitialConfig holds the configuration for the initial extension.
type InitialConfig struct {
	*extension.Config
	Extension string `json:"extension"`
}

// Initial represents the initial extension instance.
type Initial struct {
	*InitialConfig
	logger                ocfllogger.OCFLLogger
	strictExtensionConfig bool
}

// WithLogger sets the logger for the extension and returns the extension itself.
func (sl *Initial) WithLogger(logger ocfllogger.OCFLLogger) extension.Extension {
	sl.logger = logger.With("extension", InitialName)
	return sl
}

// Load unmarshals the configuration data and initializes the extension.
func (sl *Initial) Load(data jsontext.Value, _ fs.FS) error {
	if err := extension.UnmarshalConfig(data, sl.InitialConfig, sl.strictExtensionConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal InitialConfig '%s'", string(data))
	}
	return nil
}

// Terminate cleans up any resources used by the extension.
func (sl *Initial) Terminate() error {
	return nil
}

// SetExtension sets the functional extension name.
func (sl *Initial) SetExtension(ext string) {
	sl.ExtensionName = ext
}

// GetExtension returns the functional extension name.
func (sl *Initial) GetExtension() string {
	return sl.InitialConfig.Extension
}

// GetConfig returns the extension's configuration.
func (sl *Initial) GetConfig() any {
	return sl.InitialConfig
}

// IsRegistered returns true if the extension is registered.
func (sl *Initial) IsRegistered() bool {
	return true
}

// SetParams sets external parameters for the extension.
func (sl *Initial) SetParams(params map[string]string) error {
	strict, err := extension.StrictExtensionConfigEnabled(params)
	if err != nil {
		return errors.Wrap(err, "invalid strict extension config parameter")
	}
	sl.strictExtensionConfig = strict
	name := fmt.Sprintf("ext-%s-%s", InitialName, "extension")
	if p, ok := params[name]; ok {
		sl.InitialConfig.Extension = p
	}
	return nil
}

// GetName returns the name of the extension.
func (sl *Initial) GetName() string { return InitialName }

// WriteConfig writes the extension's configuration to the storage root.
func (sl *Initial) WriteConfig(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot open config.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, sl.InitialConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}

	return nil
}

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (sl *Initial) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

// check interface satisfaction
var (
	_ extension.Extension             = &Initial{}
	_ extension.Initial               = &Initial{}
	_ extension.DefaultConfigProvider = &Initial{}
)
