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

	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/metadata"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

// defaultRepository is the standard implementation of the [Repository] facade.
type defaultRepository struct {
	sr             storageroot.StorageRoot
	logger         ocfllogger.OCFLLogger
	lock           lock.ObjectLock
	cache          cache.InventoryCache
	metadataStore  metadata.ObjectMetadataStore
	upgradeOnWrite bool
	targetVersion  version.OCFLVersion
}

// RepositoryOption configures optional behavior and extensions for a [Repository] facade.
type RepositoryOption func(*defaultRepository)

// WithObjectLock configures an [lock.ObjectLock] (such as [lock.InMemoryObjectLock],
// [lock.DbObjectLock], or [lock.RedisObjectLock]) to serialize concurrent write operations
// on the same object ID.
func WithObjectLock(l lock.ObjectLock) RepositoryOption {
	return func(r *defaultRepository) {
		r.lock = l
	}
}

// WithInventoryCache configures an [cache.InventoryCache] (such as [cache.InMemoryInventoryCache]
// or [cache.RedisInventoryCache]) to cache parsed OCFL inventories and eliminate redundant storage I/O.
func WithInventoryCache(c cache.InventoryCache) RepositoryOption {
	return func(r *defaultRepository) {
		r.cache = c
	}
}

// WithMetadataStore configures an [metadata.ObjectMetadataStore] (such as [metadata.InMemoryMetadataStore]
// or [metadata.DbMetadataStore]) to maintain an O(1) relational metadata index and accelerate ID streaming.
func WithMetadataStore(s metadata.ObjectMetadataStore) RepositoryOption {
	return func(r *defaultRepository) {
		r.metadataStore = s
	}
}

// WithUpgradeOnWrite enables automatic transparent upgrades of OCFL objects to a newer specification version
// (defaulting to the storage root's version, or an explicitly specified target version) during write operations
// ([Repository.UpdateObject] and [Repository.PutObject]).
//
// When enabled, if an existing object is written to and its specification version is lower than the target version,
// the object's Namaste declaration and inventory type URI will be transparently upgraded as part of committing the new version.
func WithUpgradeOnWrite(target ...version.OCFLVersion) RepositoryOption {
	return func(r *defaultRepository) {
		r.upgradeOnWrite = true
		if len(target) > 0 && target[0] != "" {
			r.targetVersion = target[0]
		}
	}
}

// New creates a new [Repository] facade wrapping an already initialized or loaded [storageroot.StorageRoot].
//
// Example:
//
//	repo := repository.New(sr, logger, repository.WithObjectLock(lock), repository.WithInventoryCache(cache))
//	defer repo.Close()
func New(sr storageroot.StorageRoot, logger ocfllogger.OCFLLogger, opts ...RepositoryOption) Repository {
	r := &defaultRepository{
		sr:     sr,
		logger: logger,
	}
	for _, opt := range opts {
		opt(r)
	}
	if r.cache != nil && r.sr != nil {
		r.sr.WithInventoryCache(r.cache)
	}
	return r
}

// NewRepository is an alias for [New].
func NewRepository(sr storageroot.StorageRoot, logger ocfllogger.OCFLLogger, opts ...RepositoryOption) Repository {
	return New(sr, logger, opts...)
}

// NewFromFS loads a StorageRoot from the provided filesystem fsys and returns a ready-to-use [Repository] facade.
// It automatically detects the OCFL version, initializes the extension manager, and loads the storage root layout.
//
// Example:
//
//	repo, err := repository.NewFromFS(ctx, fsys, nil, logger, repository.WithObjectLock(lock))
//	if err != nil {
//	    log.Fatalf("failed to open OCFL repository: %v", err)
//	}
//	defer repo.Close()
func NewFromFS(ctx context.Context, fsys fs.FS, extensionParams map[string]string, logger ocfllogger.OCFLLogger, opts ...RepositoryOption) (Repository, error) {
	sr, err := ocfl.LoadStorageRoot(ctx, fsys, extensionParams, nil, logger)
	if err != nil {
		return nil, errors.Wrap(err, "cannot load storage root")
	}
	return New(sr, logger, opts...), nil
}

// NewRepositoryFromFS is an alias for [NewFromFS].
func NewRepositoryFromFS(ctx context.Context, fsys fs.FS, extensionParams map[string]string, logger ocfllogger.OCFLLogger, opts ...RepositoryOption) (Repository, error) {
	return NewFromFS(ctx, fsys, extensionParams, logger, opts...)
}
