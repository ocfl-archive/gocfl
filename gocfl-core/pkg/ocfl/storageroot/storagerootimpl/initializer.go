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

package storagerootimpl

import (
	"context"

	"emperror.dev/errors"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func NewInitializer(ctx context.Context, factory factory.StorageRoot, extensionFactory extension.Factory[storageroot.ExtensionManager], _ any, logger ocfllogger.OCFLLogger) storageroot.Initializer {
	return &initializer{
		ctx:              ctx,
		factory:          factory,
		extensionFactory: extensionFactory,
		logger:           logger.With("task", "storage root initializer"),
	}
}

type initializer struct {
	storageroot.StorageRoot
	storageRootFS    appendfs.FS
	logger           ocfllogger.OCFLLogger
	ctx              context.Context
	factory          factory.StorageRoot
	extensionFactory extension.Factory[storageroot.ExtensionManager]
}

func (init *initializer) Close() error {
	return nil
}

func (init *initializer) SetStorageRoot(sr storageroot.StorageRoot) storageroot.Initializer {
	init.StorageRoot = sr
	return init
}

func (init *initializer) Init() error {
	init.storageRootFS = init.GetWriteFS()
	if init.storageRootFS == nil {
		return errors.New("storageRootFS is nil. initialize StorageRoot with WithWriteFS() first")
	}
	if empty, err := writefs.IsEmpty(init.storageRootFS, ""); err != nil {
		if errors.Is(err, writefs.ErrNotImplemented) {
			init.logger.Warn().Msgf("cannot check whether %v is empty", init.storageRootFS)
		} else {
			return errors.Wrapf(err, "cannot check whether %v is empty", init.storageRootFS)
		}
	} else if !empty {
		return errors.Errorf("cannot create storage root. '%v' is not empty", init.storageRootFS)
	}
	extensionManager := init.GetExtensionManager()
	if extensionManager == nil {
		return errors.New("extension manager is nil. initialize with WithExtensionManager() first")
	}
	objectConformanceDeclaration := "ocfl_" + string(init.factory.GetVersion())
	objectConformanceDeclarationFile := "0=" + objectConformanceDeclaration
	if _, err := writefs.WriteFile(init.storageRootFS, objectConformanceDeclarationFile, []byte(objectConformanceDeclaration+"\n")); err != nil {
		return errors.Wrapf(err, "cannot create '%v/%s'", init.storageRootFS, objectConformanceDeclarationFile)
	}

	/*
		if err := writefs.MkDir(init.storageRootFS, "extensions"); err != nil {
			return errors.Wrapf(err, "cannot create '%v/%s'", init.storageRootFS, "extensions")
		}
	*/
	subFS, closer, err := appendfs.Sub(init.storageRootFS, "extensions")
	if err != nil {
		return errors.Wrapf(err, "cannot create subfs of %v for folder '%s'", init.storageRootFS, "extensions")
	}
	defer func() { _ = closer.Close() }()
	if err := init.GetExtensionManager().WriteConfig(subFS); err != nil {
		return errors.Wrapf(err, "cannot write extension config to %v", subFS)
	}

	for name, doc := range init.extensionFactory.GetExtensionDocs() {
		if doc == nil {
			continue
		}
		if _, err := writefs.WriteFile(init.storageRootFS, name+".md", []byte(*doc)); err != nil {
			return errors.Wrapf(err, "cannot write extension doc %v/%s", init.storageRootFS, name)
		}
	}
	if spec, ok := version.Spec[init.GetVersion()]; ok {
		specName := "ocfl_spec_" + init.GetVersion().String() + ".md"
		if _, err := writefs.WriteFile(init.storageRootFS, specName, []byte(spec)); err != nil {
			return errors.Wrapf(err, "cannot write extension doc %v/%s", init.storageRootFS, specName)
		}
	}

	if err := init.GetExtensionManager().StoreRootLayout(init.storageRootFS); err != nil {
		return errors.Wrap(err, "cannot store ocfl layout")
	}
	return nil

}

var _ storageroot.Initializer = (*initializer)(nil)
