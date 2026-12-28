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

package repository

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"path"
	"time"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/metadata"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/util"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
)

// UpgradeObject explicitly migrates an existing object to a newer OCFL specification version (e.g. 1.0 -> 1.1).
func (r *defaultRepository) UpgradeObject(ctx context.Context, id string, targetVersion version.OCFLVersion) error {
	if !version.ValidVersion(targetVersion) {
		return errors.Errorf("invalid or unsupported OCFL version '%s'", targetVersion)
	}
	if r.lock != nil {
		return r.lock.DoInWriteLock(ctx, id, func(ctx context.Context) error {
			return r.upgradeObjectInternal(ctx, id, targetVersion)
		})
	}
	return r.upgradeObjectInternal(ctx, id, targetVersion)
}

func (r *defaultRepository) upgradeObjectInternal(ctx context.Context, id string, targetVersion version.OCFLVersion) error {
	if !r.sr.IsWriteable() {
		return errors.New("cannot upgrade object: repository storage root is read-only")
	}

	exists, err := r.sr.ObjectExists(id)
	if err != nil {
		return errors.Wrapf(err, "cannot check if object '%s' exists", id)
	}
	if !exists {
		return errors.Errorf("cannot upgrade object '%s': object does not exist", id)
	}

	folder, err := r.sr.IdToFolder(id)
	if err != nil {
		return errors.Wrapf(err, "cannot map id '%s' to folder", id)
	}

	writeFS := r.sr.GetWriteFS()
	objFS, closer, err := appendfs.Sub(writeFS, folder)
	if err != nil {
		return errors.Wrapf(err, "cannot sub fsys for object '%s' at '%s'", id, folder)
	}
	if closer != nil {
		defer func() { _ = closer.Close() }()
	}

	curVer, err := util.GetObjectVersion(objFS)
	if err != nil {
		return errors.Wrapf(err, "cannot detect current version for object '%s'", id)
	}

	if curVer == targetVersion {
		return nil
	}

	if version.Less(targetVersion, curVer) {
		return errors.Errorf("cannot downgrade object '%s' from %s to %s", id, curVer, targetVersion)
	}

	// 1. Remove old namaste declaration & write new one
	oldNamaste := "0=ocfl_object_" + string(curVer)
	newNamaste := "0=ocfl_object_" + string(targetVersion)
	_ = writefs.Remove(objFS, oldNamaste)
	if _, err := writefs.WriteFile(objFS, newNamaste, []byte("ocfl_object_"+string(targetVersion)+"\n")); err != nil {
		return errors.Wrapf(err, "cannot write new namaste declaration '%s'", newNamaste)
	}

	// 2. Load the object to update the root inventory.json
	obj, err := ocfl.LoadObject(ctx, objFS, nil, r.logger)
	if err != nil {
		return errors.Wrapf(err, "cannot load object '%s' for upgrade", id)
	}
	defer func() { _ = obj.Close() }()

	inv := obj.GetInventory()
	if inv == nil {
		return errors.Errorf("object '%s' has no inventory", id)
	}

	specURI := inventory.Spec(targetVersion.GetInventoryType())
	inv.WithSpec(specURI)

	// Write root inventory.json and its checksum sidecar
	iFileName := "inventory.json"
	jsonBytes, err := json.Marshal(inv, jsontext.WithIndent("   "))
	if err != nil {
		return errors.Wrap(err, "cannot marshal upgraded inventory")
	}
	h, err := checksum.GetHash(inv.GetDigestAlgorithm())
	if err != nil {
		return errors.Wrapf(err, "invalid digest algorithm '%s'", string(inv.GetDigestAlgorithm()))
	}
	if _, err := h.Write(jsonBytes); err != nil {
		return errors.Wrap(err, "cannot create checksum of upgraded inventory")
	}
	checksumBytes := h.Sum(nil)
	checksumString := fmt.Sprintf("%x %s", checksumBytes, iFileName)

	iWriter, err := writefs.Create(objFS, iFileName)
	if err != nil {
		return errors.Wrap(err, "cannot write upgraded inventory.json")
	}
	if _, err := iWriter.Write(jsonBytes); err != nil {
		_ = iWriter.Close()
		return errors.Wrap(err, "cannot write to upgraded inventory.json")
	}
	if err := iWriter.Close(); err != nil {
		return errors.Wrap(err, "cannot close upgraded inventory.json")
	}

	csFileName := fmt.Sprintf("inventory.json.%s", string(inv.GetDigestAlgorithm()))
	iCSWriter, err := writefs.Create(objFS, csFileName)
	if err != nil {
		return errors.Wrapf(err, "cannot create '%s'", csFileName)
	}
	if _, err := iCSWriter.Write([]byte(checksumString)); err != nil {
		_ = iCSWriter.Close()
		return errors.Wrapf(err, "cannot write to '%s'", csFileName)
	}
	if err := iCSWriter.Close(); err != nil {
		return errors.Wrapf(err, "cannot close '%s'", csFileName)
	}

	if r.cache != nil && inv != nil {
		_ = r.cache.Put(ctx, inv)
	}
	if r.metadataStore != nil && inv != nil {
		_ = r.metadataStore.Put(ctx, &metadata.ObjectMetadata{
			ObjectID:        id,
			HeadVersion:     inv.GetHead(),
			OCFLVersion:     targetVersion,
			InventoryDigest: fmt.Sprintf("%x", checksumBytes),
			DigestAlgorithm: inv.GetDigestAlgorithm(),
			StoragePath:     folder,
			LastModified:    time.Now(),
		})
	}

	r.logger.Info().Msgf("successfully upgraded object '%s' from %s to %s", id, curVer, targetVersion)
	r.sr.SetModified()
	return nil
}

