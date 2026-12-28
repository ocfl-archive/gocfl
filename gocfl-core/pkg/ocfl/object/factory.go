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

package object

import (
	"context"
)

// ConfigName represents the name of a configuration parameter for the object factory.
type ConfigName string

const (
	// BaseName is the configuration name for the object instance.
	BaseName ConfigName = "object"
	// ValidatorName is the configuration name for the validator instance.
	ValidatorName ConfigName = "validator"
	// LoaderName is the configuration name for the loader instance.
	LoaderName ConfigName = "loader"
	// InitializerName is the configuration name for the initializer instance.
	InitializerName ConfigName = "initializer"
	// ExtractorName is the configuration name for the extractor instance.
	ExtractorName ConfigName = "extractor"
	// VersionWriterName is the configuration name for the version writer instance.
	VersionWriterName ConfigName = "versionwriter"
)

// Factory is the interface for creating object components.
//
// This interface is also implemented by the Unified Factory in [pkg/ocfl/factory/factory.go].
// It's recommended to use the Unified Factory instead of calling this interface directly.
type Factory interface {
	// NewObject creates a new Object instance.
	NewObject(ctx context.Context) Object
	// NewLoader creates a new Loader instance.
	NewLoader(ctx context.Context) Loader
	// NewInitializer creates a new Initializer instance.
	NewInitializer(ctx context.Context) Initializer
	// NewValidator creates a new Validator instance.
	NewValidator(ctx context.Context) Validator
	// NewExtractor creates a new Extractor instance.
	NewExtractor(ctx context.Context) Extractor
	// NewVersionWriter creates a new VersionWriter instance.
	NewVersionWriter(ctx context.Context) VersionWriter
	// NewVersionFSMap creates a new VersionFSMap instance.
	NewVersionFSMap(ctx context.Context) VersionFSMap
}
