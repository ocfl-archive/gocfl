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
	sourcePtr := flag.String("source", "", "Source directory to ingest (optional, auto-generated if omitted)")
	messagePtr := flag.String("message", "Ingest directory payload into OCFL object", "Commit message")
	userPtr := flag.String("user", "Archivist Alice", "Author user name")
	addressPtr := flag.String("address", "mailto:alice@example.org", "Author URI/email address")
	flag.Parse()

	if *pathPtr == "" {
		fmt.Println("Usage: go run main.go -path <storage_root_path> [-id <object_id>] [-source <source_dir>] [-message <msg>]")
		fmt.Println("Example: go run main.go -path ./my-repository -id item-123 -source ./my-data")
		os.Exit(1)
	}

	fmt.Println("=================================================")
	fmt.Println("  OCFL Repository Put Object Example")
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

	// --- Step 5: Prepare Ingest Payload Directory ---
	sourceDir := *sourcePtr
	tempSourceCreated := false
	if sourceDir == "" {
		tmp, err := os.MkdirTemp("", "ocfl-put-sample-")
		if err != nil {
			log.Fatalf("failed to create temp dir: %v", err)
		}
		sourceDir = tmp
		tempSourceCreated = true
		_ = os.WriteFile(filepath.Join(sourceDir, "README.md"), []byte("# Dataset Readme\nInitial deposit of research data.\n"), 0644)
		_ = os.MkdirAll(filepath.Join(sourceDir, "data"), 0755)
		_ = os.WriteFile(filepath.Join(sourceDir, "data", "records.csv"), []byte("id,name,value\n1,Alpha,100\n2,Beta,200\n"), 0644)
		_ = os.MkdirAll(filepath.Join(sourceDir, "metadata"), 0755)
		_ = os.WriteFile(filepath.Join(sourceDir, "metadata", "catalog.json"), []byte("{\"title\":\"Sample Dataset\",\"version\":1}\n"), 0644)
		fmt.Printf("Created sample ingest payload directory at: %s\n", sourceDir)
	}
	if tempSourceCreated {
		defer func() { _ = os.RemoveAll(sourceDir) }()
	}

	// --- Step 6: Ingest Directory into OCFL Object (PutObject) ---
	fmt.Printf("[Step 1] Ingesting directory into object '%s'...\n", *idPtr)
	versionInfo := repository.VersionInfo{
		Message:     *messagePtr,
		UserName:    *userPtr,
		UserAddress: *addressPtr,
	}
	sourceFS := os.DirFS(sourceDir)
	if err := repo.PutObject(ctx, *idPtr, sourceFS, versionInfo); err != nil {
		log.Fatalf("failed to put object: %v", err)
	}
	fmt.Println("  Directory successfully committed to object.")

	// --- Step 7: Verify Object State ---
	fmt.Println()
	fmt.Println("[Step 2] Verifying object state:")
	details, err := repo.DescribeObject(ctx, *idPtr)
	if err != nil {
		log.Fatalf("failed to describe object: %v", err)
	}
	fmt.Printf("  Object ID      : %s\n", details.ID)
	fmt.Printf("  Head Version   : %s\n", details.Head)
	fmt.Printf("  OCFL Spec      : %s\n", details.OCFLVersion)
	fmt.Printf("  Digest Algo    : %s\n", details.DigestAlgorithm)
	if details.Metadata != nil {
		fmt.Printf("  Total Versions : %d\n", len(details.Metadata.Versions))
	}

	fmt.Println()
	fmt.Println("Put operation finished successfully.")
}
