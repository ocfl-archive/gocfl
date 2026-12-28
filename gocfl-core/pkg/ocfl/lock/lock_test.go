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

package lock_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNoOpLock(t *testing.T) {
	ctx := context.Background()
	l := lock.NewNoOpLock()
	defer func() { _ = l.Close() }()

	// Lock
	unlock, err := l.Lock(ctx, "obj-1")
	require.NoError(t, err)
	require.NoError(t, unlock())

	// TryLock
	unlock, ok, err := l.TryLock(ctx, "obj-1")
	require.NoError(t, err)
	assert.True(t, ok)
	require.NoError(t, unlock())

	// RLock
	unlock, err = l.RLock(ctx, "obj-1")
	require.NoError(t, err)
	require.NoError(t, unlock())

	// TryRLock
	unlock, ok, err = l.TryRLock(ctx, "obj-1")
	require.NoError(t, err)
	assert.True(t, ok)
	require.NoError(t, unlock())

	// DoInWriteLock
	var executed bool
	err = l.DoInWriteLock(ctx, "obj-1", func(ctx context.Context) error {
		executed = true
		return nil
	})
	require.NoError(t, err)
	assert.True(t, executed)

	// DoInReadLock
	executed = false
	err = l.DoInReadLock(ctx, "obj-1", func(ctx context.Context) error {
		executed = true
		return nil
	})
	require.NoError(t, err)
	assert.True(t, executed)

	// Empty ID
	_, err = l.Lock(ctx, "")
	assert.ErrorIs(t, err, lock.ErrInvalidObjectID)
}

func TestInMemoryObjectLock_MutualExclusion(t *testing.T) {
	ctx := context.Background()
	l := lock.NewInMemoryObjectLock()
	defer func() { _ = l.Close() }()

	objID := "item-concurrent"
	var activeWriters int32
	var totalIterations int32

	var wg sync.WaitGroup
	const goroutines = 20
	const iterationsPerGoroutine = 50

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterationsPerGoroutine; i++ {
				err := l.DoInWriteLock(ctx, objID, func(ctx context.Context) error {
					current := atomic.AddInt32(&activeWriters, 1)
					if current != 1 {
						t.Errorf("expected exactly 1 active writer, got %d", current)
					}
					time.Sleep(time.Microsecond * 50)
					atomic.AddInt32(&activeWriters, -1)
					atomic.AddInt32(&totalIterations, 1)
					return nil
				})
				if err != nil {
					t.Errorf("lock error: %v", err)
				}
			}
		}()
	}

	wg.Wait()
	assert.Equal(t, int32(goroutines*iterationsPerGoroutine), atomic.LoadInt32(&totalIterations))
}

func TestInMemoryObjectLock_ReadWriteSeparation(t *testing.T) {
	ctx := context.Background()
	l := lock.NewInMemoryObjectLock()
	defer func() { _ = l.Close() }()

	objID := "item-rw"

	// 1. Multiple readers can hold read lock simultaneously
	unlock1, err := l.RLock(ctx, objID)
	require.NoError(t, err)
	unlock2, err := l.RLock(ctx, objID)
	require.NoError(t, err)

	// Writer should fail TryLock while readers hold lock
	_, ok, err := l.TryLock(ctx, objID)
	require.NoError(t, err)
	assert.False(t, ok)

	// Release readers
	require.NoError(t, unlock1())
	require.NoError(t, unlock2())

	// Writer can now acquire
	unlockW, ok, err := l.TryLock(ctx, objID)
	require.NoError(t, err)
	assert.True(t, ok)

	// Reader cannot acquire while writer holds lock
	_, ok, err = l.TryRLock(ctx, objID)
	require.NoError(t, err)
	assert.False(t, ok)

	require.NoError(t, unlockW())
}

