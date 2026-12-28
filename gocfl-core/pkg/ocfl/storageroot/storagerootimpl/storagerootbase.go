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
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"slices"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/validation"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

type StorageRootBaseConfig struct{}

// NewStorageRootBase creates an empty OCFL storage root base structure.
func NewStorageRootBase(ctx context.Context, fact factory.StorageRoot, defaultVersion version.OCFLVersion, extensionFactory extension.Factory[storageroot.ExtensionManager], conf any, logger ocfllogger.OCFLLogger) *StorageRootBase {
	storageRootBaseConfig, ok := conf.(*StorageRootBaseConfig)
	if conf != nil && !ok {
		logger.Error().Msg("invalid config type for storagerootbase")
	}
	ocfl := &StorageRootBase{
		ctx:     ctx,
		factory: fact,
		//fsys:             fsys,
		extensionFactory: extensionFactory,
		version:          defaultVersion,
		//extensionManager: extensionManager,
		config: storageRootBaseConfig,
		logger: logger,
	}
	return ocfl
}

type StorageRootBase struct {
	ctx              context.Context
	extensionFactory extension.Factory[storageroot.ExtensionManager]
	extensionManager storageroot.ExtensionManager
	logger           ocfllogger.OCFLLogger
	version          version.OCFLVersion
	digest           checksum.DigestAlgorithm
	modified         bool
	factory          factory.StorageRoot
	sourceFS         fs.FS
	appendFS         appendfs.FS
	config           *StorageRootBaseConfig
	inventoryCache   cache.InventoryCache
}

func (osr *StorageRootBase) Close() error {
	if osr.extensionManager != nil {
		return errors.WithStack(osr.extensionManager.Terminate())
	}
	return nil
}

func (osr *StorageRootBase) IsWriteable() bool {
	return osr.appendFS != nil
}

func (osr *StorageRootBase) WithDigestAlgorithm(digest checksum.DigestAlgorithm) storageroot.StorageRoot {
	osr.digest = digest
	return osr
}

func (osr *StorageRootBase) GetReadFS() fs.FS {
	return osr.sourceFS
}

func (osr *StorageRootBase) GetWriteFS() appendfs.FS {
	if osr.appendFS == nil {
		osr.logger.Panic().Msg("append fs is not set")
	}
	return osr.appendFS
}

func (osr *StorageRootBase) WithReadFS(sourceFS fs.FS) storageroot.StorageRoot {
	osr.sourceFS = sourceFS
	return osr
}

func (osr *StorageRootBase) WithWriteFS(appendFS appendfs.FS) storageroot.StorageRoot {
	osr.appendFS = appendFS
	return osr
}

func (osr *StorageRootBase) WithInventoryCache(c cache.InventoryCache) storageroot.StorageRoot {
	osr.inventoryCache = c
	return osr
}

func (osr *StorageRootBase) GetInventoryCache() cache.InventoryCache {
	return osr.inventoryCache
}

func (osr *StorageRootBase) GetExtensionManager() storageroot.ExtensionManager {
	return osr.extensionManager
}

func (osr *StorageRootBase) GetOCFLVersion() version.OCFLVersion {
	return osr.factory.GetVersion()
}

func (osr *StorageRootBase) GetLoader() storageroot.Loader {
	return osr.factory.NewStorageRootLoader(osr.ctx).SetStorageRoot(osr).SetExtensionFactory(osr.extensionFactory)
}

func (osr *StorageRootBase) GetInitializer() storageroot.Initializer {
	return osr.factory.NewStorageRootInitializer(osr.ctx).SetStorageRoot(osr)
}

func (osr *StorageRootBase) WithExtensionManager(extensionManager storageroot.ExtensionManager) storageroot.StorageRoot {
	osr.extensionManager = extensionManager
	return osr
}
func (osr *StorageRootBase) String() string {
	return fmt.Sprintf("StorageRoot: %v", osr.sourceFS)
}

func (osr *StorageRootBase) IsModified() bool {
	return osr.modified
}
func (osr *StorageRootBase) SetModified() {
	osr.modified = true
}

func (osr *StorageRootBase) GetDigest() checksum.DigestAlgorithm { return osr.digest }

func (osr *StorageRootBase) SetDigest(digest checksum.DigestAlgorithm) {
	if osr.digest == "" {
		osr.digest = digest
	}
}

func (osr *StorageRootBase) GetVersion() version.OCFLVersion { return osr.version }

func (osr *StorageRootBase) Context() context.Context { return osr.ctx }

func (osr *StorageRootBase) GetFolders() ([]string, error) {
	if osr.sourceFS == nil {
		return nil, errors.New("cannot read folders: read filesystem is not set")
	}
	dirs, err := fs.ReadDir(osr.sourceFS, ".")
	if err != nil {
		return nil, errors.Wrap(err, "cannot read folders of storage root")
	}
	var result []string
	for _, dir := range dirs {
		if !dir.IsDir() || dir.Name() == "." || dir.Name() == ".." {
			continue
		}
		result = append(result, dir.Name())
	}
	return result, nil
}

//
// Object Functions
//

