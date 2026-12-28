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
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/validation"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

type LoaderConfig struct{}

func NewLoader(ctx context.Context, factory factory.Object, config any, logger ocfllogger.OCFLLogger) *Loader {
	loaderConfig, ok := config.(*LoaderConfig)
	if config != nil && !ok {
		logger.Error().Msg("invalid config type for loader")
	}
	return &Loader{
		ctx:     ctx,
		factory: factory,
		logger:  logger.With("task", "loader"),
		config:  loaderConfig,
	}
}

type Loader struct {
	obj              object.Object
	ctx              context.Context
	extensionFactory extension.Factory[object.ExtensionManager]
	logger           ocfllogger.OCFLLogger
	factory          factory.Object
	config           *LoaderConfig
}

func (loader *Loader) GetFS() fs.FS {
	return loader.obj.GetReadFS()
}

func (loader *Loader) Load() error {
	if loader.obj.GetReadFS() == nil {
		return errors.New("object read FS is nil")
	}
	if err := loader.loadExtensionManager(); err != nil {
		return errors.Wrap(err, "loading extension manager")
	}
	if err := loader.loadInventory(); err != nil {
		return errors.Wrap(err, "cannot load inventory.json")
	}
	return nil
}

func (loader *Loader) SetExtensionFactory(factory extension.Factory[object.ExtensionManager]) object.Loader {
	loader.extensionFactory = factory
	return loader
}

func (loader *Loader) WithObject(o object.Object) object.Loader {
	loader.obj = o
	return loader
}

func (loader *Loader) Close() error {
	return nil
}

func (loader *Loader) findInventoryFile() (string, error) {
	// for version 1.0 and 1.1 there MUST be an inventory.json in the object root
	if slices.Contains([]version.OCFLVersion{version.V10, version.V11}, loader.obj.GetOCFLVersion()) {
		return "inventory.json", nil
	}
	dirs, err := fs.ReadDir(loader.obj.GetReadFS(), ".")
	if err != nil {
		return "", errors.Wrapf(err, "failed to read directory %v", loader.obj.GetReadFS())
	}
	for _, d := range dirs {
		if d.IsDir() {
			continue
		}
		if d.Name() == "inventory.json" {
			return "inventory.json", nil
		}
	}
	var headNumber int64
	var p string
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		folderName := d.Name()
		if len(folderName) == 0 || folderName[0] != 'v' {
			continue
		}
		num, err := strconv.ParseInt(strings.TrimLeft(strings.TrimSuffix(folderName[1:], ".zip"), "0"), 10, 64)
		if err != nil {
			return "", errors.Wrapf(err, "failed to parse version number from folder name '%s'", folderName)
		}
		if num > headNumber {
			p = path.Join(folderName, "inventory.json")
			headNumber = num
		}
	}
	if headNumber == 0 {
		return "", errors.Errorf("failed to find inventory.json in %v", loader.obj.GetReadFS())
	}
	return p, nil
}

func unmarshalInventoryData(ctx context.Context, data []byte, ver version.OCFLVersion, fact factory.Object, logger ocfllogger.OCFLLogger) (inventory.Inventory, error) {
	anyMap := map[string]any{}
	if err := json.Unmarshal(data, &anyMap); err != nil {
		return nil, errors.Wrapf(err, "cannot unmarshal json '%s'", string(data))
	}
	var iVer version.OCFLVersion
	t, ok := anyMap["type"]
	if !ok {
		return nil, errors.New("no type in inventory")
	}
	sStr, ok := t.(string)
	if !ok {
		return nil, errors.Errorf("type not a string in inventory - '%v'", t)
	}
	switch sStr {
	case "https://ocfl.io/1.1/spec/#inventory":
		iVer = version.V11
	case "https://ocfl.io/1.0/spec/#inventory":
		iVer = version.V10
	case "https://ocfl.io/2.0/spec/#inventory":
		iVer = version.V20
	default:
		// if we don't know anything use the old stuff
		return nil, errors.Errorf("unsupported inventory type '%s'", sStr)
	}
	if _, ok := anyMap["manifest"]; !ok {
		logger.ValidationError(validation.E041, "manifest not found in inventory")
	}
	if _, ok := anyMap["versions"]; !ok {
		logger.ValidationError(validation.E041, "versions not found in inventory")
	}
	if ver != iVer {
		logger.ValidationError(validation.E000, "version of inventory '%s' does not match version of object '%s'", iVer, ver)
	}
	inv := fact.NewInventory(ctx)
	if err := json.Unmarshal(data, inv); err != nil {
		// now lets try it again
		jsonMap := map[string]any{}
		// check for json format error
		if err2 := json.Unmarshal(data, &jsonMap); err2 != nil {
			logger.ValidationError(validation.E033, "json unmarshal error: %v", err2)
			logger.ValidationError(validation.E034, "json unmarshal error: %v", err2)
		} else {
			if _, ok := jsonMap["head"].(string); !ok {
				logger.ValidationError(validation.E040, "json head not a string: %v", jsonMap["head"])
			}
		}
		//return nil, errors.Wrapf(err, "cannot marshal data - '%s'", string(data))
	}

	return inv, inv.Finalize(false)
}

var inventorySideCarFormat = regexp.MustCompile(`^([a-fA-F0-9]+)\s+inventory.json$`)

