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

package metadata

import (
	"context"
	"iter"
	"sync"
)

// InMemoryMetadataStore is a thread-safe in-memory implementation of [ObjectMetadataStore].
// It provides fast O(1) lookups and Go 1.23+ sequence iteration, ideal for single-process applications and tests.
type InMemoryMetadataStore struct {
	mu     sync.RWMutex
	items  map[string]*ObjectMetadata
	closed bool
}

// NewInMemoryStore creates a new in-memory metadata store.
func NewInMemoryStore() *InMemoryMetadataStore {
	return &InMemoryMetadataStore{
		items: make(map[string]*ObjectMetadata),
	}
}

// Get retrieves the indexed metadata for objectID.
func (m *InMemoryMetadataStore) Get(_ context.Context, objectID string) (*ObjectMetadata, bool, error) {
	if objectID == "" {
		return nil, false, ErrInvalidObjectID
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.closed {
		return nil, false, ErrStoreClosed
	}

	meta, found := m.items[objectID]
	if !found {
		return nil, false, nil
	}

	// Return a copy to avoid mutation race conditions
	copyMeta := *meta
	return &copyMeta, true, nil
}

// Put inserts or updates the metadata entry for an object.
func (m *InMemoryMetadataStore) Put(_ context.Context, meta *ObjectMetadata) error {
	if meta == nil {
		return ErrNilMetadata
	}
	if meta.ObjectID == "" {
		return ErrInvalidObjectID
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return ErrStoreClosed
	}

	copyMeta := *meta
	m.items[meta.ObjectID] = &copyMeta
	return nil
}

// Delete removes the indexed metadata entry for objectID.
func (m *InMemoryMetadataStore) Delete(_ context.Context, objectID string) error {
	if objectID == "" {
		return ErrInvalidObjectID
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return ErrStoreClosed
	}

	delete(m.items, objectID)
	return nil
}

// Contains checks if objectID exists in the index.
func (m *InMemoryMetadataStore) Contains(_ context.Context, objectID string) (bool, error) {
	if objectID == "" {
		return false, ErrInvalidObjectID
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.closed {
		return false, ErrStoreClosed
	}

	_, found := m.items[objectID]
	return found, nil
}

// IterObjectIDs returns a Go 1.23+ sequence iterator for streaming all indexed object IDs.
func (m *InMemoryMetadataStore) IterObjectIDs(ctx context.Context) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		m.mu.RLock()
		if m.closed {
			m.mu.RUnlock()
			yield("", ErrStoreClosed)
			return
		}

		// Snapshot keys under read lock to allow iterator consumption without holding lock
		keys := make([]string, 0, len(m.items))
		for k := range m.items {
			keys = append(keys, k)
		}
		m.mu.RUnlock()

		for _, k := range keys {
			select {
			case <-ctx.Done():
				yield("", ctx.Err())
				return
			default:
				if !yield(k, nil) {
					return
				}
			}
		}
	}
}

// Count returns the number of indexed objects.
func (m *InMemoryMetadataStore) Count(_ context.Context) (int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.closed {
		return 0, ErrStoreClosed
	}

	return int64(len(m.items)), nil
}

// Close marks the in-memory metadata store as closed and frees all entries.
func (m *InMemoryMetadataStore) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return nil
	}

	m.closed = true
	m.items = nil
	return nil
}

var _ ObjectMetadataStore = (*InMemoryMetadataStore)(nil)
