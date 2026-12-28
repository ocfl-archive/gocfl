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

package lock

import (
	"context"
	"sync"

	"golang.org/x/sync/semaphore"
)

const maxReaders = 1 << 30

// inMemoryEntry tracks the synchronization primitive and active reference count
// for a specific object identifier.
type inMemoryEntry struct {
	sem      *semaphore.Weighted
	refCount int
}

// InMemoryObjectLock is a high-performance in-process implementation of [ObjectLock].
// It provides read-write locking per object ID with context-aware cancellation and
// automatic memory reclamation when locks are released.
type InMemoryObjectLock struct {
	mu      sync.Mutex
	entries map[string]*inMemoryEntry
	closed  bool
}

// NewInMemoryObjectLock creates a new in-memory read-write lock manager.
func NewInMemoryObjectLock() *InMemoryObjectLock {
	return &InMemoryObjectLock{
		entries: make(map[string]*inMemoryEntry),
	}
}

func (m *InMemoryObjectLock) getOrCreateEntry(objectID string) (*inMemoryEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return nil, ErrClosed
	}

	entry, ok := m.entries[objectID]
	if !ok {
		entry = &inMemoryEntry{
			sem: semaphore.NewWeighted(maxReaders),
		}
		m.entries[objectID] = entry
	}
	entry.refCount++
	return entry, nil
}

func (m *InMemoryObjectLock) releaseEntry(objectID string, entry *inMemoryEntry, weight int64) error {
	entry.sem.Release(weight)

	m.mu.Lock()
	defer m.mu.Unlock()

	entry.refCount--
	if entry.refCount <= 0 {
		delete(m.entries, objectID)
	}
	return nil
}

func (m *InMemoryObjectLock) abortEntry(objectID string, entry *inMemoryEntry) {
	m.mu.Lock()
	defer m.mu.Unlock()

	entry.refCount--
	if entry.refCount <= 0 {
		delete(m.entries, objectID)
	}
}

// Lock acquires an exclusive write lock for objectID, blocking until acquired or ctx is cancelled.
func (m *InMemoryObjectLock) Lock(ctx context.Context, objectID string) (UnlockFunc, error) {
	if objectID == "" {
		return nil, ErrInvalidObjectID
	}

	entry, err := m.getOrCreateEntry(objectID)
	if err != nil {
		return nil, err
	}

	if err := entry.sem.Acquire(ctx, maxReaders); err != nil {
		m.abortEntry(objectID, entry)
		return nil, err
	}

	var once sync.Once
	return func() error {
		var unlockErr error
		once.Do(func() {
			unlockErr = m.releaseEntry(objectID, entry, maxReaders)
		})
		return unlockErr
	}, nil
}

// TryLock attempts to acquire an exclusive write lock for objectID without blocking.
func (m *InMemoryObjectLock) TryLock(ctx context.Context, objectID string) (UnlockFunc, bool, error) {
	if objectID == "" {
		return nil, false, ErrInvalidObjectID
	}

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, false, ErrClosed
	}

	entry, ok := m.entries[objectID]
	if !ok {
		entry = &inMemoryEntry{
			sem: semaphore.NewWeighted(maxReaders),
		}
		m.entries[objectID] = entry
	}
	entry.refCount++

	if !entry.sem.TryAcquire(maxReaders) {
		entry.refCount--
		if entry.refCount <= 0 {
			delete(m.entries, objectID)
		}
		m.mu.Unlock()
		return nil, false, nil
	}
	m.mu.Unlock()

	var once sync.Once
	return func() error {
		var unlockErr error
		once.Do(func() {
			unlockErr = m.releaseEntry(objectID, entry, maxReaders)
		})
		return unlockErr
	}, true, nil
}

// RLock acquires a shared read lock for objectID, blocking until acquired or ctx is cancelled.
func (m *InMemoryObjectLock) RLock(ctx context.Context, objectID string) (UnlockFunc, error) {
	if objectID == "" {
		return nil, ErrInvalidObjectID
	}

	entry, err := m.getOrCreateEntry(objectID)
	if err != nil {
		return nil, err
	}

	if err := entry.sem.Acquire(ctx, 1); err != nil {
		m.abortEntry(objectID, entry)
		return nil, err
	}

	var once sync.Once
	return func() error {
		var unlockErr error
		once.Do(func() {
			unlockErr = m.releaseEntry(objectID, entry, 1)
		})
		return unlockErr
	}, nil
}

// TryRLock attempts to acquire a shared read lock for objectID without blocking.
func (m *InMemoryObjectLock) TryRLock(ctx context.Context, objectID string) (UnlockFunc, bool, error) {
	if objectID == "" {
		return nil, false, ErrInvalidObjectID
	}

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, false, ErrClosed
	}

	entry, ok := m.entries[objectID]
	if !ok {
		entry = &inMemoryEntry{
			sem: semaphore.NewWeighted(maxReaders),
		}
		m.entries[objectID] = entry
	}
	entry.refCount++

	if !entry.sem.TryAcquire(1) {
		entry.refCount--
		if entry.refCount <= 0 {
			delete(m.entries, objectID)
		}
		m.mu.Unlock()
		return nil, false, nil
	}
	m.mu.Unlock()

	var once sync.Once
	return func() error {
		var unlockErr error
		once.Do(func() {
			unlockErr = m.releaseEntry(objectID, entry, 1)
		})
		return unlockErr
	}, true, nil
}

// DoInWriteLock acquires an exclusive write lock for objectID, executes fn, and releases the lock.
func (m *InMemoryObjectLock) DoInWriteLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error {
	unlock, err := m.Lock(ctx, objectID)
	if err != nil {
		return err
	}
	defer func() { _ = unlock() }()
	return fn(ctx)
}

// DoInReadLock acquires a shared read lock for objectID, executes fn, and releases the lock.
func (m *InMemoryObjectLock) DoInReadLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error {
	unlock, err := m.RLock(ctx, objectID)
	if err != nil {
		return err
	}
	defer func() { _ = unlock() }()
	return fn(ctx)
}

// Close closes the in-memory lock manager.
func (m *InMemoryObjectLock) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	m.entries = make(map[string]*inMemoryEntry)
	return nil
}