func TestInMemoryObjectLock_ContextCancellation(t *testing.T) {
	ctx := context.Background()
	l := lock.NewInMemoryObjectLock()
	defer func() { _ = l.Close() }()

	objID := "item-cancel"

	unlock, err := l.Lock(ctx, objID)
	require.NoError(t, err)

	cancelCtx, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err = l.Lock(cancelCtx, objID)
	elapsed := time.Since(start)

	assert.Error(t, err)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.True(t, elapsed >= 25*time.Millisecond)

	require.NoError(t, unlock())
}

func TestDbObjectLock_LifecycleAndMutualExclusion(t *testing.T) {
	ctx := context.Background()
	db := newMemoryDB()

	nodeA := lock.NewDbObjectLock(db,
		lock.WithOwnerID("node-A"),
		lock.WithTableName("ocfl_locks"),
		lock.WithLockTTL(5*time.Second),
		lock.WithRetryInterval(10*time.Millisecond, 25*time.Millisecond),
	)
	defer func() { _ = nodeA.Close() }()

	nodeB := lock.NewDbObjectLock(db,
		lock.WithOwnerID("node-B"),
		lock.WithTableName("ocfl_locks"),
		lock.WithLockTTL(5*time.Second),
		lock.WithRetryInterval(10*time.Millisecond, 25*time.Millisecond),
	)
	defer func() { _ = nodeB.Close() }()

	objID := "cluster-obj-01"

	// 1. Node A acquires lock
	unlockA, err := nodeA.Lock(ctx, objID)
	require.NoError(t, err)

	// 2. Node B attempts non-blocking TryLock -> must fail
	_, acquired, err := nodeB.TryLock(ctx, objID)
	require.NoError(t, err)
	assert.False(t, acquired)

	// 3. Node B attempts blocking Lock with timeout -> must timeout
	cancelCtx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	_, err = nodeB.Lock(cancelCtx, objID)
	cancel()
	assert.ErrorIs(t, err, context.DeadlineExceeded)

	// 4. Node A releases lock
	require.NoError(t, unlockA())

	// 5. Node B can now acquire lock
	unlockB, acquired, err := nodeB.TryLock(ctx, objID)
	require.NoError(t, err)
	assert.True(t, acquired)
	require.NoError(t, unlockB())
}

func TestDbObjectLock_LeaseExpirationAndStealing(t *testing.T) {
	ctx := context.Background()
	db := newMemoryDB()

	// Short TTL of 50ms, without local lock to test raw DB lease expiration
	nodeA := lock.NewDbObjectLock(db,
		lock.WithOwnerID("node-A"),
		lock.WithLockTTL(50*time.Millisecond),
		lock.WithHeartbeatInterval(1*time.Hour), // disable heartbeat for test
		lock.WithLocalLock(false),
	)
	defer func() { _ = nodeA.Close() }()

	nodeB := lock.NewDbObjectLock(db,
		lock.WithOwnerID("node-B"),
		lock.WithLockTTL(50*time.Millisecond),
		lock.WithRetryInterval(10*time.Millisecond, 20*time.Millisecond),
		lock.WithLocalLock(false),
	)
	defer func() { _ = nodeB.Close() }()

	objID := "crashed-node-obj"

	// Node A acquires lock and simulates a crash (does not call unlock, closes lock manager)
	_, err := nodeA.Lock(ctx, objID)
	require.NoError(t, err)
	_ = nodeA.Close()

	// Node B attempts to acquire immediately -> should wait and steal after lease expires
	start := time.Now()
	unlockB, err := nodeB.Lock(ctx, objID)
	elapsed := time.Since(start)

	require.NoError(t, err)
	assert.True(t, elapsed >= 40*time.Millisecond, "expected Node B to wait for lease expiration")
	require.NoError(t, unlockB())
}

