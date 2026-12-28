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
	"io"
	"io/fs"
	"time"

	"emperror.dev/errors"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/metadata"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
)

// defaultObjectUpdater adapts [object.VersionWriter] to the [ObjectUpdater] interface.
type defaultObjectUpdater struct {
	writer object.VersionWriter
}

// AddData writes byte data to the logical path in the version writer.
func (u *defaultObjectUpdater) AddData(data []byte, logicalPath string) error {
	return u.writer.AddData(data, logicalPath, false, "", false, false)
}

// AddReader streams content from an io.ReadCloser into the version writer.
func (u *defaultObjectUpdater) AddReader(r io.ReadCloser, logicalPath string) error {
	_, err := u.writer.AddReader(r, []string{logicalPath}, "", false, false)
	return err
}

// AddFolder recursively adds all files from sourceFS into the version writer.
func (u *defaultObjectUpdater) AddFolder(sourceFS fs.FS) error {
	return u.writer.AddFolder(sourceFS, false, "")
}

// DeleteFile removes the logical path from the current version state.
func (u *defaultObjectUpdater) DeleteFile(logicalPath string) error {
	return u.writer.DeleteFile(logicalPath, "")
}

// RenameFile moves or renames a logical path within the version state.
func (u *defaultObjectUpdater) RenameFile(sourceLogicalPath, destLogicalPath string) error {
	return u.writer.RenameFile(sourceLogicalPath, destLogicalPath, "")
}

// PutObject ingests an entire filesystem tree from sourceFS as a complete object version.
func (r *defaultRepository) PutObject(ctx context.Context, id string, sourceFS fs.FS, info VersionInfo) error {
	return r.UpdateObject(ctx, id, info, func(u ObjectUpdater) error {
		return u.AddFolder(sourceFS)
	})
}

// UpdateObject executes a transactional modification callback on the object.
// If the object does not exist, it is initialized; otherwise its latest state is updated.
func (r *defaultRepository) UpdateObject(ctx context.Context, id string, info VersionInfo, updateFn func(u ObjectUpdater) error) error {
	if r.lock != nil {
		return r.lock.DoInWriteLock(ctx, id, func(ctx context.Context) error {
			return r.updateObjectInternal(ctx, id, info, updateFn)
		})
	}
	return r.updateObjectInternal(ctx, id, info, updateFn)
}

func (r *defaultRepository) updateObjectInternal(ctx context.Context, id string, info VersionInfo, updateFn func(u ObjectUpdater) error) error {
	if !r.sr.IsWriteable() {
		return errors.New("cannot update object: repository storage root is read-only")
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

	exists, err := r.sr.ObjectExists(id)
	if err != nil {
		return errors.Wrapf(err, "cannot check if object '%s' exists", id)
	}

	var obj object.Object
	if !exists {
		initVer := r.targetVersion
		if initVer == "" {
			initVer = r.sr.GetVersion()
		}
		obj, err = ocfl.InitObject(ctx, objFS, nil, initVer, id, r.sr.GetDigest(), nil, r.logger)
		if err != nil {
			return errors.Wrapf(err, "cannot init object '%s'", id)
		}
	} else {
		obj, err = ocfl.LoadObject(ctx, objFS, nil, r.logger)
		if err != nil {
			return errors.Wrapf(err, "cannot load object '%s'", id)
		}

		if r.upgradeOnWrite {
			targetVer := r.targetVersion
			if targetVer == "" {
				targetVer = r.sr.GetVersion()
			}
			curVer := obj.GetOCFLVersion()
			if version.Less(curVer, targetVer) {
				r.logger.Info().Msgf("upgrade-on-write: upgrading object '%s' from %s to %s", id, curVer, targetVer)
				oldNamaste := "0=ocfl_object_" + string(curVer)
				newNamaste := "0=ocfl_object_" + string(targetVer)
				_ = writefs.Remove(objFS, oldNamaste)
				if _, err := writefs.WriteFile(objFS, newNamaste, []byte("ocfl_object_"+string(targetVer)+"\n")); err != nil {
					return errors.Wrapf(err, "cannot write new namaste declaration '%s'", newNamaste)
				}
				_ = obj.Close()
				obj, err = ocfl.LoadObject(ctx, objFS, nil, r.logger)
				if err != nil {
					return errors.Wrapf(err, "cannot reload object '%s' after upgrade", id)
				}
				if inv := obj.GetInventory(); inv != nil {
					inv.WithSpec(inventory.Spec(targetVer.GetInventoryType()))
				}
			}
		}
	}
	defer func() { _ = obj.Close() }()

	msg := info.Message
	if msg == "" {
		msg = "Auto-commit"
	}
	user := info.UserName
	if user == "" {
		user = "gocfl"
	}
	addr := info.UserAddress
	if addr == "" {
		addr = "gocfl@localhost"
	}

	vw, err := obj.StartUpdate(msg, user, addr, false)
	if err != nil {
		return errors.Wrapf(err, "cannot start update for object '%s'", id)
	}
	defer func() { _ = vw.Close() }()

	updater := &defaultObjectUpdater{writer: vw}
	if err := updateFn(updater); err != nil {
		return errors.Wrapf(err, "update callback failed for object '%s'", id)
	}

	if err := vw.Close(); err != nil {
		return errors.Wrapf(err, "cannot close and commit version writer for object '%s'", id)
	}

	inv := obj.GetInventory()
	if r.cache != nil && inv != nil {
		_ = r.cache.Put(ctx, inv)
	}
	if r.metadataStore != nil && inv != nil {
		_, digestString, _ := inv.Bytes()
		_ = r.metadataStore.Put(ctx, &metadata.ObjectMetadata{
			ObjectID:        id,
			HeadVersion:     inv.GetHead(),
			OCFLVersion:     obj.GetOCFLVersion(),
			InventoryDigest: digestString,
			DigestAlgorithm: inv.GetDigestAlgorithm(),
			StoragePath:     folder,
			LastModified:    time.Now(),
		})
	}

	r.sr.SetModified()
	return nil
}
