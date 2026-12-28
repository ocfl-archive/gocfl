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
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/util"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/rs/zerolog"
)

func main() {
	// --- Step 1: Command Line Parameter Parsing ---
	pathPtr := flag.String("path", "", "Path to the OCFL Storage Root")
	idPtr := flag.String("id", "item-001", "OCFL Object ID")
	filePtr := flag.String("file", "docs/README.txt", "Logical file path to read")
	destPtr := flag.String("dest", "", "Destination directory for object extraction (optional)")
	flag.Parse()

	if *pathPtr == "" {
		fmt.Println("Usage: go run main.go -path <storage_root_path> [-id <object_id>] [-file <logical_path>] [-dest <dest_dir>]")
		fmt.Println("Example: go run main.go -path ./my-repository -id item-123 -file docs/README.txt")
		os.Exit(1)
	}

	fmt.Println("=================================================")
	fmt.Println("  OCFL Repository Read & Extract Example")
	fmt.Println("=================================================")
	fmt.Printf("Repository Path : %s\n", *pathPtr)
	fmt.Printf("Object ID       : %s\n", *idPtr)
	fmt.Printf("Target File     : %s\n\n", *filePtr)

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

	// --- Step 5: Ensure Object Exists ---
	exists, err := repo.ContainsObject(ctx, *idPtr)
	if err != nil {
		log.Fatalf("failed to check if object exists: %v", err)
	}
	if !exists {
		fmt.Printf("[Bootstrap] Object '%s' does not exist. Initializing with sample content...\n", *idPtr)
		err = repo.UpdateObject(ctx, *idPtr, repository.VersionInfo{
			Message:     "Initial read demo content",
			UserName:    "Archivist Alice",
			UserAddress: "mailto:alice@example.org",
		}, func(u repository.ObjectUpdater) error {
			if err := u.AddData([]byte("# Welcome\nThis is a sample document in OCFL.\n"), "docs/README.txt"); err != nil {
				return err
			}
			return u.AddData([]byte("{\"status\":\"active\",\"code\":200}\n"), "config/app.json")
		})
		if err != nil {
			log.Fatalf("failed to create sample object: %v", err)
		}
		fmt.Println("  Sample object created.")
		fmt.Println()
	}

	// --- Step 6: Stream & Read a Single File (OpenFileReader) ---
	targetFile := *filePtr
	fmt.Printf("[Step 1] Reading file via OpenFileReader: '%s'...\n", targetFile)
	rc, err := repo.OpenFileReader(ctx, *idPtr, targetFile)
	if err != nil {
		fmt.Printf("  Could not open '%s' (%v). Trying fallback 'README.md'...\n", targetFile, err)
		targetFile = "README.md"
		rc, err = repo.OpenFileReader(ctx, *idPtr, targetFile)
		if err != nil {
			log.Fatalf("failed to open reader: %v", err)
		}
	}
	defer func() { _ = rc.Close() }()

	contentBytes, err := io.ReadAll(rc)
	if err != nil {
		log.Fatalf("failed to read from stream: %v", err)
	}

	fmt.Println("--- Content Start ---")
	fmt.Print(string(contentBytes))
	fmt.Println("--- Content End ---")
	fmt.Printf("  Read %d bytes successfully.\n", len(contentBytes))

	// --- Step 7: Extract Object Payload (GetObject) ---
	destDir := *destPtr
	isTempDest := false
	if destDir == "" {
		tmp, err := os.MkdirTemp("", "ocfl-extracted-")
		if err != nil {
			log.Fatalf("failed to create temp extraction dir: %v", err)
		}
		destDir = tmp
		isTempDest = true
	}
	if isTempDest {
		defer func() { _ = os.RemoveAll(destDir) }()
	}

	fmt.Println()
	fmt.Printf("[Step 2] Extracting HEAD version files to: %s\n", destDir)
	destPath := writefs.RealPath(vfs, destDir)
	destFS, destCloser, err := appendfs.Sub(vfs, destPath)
	if err != nil {
		log.Fatalf("failed to create subfs for dest dir '%s': %v", destDir, err)
	}
	defer func() { _ = destCloser.Close() }()

	if err := repo.GetObject(ctx, *idPtr, destFS, nil); err != nil {
		log.Fatalf("failed to extract object: %v", err)
	}

	fmt.Println("  Extraction complete. Extracted files:")
	_ = filepath.Walk(destDir, func(path string, info fs.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(destDir, path)
		fmt.Printf("    - %s (%d bytes)\n", filepath.ToSlash(rel), info.Size())
		return nil
	})

	fmt.Println()
	fmt.Println("Read operation finished successfully.")
}
