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
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/je4/utils/v2/pkg/zLogger"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/vfsrw"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/cache"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/lock"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/repository"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/rs/zerolog"
)

func main() {
	// --- Step 1: Command Line Parameter Parsing ---
	pathPtr := flag.String("path", "", "Path to the OCFL Storage Root")
	idPtr := flag.String("id", "lifecycle-demo-001", "OCFL Object ID for lifecycle demo")
	flag.Parse()

	if *pathPtr == "" {
		fmt.Println("Usage: go run main.go -path <storage_root_path> [-id <object_id>]")
		fmt.Println("Example: go run main.go -path ./my-repository -id demo-item")
		os.Exit(1)
	}

	fmt.Println("=================================================")
	fmt.Println("  OCFL Repository Full Lifecycle Walkthrough")
	fmt.Println("=================================================")
	fmt.Printf("Repository Path : %s\n", *pathPtr)
	fmt.Printf("Object ID       : %s\n\n", *idPtr)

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

	// [1] Initialize Repository
	fmt.Println("[Step 1/8] Initializing OCFL Repository...")
	sr, err := ocfl.InitStorageRoot(ctx, storageRootFS, nil, version.V11, checksum.DigestSHA512, nil, logger)
	if err != nil {
		// If already initialized, load instead
		sr, err = ocfl.LoadStorageRoot(ctx, storageRootFS, nil, nil, logger)
		if err != nil {
			log.Fatalf("failed to load/init storage root: %v", err)
		}
	} else {
		sr = sr.WithReadFS(storageRootFS)
	}
	repo := repository.New(sr, logger,
		repository.WithObjectLock(lock.NewInMemoryObjectLock()),
		repository.WithInventoryCache(cache.NewInMemoryCache(cache.WithMemoryCapacity(100))),
		repository.WithUpgradeOnWrite(),
	)
	defer func() { _ = repo.Close() }()

	fmt.Printf("  Storage Root initialized at: %s\n", srPath)
	fmt.Printf("  OCFL Version               : %s\n\n", repo.StorageRoot().GetOCFLVersion())

	// [2] Ingest Initial Directory (v1)
	fmt.Println("[Step 2/8] Creating Object & Committing Version 1 (v1)...")
	v1Source, err := os.MkdirTemp("", "ocfl-v1-src-")
	if err != nil {
		log.Fatalf("failed to create v1 temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(v1Source) }()

	_ = os.WriteFile(filepath.Join(v1Source, "README.md"), []byte("# Lifecycle Demo\nInitial deposit of files.\n"), 0644)
	_ = os.MkdirAll(filepath.Join(v1Source, "data"), 0755)
	_ = os.WriteFile(filepath.Join(v1Source, "data", "records.csv"), []byte("id,val\n1,100\n2,200\n"), 0644)
	_ = os.MkdirAll(filepath.Join(v1Source, "config"), 0755)
	_ = os.WriteFile(filepath.Join(v1Source, "config", "app.json"), []byte("{\"env\":\"prod\",\"version\":1}\n"), 0644)

	err = repo.PutObject(ctx, *idPtr, os.DirFS(v1Source), repository.VersionInfo{
		Message:     "Version 1 initial commit",
		UserName:    "Archivist Alice",
		UserAddress: "mailto:alice@example.org",
	})
	if err != nil {
		log.Fatalf("failed to put v1: %v", err)
	}
	fmt.Println("  v1 committed successfully.")
	fmt.Println()

	// [3] Apply Staged Mutations (v2)
	fmt.Println("[Step 3/8] Applying Granular Mutations for Version 2 (v2)...")
	err = repo.UpdateObject(ctx, *idPtr, repository.VersionInfo{
		Message:     "Version 2: updates and renames",
		UserName:    "Curator Bob",
		UserAddress: "mailto:bob@example.org",
	}, func(updater repository.ObjectUpdater) error {
		if err := updater.AddData([]byte("# Lifecycle Demo (Revised)\nUpdated in version 2.\n"), "docs/README.md"); err != nil {
			return err
		}
		if err := updater.RenameFile("README.md", "docs/README.old.md"); err != nil {
			return err
		}
		if err := updater.DeleteFile("data/records.csv"); err != nil {
			return err
		}
		return updater.AddData([]byte("{\"env\":\"prod\",\"version\":2,\"status\":\"active\"}\n"), "config/app.json")
	})
	if err != nil {
		log.Fatalf("failed to update v2: %v", err)
	}
	fmt.Println("  v2 committed with additions, renames, and deletions.")
	fmt.Println()

	// [4] Direct Reading
	fmt.Println("[Step 4/8] Reading File Contents Directly...")
	rc, err := repo.OpenFileReader(ctx, *idPtr, "docs/README.md")
	if err != nil {
		log.Fatalf("failed to open reader: %v", err)
	}
	content, _ := io.ReadAll(rc)
	_ = rc.Close()
	fmt.Printf("  Content of docs/README.md in HEAD: %q\n\n", string(content))

	// [5] Metadata & History Inspection
	fmt.Println("[Step 5/8] Inspecting Object Metadata & Version History...")
	details, err := repo.DescribeObject(ctx, *idPtr)
	if err != nil {
		log.Fatalf("failed to describe object: %v", err)
	}
	fmt.Printf("  Object ID      : %s\n", details.ID)
	fmt.Printf("  Head Version   : %s\n", details.Head)
	if details.Metadata != nil {
		fmt.Printf("  Total Versions : %d\n", len(details.Metadata.Versions))
		for vNum, v := range details.Metadata.Versions {
			if v != nil {
				fmt.Printf("    * %s (%s) by %s: %s\n", vNum, v.Created.Format("2006-01-02 15:04:05"), v.Name, v.Message)
			}
		}
	}
	fmt.Println()

	// [6] Specification Validation
	fmt.Println("[Step 6/8] Validating Object and Repository...")
	if err := repo.ValidateObject(ctx, *idPtr); err != nil {
		fmt.Printf("  Object Validation Status    : INVALID (%v)\n", err)
	} else {
		fmt.Println("  Object Validation Status    : VALID")
	}

	if err := repo.ValidateRepository(ctx); err != nil {
		fmt.Printf("  Repository Validation Status: INVALID (%v)\n", err)
	} else {
		fmt.Println("  Repository Validation Status: VALID")
	}
	fmt.Println()

	// [7] Version Extraction
	fmt.Println("[Step 7/8] Extracting Head Version Payload...")
	extractDest, err := os.MkdirTemp("", "ocfl-extracted-lifecycle-")
	if err != nil {
		log.Fatalf("failed to create temp extract dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(extractDest) }()

	destPath := writefs.RealPath(vfs, extractDest)
	destFS, destCloser, err := appendfs.Sub(vfs, destPath)
	if err != nil {
		log.Fatalf("failed to create subfs for extraction: %v", err)
	}
	err = repo.GetObject(ctx, *idPtr, destFS, nil)
	_ = destCloser.Close()
	if err != nil {
		log.Fatalf("failed to get object: %v", err)
	}

	fmt.Printf("  Extracted HEAD files to: %s\n", extractDest)
	_ = filepath.Walk(extractDest, func(path string, info fs.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(extractDest, path)
		fmt.Printf("    - %s\n", filepath.ToSlash(rel))
		return nil
	})
	fmt.Println()

	// [8] Listing and Purging
	fmt.Println("[Step 8/8] Listing Objects & Purging Lifecycle Item...")
	idsBefore, _ := repo.ListObjectIDs(ctx)
	fmt.Printf("  Objects before purge: %v\n", idsBefore)

	if err := repo.PurgeObject(ctx, *idPtr); err != nil {
		log.Fatalf("failed to purge object: %v", err)
	}
	contains, _ := repo.ContainsObject(ctx, *idPtr)
	fmt.Printf("  Object purged. Contains object: %v\n", contains)
	idsAfter, _ := repo.ListObjectIDs(ctx)
	fmt.Printf("  Objects after purge : %v\n", idsAfter)

	fmt.Println()
	fmt.Println("Full repository lifecycle walkthrough finished successfully!")
}
