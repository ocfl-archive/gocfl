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
	"path"

	"emperror.dev/errors"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
)

// ContainsObject checks if an object with the given ID exists within the repository.
func (r *defaultRepository) ContainsObject(ctx context.Context, id string) (bool, error) {
	if r.metadataStore != nil {
		found, err := r.metadataStore.Contains(ctx, id)
		if err == nil && found {
			return true, nil
		}
	}
	if r.cache != nil {
		_, found, err := r.cache.Get(ctx, id)
		if err == nil && found {
			return true, nil
		}
	}
	return r.sr.ObjectExists(id)
}

// GetInventory retrieves the parsed root inventory for the specified object ID,
// utilizing the configured cache if available.
func (r *defaultRepository) GetInventory(ctx context.Context, id string) (inventory.Inventory, error) {
	if r.lock != nil {
		var inv inventory.Inventory
		err := r.lock.DoInReadLock(ctx, id, func(ctx context.Context) error {
			var err error
			inv, err = r.getInventoryInternal(ctx, id)
			return err
		})
		return inv, err
	}
	return r.getInventoryInternal(ctx, id)
}

func (r *defaultRepository) getInventoryInternal(ctx context.Context, id string) (inventory.Inventory, error) {
	if r.cache != nil {
		if inv, found, err := r.cache.Get(ctx, id); err == nil && found && inv != nil {
			return inv, nil
		}
	}

	readFS := r.sr.GetReadFS()
	if readFS == nil {
		return nil, errors.New("cannot get inventory: repository storage root has no readable filesystem")
	}
	folder, err := r.sr.IdToFolder(id)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot map id '%s' to folder", id)
	}
	objFS, err := fs.Sub(readFS, folder)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot sub fsys for object '%s'", id)
	}
	obj, err := ocfl.LoadObject(ctx, objFS, nil, r.logger)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot load object '%s'", id)
	}
	if r.cache != nil {
		obj = obj.WithInventoryCache(r.cache)
	}
	defer func() { _ = obj.Close() }()

	inv := obj.GetInventory()
	if inv == nil {
		return nil, errors.Errorf("object '%s' has no inventory", id)
	}
	return inv, nil
}

// DescribeObject loads the object and extracts summary details, HEAD version number,
// digest algorithm, and inventory metadata.
func (r *defaultRepository) DescribeObject(ctx context.Context, id string) (*ObjectDetails, error) {
	if r.lock != nil {
		var details *ObjectDetails
		err := r.lock.DoInReadLock(ctx, id, func(ctx context.Context) error {
			var err error
			details, err = r.describeObjectInternal(ctx, id)
			return err
		})
		return details, err
	}
	return r.describeObjectInternal(ctx, id)
}

func (r *defaultRepository) describeObjectInternal(ctx context.Context, id string) (*ObjectDetails, error) {
	readFS := r.sr.GetReadFS()
	if readFS == nil {
		return nil, errors.New("cannot describe object: repository storage root has no readable filesystem")
	}
	folder, err := r.sr.IdToFolder(id)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot map id '%s' to folder", id)
	}
	objFS, err := fs.Sub(readFS, folder)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot sub fsys for object '%s'", id)
	}
	obj, err := ocfl.LoadObject(ctx, objFS, nil, r.logger)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot load object '%s'", id)
	}
	if r.cache != nil {
		obj = obj.WithInventoryCache(r.cache)
	}
	defer func() { _ = obj.Close() }()

	inv := obj.GetInventory()
	ext := obj.GetExtractor()
	defer func() { _ = ext.Close() }()

	meta, err := ext.GetMetadata()
	if err != nil {
		return nil, errors.Wrapf(err, "cannot get metadata for object '%s'", id)
	}

	return &ObjectDetails{
		ID:              id,
		OCFLVersion:     obj.GetOCFLVersion(),
		Head:            inv.GetHead(),
		DigestAlgorithm: inv.GetDigestAlgorithm(),
		Metadata:        meta,
	}, nil
}

