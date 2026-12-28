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
	"io/fs"
	"runtime"

	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"golang.org/x/sync/errgroup"
)

// ValidateObject validates the given object against the OCFL specification.
func (r *defaultRepository) ValidateObject(ctx context.Context, id string) error {
	if r.lock != nil {
		return r.lock.DoInReadLock(ctx, id, func(ctx context.Context) error {
			return r.validateObjectInternal(ctx, id)
		})
	}
	return r.validateObjectInternal(ctx, id)
}

func (r *defaultRepository) validateObjectInternal(ctx context.Context, id string) error {
	readFS := r.sr.GetReadFS()
	if readFS == nil {
		return errors.New("cannot validate object: repository storage root has no readable filesystem")
	}
	folder, err := r.sr.IdToFolder(id)
	if err != nil {
		return errors.Wrapf(err, "cannot map id '%s' to folder", id)
	}
	objFS, err := fs.Sub(readFS, folder)
	if err != nil {
		return errors.Wrapf(err, "cannot sub fsys for object '%s'", id)
	}
	return ocfl.ValidateObject(ctx, objFS, r.logger)
}

// ValidateRepository validates the storage root and concurrently validates all discovered objects.
func (r *defaultRepository) ValidateRepository(ctx context.Context) error {
	readFS := r.sr.GetReadFS()
	if readFS == nil {
		return errors.New("cannot validate repository: repository storage root has no readable filesystem")
	}
	if err := r.sr.Check(); err != nil {
		return errors.Wrap(err, "storage root check failed")
	}
	folders, err := findObjectFolders(ctx, readFS, ".")
	if err != nil {
		return errors.Wrap(err, "cannot list object folders")
	}

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(runtime.GOMAXPROCS(0) * 2)

	for _, folder := range folders {
		g.Go(func() error {
			objFS, err := fs.Sub(readFS, folder)
			if err != nil {
				return errors.Wrapf(err, "cannot sub fsys for folder '%s'", folder)
			}
			if err := ocfl.ValidateObject(gctx, objFS, r.logger); err != nil {
				return errors.Wrapf(err, "validation failed for object at '%s'", folder)
			}
			return nil
		})
	}

	return g.Wait()
}
