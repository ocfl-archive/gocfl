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

package repository_test

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/je4/utils/v2/pkg/zLogger"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/osfsrw"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/metadata"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/repository"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepositoryLifecycle(t *testing.T) {
	ctx := context.Background()
	ocflVer := version.V11
	objID := "item-001"

	out := zerolog.ConsoleWriter{Out: os.Stderr}
	zlogger := zerolog.New(out)
	var _zlogger zLogger.ZLogger = &zlogger
	logger := ocfl.NewOCFLLogger(ctx, &zlogger, nil, ocflVer, nil)

	// 1. Setup local temporary filesystem with osfsrw
	tempDir := t.TempDir()
	osFS, err := osfsrw.NewFS(tempDir, false, _zlogger)
	require.NoError(t, err)

	// 2. Initialize StorageRoot
	sr, err := ocfl.InitStorageRoot(ctx, osFS, nil, ocflVer, checksum.DigestSHA512, nil, logger)
	require.NoError(t, err)
	sr = sr.WithReadFS(osFS)

	// 3. Create Repository Facade
	repo := repository.New(sr, logger)
	defer func() { _ = repo.Close() }()

	exists, err := repo.ContainsObject(ctx, objID)
	require.NoError(t, err)
	assert.False(t, exists)

	// 4. Initial Ingest via UpdateObject (v1)
	err = repo.UpdateObject(ctx, objID, repository.VersionInfo{
		Message:     "Initial commit",
		UserName:    "Alice",
		UserAddress: "mailto:alice@example.org",
	}, func(u repository.ObjectUpdater) error {
		if err := u.AddData([]byte("Welcome to Go OCFL v1"), "readme.txt"); err != nil {
			return err
		}
		if err := u.AddData([]byte("Document v1"), "sub/doc.txt"); err != nil {
			return err
		}
		return nil
	})
	require.NoError(t, err)

	exists, err = repo.ContainsObject(ctx, objID)
	require.NoError(t, err)
	assert.True(t, exists)

	// 5. DescribeObject at v1
	detailsV1, err := repo.DescribeObject(ctx, objID)
	require.NoError(t, err)
	assert.Equal(t, objID, detailsV1.ID)
	assert.Equal(t, "v1", detailsV1.Head.String())
	assert.Equal(t, checksum.DigestSHA512, detailsV1.DigestAlgorithm)

	// 6. Read file from HEAD state (v1)
	rdr1, err := repo.OpenFileReader(ctx, objID, "readme.txt")
	require.NoError(t, err)
	content1, err := io.ReadAll(rdr1)
	require.NoError(t, err)
	_ = rdr1.Close()
	assert.Equal(t, "Welcome to Go OCFL v1", string(content1))

	// 7. UpdateObject (v2): modify readme.txt, remove sub/doc.txt, add log.txt
	err = repo.UpdateObject(ctx, objID, repository.VersionInfo{
		Message:     "Second commit",
		UserName:    "Bob",
		UserAddress: "mailto:bob@example.org",
	}, func(u repository.ObjectUpdater) error {
		if err := u.AddData([]byte("Welcome to Go OCFL v2 updated"), "readme.txt"); err != nil {
			return err
		}
		if err := u.DeleteFile("sub/doc.txt"); err != nil {
			return err
		}
		if err := u.AddData([]byte("Log info"), "log.txt"); err != nil {
			return err
		}
		return nil
	})
	require.NoError(t, err)

	// 8. DescribeObject at v2
	detailsV2, err := repo.DescribeObject(ctx, objID)
	require.NoError(t, err)
	assert.Equal(t, "v2", detailsV2.Head.String())

	// 9. Read HEAD state (v2)
	rdr2, err := repo.OpenFileReader(ctx, objID, "readme.txt")
	require.NoError(t, err)
	content2, err := io.ReadAll(rdr2)
	require.NoError(t, err)
	_ = rdr2.Close()
	assert.Equal(t, "Welcome to Go OCFL v2 updated", string(content2))

	// Deleted file should return error
	_, err = repo.OpenFileReader(ctx, objID, "sub/doc.txt")
	assert.Error(t, err)

	// 10. ListObjectIDs and ObjectIDs iterator
	ids, err := repo.ListObjectIDs(ctx)
	require.NoError(t, err)
	assert.Contains(t, ids, objID)

	var iterIDs []string
	for id, iterErr := range repo.ObjectIDs(ctx) {
		require.NoError(t, iterErr)
		iterIDs = append(iterIDs, id)
	}
	assert.Equal(t, ids, iterIDs)

	// Context cancellation check
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	for _, iterErr := range repo.ObjectIDs(canceledCtx) {
		assert.ErrorIs(t, iterErr, context.Canceled)
	}

	// 11. Validation
	err = repo.ValidateObject(ctx, objID)
	assert.NoError(t, err)

	err = repo.ValidateRepository(ctx)
	assert.NoError(t, err)

	// 12. PurgeObject
	err = repo.PurgeObject(ctx, objID)
	require.NoError(t, err)

	exists, err = repo.ContainsObject(ctx, objID)
	require.NoError(t, err)
	assert.False(t, exists)

	idsAfter, err := repo.ListObjectIDs(ctx)
	require.NoError(t, err)
	assert.NotContains(t, idsAfter, objID)
}

