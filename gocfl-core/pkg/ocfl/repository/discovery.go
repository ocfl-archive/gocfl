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
	"iter"
	"path"

	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
)

// ObjectIDs returns an iterator sequence ([iter.Seq2]) that scans the storage root or queries the metadata store and yields object IDs lazily.
func (r *defaultRepository) ObjectIDs(ctx context.Context) iter.Seq2[string, error] {
	if r.metadataStore != nil {
		return r.metadataStore.IterObjectIDs(ctx)
	}
	return func(yield func(string, error) bool) {
		readFS := r.sr.GetReadFS()
		if readFS == nil {
			yield("", errors.New("cannot list object IDs: repository storage root has no readable filesystem"))
			return
		}
		folders, err := findObjectFolders(ctx, readFS, ".")
		if err != nil {
			yield("", errors.Wrap(err, "cannot retrieve object folders"))
			return
		}

		for _, folder := range folders {
			if err := ctx.Err(); err != nil {
				yield("", err)
				return
			}
			objFS, err := fs.Sub(readFS, folder)
			if err != nil {
				r.logger.Warn().Msgf("cannot sub fsys for folder '%s': %v", folder, err)
				continue
			}
			obj, err := ocfl.LoadObject(ctx, objFS, nil, r.logger)
			if err != nil {
				r.logger.Warn().Msgf("cannot load object at folder '%s': %v", folder, err)
				continue
			}
			var id string
			if inv := obj.GetInventory(); inv != nil {
				id = inv.GetID()
			}
			_ = obj.Close()
			if id != "" {
				if !yield(id, nil) {
					return
				}
			}
		}
	}
}

// ListObjectIDs discovers and collects all object IDs in the storage root into a slice.
func (r *defaultRepository) ListObjectIDs(ctx context.Context) ([]string, error) {
	var ids []string
	for id, err := range r.ObjectIDs(ctx) {
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// findObjectFolders recursively discovers all directories ending in an OCFL object declaration.
func findObjectFolders(ctx context.Context, fsys fs.FS, currentPath string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(fsys, currentPath)
	if err != nil {
		return nil, err
	}
	var hasFile bool
	var subDirs []string
	for _, entry := range entries {
		name := entry.Name()
		if name == "." || name == ".." || name == "" {
			continue
		}
		if entry.IsDir() {
			if (currentPath == "." || currentPath == "") && name == "extensions" {
				continue
			}
			subDirs = append(subDirs, name)
		} else {
			hasFile = true
		}
	}

	if hasFile && currentPath != "." && currentPath != "" {
		return []string{currentPath}, nil
	}

	var results []string
	for _, subDir := range subDirs {
		var nextPath string
		if currentPath == "." || currentPath == "" {
			nextPath = subDir
		} else {
			nextPath = path.Join(currentPath, subDir)
		}
		folders, err := findObjectFolders(ctx, fsys, nextPath)
		if err != nil {
			return nil, err
		}
		results = append(results, folders...)
	}
	return results, nil
}
