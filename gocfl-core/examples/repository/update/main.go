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

package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/je4/utils/v2/pkg/zLogger"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/vfsrw"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/repository"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/util"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/rs/zerolog"
)

func main() {
	// --- Step 1: Command Line Parameter Parsing ---
	pathPtr := flag.String("path", "", "Path to the OCFL Storage Root")
	idPtr := flag.String("id", "item-001", "OCFL Object ID")
	messagePtr := flag.String("message", "Apply updates: rename README, add summary, remove obsolete data", "Commit message")
	userPtr := flag.String("user", "Curator Bob", "Author user name")
	addressPtr := flag.String("address", "mailto:bob@example.org", "Author URI/email address")
	flag.Parse()

	if *pathPtr == "" {
		fmt.Println("Usage: go run main.go -path <storage_root_path> [-id <object_id>] [-message <msg>]")
		fmt.Println("Example: go run main.go -path ./my-repository -id item-123")
		os.Exit(1)
	}

	fmt.Println("=================================================")
	fmt.Println("  OCFL Repository Update Object Example")
	fmt.Println("=================================================")
	fmt.Printf("Repository Path : %s\n", *pathPtr)
	fmt.Printf("Object ID       : %s\n", *idPtr)
	fmt.Printf("Commit Message  : %s\n", *messagePtr)
	fmt.Printf("Committer       : %s <%s>\n\n", *userPtr, *addressPtr)

	// --- Step 2: Logging Infrastructure Setup ---
	ctx := context.Background()
	out := zerolog.ConsoleWriter{Out: os.Stderr}
	zlogger := zerolog.New(out)
	var _zlogger zLogger.ZLogger = &zlogger
	logger := ocfl.NewOCFLLogger(ctx, &zlogger, nil, version.V11, nil)

	// --- Step 3: Virtual Filesystem (VFS) Setup ---
	cfg := vfsrw.Config{}
	vfs, err := vfsrw.NewFS(cfg, _zlogger)
	if err != nil {
		log.Fatalf("failed to create vfs: %v", err)
	}
	defer func() { _ = vfs.Close() }()

	if err := vfsrw.AddLocal(vfs, nil); err != nil {
		logger.Fatal().Err(err).Msg("failed to add local filesystem")
	}

	srPath := writefs.RealPath(vfs, *pathPtr)
	storageRootFS, closer, err := appendfs.Sub(vfs, srPath)
	if err != nil {
		log.Fatalf("failed to create subfs for storage root '%s': %v", srPath, err)
	}
	defer func() { _ = closer.Close() }()

	// --- Step 4: Open or Initialize Repository ---
	var repo repository.Repository
	_, err = util.GetStorageRootVersion(storageRootFS)
	if err == nil {
		repo, err = repository.NewFromFS(ctx, storageRootFS, nil, logger,
			repository.WithObjectLock(lock.NewInMemoryObjectLock()),
			repository.WithInventoryCache(cache.NewInMemoryCache(cache.WithMemoryCapacity(100))),
			repository.WithUpgradeOnWrite(),
		)
		if err != nil {
			log.Fatalf("failed to load existing repository: %v", err)
		}
	} else {
		sr, err := ocfl.InitStorageRoot(ctx, storageRootFS, nil, version.V11, checksum.DigestSHA512, nil, logger)
		if err != nil {
			log.Fatalf("failed to initialize storage root: %v", err)
		}
		sr = sr.WithReadFS(storageRootFS)
		repo = repository.New(sr, logger,
			repository.WithObjectLock(lock.NewInMemoryObjectLock()),
			repository.WithInventoryCache(cache.NewInMemoryCache(cache.WithMemoryCapacity(100))),
			repository.WithUpgradeOnWrite(),
		)
	}
	defer func() { _ = repo.Close() }()

	// --- Step 5: Bootstrap Initial v1 if Object Does Not Exist ---
	exists, err := repo.ContainsObject(ctx, *idPtr)
	if err != nil {
		log.Fatalf("failed to check if object exists: %v", err)
	}
	if !exists {
		fmt.Printf("[Bootstrap] Object '%s' does not exist yet. Initializing with v1...\n", *idPtr)
		err = repo.UpdateObject(ctx, *idPtr, repository.VersionInfo{
			Message:     "Initial v1 bootstrap",
			UserName:    "Archivist Alice",
			UserAddress: "mailto:alice@example.org",
		}, func(u repository.ObjectUpdater) error {
			if err := u.AddData([]byte("# Initial Readme\nCreated prior to update demo.\n"), "README.md"); err != nil {
				return err
			}
			return u.AddData([]byte("id,item\n1,OldData\n"), "data/records.csv")
		})
		if err != nil {
			log.Fatalf("failed to bootstrap v1: %v", err)
		}
		fmt.Println("  Initial v1 committed.")
		fmt.Println()
	}

	beforeDetails, err := repo.DescribeObject(ctx, *idPtr)
	if err != nil {
		log.Fatalf("failed to describe object before update: %v", err)
	}
	fmt.Println("[Step 1] Current object state before update:")
	fmt.Printf("  Head Version : %s\n", beforeDetails.Head)

	// --- Step 6: Apply Granular Mutations in a New Version Commit ---
	fmt.Println()
	fmt.Println("[Step 2] Staging mutations via ObjectUpdater callback...")
	versionInfo := repository.VersionInfo{
		Message:     *messagePtr,
		UserName:    *userPtr,
		UserAddress: *addressPtr,
	}

	err = repo.UpdateObject(ctx, *idPtr, versionInfo, func(updater repository.ObjectUpdater) error {
		// 1. Add new files from []byte content
		if err := updater.AddData([]byte("{\"status\":\"published\",\"revised\":true}\n"), "metadata/status.json"); err != nil {
			return err
		}
		fmt.Println("  + Added file: metadata/status.json")

		// 2. Add new files from io.ReadCloser stream
		streamContent := []byte("Executive Summary Report\nAll checks passed.\n")
		reader := io.NopCloser(bytes.NewReader(streamContent))
		if err := updater.AddReader(reader, "reports/summary.txt"); err != nil {
			return err
		}
		fmt.Println("  + Streamed file: reports/summary.txt")

		// 3. Rename existing file
		if err := updater.RenameFile("README.md", "docs/README.txt"); err != nil {
			// If file didn't exist with that name, ignore error or log
			fmt.Printf("  ~ Rename notice: %v\n", err)
		} else {
			fmt.Println("  ~ Renamed file: README.md -> docs/README.txt")
		}

		// 4. Remove obsolete file
		if err := updater.DeleteFile("data/records.csv"); err != nil {
			fmt.Printf("  - Delete notice: %v\n", err)
		} else {
			fmt.Println("  - Removed file: data/records.csv")
		}

		return nil
	})
	if err != nil {
		log.Fatalf("failed to update object: %v", err)
	}

	// --- Step 7: Verify New Version State ---
	fmt.Println()
	fmt.Println("[Step 3] Verifying new version state:")
	afterDetails, err := repo.DescribeObject(ctx, *idPtr)
	if err != nil {
		log.Fatalf("failed to describe object after update: %v", err)
	}
	fmt.Printf("  New Head Version : %s\n", afterDetails.Head)
	if afterDetails.Metadata != nil {
		fmt.Printf("  Total Versions   : %d\n", len(afterDetails.Metadata.Versions))
	}

	fmt.Println()
	fmt.Println("Update operation finished successfully.")
}