func TestRepositoryWriteOnlyStorageRoot(t *testing.T) {
	ctx := context.Background()
	ocflVer := version.V11
	objID := "item-writeonly"

	out := zerolog.ConsoleWriter{Out: os.Stderr}
	zlogger := zerolog.New(out)
	var _zlogger zLogger.ZLogger = &zlogger
	logger := ocfl.NewOCFLLogger(ctx, &zlogger, nil, ocflVer, nil)

	tempDir := t.TempDir()
	osFS, err := osfsrw.NewFS(tempDir, false, _zlogger)
	require.NoError(t, err)

	// Initialize StorageRoot without WithReadFS (write-only)
	sr, err := ocfl.InitStorageRoot(ctx, osFS, nil, ocflVer, checksum.DigestSHA512, nil, logger)
	require.NoError(t, err)

	repo := repository.New(sr, logger)
	defer func() { _ = repo.Close() }()

	// Writing should succeed
	err = repo.UpdateObject(ctx, objID, repository.VersionInfo{
		Message: "Writeonly commit",
	}, func(u repository.ObjectUpdater) error {
		return u.AddData([]byte("data"), "file.txt")
	})
	require.NoError(t, err)

	// Read operations should return explicit error without panicking
	_, err = repo.DescribeObject(ctx, objID)
	assert.ErrorContains(t, err, "no readable filesystem")

	_, err = repo.OpenFileReader(ctx, objID, "file.txt")
	assert.ErrorContains(t, err, "no readable filesystem")

	_, err = repo.ListObjectIDs(ctx)
	assert.ErrorContains(t, err, "no readable filesystem")

	err = repo.ValidateObject(ctx, objID)
	assert.ErrorContains(t, err, "no readable filesystem")

	err = repo.ValidateRepository(ctx)
	assert.ErrorContains(t, err, "no readable filesystem")
}