func (osr *StorageRootBase) ObjectExists(id string) (bool, error) {
	//if we cannot read, there's no point in checking for existence of the object
	if osr.sourceFS == nil {
		return false, nil
	}
	folder, err := osr.extensionManager.BuildStorageRootPath(osr, id)
	if err != nil {
		return false, errors.Wrapf(err, "cannot build storage path for id %s", id)
	}
	subFS, err := writefs.Sub(osr.sourceFS, folder)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, errors.Wrapf(err, "cannot create subfs %s of %v", folder, osr.sourceFS)
	}
	dirs, err := fs.ReadDir(subFS, ".")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, errors.Wrapf(err, "cannot read content of %s", folder)
	}
	return len(dirs) > 0, nil
}

// GetObjectFolders returns all folder trees which end in a folder containing a file.
func (osr *StorageRootBase) GetObjectFolders() ([]string, error) {
	if osr.sourceFS == nil {
		return nil, errors.New("cannot get object folders: read filesystem is not set")
	}
	var recurse func(base string) ([]string, error)
	recurse = func(base string) ([]string, error) {
		des, err := fs.ReadDir(osr.sourceFS, base)
		if err != nil {
			return nil, errors.Wrapf(err, "cannot read content of %s", base)
		}
		var result []string
		for _, de := range des {
			currPath := filepath.ToSlash(filepath.Join(base, de.Name()))
			// directory hierarchy must contain only folders, no files --> if file exists, it's an object folder
			if de.IsDir() {
				dirs, err := recurse(currPath)
				if err != nil {
					return nil, errors.Wrapf(err, "cannot recurse into %s", currPath)
				}
				result = append(result, dirs...)
			} else {
				if de.Name() == "." || de.Name() == ".." {
					continue
				}
				result = append(result, base)
				break
			}

		}
		return result, nil
	}
	dirs, err := osr.GetFolders()
	if err != nil {
		return nil, errors.WithStack(err)
	}
	var result []string
	for _, dir := range dirs {
		if dir == "extensions" {
			continue
		}
		dirs, err := recurse(dir)
		if err != nil {
			return nil, errors.WithStack(err)
		}
		result = append(result, dirs...)
	}
	return result, nil
}

func (osr *StorageRootBase) IdToFolder(id string) (folder string, err error) {
	folder, err = osr.extensionManager.BuildStorageRootPath(osr, id)
	return folder, errors.WithStack(err)
}

//
// Check functions
//

func (osr *StorageRootBase) Check() error {
	// https://ocfl.io/1.0/spec/validation-codes.html

	if err := osr.CheckDirectory(); err != nil {
		return errors.WithStack(err)
	}
	osr.logger.Info().Msgf("StorageRoot with version '%s' found", osr.version)
	/*
		if err := osr.CheckObjects(); err != nil {
			return errors.WithStack(err)
		}
	*/

	return nil
}

func (osr *StorageRootBase) CheckDirectory() (err error) {
	if osr.sourceFS == nil {
		return errors.New("cannot check directory: read filesystem is not set")
	}
	// An OCFL Storage Root must contain a Root Conformance Declaration identifying it as such.
	files, err := fs.ReadDir(osr.sourceFS, ".")
	if err != nil {
		return errors.Wrap(err, "cannot get files")
	}
	var ver version.OCFLVersion
	for _, file := range files {
		if file.IsDir() {
			continue
		} else {
			// check for version file
			if matches := version.OCFLStorageRootVersionNamasteRegexp.FindStringSubmatch(file.Name()); matches != nil {
				// more than one version file is confusing...
				if ver != "" {
					osr.logger.ValidationError(validation.E076, "additional version file '%s' in storage root", file.Name())
				} else {
					ver = version.OCFLVersion(matches[1])
				}
			} else {
				// any files are ok -- https://ocfl.io/1.0/spec/#root-structure
			}
		}
	}
	// no version found
	if ver == "" {
		osr.logger.ValidationError(validation.E076, "no version file in storage root")
		osr.logger.ValidationError(validation.E077, "no version file in storage root")
	} else {
		osr.version = ver
	}
	return nil
}

func (osr *StorageRootBase) Stat(w io.Writer, _ string, _ string, statInfo []object.StatInfo) error {
	if _, err := fmt.Fprintf(w, "Storage Root\n"); err != nil {
		return errors.Wrap(err, "cannot write to writer")
	}
	if _, err := fmt.Fprintf(w, "OCFL Version: %s\n", osr.GetVersion()); err != nil {
		return errors.Wrap(err, "cannot write to writer")
	}
	if slices.Contains(statInfo, object.StatExtensionConfigs) || len(statInfo) == 0 {
		data, err := json.Marshal(osr.extensionManager.GetConfig(), jsontext.WithIndent("  "))
		if err != nil {
			return errors.Wrap(err, "cannot marshal ExtensionManagerConfig")
		}
		if _, err := fmt.Fprintf(w, "Initial Extension:\n---\n%s\n---\n", string(data)); err != nil {
			return errors.Wrap(err, "cannot write to writer")
		}
		if _, err := fmt.Fprintf(w, "Extension Configurations:\n"); err != nil {
			return errors.Wrap(err, "cannot write to writer")
		}
		for _, ext := range osr.extensionManager.GetExtensions() {
			cfg := ext.GetConfig()
			str, _ := json.Marshal(cfg, jsontext.WithIndent("  "))

			if _, err := fmt.Fprintf(w, "---\n%s\n", str); err != nil {
				return errors.Wrap(err, "cannot write to writer")
			}
		}
	}
	return nil
}

var _ storageroot.StorageRoot = (*StorageRootBase)(nil)
