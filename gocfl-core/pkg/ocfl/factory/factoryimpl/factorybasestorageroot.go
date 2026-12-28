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

package factoryimpl

import (
	"context"

	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot/storagerootimpl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func NewFactoryBaseStorageRoot(version version.OCFLVersion, extensionFactory extension.Factory[storageroot.ExtensionManager], logger ocfllogger.OCFLLogger) factory.StorageRoot {
	return &FactoryBaseStorageRoot{
		logger:           logger,
		version:          version,
		extensionFactory: extensionFactory,
		config:           make(map[storageroot.ConfigName]any),
	}
}

type FactoryBaseStorageRoot struct {
	logger           ocfllogger.OCFLLogger
	version          version.OCFLVersion
	extensionFactory extension.Factory[storageroot.ExtensionManager]
	config           map[storageroot.ConfigName]any
}

// WithConfig sets the configuration for the factory.
func (f *FactoryBaseStorageRoot) WithConfig(config map[storageroot.ConfigName]any) factory.StorageRoot {
	f.config = config
	return f
}

func (f *FactoryBaseStorageRoot) Copy() factory.StorageRoot {
	return &FactoryBaseStorageRoot{
		logger:           f.logger,
		version:          f.version,
		extensionFactory: f.extensionFactory,
		config:           f.config,
	}
}

func (f *FactoryBaseStorageRoot) GetVersion() version.OCFLVersion {
	return f.version
}

func (f *FactoryBaseStorageRoot) NewStorageRoot(ctx context.Context) storageroot.StorageRoot {
	return storagerootimpl.NewStorageRootBase(ctx, f, f.version, f.extensionFactory, f.config[storageroot.BaseName], f.logger)
}

func (f *FactoryBaseStorageRoot) NewStorageRootInitializer(ctx context.Context) storageroot.Initializer {
	return storagerootimpl.NewInitializer(ctx, f, f.extensionFactory, f.config[storageroot.InitializerName], f.logger)
}

func (f *FactoryBaseStorageRoot) NewStorageRootLoader(ctx context.Context) storageroot.Loader {
	return storagerootimpl.NewLoader(ctx, f.config[storageroot.LoaderName], f.logger)
}

var _ factory.StorageRoot = (*FactoryBaseStorageRoot)(nil)