func TestRepository_ConcurrentUpdatesWithLock(t *testing.T) {
	ctx := context.Background()
	ocflVer := version.V11
	objID := "item-concurrent-lock"

	out := zerolog.ConsoleWriter{Out: os.Stderr}
	zlogger := zerolog.New(out)
	var _zlogger zLogger.ZLogger = &zlogger
	logger := ocfl.NewOCFLLogger(ctx, &zlogger, nil, ocflVer, nil)

	tempDir := t.TempDir()
	osFS, err := osfsrw.NewFS(tempDir, false, _zlogger)
	require.NoError(t, err)

	sr, err := ocfl.InitStorageRoot(ctx, osFS, nil, ocflVer, checksum.DigestSHA512, nil, logger)
	require.NoError(t, err)
	sr = sr.WithReadFS(osFS)

	// Create repository configured with InMemoryObjectLock
	objLock := lock.NewInMemoryObjectLock()
	repo := repository.New(sr, logger, repository.WithObjectLock(objLock))
	defer func() { _ = repo.Close() }()

	const numUpdates = 5
	var wg sync.WaitGroup

	for i := 0; i < numUpdates; i++ {
		versionIdx := i + 1
		wg.Add(1)
		go func() {
			defer wg.Done()
			updateErr := repo.UpdateObject(ctx, objID, repository.VersionInfo{
				Message:  fmt.Sprintf("Version update %d", versionIdx),
				UserName: fmt.Sprintf("Worker-%d", versionIdx),
			}, func(u repository.ObjectUpdater) error {
				time.Sleep(10 * time.Millisecond) // simulate I/O workload
				return u.AddData([]byte(fmt.Sprintf("Content for version %d", versionIdx)), fmt.Sprintf("file_%d.txt", versionIdx))
			})
			if updateErr != nil {
				t.Errorf("concurrent update %d failed: %v", versionIdx, updateErr)
			}
		}()
	}

	wg.Wait()

	// Verify that the object was created and reached HEAD = v5 cleanly
	details, err := repo.DescribeObject(ctx, objID)
	require.NoError(t, err)
	assert.Equal(t, fmt.Sprintf("v%d", numUpdates), details.Head.String())

	// Validate the entire object structure and checksums
	err = repo.ValidateObject(ctx, objID)
	require.NoError(t, err)
}

func TestRepository_UpgradeOnWrite(t *testing.T) {
	ctx := context.Background()
	srVer := version.V11
	objID := "item-upgrade-on-write"

	out := zerolog.ConsoleWriter{Out: os.Stderr}
	zlogger := zerolog.New(out)
	var _zlogger zLogger.ZLogger = &zlogger
	logger := ocfl.NewOCFLLogger(ctx, &zlogger, nil, srVer, nil)

	tempDir := t.TempDir()
	osFS, err := osfsrw.NewFS(tempDir, false, _zlogger)
	require.NoError(t, err)

	// 1. Initialize StorageRoot with OCFL v1.1
	sr, err := ocfl.InitStorageRoot(ctx, osFS, nil, srVer, checksum.DigestSHA512, nil, logger)
	require.NoError(t, err)
	sr = sr.WithReadFS(osFS)

	// 2. Initialize an OCFL 1.0 object inside the storage root
	folder, err := sr.IdToFolder(objID)
	require.NoError(t, err)
	objFS, closer, err := appendfs.Sub(osFS, folder)
	require.NoError(t, err)
	if closer != nil {
		defer func() { _ = closer.Close() }()
	}

	objV10, err := ocfl.InitObject(ctx, objFS, nil, version.V10, objID, checksum.DigestSHA512, nil, logger)
	require.NoError(t, err)
	vw, err := objV10.StartUpdate("Initial v1.0 commit", "Alice", "alice@example.org", false)
	require.NoError(t, err)
	err = vw.AddData([]byte("v1 data under ocfl 1.0"), "file1.txt", false, "", false, false)
	require.NoError(t, err)
	err = vw.Close()
	require.NoError(t, err)
	_ = objV10.Close()

	// 3. Open Repository without upgrade option - should read as OCFL 1.0
	repoBase := repository.New(sr, logger)
	detailsV1, err := repoBase.DescribeObject(ctx, objID)
	require.NoError(t, err)
	assert.Equal(t, version.V10, detailsV1.OCFLVersion)
	assert.Equal(t, "v1", detailsV1.Head.String())
	_ = repoBase.Close()

	// 4. Open Repository WITH WithUpgradeOnWrite (defaults to storage root's v1.1)
	repoUpgrading := repository.New(sr, logger, repository.WithUpgradeOnWrite())
	defer func() { _ = repoUpgrading.Close() }()

	// 5. Update object to v2 - should transparently upgrade object to OCFL 1.1
	err = repoUpgrading.UpdateObject(ctx, objID, repository.VersionInfo{
		Message:  "Upgrade to v2 under OCFL 1.1",
		UserName: "Bob",
	}, func(u repository.ObjectUpdater) error {
		return u.AddData([]byte("v2 new content"), "file2.txt")
	})
	require.NoError(t, err)

	// 6. Verify object is now OCFL 1.1 with HEAD = v2
	detailsV2, err := repoUpgrading.DescribeObject(ctx, objID)
	require.NoError(t, err)
	assert.Equal(t, version.V11, detailsV2.OCFLVersion)
	assert.Equal(t, "v2", detailsV2.Head.String())

	// 7. Validate object & whole repository
	err = repoUpgrading.ValidateObject(ctx, objID)
	require.NoError(t, err)

	err = repoUpgrading.ValidateRepository(ctx)
	require.NoError(t, err)
}

