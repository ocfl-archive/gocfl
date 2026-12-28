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

package cache_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory/factoryimpl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger/ocflloggerimpl"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func createTestInventory(ctx context.Context, id string) inventory.Inventory {
	logger := ocflloggerimpl.NewNopLogger()
	fact := factoryimpl.NewFactoryObject11(nil, logger)
	inv := fact.NewInventory(ctx).
		WithID(id).
		WithDigestAlgorithm(checksum.DigestSHA512).
		WithWriteable()
	_ = inv.Finalize(true)
	return inv
}

func TestNoOpInventoryCache(t *testing.T) {
	ctx := context.Background()
	c := cache.NewNoOpCache()

	inv := createTestInventory(ctx, "ark:/12345/test-01")

	// Put should succeed silently
	require.NoError(t, c.Put(ctx, inv))
	require.NoError(t, c.PutVersion(ctx, "ark:/12345/test-01", inventory.NewVersionNumber().WithString("v1"), inv))

	// Get should return miss
	got, found, err := c.Get(ctx, "ark:/12345/test-01")
	assert.NoError(t, err)
	assert.False(t, found)
	assert.Nil(t, got)

	gotVer, foundVer, errVer := c.GetVersion(ctx, "ark:/12345/test-01", inventory.NewVersionNumber().WithString("v1"))
	assert.NoError(t, errVer)
	assert.False(t, foundVer)
	assert.Nil(t, gotVer)

	// Invalidate and Close
	assert.NoError(t, c.Invalidate(ctx, "ark:/12345/test-01"))
	assert.NoError(t, c.InvalidateAll(ctx))
	assert.NoError(t, c.Close())
}

func TestInMemoryInventoryCache_Basic(t *testing.T) {
	ctx := context.Background()
	c := cache.NewInMemoryCache(
		cache.WithMemoryCapacity(100),
		cache.WithMemoryTTL(10*time.Minute),
	)
	defer c.Close()

	inv1 := createTestInventory(ctx, "obj-1")
	inv2 := createTestInventory(ctx, "obj-2")

	// 1. Initial Get Miss
	got, found, err := c.Get(ctx, "obj-1")
	assert.NoError(t, err)
	assert.False(t, found)
	assert.Nil(t, got)

	// 2. Put and Get Hit
	require.NoError(t, c.Put(ctx, inv1))
	got, found, err = c.Get(ctx, "obj-1")
	assert.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "obj-1", got.GetID())

	// 3. Put Version
	v1 := inventory.NewVersionNumber().WithString("v1")
	require.NoError(t, c.PutVersion(ctx, "obj-1", v1, inv1))

	gotV1, foundV1, errV1 := c.GetVersion(ctx, "obj-1", v1)
	assert.NoError(t, errV1)
	assert.True(t, foundV1)
	assert.Equal(t, "obj-1", gotV1.GetID())

	// 4. Put second object
	require.NoError(t, c.Put(ctx, inv2))
	assert.GreaterOrEqual(t, c.Len(), 2)

	// 5. Invalidate single object
	require.NoError(t, c.Invalidate(ctx, "obj-1"))
	got, found, err = c.Get(ctx, "obj-1")
	assert.NoError(t, err)
	assert.False(t, found)

	gotV1, foundV1, errV1 = c.GetVersion(ctx, "obj-1", v1)
	assert.NoError(t, errV1)
	assert.False(t, foundV1)

	// obj-2 should still be present
	got2, found2, err2 := c.Get(ctx, "obj-2")
	assert.NoError(t, err2)
	assert.True(t, found2)
	assert.Equal(t, "obj-2", got2.GetID())

	// 6. InvalidateAll
	require.NoError(t, c.InvalidateAll(ctx))
	got2, found2, err2 = c.Get(ctx, "obj-2")
	assert.NoError(t, err2)
	assert.False(t, found2)
}

func TestInMemoryInventoryCache_TTL(t *testing.T) {
	ctx := context.Background()
	c := cache.NewInMemoryCache(
		cache.WithMemoryCapacity(100),
		cache.WithMemoryTTL(20*time.Millisecond),
	)
	defer c.Close()

	inv := createTestInventory(ctx, "obj-ttl")
	require.NoError(t, c.Put(ctx, inv))

	// Immediately available
	got, found, err := c.Get(ctx, "obj-ttl")
	assert.NoError(t, err)
	assert.True(t, found)
	assert.NotNil(t, got)

	// Wait for TTL to expire
	time.Sleep(30 * time.Millisecond)

	gotExpired, foundExpired, errExpired := c.Get(ctx, "obj-ttl")
	assert.NoError(t, errExpired)
	assert.False(t, foundExpired)
	assert.Nil(t, gotExpired)
}

func TestInMemoryInventoryCache_Concurrent(t *testing.T) {
	ctx := context.Background()
	c := cache.NewInMemoryCache(
		cache.WithMemoryCapacity(500),
		cache.WithMemoryTTL(5*time.Minute),
	)
	defer c.Close()

	const numGoroutines = 20
	const numOps = 50
	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	for g := 0; g < numGoroutines; g++ {
		go func(gid int) {
			defer wg.Done()
			for i := 0; i < numOps; i++ {
				objID := fmt.Sprintf("obj-%d", (gid+i)%10)
				inv := createTestInventory(ctx, objID)

				if i%3 == 0 {
					_ = c.Put(ctx, inv)
				} else if i%3 == 1 {
					_, _, _ = c.Get(ctx, objID)
				} else {
					_ = c.Invalidate(ctx, objID)
				}
			}
		}(g)
	}

	wg.Wait()
}

func TestInMemoryInventoryCache_Errors(t *testing.T) {
	ctx := context.Background()
	c := cache.NewInMemoryCache()

	// Empty objectID
	_, _, err := c.Get(ctx, "")
	assert.ErrorIs(t, err, cache.ErrInvalidObjectID)

	_, _, err = c.GetVersion(ctx, "", inventory.NewVersionNumber().WithString("v1"))
	assert.ErrorIs(t, err, cache.ErrInvalidObjectID)

	err = c.Invalidate(ctx, "")
	assert.ErrorIs(t, err, cache.ErrInvalidObjectID)

	// Nil inventory
	err = c.Put(ctx, nil)
	assert.Error(t, err)

	// Closed cache
	require.NoError(t, c.Close())

	_, _, err = c.Get(ctx, "obj-1")
	assert.ErrorIs(t, err, cache.ErrCacheClosed)

	inv := createTestInventory(ctx, "obj-1")
	err = c.Put(ctx, inv)
	assert.ErrorIs(t, err, cache.ErrCacheClosed)

	err = c.Invalidate(ctx, "obj-1")
	assert.ErrorIs(t, err, cache.ErrCacheClosed)

	err = c.InvalidateAll(ctx)
	assert.ErrorIs(t, err, cache.ErrCacheClosed)
}
