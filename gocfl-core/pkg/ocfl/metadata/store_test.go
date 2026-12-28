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
	"testing"
	"time"

	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNoOpMetadataStore(t *testing.T) {
	ctx := context.Background()
	store := NewNoOpStore()

	meta := &ObjectMetadata{
		ObjectID:        "obj-1",
		HeadVersion:     inventory.NewVersionNumber().WithString("v1"),
		OCFLVersion:     version.V11,
		InventoryDigest: "abc123",
		DigestAlgorithm: checksum.DigestSHA512,
		StoragePath:     "00/11/22/obj-1",
		LastModified:    time.Now(),
	}

	require.NoError(t, store.Put(ctx, meta))

	got, found, err := store.Get(ctx, "obj-1")
	assert.NoError(t, err)
	assert.False(t, found)
	assert.Nil(t, got)

	contains, err := store.Contains(ctx, "obj-1")
	assert.NoError(t, err)
	assert.False(t, contains)

	count, err := store.Count(ctx)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), count)

	var ids []string
	for id, err := range store.IterObjectIDs(ctx) {
		assert.NoError(t, err)
		ids = append(ids, id)
	}
	assert.Empty(t, ids)

	assert.NoError(t, store.Delete(ctx, "obj-1"))
	assert.NoError(t, store.Close())
}

func TestInMemoryMetadataStore_CRUD(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStore()
	defer store.Close()

	now := time.Now().Truncate(time.Millisecond)
	meta1 := &ObjectMetadata{
		ObjectID:        "ark:/12345/item-01",
		HeadVersion:     inventory.NewVersionNumber().WithString("v1"),
		OCFLVersion:     version.V11,
		InventoryDigest: "digest-v1",
		DigestAlgorithm: checksum.DigestSHA512,
		StoragePath:     "items/01",
		LastModified:    now,
	}

	meta2 := &ObjectMetadata{
		ObjectID:        "ark:/12345/item-02",
		HeadVersion:     inventory.NewVersionNumber().WithString("v2"),
		OCFLVersion:     version.V11,
		InventoryDigest: "digest-v2",
		DigestAlgorithm: checksum.DigestSHA512,
		StoragePath:     "items/02",
		LastModified:    now.Add(time.Hour),
	}

	// 1. Initial State
	got, found, err := store.Get(ctx, "ark:/12345/item-01")
	assert.NoError(t, err)
	assert.False(t, found)
	assert.Nil(t, got)

	contains, err := store.Contains(ctx, "ark:/12345/item-01")
	assert.NoError(t, err)
	assert.False(t, contains)

	count, err := store.Count(ctx)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), count)

	// 2. Put
	require.NoError(t, store.Put(ctx, meta1))
	require.NoError(t, store.Put(ctx, meta2))

	count, err = store.Count(ctx)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), count)

	contains, err = store.Contains(ctx, "ark:/12345/item-01")
	assert.NoError(t, err)
	assert.True(t, contains)

	got, found, err = store.Get(ctx, "ark:/12345/item-01")
	assert.NoError(t, err)
	assert.True(t, found)
	require.NotNil(t, got)
	assert.Equal(t, "ark:/12345/item-01", got.ObjectID)
	assert.Equal(t, "v1", got.HeadVersion.String())
	assert.Equal(t, "digest-v1", got.InventoryDigest)
	assert.Equal(t, "items/01", got.StoragePath)

	// 3. Update
	meta1Updated := *meta1
	meta1Updated.HeadVersion = inventory.NewVersionNumber().WithString("v2")
	meta1Updated.InventoryDigest = "digest-v2-updated"
	require.NoError(t, store.Put(ctx, &meta1Updated))

	gotUpdated, found, err := store.Get(ctx, "ark:/12345/item-01")
	assert.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "v2", gotUpdated.HeadVersion.String())
	assert.Equal(t, "digest-v2-updated", gotUpdated.InventoryDigest)

	// 4. Stream IDs
	var ids []string
	for id, err := range store.IterObjectIDs(ctx) {
		assert.NoError(t, err)
		ids = append(ids, id)
	}
	assert.ElementsMatch(t, []string{"ark:/12345/item-01", "ark:/12345/item-02"}, ids)

	// 5. Delete
	require.NoError(t, store.Delete(ctx, "ark:/12345/item-01"))
	contains, err = store.Contains(ctx, "ark:/12345/item-01")
	assert.NoError(t, err)
	assert.False(t, contains)

	count, err = store.Count(ctx)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), count)
}

func TestInMemoryMetadataStore_Errors(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStore()

	// Empty objectID
	_, _, err := store.Get(ctx, "")
	assert.ErrorIs(t, err, ErrInvalidObjectID)

	_, err = store.Contains(ctx, "")
	assert.ErrorIs(t, err, ErrInvalidObjectID)

	err = store.Delete(ctx, "")
	assert.ErrorIs(t, err, ErrInvalidObjectID)

	err = store.Put(ctx, nil)
	assert.ErrorIs(t, err, ErrNilMetadata)

	err = store.Put(ctx, &ObjectMetadata{ObjectID: ""})
	assert.ErrorIs(t, err, ErrInvalidObjectID)

	// Closed store
	require.NoError(t, store.Close())

	_, _, err = store.Get(ctx, "obj-1")
	assert.ErrorIs(t, err, ErrStoreClosed)

	_, err = store.Contains(ctx, "obj-1")
	assert.ErrorIs(t, err, ErrStoreClosed)

	err = store.Put(ctx, &ObjectMetadata{ObjectID: "obj-1"})
	assert.ErrorIs(t, err, ErrStoreClosed)

	err = store.Delete(ctx, "obj-1")
	assert.ErrorIs(t, err, ErrStoreClosed)

	_, err = store.Count(ctx)
	assert.ErrorIs(t, err, ErrStoreClosed)
}