func TestRepository_ExplicitUpgradeObject(t *testing.T) {
	ctx := context.Background()
	srVer := version.V11
	objID := "item-explicit-upgrade"

	out := zerolog.ConsoleWriter{Out: os.Stderr}
	zlogger := zerolog.New(out)
	var _zlogger zLogger.ZLogger = &zlogger
	logger := ocfl.NewOCFLLogger(ctx, &zlogger, nil, srVer, nil)

	tempDir := t.TempDir()
	osFS, err := osfsrw.NewFS(tempDir, false, _zlogger)
	require.NoError(t, err)

	sr, err := ocfl.InitStorageRoot(ctx, osFS, nil, srVer, checksum.DigestSHA512, nil, logger)
	require.NoError(t, err)
	sr = sr.WithReadFS(osFS)

	// Initialize an OCFL 1.0 object
	folder, err := sr.IdToFolder(objID)
	require.NoError(t, err)
	objFS, closer, err := appendfs.Sub(osFS, folder)
	require.NoError(t, err)
	if closer != nil {
		defer func() { _ = closer.Close() }()
	}

	objV10, err := ocfl.InitObject(ctx, objFS, nil, version.V10, objID, checksum.DigestSHA512, nil, logger)
	require.NoError(t, err)
	vw, err := objV10.StartUpdate("v1 under 1.0", "Alice", "alice@example.org", false)
	require.NoError(t, err)
	err = vw.AddData([]byte("explicit test data"), "doc.txt", false, "", false, false)
	require.NoError(t, err)
	err = vw.Close()
	require.NoError(t, err)
	_ = objV10.Close()

	repo := repository.New(sr, logger)
	defer func() { _ = repo.Close() }()

	// Verify initially 1.0
	detailsBefore, err := repo.DescribeObject(ctx, objID)
	require.NoError(t, err)
	assert.Equal(t, version.V10, detailsBefore.OCFLVersion)

	// Explicitly upgrade object to 1.1
	err = repo.UpgradeObject(ctx, objID, version.V11)
	require.NoError(t, err)

	// Verify now 1.1
	detailsAfter, err := repo.DescribeObject(ctx, objID)
	require.NoError(t, err)
	assert.Equal(t, version.V11, detailsAfter.OCFLVersion)

	// Validate object
	err = repo.ValidateObject(ctx, objID)
	require.NoError(t, err)

	// Idempotency: upgrading already upgraded object succeeds without error
	err = repo.UpgradeObject(ctx, objID, version.V11)
	require.NoError(t, err)

	// Downgrade attempt: should return error
	err = repo.UpgradeObject(ctx, objID, version.V10)
	assert.ErrorContains(t, err, "cannot downgrade")

	// Non-existent object: should return error
	err = repo.UpgradeObject(ctx, "non-existent-item", version.V11)
	assert.ErrorContains(t, err, "does not exist")
}

