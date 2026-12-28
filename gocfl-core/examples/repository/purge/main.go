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
	"context"
	"flag"
	"fmt"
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
	idPtr := flag.String("id", "disposable-item-001", "Target OCFL Object ID to purge")
	flag.Parse()

	if *pathPtr == "" {
		fmt.Println("Usage: go run main.go -path <storage_root_path> -id <object_id>")
		fmt.Println("Example: go run main.go -path ./my-repository -id item-123")
		os.Exit(1)
	}

	fmt.Println("=================================================")
	fmt.Println("  OCFL Repository Purge Object Example")
	fmt.Println("=================================================")
	fmt.Printf("Repository Path : %s\n", *pathPtr)
	fmt.Printf("Target Object ID: %s\n\n", *idPtr)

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

	// --- Step 5: Ensure Object Exists to Demonstrate Purging ---
	exists, err := repo.ContainsObject(ctx, *idPtr)
	if err != nil {
		log.Fatalf("failed to check if object exists: %v", err)
	}
	if !exists {
		fmt.Printf("[Bootstrap] Object '%s' does not exist. Creating a temporary object for purge demo...\n", *idPtr)
		err = repo.UpdateObject(ctx, *idPtr, repository.VersionInfo{
			Message:     "Temporary item to purge",
			UserName:    "Archivist Alice",
			UserAddress: "mailto:alice@example.org",
		}, func(u repository.ObjectUpdater) error {
			return u.AddData([]byte("Temporary data file to be purged.\n"), "temp/data.txt")
		})
		if err != nil {
			log.Fatalf("failed to create temporary object: %v", err)
		}
		fmt.Println("  Temporary object created.")
		fmt.Println()
	}

	// --- Step 6: Check Object State Before Purge ---
	fmt.Println("[Step 1] Object status before purge:")
	details, err := repo.DescribeObject(ctx, *idPtr)
	if err != nil {
		log.Fatalf("failed to describe object before purge: %v", err)
	}
	fmt.Printf("  Object ID    : %s\n", details.ID)
	fmt.Printf("  Head Version : %s\n", details.Head)
	fmt.Printf("  Exists       : true\n\n")

	// --- Step 7: Purge Object ---
	fmt.Printf("[Step 2] Purging object '%s'...\n", *idPtr)
	if err := repo.PurgeObject(ctx, *idPtr); err != nil {
		log.Fatalf("failed to purge object: %v", err)
	}
	fmt.Println("  Object purged successfully from storage root.")
	fmt.Println()

	// --- Step 8: Verify Object No Longer Exists ---
	fmt.Println("[Step 3] Verifying post-purge state:")
	stillExists, err := repo.ContainsObject(ctx, *idPtr)
	if err != nil {
		log.Fatalf("failed to verify contains object: %v", err)
	}
	fmt.Printf("  Contains Object: %v\n", stillExists)
	if !stillExists {
		fmt.Println("  Confirmed: Object has been permanently removed.")
	} else {
		fmt.Println("  Warning: Object still reports as present!")
	}

	fmt.Println()
	fmt.Println("Purge operation finished successfully.")
}
