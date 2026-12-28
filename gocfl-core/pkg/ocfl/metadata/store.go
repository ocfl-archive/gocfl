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

// Package metadata provides fast, indexed metadata storage, O(1) existence checks,
// and memory-efficient streaming iteration of Oxford Common File Layout (OCFL) objects.
//
// In large OCFL storage roots (such as cloud buckets containing millions of objects), scanning
// directories or walking S3 prefixes to check if an object exists or to list all object identifiers
// is extremely slow and costly ($O(N)$ HTTP requests). This package provides the [ObjectMetadataStore]
// Service Provider Interface (SPI) and built-in implementations:
//   - [NoOpMetadataStore]: Zero-allocation no-op implementation when indexing is disabled.
//   - [InMemoryMetadataStore]: Thread-safe in-memory index for standalone nodes and testing.
//   - [DbMetadataStore]: Production-grade relational database index (PostgreSQL, MariaDB, MySQL, SQLite)
//     with automatic schema migration and Go 1.23+ sequence iterator streaming.
package metadata

import (
	"context"
	"errors"
	"iter"
	"time"

	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
)

var (
	// ErrInvalidObjectID is returned when an empty or invalid object ID is supplied.
	ErrInvalidObjectID = errors.New("object ID cannot be empty")

	// ErrNilMetadata is returned when attempting to store a nil metadata record.
	ErrNilMetadata = errors.New("metadata record cannot be nil")

	// ErrStoreClosed is returned when operations are attempted on a closed metadata store.
	ErrStoreClosed = errors.New("metadata store is closed")
)

// ObjectMetadata represents indexed summary information about an OCFL object in the repository.
type ObjectMetadata struct {
	// ObjectID is the unique permanent identifier of the OCFL object.
	ObjectID string `json:"objectId"`

	// HeadVersion is the current HEAD version number of the object (e.g. "v1", "v2").
	HeadVersion *inventory.VersionNumber `json:"headVersion"`

	// OCFLVersion is the OCFL specification version (e.g., v1.0, v1.1).
	OCFLVersion version.OCFLVersion `json:"ocflVersion"`

	// InventoryDigest is the cryptographic checksum of the root inventory.json.
	InventoryDigest string `json:"inventoryDigest"`

	// DigestAlgorithm is the cryptographic digest algorithm used by the object inventory (e.g. sha512).
	DigestAlgorithm checksum.DigestAlgorithm `json:"digestAlgorithm"`

	// StoragePath is the relative or absolute storage layout path of the object root within the storage root.
	StoragePath string `json:"storagePath,omitempty"`

	// LastModified is the timestamp of the latest object version or last indexing operation.
	LastModified time.Time `json:"lastModified"`
}

// ObjectMetadataStore defines the interface for persisting and querying OCFL object metadata.
// All implementations must be safe for concurrent access by multiple goroutines.
type ObjectMetadataStore interface {
	// Get retrieves the indexed metadata for the given objectID.
	// Returns (meta, true, nil) if found, (nil, false, nil) if not found, or (nil, false, err) on error.
	Get(ctx context.Context, objectID string) (*ObjectMetadata, bool, error)

	// Put inserts or updates the metadata entry for an object.
	Put(ctx context.Context, meta *ObjectMetadata) error

	// Delete removes the indexed metadata entry for objectID.
	Delete(ctx context.Context, objectID string) error

	// Contains checks if the given objectID exists in the metadata index in O(1) time.
	Contains(ctx context.Context, objectID string) (bool, error)

	// IterObjectIDs returns a Go 1.23+ sequence iterator for streaming all indexed object IDs.
	// In database implementations, this streams rows lazily with constant memory consumption.
	IterObjectIDs(ctx context.Context) iter.Seq2[string, error]

	// Count returns the total number of indexed objects.
	Count(ctx context.Context) (int64, error)

	// Close releases any background resources or database connections held by the store.
	Close() error
}