func TestRepository_WithInventoryCache(t *testing.T) {
	ctx := context.Background()
	srVer := version.V11
	objID := "cached-item-01"

	out := zerolog.ConsoleWriter{Out: os.Stderr}
	zlogger := zerolog.New(out)
	var _zlogger zLogger.ZLogger = &zlogger
	logger := ocfl.NewOCFLLogger(ctx, &zlogger, nil, srVer, nil)

	tempDir := t.TempDir()
	osFS, err := osfsrw.NewFS(tempDir, false, _zlogger)
	require.NoError(t, err)

	sr, err := ocfl.InitStorageRoot(ctx, osFS, nil, srVer, checksum.DigestSHA512, nil, logger)
	require.NoError(t, err)
	sr = sr.WithReadFS(osFS)

	invCache := cache.NewInMemoryCache(
		cache.WithMemoryCapacity(100),
		cache.WithMemoryTTL(10*time.Minute),
	)
	defer invCache.Close()

	repo := repository.New(sr, logger, repository.WithInventoryCache(invCache))
	defer func() { _ = repo.Close() }()

	// 1. Initial UpdateObject: writes to storage and automatically puts into cache
	err = repo.UpdateObject(ctx, objID, repository.VersionInfo{
		Message:  "Cached version 1",
		UserName: "Alice",
	}, func(u repository.ObjectUpdater) error {
		return u.AddData([]byte("cached payload content"), "hello.txt")
	})
	require.NoError(t, err)

	// Verify inventory is in cache
	cachedInv, found, err := invCache.Get(ctx, objID)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, objID, cachedInv.GetID())
	assert.Equal(t, "v1", cachedInv.GetHead().String())

	// 2. GetInventory returns cached inventory directly
	repoInv, err := repo.GetInventory(ctx, objID)
	require.NoError(t, err)
	assert.Equal(t, objID, repoInv.GetID())
	assert.Equal(t, "v1", repoInv.GetHead().String())

	// 3. Update to v2: updates both storage and cache
	err = repo.UpdateObject(ctx, objID, repository.VersionInfo{
		Message:  "Cached version 2",
		UserName: "Bob",
	}, func(u repository.ObjectUpdater) error {
		return u.AddData([]byte("cached payload v2"), "hello.txt")
	})
	require.NoError(t, err)

	cachedInvV2, found, err := invCache.Get(ctx, objID)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "v2", cachedInvV2.GetHead().String())

	// 4. PurgeObject: removes from storage and invalidates cache
	err = repo.PurgeObject(ctx, objID)
	require.NoError(t, err)

	_, foundAfterPurge, err := invCache.Get(ctx, objID)
	require.NoError(t, err)
	assert.False(t, foundAfterPurge)
}

