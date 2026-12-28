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

package extension

import (
	"encoding/json/jsontext"
	"io/fs"

	"emperror.dev/errors"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
)

// DefaultExtensionManagerName is the name of the default gocfl extension manager.
const DefaultExtensionManagerName = "NNNN-gocfl-extension-manager"

// DefaultExtensionInitialName is the name of the default initial extension.
const DefaultExtensionInitialName = "initial"

// ManagerTypeAssertionError is returned when a manager cannot be converted to the expected type.
var ManagerTypeAssertionError = errors.New("cannot convert manager to type")

// CreatorFunc is a function type that creates an Extension from raw data.
type CreatorFunc func(data jsontext.Value, extFS fs.FS) (Extension, error)

// Initial is an interface for extensions that handle initial object state.
type Initial interface {
	Extension
	// GetExtension returns the name of the initial extension.
	GetExtension() string
	// SetExtension sets the name of the initial extension.
	SetExtension(ext string)
}

// ManagerCore is the base interface for an extension manager.
// It manages a collection of extensions and provides methods for their lifecycle and configuration.
type ManagerCore[T any] interface {
	Extension
	// GetConfig returns the configuration of the manager.
	GetConfig() any
	// GetExtensions returns all extensions managed by this manager.
	GetExtensions() []Extension
	// Add adds an extension to the manager.
	Add(ext Extension) error
	// Finalize signals that no more extensions will be added and performs final setup.
	Finalize()
	// GetConfigName returns the configuration for a specific extension by name.
	GetConfigName(extName string) (any, error)
	// StoreRootLayout writes the storage root layout configuration.
	StoreRootLayout(fsys appendfs.FS) error
	// SetInitial sets the initial extension for the manager.
	SetInitial(initial Initial)
}

// ManagerConfig represents the configuration for an extension manager.
type ManagerConfig struct {
	*Config
	Sort      map[string][]string   `json:"sort"`      // Sorting rules for extensions.
	Exclusion map[string][][]string `json:"exclusion"` // Exclusion rules for extensions.
}