// PurgeObject permanently deletes the object directory and all its files from the storage root.
func (r *defaultRepository) PurgeObject(ctx context.Context, id string) error {
	if r.lock != nil {
		return r.lock.DoInWriteLock(ctx, id, func(ctx context.Context) error {
			return r.purgeObjectInternal(ctx, id)
		})
	}
	return r.purgeObjectInternal(ctx, id)
}

func (r *defaultRepository) purgeObjectInternal(ctx context.Context, id string) error {
	if !r.sr.IsWriteable() {
		return errors.New("cannot purge object: repository storage root is read-only")
	}
	folder, err := r.sr.IdToFolder(id)
	if err != nil {
		return errors.Wrapf(err, "cannot map id '%s' to folder", id)
	}
	writeFS := r.sr.GetWriteFS()
	if err := removeRecursive(ctx, writeFS, folder); err != nil {
		return errors.Wrapf(err, "failed to delete object folder '%s'", folder)
	}

	if r.cache != nil {
		_ = r.cache.Invalidate(ctx, id)
	}
	if r.metadataStore != nil {
		_ = r.metadataStore.Delete(ctx, id)
	}

	r.sr.SetModified()
	return nil
}

// removeRecursive walks the directory bottom-up and removes files and subdirectories.
func removeRecursive(ctx context.Context, fsys fs.FS, dir string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		// If dir doesn't exist, nothing to purge
		return nil
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		sub := path.Join(dir, entry.Name())
		if entry.IsDir() {
			if err := removeRecursive(ctx, fsys, sub); err != nil {
				return err
			}
		} else {
			if err := writefs.Remove(fsys, sub); err != nil {
				return err
			}
		}
	}
	return writefs.Remove(fsys, dir)
}

// StorageRoot returns the underlying [storageroot.StorageRoot].
func (r *defaultRepository) StorageRoot() storageroot.StorageRoot {
	return r.sr
}

// Close closes the underlying storage root and terminates any extension, cache, metadata, or lock managers.
func (r *defaultRepository) Close() error {
	var errs []error
	if r.lock != nil {
		if err := r.lock.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if r.cache != nil {
		if err := r.cache.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if r.metadataStore != nil {
		if err := r.metadataStore.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if r.sr != nil {
		if err := r.sr.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Combine(errs...)
}