func TestRepository_WithMetadataStore(t *testing.T) {
	ctx := context.Background()
	srVer := version.V11
	objID1 := "meta-item-01"
	objID2 := "meta-item-02"

	out := zerolog.ConsoleWriter{Out: os.Stderr}
	zlogger := zerolog.New(out)
	var _zlogger zLogger.ZLogger = &zlogger
	logger := ocfl.NewOCFLLogger(ctx, &zlogger, nil, srVer, nil)

	tempDir := t.TempDir()
	osFS, err := osfsrw.NewFS(tempDir, false, _zlogger)
	require.NoError(t, err)

	sr, err := ocfl.InitStorageRoot(ctx, osFS, nil, srVer, checksum.DigestSHA512, nil, logger)
	require.NoError(t, err)
	sr = sr.WithReadFS(osFS)

	metaStore := metadata.NewInMemoryStore()
	defer metaStore.Close()

	repo := repository.New(sr, logger, repository.WithMetadataStore(metaStore))
	defer func() { _ = repo.Close() }()

	// 1. Ingest item 1
	err = repo.UpdateObject(ctx, objID1, repository.VersionInfo{Message: "v1 item 1"}, func(u repository.ObjectUpdater) error {
		return u.AddData([]byte("item 1 content"), "data.txt")
	})
	require.NoError(t, err)

	// 2. Ingest item 2
	err = repo.UpdateObject(ctx, objID2, repository.VersionInfo{Message: "v1 item 2"}, func(u repository.ObjectUpdater) error {
		return u.AddData([]byte("item 2 content"), "data.txt")
	})
	require.NoError(t, err)

	// 3. Verify MetadataStore contains both items
	count, err := metaStore.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(2), count)

	meta1, found1, err := metaStore.Get(ctx, objID1)
	require.NoError(t, err)
	assert.True(t, found1)
	assert.Equal(t, objID1, meta1.ObjectID)
	assert.Equal(t, "v1", meta1.HeadVersion.String())

	// 4. ContainsObject uses MetadataStore O(1) index
	exists, err := repo.ContainsObject(ctx, objID1)
	require.NoError(t, err)
	assert.True(t, exists)

	// 5. ListObjectIDs and ObjectIDs stream from MetadataStore
	ids, err := repo.ListObjectIDs(ctx)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{objID1, objID2}, ids)

	// 6. Purge item 1: removes from metadata store
	err = repo.PurgeObject(ctx, objID1)
	require.NoError(t, err)

	count, err = metaStore.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	contains, err := repo.ContainsObject(ctx, objID1)
	require.NoError(t, err)
	assert.False(t, contains)
}

func TestRepository_FullStack_Lock_Cache_Metadata(t *testing.T) {
	ctx := context.Background()
	srVer := version.V11
	objID := "fullstack-item"

	out := zerolog.ConsoleWriter{Out: os.Stderr}
	zlogger := zerolog.New(out)
	var _zlogger zLogger.ZLogger = &zlogger
	logger := ocfl.NewOCFLLogger(ctx, &zlogger, nil, srVer, nil)

	tempDir := t.TempDir()
	osFS, err := osfsrw.NewFS(tempDir, false, _zlogger)
	require.NoError(t, err)

	sr, err := ocfl.InitStorageRoot(ctx, osFS, nil, srVer, checksum.DigestSHA512, nil, logger)
	require.NoError(t, err)
	sr = sr.WithReadFS(osFS)

	objLock := lock.NewInMemoryObjectLock()
	defer objLock.Close()

	invCache := cache.NewInMemoryCache()
	defer invCache.Close()

	metaStore := metadata.NewInMemoryStore()
	defer metaStore.Close()

	repo := repository.New(sr, logger,
		repository.WithObjectLock(objLock),
		repository.WithInventoryCache(invCache),
		repository.WithMetadataStore(metaStore),
	)
	defer func() { _ = repo.Close() }()

	// Concurrent writes on same object ID should be safely serialized
	const numWriters = 5
	var wg sync.WaitGroup
	wg.Add(numWriters)

	for i := 0; i < numWriters; i++ {
		go func(workerID int) {
			defer wg.Done()
			_ = repo.UpdateObject(ctx, objID, repository.VersionInfo{
				Message: fmt.Sprintf("Commit from worker %d", workerID),
			}, func(u repository.ObjectUpdater) error {
				return u.AddData([]byte(fmt.Sprintf("Worker %d payload", workerID)), fmt.Sprintf("worker_%d.txt", workerID))
			})
		}(i)
	}

	wg.Wait()

	// Verify object exists and metadata store is in sync
	exists, err := repo.ContainsObject(ctx, objID)
	require.NoError(t, err)
	assert.True(t, exists)

	details, err := repo.DescribeObject(ctx, objID)
	require.NoError(t, err)
	assert.Equal(t, fmt.Sprintf("v%d", numWriters), details.Head.String())

	// Cache has the latest version
	cachedInv, found, err := invCache.Get(ctx, objID)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, fmt.Sprintf("v%d", numWriters), cachedInv.GetHead().String())
}
