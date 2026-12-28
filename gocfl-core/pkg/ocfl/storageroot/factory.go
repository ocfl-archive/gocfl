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

package storageroot

import (
	"context"
)

// ConfigName represents the name of a configuration parameter for the storage root factory.
type ConfigName string

const (
	// BaseName is the configuration name for the storage root instance.
	BaseName ConfigName = "storageroot"
	// InitializerName is the configuration name for the initializer instance.
	InitializerName ConfigName = "initializer"
	// LoaderName is the configuration name for the loader instance.
	LoaderName ConfigName = "loader"
)

// Factory is the interface for creating storage root components.
//
// This interface is also implemented by the Unified Factory in [pkg/ocfl/factory/factory.go].
// It's recommended to use the Unified Factory instead of calling this interface directly.
type Factory interface {
	// NewStorageRoot creates a new StorageRoot instance.
	NewStorageRoot(ctx context.Context) StorageRoot
	// NewStorageRootInitializer creates a new Initializer instance.
	NewStorageRootInitializer(ctx context.Context) Initializer
	// NewStorageRootLoader creates a new Loader instance.
	NewStorageRootLoader(ctx context.Context) Loader
}