// GetObject extracts the logical file tree of a version into destFS.
func (r *defaultRepository) GetObject(ctx context.Context, id string, destFS appendfs.FS, ver *inventory.VersionNumber) error {
	if r.lock != nil {
		return r.lock.DoInReadLock(ctx, id, func(ctx context.Context) error {
			return r.getObjectInternal(ctx, id, destFS, ver)
		})
	}
	return r.getObjectInternal(ctx, id, destFS, ver)
}

func (r *defaultRepository) getObjectInternal(ctx context.Context, id string, destFS appendfs.FS, ver *inventory.VersionNumber) error {
	readFS := r.sr.GetReadFS()
	if readFS == nil {
		return errors.New("cannot get object: repository storage root has no readable filesystem")
	}
	folder, err := r.sr.IdToFolder(id)
	if err != nil {
		return errors.Wrapf(err, "cannot map id '%s' to folder", id)
	}
	return ocfl.Extract(ctx, readFS, destFS, folder, ver, false, "", r.logger)
}

// OpenFileReader opens a streaming read handle for a specific logical file in the object's HEAD state.
func (r *defaultRepository) OpenFileReader(ctx context.Context, id string, logicalPath string) (io.ReadCloser, error) {
	if r.lock != nil {
		unlock, err := r.lock.RLock(ctx, id)
		if err != nil {
			return nil, err
		}
		rc, err := r.openFileReaderInternal(ctx, id, logicalPath)
		if err != nil {
			_ = unlock()
			return nil, err
		}
		return &closableReader{
			ReadCloser: rc,
			onClose:    unlock,
		}, nil
	}
	return r.openFileReaderInternal(ctx, id, logicalPath)
}

func (r *defaultRepository) openFileReaderInternal(ctx context.Context, id string, logicalPath string) (io.ReadCloser, error) {
	readFS := r.sr.GetReadFS()
	if readFS == nil {
		return nil, errors.New("cannot open file reader: repository storage root has no readable filesystem")
	}
	folder, err := r.sr.IdToFolder(id)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot map id '%s' to folder", id)
	}
	objFS, err := fs.Sub(readFS, folder)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot sub fsys for object '%s'", id)
	}
	obj, err := ocfl.LoadObject(ctx, objFS, nil, r.logger)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot load object '%s'", id)
	}
	if r.cache != nil {
		obj = obj.WithInventoryCache(r.cache)
	}

	inv := obj.GetInventory()
	if inv == nil {
		_ = obj.Close()
		return nil, errors.Errorf("object '%s' has no inventory", id)
	}

	// Find internal physical path for the logical path
	var foundPath string
	cleanLogical := path.Clean(logicalPath)
	err = inv.IterateFiles(nil, func(internals, externals []string, digest string) error {
		for _, ext := range externals {
			if path.Clean(ext) == cleanLogical && len(internals) > 0 {
				foundPath = internals[0]
				return nil
			}
		}
		return nil
	})
	if err != nil {
		_ = obj.Close()
		return nil, errors.Wrapf(err, "failed to scan state files for '%s'", logicalPath)
	}

	if foundPath == "" {
		_ = obj.Close()
		return nil, errors.Errorf("file '%s' not found in HEAD state of object '%s'", logicalPath, id)
	}

	fp, err := objFS.Open(foundPath)
	if err != nil {
		_ = obj.Close()
		return nil, errors.Wrapf(err, "cannot open file '%s' at '%s'", logicalPath, foundPath)
	}

	return &closableReader{
		ReadCloser: fp,
		onClose: func() error {
			return obj.Close()
		},
	}, nil
}

// closableReader wraps an [io.ReadCloser] alongside an onClose hook (e.g. closing the underlying OCFL object).
type closableReader struct {
	io.ReadCloser
	onClose func() error
}

// Close closes the underlying reader and invokes the onClose hook, returning combined errors if any occur.
func (cr *closableReader) Close() error {
	return errors.Combine(cr.ReadCloser.Close(), cr.onClose())
}
