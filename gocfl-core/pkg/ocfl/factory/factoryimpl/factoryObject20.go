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
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object/objectimpl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func NewFactoryObject20(extensionFactory extension.Factory[object.ExtensionManager], logger ocfllogger.OCFLLogger) factory.Object {
	f := &factoryObject20{
		FactoryBaseObject: NewFactoryBaseObject(version.V20, inventory.Spec20, extensionFactory, logger).(*FactoryBaseObject),
		logger:            logger,
	}
	f.FactoryBaseObject.factory = f
	return f
}

type factoryObject20 struct {
	*FactoryBaseObject
	conf   map[object.ConfigName]any
	logger ocfllogger.OCFLLogger
}

func (f *factoryObject20) WithConfig(conf map[object.ConfigName]any) factory.Object {
	f.FactoryBaseObject.WithConfig(conf)
	f.conf = conf
	return f
}

func (f *factoryObject20) Copy() factory.Object {
	fNew := &factoryObject20{
		FactoryBaseObject: f.FactoryBaseObject.Copy().(*FactoryBaseObject),
		conf:              f.conf,
		logger:            f.logger,
	}
	fNew.FactoryBaseObject.factory = fNew
	return fNew
}

func (f *factoryObject20) NewLoader(ctx context.Context) object.Loader {
	return objectimpl.NewLoader20(
		ctx,
		f,
		f.GetConfig()[object.LoaderName],
		f.logger,
	)
}

func (f *factoryObject20) NewVersionWriter(ctx context.Context) object.VersionWriter {
	return objectimpl.NewVersionWriter20(
		ctx,
		f,
		f.GetConfig()[object.VersionWriterName],
		f.logger,
	)
}

func (f *factoryObject20) NewExtractor(ctx context.Context) object.Extractor {
	return objectimpl.NewExtractor20(
		ctx,
		f,
		f.GetConfig()[object.ExtractorName],
		f.logger,
	)
}

func (f *factoryObject20) NewValidator(ctx context.Context) object.Validator {
	return objectimpl.NewObjectBaseValidator20(
		ctx,
		f,
		f.GetConfig()[object.ValidatorName],
		f.logger,
	)
}

func (f *factoryObject20) NewVersionFSMap(context.Context) object.VersionFSMap {
	return objectimpl.NewVersionFSMap20(f.logger)
}

var _ factory.Object = (*factoryObject20)(nil)
