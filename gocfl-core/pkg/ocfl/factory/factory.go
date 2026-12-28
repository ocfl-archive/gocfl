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

// Package factory provides unified factory interfaces for creating OCFL objects and storage roots.
// It combines sub-factories from various OCFL components into a single, cohesive interface.
package factory

import (
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
)

// Object is the unified factory interface for OCFL objects.
// It combines object and inventory factories and provides methods for configuration and cloning.
type Object interface {
	// Factory provides methods for creating object-related components.
	object.Factory
	// Factory provides methods for creating inventory-related components.
	inventory.Factory
	// GetVersion returns the OCFL version used by the factory.
	GetVersion() version.OCFLVersion
	// WithConfig sets the configuration for the factory.
	WithConfig(config map[object.ConfigName]any) Object
	// GetConfig returns the configuration for the factory.
	GetConfig() map[object.ConfigName]any
	// Copy returns a deep copy of the factory.
	Copy() Object
}

// StorageRoot is the unified factory interface for OCFL storage roots.
// It provides methods for configuration and cloning of storage root factories.
type StorageRoot interface {
	// Factory provides methods for creating storage root-related components.
	storageroot.Factory
	// GetVersion returns the OCFL version used by the factory.
	GetVersion() version.OCFLVersion
	// WithConfig sets the configuration for the factory.
	WithConfig(config map[storageroot.ConfigName]any) StorageRoot
	// Copy returns a deep copy of the factory.
	Copy() StorageRoot
}
