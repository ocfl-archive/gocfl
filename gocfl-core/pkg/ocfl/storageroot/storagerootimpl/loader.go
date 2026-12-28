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
	"io/fs"

	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/validation"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func NewLoader(ctx context.Context, _ any, logger ocfllogger.OCFLLogger) *Loader {
	return &Loader{
		ctx:    ctx,
		logger: logger.With("task", "storage root loader"),
	}
}

type Loader struct {
	storageroot.StorageRoot
	ctx              context.Context
	extensionFactory extension.Factory[storageroot.ExtensionManager]
	sourceFS         fs.FS
	logger           ocfllogger.OCFLLogger
}

func (loader *Loader) Close() error {
	loader.sourceFS = nil
	return nil
}

func (loader *Loader) Load() error {
	loader.sourceFS = loader.GetReadFS()
	if loader.sourceFS == nil {
		return errors.New("sourceFS is nil. initialize StorageRoot with WithReadFS() first")
	}
	if err := loader.loadExtensionManager(); err != nil {
		return errors.Wrap(err, "loading extension manager")
	}
	return nil
}

func (loader *Loader) SetExtensionFactory(factory extension.Factory[storageroot.ExtensionManager]) storageroot.Loader {
	loader.extensionFactory = factory
	return loader
}

func (loader *Loader) SetStorageRoot(sr storageroot.StorageRoot) storageroot.Loader {
	loader.StorageRoot = sr
	return loader
}

func (loader *Loader) loadExtensionManager() error {
	var extensionFS fs.FS
	if f, err := loader.sourceFS.Open("extensions"); err == nil {
		_ = f.Close()
		extensionFS, err = fs.Sub(loader.sourceFS, "extensions")
		if err != nil {
			return errors.Wrapf(err, "cannot create subfs of %v for folder '%s'", loader.sourceFS, "extensions")
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return errors.Wrapf(err, "cannot open folder '%s' in %v", "extensions", loader.sourceFS)
	}
	manager, err := loader.extensionFactory.LoadExtensionManager(extensionFS)
	if err != nil {
		loader.logger.ValidationError(validation.W000, "cannot initialize all extensions in folder '%s': %v", extensionFS, err)
		if manager == nil {
			return errors.Wrap(err, "cannot create extension manager")
		}
	}
	extensionManager, ok := manager.(storageroot.ExtensionManager)
	if !ok {
		return errors.Errorf("extension manager does not implement storageroot.ExtensionManager")
	}
	loader.StorageRoot.WithExtensionManager(extensionManager)
	return nil
}

var _ storageroot.Loader = (*Loader)(nil)
