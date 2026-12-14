package ocfl_test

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
	"github.com/ocfl-archive/filesystem/pkg/osfsrw"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/lock"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/version"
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
	repo := ocfl.NewRepository(sr, logger)
	defer func() { _ = repo.Close() }()

	exists, err := repo.ContainsObject(ctx, objID)
	require.NoError(t, err)
	assert.False(t, exists)

	// 4. Initial Ingest via UpdateObject (v1)
	err = repo.UpdateObject(ctx, objID, ocfl.VersionInfo{
		Message:     "Initial commit",
		UserName:    "Alice",
		UserAddress: "mailto:alice@example.org",
	}, func(u ocfl.ObjectUpdater) error {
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
	err = repo.UpdateObject(ctx, objID, ocfl.VersionInfo{
		Message:     "Second commit",
		UserName:    "Bob",
		UserAddress: "mailto:bob@example.org",
	}, func(u ocfl.ObjectUpdater) error {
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

	repo := ocfl.NewRepository(sr, logger)
	defer func() { _ = repo.Close() }()

	// Writing should succeed
	err = repo.UpdateObject(ctx, objID, ocfl.VersionInfo{
		Message: "Writeonly commit",
	}, func(u ocfl.ObjectUpdater) error {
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
	repo := ocfl.NewRepository(sr, logger, ocfl.WithObjectLock(objLock))
	defer func() { _ = repo.Close() }()

	const numUpdates = 5
	var wg sync.WaitGroup

	for i := 0; i < numUpdates; i++ {
		versionIdx := i + 1
		wg.Add(1)
		go func() {
			defer wg.Done()
			updateErr := repo.UpdateObject(ctx, objID, ocfl.VersionInfo{
				Message:  fmt.Sprintf("Version update %d", versionIdx),
				UserName: fmt.Sprintf("Worker-%d", versionIdx),
			}, func(u ocfl.ObjectUpdater) error {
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
