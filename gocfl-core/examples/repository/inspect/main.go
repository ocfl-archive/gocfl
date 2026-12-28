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
	idPtr := flag.String("id", "", "Target OCFL Object ID to inspect (optional, inspects all if omitted)")
	flag.Parse()

	if *pathPtr == "" {
		fmt.Println("Usage: go run main.go -path <storage_root_path> [-id <object_id>]")
		fmt.Println("Example: go run main.go -path ./my-repository [-id item-123]")
		os.Exit(1)
	}

	fmt.Println("=================================================")
	fmt.Println("  OCFL Repository Inspect & Validate Example")
	fmt.Println("=================================================")
	fmt.Printf("Repository Path: %s\n", *pathPtr)
	if *idPtr != "" {
		fmt.Printf("Target Object  : %s\n", *idPtr)
	}
	fmt.Println()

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

	// --- Step 5: Ensure at least one object exists for inspection demo ---
	objectIDs, err := repo.ListObjectIDs(ctx)
	if err != nil {
		log.Fatalf("failed to list object IDs: %v", err)
	}
	if len(objectIDs) == 0 && *idPtr == "" {
		sampleID := "sample-item-001"
		fmt.Printf("[Bootstrap] Repository is empty. Creating sample object '%s'...\n", sampleID)
		err = repo.UpdateObject(ctx, sampleID, repository.VersionInfo{
			Message:     "Initial sample object",
			UserName:    "Archivist Alice",
			UserAddress: "mailto:alice@example.org",
		}, func(u repository.ObjectUpdater) error {
			if err := u.AddData([]byte("# Sample Dataset\nSample content for inspection.\n"), "README.md"); err != nil {
				return err
			}
			return u.AddData([]byte("{\"status\":\"ok\"}\n"), "config/status.json")
		})
		if err != nil {
			log.Fatalf("failed to create sample object: %v", err)
		}
		objectIDs, _ = repo.ListObjectIDs(ctx)
		fmt.Println("  Sample object created.")
		fmt.Println()
	}

	// --- Step 6: List All Object Identifiers ---
	fmt.Printf("[Step 1] Object Identifiers in Repository (%d total):\n", len(objectIDs))
	for _, oid := range objectIDs {
		fmt.Printf("  * %s\n", oid)
	}
	fmt.Println()

	// --- Step 7: Inspect Specific Object or All Objects ---
	targetIDs := objectIDs
	if *idPtr != "" {
		targetIDs = []string{*idPtr}
	}

	for _, oid := range targetIDs {
		exists, err := repo.ContainsObject(ctx, oid)
		if err != nil || !exists {
			fmt.Printf("Object '%s' does not exist in repository.\n", oid)
			continue
		}

		fmt.Println("=================================================")
		fmt.Printf("  Object Details: %s\n", oid)
		fmt.Println("=================================================")
		details, err := repo.DescribeObject(ctx, oid)
		if err != nil {
			log.Fatalf("failed to describe object '%s': %v", oid, err)
		}

		fmt.Printf("  OCFL Spec Version : %s\n", details.OCFLVersion)
		fmt.Printf("  Head Version      : %s\n", details.Head)
		fmt.Printf("  Digest Algorithm  : %s\n", details.DigestAlgorithm)

		if details.Metadata != nil {
			fmt.Printf("  Total Versions    : %d\n\n", len(details.Metadata.Versions))
			fmt.Println("  Version History:")
			for vNum, v := range details.Metadata.Versions {
				if v != nil {
					fmt.Printf("    [%s] Created: %s\n", vNum, v.Created.Format("2006-01-02 15:04:05 MST"))
					fmt.Printf("        Author : %s <%s>\n", v.Name, v.Address)
					fmt.Printf("        Message: %s\n", v.Message)
				}
			}
			fmt.Println()

			if len(details.Metadata.Files) > 0 {
				fmt.Println("  Active File Manifest:")
				for fID, fm := range details.Metadata.Files {
					for vNum, names := range fm.VersionName {
						for _, name := range names {
							fmt.Printf("    - [%s] %s (id: %s)\n", vNum, name, fID)
						}
					}
				}
				fmt.Println()
			}
		}

		// Validate Object
		fmt.Println("  Object Validation:")
		if err := repo.ValidateObject(ctx, oid); err != nil {
			fmt.Printf("    Status: INVALID (%v)\n", err)
		} else {
			fmt.Println("    Status: VALID (0 errors)")
		}
		fmt.Println()
	}

	// --- Step 8: Validate Repository Storage Root Conformance ---
	fmt.Println("[Step 2] Repository Storage Root Conformance:")
	if err := repo.ValidateRepository(ctx); err != nil {
		fmt.Printf("  Storage Root Validation: INVALID (%v)\n", err)
	} else {
		fmt.Println("  Storage Root Validation: VALID (0 errors)")
	}

	fmt.Println()
	fmt.Println("Inspection operation finished successfully.")
}
