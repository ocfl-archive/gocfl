package metadata

import (
	"context"
	"iter"
)

// NoOpMetadataStore is a zero-allocation, stateless implementation of [ObjectMetadataStore].
// It ignores all store operations and returns empty results.
type NoOpMetadataStore struct{}

// NewNoOpStore creates a new zero-overhead [NoOpMetadataStore].
func NewNoOpStore() *NoOpMetadataStore {
	return &NoOpMetadataStore{}
}

// Get always returns (nil, false, nil).
func (n *NoOpMetadataStore) Get(_ context.Context, _ string) (*ObjectMetadata, bool, error) {
	return nil, false, nil
}

// Put always returns nil.
func (n *NoOpMetadataStore) Put(_ context.Context, _ *ObjectMetadata) error {
	return nil
}

// Delete always returns nil.
func (n *NoOpMetadataStore) Delete(_ context.Context, _ string) error {
	return nil
}

// Contains always returns (false, nil).
func (n *NoOpMetadataStore) Contains(_ context.Context, _ string) (bool, error) {
	return false, nil
}

// IterObjectIDs returns an empty iterator.
func (n *NoOpMetadataStore) IterObjectIDs(_ context.Context) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {}
}

// Count always returns (0, nil).
func (n *NoOpMetadataStore) Count(_ context.Context) (int64, error) {
	return 0, nil
}

// Close always returns nil.
func (n *NoOpMetadataStore) Close() error {
	return nil
}

var _ ObjectMetadataStore = (*NoOpMetadataStore)(nil)