func TestDbObjectLock_HeartbeatExtension(t *testing.T) {
	ctx := context.Background()
	db := newMemoryDB()

	// Short TTL of 100ms with heartbeat every 25ms
	nodeA := lock.NewDbObjectLock(db,
		lock.WithOwnerID("node-A"),
		lock.WithLockTTL(100*time.Millisecond),
		lock.WithHeartbeatInterval(25*time.Millisecond),
		lock.WithLocalLock(false),
	)
	defer func() { _ = nodeA.Close() }()

	nodeB := lock.NewDbObjectLock(db,
		lock.WithOwnerID("node-B"),
		lock.WithLockTTL(100*time.Millisecond),
		lock.WithLocalLock(false),
	)
	defer func() { _ = nodeB.Close() }()

	objID := "heartbeat-obj"

	unlockA, err := nodeA.Lock(ctx, objID)
	require.NoError(t, err)

	// Wait 150ms (longer than initial 100ms TTL)
	time.Sleep(150 * time.Millisecond)

	// Node B still cannot acquire because heartbeat kept it alive
	_, acquired, err := nodeB.TryLock(ctx, objID)
	require.NoError(t, err)
	assert.False(t, acquired, "heartbeat should have prevented lease expiration")

	// Release Node A
	require.NoError(t, unlockA())

	// Now Node B can acquire
	unlockB, acquired, err := nodeB.TryLock(ctx, objID)
	require.NoError(t, err)
	assert.True(t, acquired)
	require.NoError(t, unlockB())
}

func TestDbObjectLock_HelpersAndEdgeCases(t *testing.T) {
	ctx := context.Background()
	db := newMemoryDB()

	l := lock.NewDbObjectLock(db,
		lock.WithTableName("valid_table_name"),
		lock.WithOwnerID("test-owner"),
	)
	defer func() { _ = l.Close() }()

	// Invalid empty ID
	_, err := l.Lock(ctx, "")
	assert.ErrorIs(t, err, lock.ErrInvalidObjectID)

	_, _, err = l.TryLock(ctx, "")
	assert.ErrorIs(t, err, lock.ErrInvalidObjectID)

	_, err = l.RLock(ctx, "")
	assert.ErrorIs(t, err, lock.ErrInvalidObjectID)

	_, _, err = l.TryRLock(ctx, "")
	assert.ErrorIs(t, err, lock.ErrInvalidObjectID)

	// DoInWriteLock and DoInReadLock
	var writeDone, readDone bool
	err = l.DoInWriteLock(ctx, "test-obj", func(ctx context.Context) error {
		writeDone = true
		return nil
	})
	require.NoError(t, err)
	assert.True(t, writeDone)

	err = l.DoInReadLock(ctx, "test-obj", func(ctx context.Context) error {
		readDone = true
		return nil
	})
	require.NoError(t, err)
	assert.True(t, readDone)
}

func TestRedisObjectLock_Validation(t *testing.T) {
	ctx := context.Background()

	// With nil client, check that empty object ID is caught before redis calls
	l := lock.NewRedisObjectLock(nil,
		lock.WithRedisKeyPrefix("test:lock:"),
		lock.WithRedisLockTTL(10*time.Second),
		lock.WithRedisHeartbeatInterval(3*time.Second),
		lock.WithRedisLocalLock(true),
	)
	defer func() { _ = l.Close() }()

	_, err := l.Lock(ctx, "")
	assert.ErrorIs(t, err, lock.ErrInvalidObjectID)

	_, _, err = l.TryLock(ctx, "")
	assert.ErrorIs(t, err, lock.ErrInvalidObjectID)

	_, err = l.RLock(ctx, "")
	assert.ErrorIs(t, err, lock.ErrInvalidObjectID)

	_, _, err = l.TryRLock(ctx, "")
	assert.ErrorIs(t, err, lock.ErrInvalidObjectID)

	err = l.DoInWriteLock(ctx, "", func(ctx context.Context) error { return nil })
	assert.ErrorIs(t, err, lock.ErrInvalidObjectID)

	err = l.DoInReadLock(ctx, "", func(ctx context.Context) error { return nil })
	assert.ErrorIs(t, err, lock.ErrInvalidObjectID)
}
