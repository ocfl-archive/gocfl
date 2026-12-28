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

	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory/inventoryimpl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object/objectimpl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func NewFactoryBaseObject(version version.OCFLVersion, spec inventory.Spec, extensionFactory extension.Factory[object.ExtensionManager], logger ocfllogger.OCFLLogger) factory.Object {
	f := &FactoryBaseObject{
		logger:           logger,
		version:          version,
		spec:             spec,
		extensionFactory: extensionFactory,
		config:           make(map[object.ConfigName]any),
	}
	f.factory = f
	return f
}

type FactoryBaseObject struct {
	logger           ocfllogger.OCFLLogger
	version          version.OCFLVersion
	spec             inventory.Spec
	extensionFactory extension.Factory[object.ExtensionManager]
	config           map[object.ConfigName]any
	factory          factory.Object
}

func (f *FactoryBaseObject) GetConfig() map[object.ConfigName]any {
	return f.config
}

// WithConfig sets the configuration for the factory.
func (f *FactoryBaseObject) WithConfig(conf map[object.ConfigName]any) factory.Object {
	f.config = conf
	return f
}

func (f *FactoryBaseObject) Copy() factory.Object {
	return &FactoryBaseObject{
		logger:           f.logger,
		version:          f.version,
		spec:             f.spec,
		extensionFactory: f.extensionFactory,
		config:           f.config,
	}
}

func (f *FactoryBaseObject) GetVersion() version.OCFLVersion {
	return f.version
}

func (f *FactoryBaseObject) NewLoader(ctx context.Context) object.Loader {
	return objectimpl.NewLoader(ctx, f.factory, f.config[object.LoaderName], f.logger)
}

func (f *FactoryBaseObject) NewInitializer(ctx context.Context) object.Initializer {
	return objectimpl.NewInitializer(ctx, f.factory, f.config[object.InitializerName], f.logger)
}

func (f *FactoryBaseObject) NewValidator(ctx context.Context) object.Validator {
	return objectimpl.NewObjectBaseValidator(ctx, f.factory, f.config[object.ValidatorName], f.logger)
}

func (f *FactoryBaseObject) NewExtractor(ctx context.Context) object.Extractor {
	return objectimpl.NewExtractor(ctx, f.factory, f.config[object.ExtractorName], f.logger)
}

func (f *FactoryBaseObject) NewVersionWriter(ctx context.Context) object.VersionWriter {
	return objectimpl.NewVersionWriterBase(ctx, f.factory, f.config[object.VersionWriterName], f.logger)
}

func (f *FactoryBaseObject) NewVersionFSMap(context.Context) object.VersionFSMap {
	return objectimpl.NewVersionFSMap(f.logger)
}

func (f *FactoryBaseObject) NewObject(ctx context.Context) object.Object {
	if f.version == version.V20 {
		return objectimpl.NewObject20(ctx, f.factory, f.extensionFactory, f.config[object.BaseName], f.logger)
	}
	return objectimpl.NewObjectBase(ctx, f.factory, f.version, f.extensionFactory, f.config[object.BaseName], f.logger)
}

func (f *FactoryBaseObject) NewInventory(ctx context.Context) inventory.Inventory {
	return inventoryimpl.NewInventoryBase(ctx, f.factory, f.version, f.spec, f.logger)
}

func (f *FactoryBaseObject) NewFixity(context.Context) inventory.Fixity {
	return inventoryimpl.NewFixityBase(
		[]checksum.DigestAlgorithm{checksum.DigestSHA256, checksum.DigestSHA512},
		f.logger,
	)
}

func (f *FactoryBaseObject) NewUser(context.Context) inventory.User {
	return inventoryimpl.NewUserBase(f.logger)
}

func (f *FactoryBaseObject) NewManifest(context.Context) inventory.Manifest {
	return inventoryimpl.NewManifestBase(f.logger)
}

func (f *FactoryBaseObject) NewVersions(ctx context.Context) inventory.Versions {
	return inventoryimpl.NewVersionsBase(ctx, f.factory, f.logger)
}
func (f *FactoryBaseObject) NewVersion(ctx context.Context) inventory.Version {
	return inventoryimpl.NewVersionBase(ctx, f.factory, f.logger)
}

func (f *FactoryBaseObject) NewState(context.Context) inventory.State {
	return inventoryimpl.NewStateBase(f.logger)
}

var _ factory.Object = (*FactoryBaseObject)(nil)
