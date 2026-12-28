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

package ocfl

import (
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory/factoryimpl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

// NewFactoryObject returns a FactoryObject for the specified OCFL version.
func NewFactoryObject(
	ver version.OCFLVersion,
	extensionFactory extension.Factory[object.ExtensionManager],
	logger ocfllogger.OCFLLogger,
) factory.Object {
	switch ver {
	case version.V10:
		return factoryimpl.NewFactoryObject10(extensionFactory, logger)
	case version.V11:
		return factoryimpl.NewFactoryObject11(extensionFactory, logger)
	case version.V20:
		return factoryimpl.NewFactoryObject20(extensionFactory, logger)
		// todo: should we do a default??? or add errors
	default:
		return factoryimpl.NewFactoryObject11(extensionFactory, logger)
	}
}

// NewFactoryStorageRoot returns a FactoryStorageRoot for the specified OCFL version.
func NewFactoryStorageRoot(
	ver version.OCFLVersion,
	extensionFactory extension.Factory[storageroot.ExtensionManager],
	logger ocfllogger.OCFLLogger,
) factory.StorageRoot {
	switch ver {
	case version.V10:
		return factoryimpl.NewFactoryStorageRoot10(extensionFactory, logger)
	case version.V11:
		return factoryimpl.NewFactoryStorageRoot11(extensionFactory, logger)
	case version.V20:
		return factoryimpl.NewFactoryStorageRoot20(extensionFactory, logger)
		// todo: should we do a default??? or add errors
	default:
		return factoryimpl.NewFactoryStorageRoot11(extensionFactory, logger)
	}
}
