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

package objectimpl

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

type ObjectBaseConfig struct{}

// NewObjectBase creates an empty ObjectBase structure
func NewObjectBase(ctx context.Context, fact factory.Object, _ version.OCFLVersion, extensionFactory extension.Factory[object.ExtensionManager], config any, logger ocfllogger.OCFLLogger) object.Object {
	objectbaseConfig, ok := config.(*ObjectBaseConfig)
	if config != nil && !ok {
		logger.Error().Msg("invalid config type for objectbase")
	}
	objectBase := &ObjectBase{
		extensionFactory: extensionFactory,
		//extensionManager: extensionManager.(object.ExtensionManager),
		ctx: ctx,
		//		fsys: nil,
		i: fact.NewInventory(ctx).WithWriteable(),
		//versionFolders:     []string{},
		versionInventories: map[string]inventory.Inventory{},
		changed:            false,
		logger:             logger,
		digest:             "",
		echo:               false,
		updateFiles:        []string{},
		area:               "",
		factory:            fact,
		config:             objectbaseConfig,
	}
	return objectBase
}

type ObjectBase struct {
	//	storageRoot        storageroot.StorageRoot
	extensionFactory extension.Factory[object.ExtensionManager]
	extensionManager object.ExtensionManager
	ctx              context.Context
	readFS           fs.FS
	writeFS          appendfs.FS
	i                inventory.Inventory
	//versionFolders     []string
	versionInventories map[string]inventory.Inventory
	changed            bool
	logger             ocfllogger.OCFLLogger
	//version            version.OCFLVersion
	digest         checksum.DigestAlgorithm
	echo           bool
	updateFiles    []string
	area           string
	factory        factory.Object
	config         *ObjectBaseConfig
	inventoryCache cache.InventoryCache
}

func (objectBase *ObjectBase) Close() error {
	if objectBase.extensionManager != nil {
		return errors.WithStack(objectBase.extensionManager.Terminate())
	}
	return nil
}

func (objectBase *ObjectBase) GetWriteFS() appendfs.FS {
	return objectBase.writeFS
}

func (objectBase *ObjectBase) GetFactory() factory.Object {
	return objectBase.factory
}

func (objectBase *ObjectBase) WithInventory(inv inventory.Inventory) object.Object {
	objectBase.i = inv
	return objectBase
}

func (objectBase *ObjectBase) WithExtensionManager(manager object.ExtensionManager) object.Object {
	objectBase.extensionManager = manager
	return objectBase
}

func (objectBase *ObjectBase) WithReadFS(fsys fs.FS) object.Object {
	objectBase.readFS = fsys
	return objectBase
}

func (objectBase *ObjectBase) WithWriteFS(fsys appendfs.FS) object.Object {
	objectBase.writeFS = fsys
	return objectBase
}

func (objectBase *ObjectBase) WithInventoryCache(c cache.InventoryCache) object.Object {
	objectBase.inventoryCache = c
	return objectBase
}

func (objectBase *ObjectBase) GetInventoryCache() cache.InventoryCache {
	return objectBase.inventoryCache
}

func (objectBase *ObjectBase) GetExtensionManager() object.ExtensionManager {
	return objectBase.extensionManager
}

func (objectBase *ObjectBase) IsModified() bool { return objectBase.i.IsModified() }

