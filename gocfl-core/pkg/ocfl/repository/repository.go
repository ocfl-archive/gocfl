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

// Package repository provides a high-level developer experience facade for interacting with an
// Oxford Common File Layout (OCFL) Storage Root and its contained OCFL Objects.
//
// The [Repository] facade is modeled after the ocfl-java (OcflRepository) client architecture.
// It is intended as an optional, developer-friendly abstraction layer that encapsulates storage
// layout management, object lifecycle, transactional updates, streaming reads, concurrent
// validation, and lazy iteration.
package repository

import (
	"context"
	"io"
	"io/fs"
	"iter"

	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
)

// VersionInfo encapsulates commit-level metadata when creating or updating an OCFL object version.
// If any fields are left empty during an update, sensible default fallback values are applied.
type VersionInfo struct {
	// Message is the human-readable commit message describing the changes in this version.
	// Defaults to "Auto-commit" if omitted.
	Message string

	// UserName is the name of the user or agent authoring this version.
	// Defaults to "gocfl" if omitted.
	UserName string

	// UserAddress is the URI or email address of the author (e.g. "mailto:alice@example.org").
	// Defaults to "gocfl@localhost" if omitted.
	UserAddress string
}

// ObjectUpdater is a fluent callback interface supplied to [Repository.UpdateObject].
// It provides high-level operations for staging additions, modifications, renames,
// and deletions of files within a new OCFL object version before committing.
type ObjectUpdater interface {
	// AddData adds in-memory raw byte content as a logical file at logicalPath.
	// If a file already exists at logicalPath in the staged version, it is overwritten.
	AddData(data []byte, logicalPath string) error

	// AddReader streams content from an [io.ReadCloser] into a logical file at logicalPath.
	// The reader is automatically closed when the operation completes or fails.
	AddReader(r io.ReadCloser, logicalPath string) error

	// AddFolder recursively walks the provided sourceFS filesystem and stages all files
	// into the object version, preserving their relative paths.
	AddFolder(sourceFS fs.FS) error

	// DeleteFile removes a file from the logical state of the new version.
	// Note: in accordance with OCFL immutability, previous versions retain historical copies.
	DeleteFile(logicalPath string) error

	// RenameFile moves or renames a logical file within the object's version state from
	// sourceLogicalPath to destLogicalPath.
	RenameFile(sourceLogicalPath, destLogicalPath string) error
}

// ObjectDetails provides structured summary information and metadata about an OCFL object.
type ObjectDetails struct {
	// ID is the unique identifier of the OCFL object.
	ID string

	// OCFLVersion is the OCFL specification version used by this object (e.g., v1.0, v1.1).
	OCFLVersion version.OCFLVersion

	// Head is the version number of the current HEAD version (e.g. "v1", "v2").
	Head *inventory.VersionNumber

	// DigestAlgorithm is the cryptographic digest algorithm used for the object inventory manifest (e.g. sha512).
	DigestAlgorithm checksum.DigestAlgorithm

	// Metadata contains detailed inventory metadata, version history, and fixity entries.
	Metadata *inventory.Metadata
}

// Repository provides a high-level developer experience facade for interacting with an
// OCFL Storage Root and its contained OCFL Objects.
//
// Design & Optional Use:
// The Repository facade is modeled after the ocfl-java (OcflRepository) client architecture.
// It is completely optional: developers requiring fine-grained control over internal extension
// hooks, raw inventory mutations, or manual factory lifecycles may continue using the lower-level
// [storageroot.StorageRoot] and [object.Object] APIs. For standard archival workflows, [Repository]
// significantly reduces boilerplate code and ensures transactional consistency.
//
// Thread Safety & Concurrency:
// Read operations can be safely executed concurrently. Write operations on distinct object IDs
// are safe when backed by concurrent-safe storage roots; updates to the same object ID should be
// serialized.
type Repository interface {
	io.Closer

	// ContainsObject checks whether an object with the given ID exists within the storage root.
	// Returns false if the object directory does not exist or contains no valid files.
	ContainsObject(ctx context.Context, id string) (bool, error)

	// DescribeObject retrieves summary structure details, HEAD version number, digest algorithm,
	// and version metadata for the specified object ID.
	// Requires a readable filesystem in the storage root.
	DescribeObject(ctx context.Context, id string) (*ObjectDetails, error)

	// PutObject ingests an entire directory tree from sourceFS as an object with the given ID.
	// If the object does not exist, it is initialized as v1; if it exists, a new version is created
	// containing the files from sourceFS.
	PutObject(ctx context.Context, id string, sourceFS fs.FS, info VersionInfo) error

	// UpdateObject executes a transactional modification on the specified object using a callback.
	// If the object does not exist, it is initialized automatically. Inside updateFn, callers can
	// add, replace, rename, or delete files via the [ObjectUpdater]. The changes are committed as a
	// new version when updateFn returns nil. If updateFn returns an error, changes are aborted.
	UpdateObject(ctx context.Context, id string, info VersionInfo, updateFn func(u ObjectUpdater) error) error

	// GetObject extracts the logical file tree of the specified version (or HEAD if ver is nil)
	// into the provided destination filesystem destFS.
	// Requires a readable filesystem in the storage root.
	GetObject(ctx context.Context, id string, destFS appendfs.FS, ver *inventory.VersionNumber) error

	// OpenFileReader opens a streaming [io.ReadCloser] for a single logical file within the object's
	// HEAD state. The returned reader must be closed by the caller to release underlying object resources.
	// Requires a readable filesystem in the storage root.
	OpenFileReader(ctx context.Context, id string, logicalPath string) (io.ReadCloser, error)

	// GetInventory retrieves the parsed root [inventory.Inventory] for the specified object ID,
	// utilizing the configured [cache.InventoryCache] if available.
	// Requires a readable filesystem in the storage root.
	GetInventory(ctx context.Context, id string) (inventory.Inventory, error)

	// ListObjectIDs discovers and returns a slice of all object IDs stored within the storage root.
	// For large repositories with many objects, prefer [Repository.ObjectIDs] for lazy streaming.
	// Requires a readable filesystem in the storage root.
	ListObjectIDs(ctx context.Context) ([]string, error)

	// ObjectIDs returns a lazy Go iterator (iter.Seq2[string, error]) yielding object IDs as they are
	// discovered during filesystem traversal. Supports context cancellation.
	// Requires a readable filesystem in the storage root.
	ObjectIDs(ctx context.Context) iter.Seq2[string, error]

	// ValidateObject validates a single object against the OCFL specification rules and checksum fixity.
	// Requires a readable filesystem in the storage root.
	ValidateObject(ctx context.Context, id string) error

	// ValidateRepository validates the storage root structure and concurrently validates all contained
	// OCFL objects using a bounded worker pool.
	// Requires a readable filesystem in the storage root.
	ValidateRepository(ctx context.Context) error

	// UpgradeObject explicitly migrates an existing object to a newer OCFL specification version (e.g. 1.0 -> 1.1).
	// It updates the Namaste declaration file in the object root, updates the root inventory specification type URI,
	// and regenerates the inventory sidecar digest. Historical version directories remain unchanged.
	// Requires a writable storage root.
	UpgradeObject(ctx context.Context, id string, targetVersion version.OCFLVersion) error

	// PurgeObject permanently deletes the object directory and all its versions from the writable storage root.
	// Requires a writable storage root.
	PurgeObject(ctx context.Context, id string) error

	// StorageRoot returns the underlying [storageroot.StorageRoot] instance, allowing direct access
	// to lower-level storage root operations and extensions when needed.
	StorageRoot() storageroot.StorageRoot
}
