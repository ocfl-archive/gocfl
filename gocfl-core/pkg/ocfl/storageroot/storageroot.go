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

// Package storageroot contains the interfaces and abstractions for managing OCFL (Oxford Common File Layout) storage roots.
//
// A storage root is the top-level directory in an OCFL filesystem, containing OCFL objects
// and root-level configuration like the storage layout. This package provides interfaces
// for initializing, loading, and interacting with storage roots.
package storageroot

import (
	"fmt"
	"io"
	"io/fs"

	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
)

// Initializer is the interface for creating a new OCFL storage root.
type Initializer interface {
	io.Closer
	StorageRoot
	// Init initializes the storage root.
	Init() error
	// SetStorageRoot sets the storage root for the Initializer.
	SetStorageRoot(sr StorageRoot) Initializer
}

// Loader is the interface for loading an existing OCFL storage root.
type Loader interface {
	io.Closer
	// Load reads the storage root configuration and state.
	Load() error
	// SetStorageRoot sets the storage root for the Loader.
	SetStorageRoot(sr StorageRoot) Loader
	// SetExtensionFactory sets the factory for extension management.
	SetExtensionFactory(factory extension.Factory[ExtensionManager]) Loader
}

// StorageRoot is the main interface representing an OCFL storage root.
type StorageRoot interface {
	fmt.Stringer
	// IsWriteable returns true if the storage root is writable.
	IsWriteable() bool
	// GetLoader returns a Loader for this storage root.
	GetLoader() Loader
	// GetInitializer returns an Initializer for this storage root.
	GetInitializer() Initializer
	// WithReadFS sets the read-only filesystem for the storage root.
	WithReadFS(sourceFS fs.FS) StorageRoot
	// GetReadFS returns the read-only filesystem.
	GetReadFS() fs.FS
	// WithWriteFS sets the writable filesystem for the storage root.
	WithWriteFS(appendFS appendfs.FS) StorageRoot
	// GetWriteFS returns the writable filesystem.
	GetWriteFS() appendfs.FS
	// WithExtensionManager sets the extension manager for the storage root.
	WithExtensionManager(extensionManager ExtensionManager) StorageRoot
	// GetExtensionManager returns the extension manager.
	GetExtensionManager() ExtensionManager
	// GetDigest returns the default digest algorithm for the storage root.
	GetDigest() checksum.DigestAlgorithm
	// SetDigest sets the default digest algorithm for the storage root.
	SetDigest(digest checksum.DigestAlgorithm)
	// GetFolders returns all folders in the storage root.
	GetFolders() ([]string, error)
	// GetObjectFolders returns all folders containing OCFL objects.
	GetObjectFolders() ([]string, error)
	// ObjectExists checks if an object with the given ID exists in the storage root.
	ObjectExists(id string) (bool, error)
	// Check performs a validation check on the storage root.
	Check() error
	// IdToFolder maps an object ID to its storage folder path using the storage layout.
	IdToFolder(id string) (folder string, err error)
	// IsModified returns true if the storage root has been modified.
	IsModified() bool
	// SetModified marks the storage root as modified.
	SetModified()
	// GetVersion returns the OCFL version of the storage root.
	GetVersion() version.OCFLVersion
	// GetOCFLVersion returns the OCFL version of the storage root.
	GetOCFLVersion() version.OCFLVersion
	// Stat writes statistical information about the storage root and its objects.
	Stat(w io.Writer, path string, id string, statInfo []object.StatInfo) error
	// WithDigestAlgorithm sets the default digest algorithm and returns the storage root.
	WithDigestAlgorithm(digest checksum.DigestAlgorithm) StorageRoot
	// WithInventoryCache sets the inventory cache to be shared with objects loaded by this storage root.
	WithInventoryCache(c cache.InventoryCache) StorageRoot
	// GetInventoryCache returns the associated inventory cache, or nil if caching is not configured.
	GetInventoryCache() cache.InventoryCache
	// Close finalizes the storage root.
	Close() error
}