func (objectBase *ObjectBase) Stat(w io.Writer, statInfo []object.StatInfo) error {
	_, _ = fmt.Fprintf(w, "[%s] Path: %s\n", objectBase.i.GetID(), objectBase.i.GetDigestAlgorithm())
	i := objectBase.i
	_, _ = fmt.Fprintf(w, "[%s] Head: %s\n", objectBase.i.GetID(), i.GetHead())
	fixity := i.GetFixity()
	var algs []string
	for alg := range fixity.GetDigestAlgorithms() {
		algs = append(algs, string(alg))
	}
	_, _ = fmt.Fprintf(w, "[%s] Fixity: %s\n", objectBase.i.GetID(), strings.Join(algs, ", "))
	manifest := i.GetManifest()
	cnt := 0
	for _, files := range manifest.Iterate() {
		cnt += len(files)
	}

	var uniqueFileCount int
	for range manifest.Iterate() {
		uniqueFileCount++
	}
	_, _ = fmt.Fprintf(w, "[%s] Manifest: %v files (%v unique files)\n", objectBase.i.GetID(), cnt, uniqueFileCount)
	if slices.Contains(statInfo, object.StatObjectVersions) || len(statInfo) == 0 {
		for vString, ver := range i.GetVersions().Iterate() {
			_, _ = fmt.Fprintf(w, "[%s] Version %s\n", objectBase.i.GetID(), vString)
			_, _ = fmt.Fprintf(w, "[%s]     User: %s (%s)\n", objectBase.i.GetID(), ver.GetUser().GetName(), ver.GetUser().GetAddress())
			_, _ = fmt.Fprintf(w, "[%s]     Created: %s\n", objectBase.i.GetID(), ver.GetCreated().String())
			_, _ = fmt.Fprintf(w, "[%s]     Message: %s\n", objectBase.i.GetID(), ver.GetMessage())
			if slices.Contains(statInfo, object.StatObjectVersionState) || len(statInfo) == 0 {
				for cs, sList := range ver.GetState().Iterate() {
					for _, s := range sList {
						_, _ = fmt.Fprintf(w, "[%s]        %s\n", objectBase.i.GetID(), s)
						if slices.Contains(statInfo, object.StatObjectManifest) || len(statInfo) == 0 {
							ms, err := manifest.GetFiles(cs)
							if err != nil {
								if errors.Is(err, inventory.DigestNotFound) {
									continue
								}
								return errors.Wrapf(err, "cannot get files for manifest '%s'", objectBase.i.GetID())
							}
							for _, m := range ms {
								_, _ = fmt.Fprintf(w, "[%s]           %s\n", objectBase.i.GetID(), m)
							}
						}
					}
				}
			}
		}
	}
	if slices.Contains(statInfo, object.StatObjectExtensionConfigs) || len(statInfo) == 0 {
		data, err := json.Marshal(objectBase.extensionManager.GetConfig(), jsontext.WithIndent("  "))
		if err != nil {
			return errors.Wrap(err, "cannot marshal ExtensionManagerConfig")
		}
		_, _ = fmt.Fprintf(w, "[%s] Initial Extension:\n---\n%s\n---\n", objectBase.i.GetID(), string(data))
		_, _ = fmt.Fprintf(w, "[%s] Extension Configurations:\n", objectBase.i.GetID())
		for _, ext := range objectBase.extensionManager.GetExtensions() {
			cfg := ext.GetConfig()
			str, _ := json.Marshal(cfg, jsontext.WithIndent("  "))

			_, _ = fmt.Fprintf(w, "---\n%s\n", str)
		}
	}
	return nil
}

func (objectBase *ObjectBase) CreateInventory(id string, digestAlg checksum.DigestAlgorithm, fixityAlgs []checksum.DigestAlgorithm) (inventory.Inventory, error) {
	fixity := objectBase.factory.NewFixity(objectBase.ctx).WithAlgorithms(fixityAlgs...)
	inv := objectBase.factory.NewInventory(objectBase.ctx).
		WithID(id).
		WithDigestAlgorithm(digestAlg).
		WithFixity(fixity)

	/*
		inventory, err := inventory.NewInventory(objectBase.ctx, "new", objectBase.GetOCFLVersion(), objectBase.logger)
		if err != nil {
			return nil, errors.Wrap(err, "cannot create empty inventory")
		}
	*/
	/*
		if err := inventory.Init(id, digest, fixity); err != nil {
			return nil, errors.Wrap(err, "cannot initialize empty inventory")
		}
	*/

	return inv, inv.Finalize(true)
}

func (objectBase *ObjectBase) GetInventory() inventory.Inventory {
	if objectBase.i == nil {
		objectBase.i = objectBase.factory.NewInventory(objectBase.ctx)
	}
	return objectBase.i
}

func (objectBase *ObjectBase) GetDigestAlgorithm() checksum.DigestAlgorithm {
	return objectBase.i.GetDigestAlgorithm()
}

func (objectBase *ObjectBase) StartUpdate(msg string, UserName string, UserAddress string, echo bool) (object.VersionWriter, error) {
	objectBase.logger.Debug().Msgf("'%s' / '%s' / '%s'", msg, UserName, UserAddress)
	vw := objectBase.factory.NewVersionWriter(objectBase.ctx).
		WithObject(objectBase).
		WithEcho(echo)
	if err := vw.Init(msg, UserName, UserAddress); err != nil {
		return nil, errors.Wrap(err, "cannot initialize version writer")
	}
	return vw, nil
}

func (objectBase *ObjectBase) GetID() string {
	if objectBase.i == nil {
		return ""
	}
	return objectBase.i.GetID()
}

func (objectBase *ObjectBase) GetReadFS() fs.FS {
	return objectBase.readFS
}

func (objectBase *ObjectBase) GetValidator() object.Validator {
	return objectBase.factory.NewValidator(objectBase.ctx).WithObject(objectBase)
}

func (objectBase *ObjectBase) GetOCFLVersion() version.OCFLVersion {
	return objectBase.factory.GetVersion()
}

func (objectBase *ObjectBase) GetLoader() object.Loader {
	return objectBase.factory.NewLoader(objectBase.ctx).WithObject(objectBase).SetExtensionFactory(objectBase.extensionFactory)
}

func (objectBase *ObjectBase) GetInitializer() object.Initializer {
	return objectBase.factory.NewInitializer(objectBase.ctx).WithObject(objectBase)
}

func (objectBase *ObjectBase) GetExtractor() object.Extractor {
	return objectBase.factory.NewExtractor(objectBase.ctx).WithObject(objectBase)
}

/*
func (objectBase *ObjectBase) GetAreaPath(area string) (string, error) {
	path, err := objectBase.extensionManager.GetAreaPath(area)
	return path, errors.WithStack(err)
}
*/

var _ object.Object = (*ObjectBase)(nil)
