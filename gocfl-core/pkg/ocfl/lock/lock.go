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

// Package lock provides modular concurrency control, in-memory locking, and
// distributed database locking (DbObjectLock) for Oxford Common File Layout (OCFL) objects.
//
// In clustered or multi-pod enterprise environments (e.g. Kubernetes, microservices sharing
// network storage roots or S3 backends), concurrent write operations on the same OCFL object
// can lead to race conditions, conflicting inventory versions, or corrupted state.
// This package provides a modular [ObjectLock] SPI and modern Go 1.27+ implementations:
//   - [NoOpLock]: A zero-overhead lock manager for single-threaded or externally synchronized environments.
//   - [InMemoryObjectLock]: High-performance in-memory striped/keyed locking with context cancellation.
//   - [DbObjectLock]: Enterprise-grade distributed database locking for multi-node clusters with TTL leases and automatic heartbeats.
package lock

import (
	"context"
	"errors"
)

var (
	// ErrLockTimeout is returned when a lock cannot be acquired within the configured timeout or context deadline.
	ErrLockTimeout = errors.New("lock acquisition timed out")

	// ErrLockCancelled is returned when lock acquisition is interrupted by context cancellation.
	ErrLockCancelled = errors.New("lock acquisition cancelled")

	// ErrLockHeld is returned by non-blocking lock attempts when the requested lock is already held.
	ErrLockHeld = errors.New("lock is already held by another owner")

	// ErrLockNotHeld is returned when attempting to release or heartbeat a lock that is not held by the caller.
	ErrLockNotHeld = errors.New("lock is not held by caller")

	// ErrInvalidObjectID is returned when an empty or invalid object ID is supplied.
	ErrInvalidObjectID = errors.New("object ID cannot be empty")

	// ErrClosed is returned when operations are attempted on a closed lock manager.
	ErrClosed = errors.New("lock manager is closed")
)

// UnlockFunc is a release callback returned upon acquiring a lock.
// Calling UnlockFunc releases the acquired lock. It is idempotent and safe
// to call multiple times via defer.
type UnlockFunc func() error

// ObjectLock defines the interface for synchronizing concurrent read and write
// operations on OCFL objects by their unique object identifier.
type ObjectLock interface {
	// Lock acquires an exclusive write lock for the given objectID.
	// It blocks until the lock is acquired or ctx is cancelled.
	// The returned UnlockFunc must be called (typically via defer) to release the lock.
	Lock(ctx context.Context, objectID string) (UnlockFunc, error)

	// TryLock attempts to acquire an exclusive write lock for objectID without blocking.
	// Returns (unlockFunc, true, nil) if successfully acquired, (nil, false, nil) if currently held
	// by another owner, or (nil, false, err) if an unexpected error occurred.
	TryLock(ctx context.Context, objectID string) (UnlockFunc, bool, error)

	// RLock acquires a shared read lock for the given objectID.
	// It blocks until the read lock is acquired or ctx is cancelled.
	RLock(ctx context.Context, objectID string) (UnlockFunc, error)

	// TryRLock attempts to acquire a shared read lock for objectID without blocking.
	// Returns (unlockFunc, true, nil) if acquired, (nil, false, nil) if locked exclusively,
	// or (nil, false, err) on error.
	TryRLock(ctx context.Context, objectID string) (UnlockFunc, bool, error)

	// DoInWriteLock acquires an exclusive write lock for objectID, executes fn,
	// and automatically releases the lock upon completion or error.
	DoInWriteLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error

	// DoInReadLock acquires a shared read lock for objectID, executes fn,
	// and automatically releases the lock upon completion or error.
	DoInReadLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error

	// Close shuts down the lock manager, stopping any active background routines (e.g. heartbeats)
	// and releasing associated resources.
	Close() error
}