func getInventorySidecarChecksum(objectFS fs.FS, sidecarPath string, logger ocfllogger.OCFLLogger) (string, error) {
	sidecarBytes, err := fs.ReadFile(objectFS, sidecarPath)
	if err != nil {
		if errors.Is(errors.Cause(err), fs.ErrNotExist) {
			logger.ValidationError(validation.E058, "sidecar '%v/%s' does not exist", objectFS, sidecarPath)
		} else {
			logger.ValidationError(validation.E060, "cannot read sidecar '%v/%s'", objectFS, sidecarPath)
		}
		return "", errors.Wrapf(err, "cannot read sidecar '%v/%s'", objectFS, sidecarPath)
		//		objectBase.logger.ValidationError(E058, "cannot read '%s': %v", sidecarPath, err)
	}

	digestString := strings.TrimSpace(string(sidecarBytes))
	matches := inventorySideCarFormat.FindStringSubmatch(digestString)
	if len(matches) == 0 {
		logger.ValidationError(validation.E061, "no suffix \" inventory.json\" in '%v/%s'", objectFS, sidecarPath)
		return "", errors.New(fmt.Sprintf("invalid digest file for inventory - '%s'", sidecarPath))
	}

	return matches[1], nil
}

func (loader *Loader) loadInventoryFile(filename string) (inventory.Inventory, error) {
	inv, _, err := loadInventoryFile(loader.ctx, loader.obj.GetReadFS(), filename, loader.obj.GetOCFLVersion(), loader.factory, loader.logger, validation.E063)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot load inventory file '%s'", filename)
	}
	return inv, nil
}
func loadInventoryFile(ctx context.Context, objectFS fs.FS, filename string, ver version.OCFLVersion, fact factory.Object, logger ocfllogger.OCFLLogger, missingCode validation.ErrorCode) (inventory.Inventory, string, error) {
	// load inventory file
	inventoryBytes, err := fs.ReadFile(objectFS, filename)
	if err != nil {
		if errors.Is(errors.Cause(err), fs.ErrNotExist) {
			logger.ValidationError(missingCode, "file '%v/%s' does not exist", objectFS, filename)
			return nil, "", errors.Wrapf(err, "inventory file '%v/%s' does not exist", objectFS, filename)
		}
		return nil, "", errors.Wrapf(err, "failed to read inventory file '%v/%s'", objectFS, filename)
	}
	inv, err := unmarshalInventoryData(ctx, inventoryBytes, ver, fact, logger)
	if err != nil {
		return nil, "", errors.Wrap(err, "cannot unmarshal inventory object")
	}
	if _, writeable := objectFS.(writefs.AppendFS); writeable {
		inv.WithWriteable()
	}

	digest := inv.GetDigestAlgorithm()

	// check digest for inventory
	sidecarPath := fmt.Sprintf("%s.%s", filename, digest)
	digestString, err := getInventorySidecarChecksum(objectFS, sidecarPath, logger)
	if err == nil {
		h, err := checksum.GetHash(digest)
		if err != nil {
			logger.ValidationError(validation.E060, "invalid hash %s in '%v/%s'", digest, objectFS, sidecarPath)
			return nil, "", errors.New(fmt.Sprintf("invalid digest file for inventory - '%s'", string(digest)))
		}
		h.Reset()
		h.Write(inventoryBytes)
		sumBytes := h.Sum(nil)
		inventoryDigestString := fmt.Sprintf("%x", sumBytes)
		if digestString != inventoryDigestString {
			logger.ValidationError(validation.E060, "'%s' != '%s'", digestString, inventoryDigestString)
		}
	}
	return inv, digestString, nil
}

func (loader *Loader) loadInventory() error {
	invCache := loader.obj.GetInventoryCache()
	objID := loader.obj.GetID()

	// 1. Cache Check (if cache is configured and object ID is known)
	if invCache != nil && objID != "" {
		if cachedInv, found, err := invCache.Get(loader.ctx, objID); err == nil && found && cachedInv != nil {
			loader.obj.WithInventory(cachedInv)
			return nil
		}
	}

	filename, err := loader.findInventoryFile()
	if err != nil {
		return errors.Wrap(err, "cannot find inventory file")
	}

	inv, err := loader.loadInventoryFile(filename)
	if err != nil {
		return errors.Wrapf(err, "failed to load inventory file '%s'", filename)
	}
	loader.obj.WithInventory(inv)

	// 2. Populate cache on load if present
	if invCache != nil && inv.GetID() != "" {
		_ = invCache.Put(loader.ctx, inv)
	}
	return nil
}

func (loader *Loader) loadExtensionManager() error {
	var extensionFS fs.FS
	if f, err := loader.obj.GetReadFS().Open("extensions"); err == nil {
		_ = f.Close()
		extensionFS, err = fs.Sub(loader.obj.GetReadFS(), "extensions")
		if err != nil {
			return errors.Wrapf(err, "cannot create subfs of %v for folder '%s'", loader.obj.GetReadFS(), "extensions")
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return errors.Wrapf(err, "cannot open folder '%s' in %v", "extensions", loader.obj.GetReadFS())
	}
	manager, err := loader.extensionFactory.LoadExtensionManager(extensionFS)
	if err != nil {
		loader.logger.ValidationError(validation.W000, "cannot initialize all extensions in folder '%s': %v", extensionFS, err)
		if manager == nil {
			return errors.Wrap(err, "cannot create extension manager")
		}
	}
	loader.obj.WithExtensionManager(manager)
	return nil
}

var _ object.Loader = (*Loader)(nil)
