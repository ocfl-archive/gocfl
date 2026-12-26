package lock

import (
	"context"
)

// noopLock implements [ObjectLock] as a non-blocking, zero-overhead pass-through.
type noopLock struct{}

// NewNoOpLock returns an [ObjectLock] implementation that does not perform any locking.
// This is suitable for single-threaded batch tools, read-only repositories, or environments
// where concurrency is managed externally.
func NewNoOpLock() ObjectLock {
	return &noopLock{}
}

func (n *noopLock) Lock(ctx context.Context, objectID string) (UnlockFunc, error) {
	if objectID == "" {
		return nil, ErrInvalidObjectID
	}
	return func() error { return nil }, nil
}

func (n *noopLock) TryLock(ctx context.Context, objectID string) (UnlockFunc, bool, error) {
	if objectID == "" {
		return nil, false, ErrInvalidObjectID
	}
	return func() error { return nil }, true, nil
}

func (n *noopLock) RLock(ctx context.Context, objectID string) (UnlockFunc, error) {
	if objectID == "" {
		return nil, ErrInvalidObjectID
	}
	return func() error { return nil }, nil
}

func (n *noopLock) TryRLock(ctx context.Context, objectID string) (UnlockFunc, bool, error) {
	if objectID == "" {
		return nil, false, ErrInvalidObjectID
	}
	return func() error { return nil }, true, nil
}

func (n *noopLock) DoInWriteLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error {
	if objectID == "" {
		return ErrInvalidObjectID
	}
	return fn(ctx)
}

func (n *noopLock) DoInReadLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error {
	if objectID == "" {
		return ErrInvalidObjectID
	}
	return fn(ctx)
}

func (n *noopLock) Close() error {
	return nil
}
