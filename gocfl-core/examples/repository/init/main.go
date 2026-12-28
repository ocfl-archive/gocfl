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
	"strings"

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
	versionPtr := flag.String("version", "1.1", "OCFL Specification Version (1.0 or 1.1)")
	digestPtr := flag.String("digest", "sha512", "Digest Algorithm (sha512 or sha256)")
	flag.Parse()

	if *pathPtr == "" {
		fmt.Println("Usage: go run main.go -path <storage_root_path> [-version <1.0|1.1>] [-digest <sha512|sha256>]")
		fmt.Println("Example: go run main.go -path ./my-repository")
		os.Exit(1)
	}

	ocflVer := version.V11
	if *versionPtr == "1.0" {
		ocflVer = version.V10
	}

	digestAlgo := checksum.DigestSHA512
	if strings.EqualFold(*digestPtr, "sha256") {
		digestAlgo = checksum.DigestSHA256
	}

	fmt.Println("=================================================")
	fmt.Println("  OCFL Repository Initialization Example")
	fmt.Println("=================================================")
	fmt.Printf("Repository Path : %s\n", *pathPtr)
	fmt.Printf("Default Version : %s\n", ocflVer)
	fmt.Printf("Digest Algorithm: %s\n\n", digestAlgo)

	// --- Step 2: Logging Infrastructure Setup ---
	ctx := context.Background()
	out := zerolog.ConsoleWriter{Out: os.Stderr}
	zlogger := zerolog.New(out)
	var _zlogger zLogger.ZLogger = &zlogger
	logger := ocfl.NewOCFLLogger(ctx, &zlogger, nil, ocflVer, nil)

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

	// --- Step 4: Open or Initialize OCFL Repository ---
	var repo repository.Repository
	_, err = util.GetStorageRootVersion(storageRootFS)
	if err == nil {
		fmt.Println("[Step 1] Loading existing OCFL Repository...")
		repo, err = repository.NewFromFS(ctx, storageRootFS, nil, logger,
			repository.WithObjectLock(lock.NewInMemoryObjectLock()),
			repository.WithInventoryCache(cache.NewInMemoryCache(cache.WithMemoryCapacity(100))),
			repository.WithUpgradeOnWrite(),
		)
		if err != nil {
			log.Fatalf("failed to load existing repository: %v", err)
		}
		fmt.Println("  Repository loaded successfully.")
	} else {
		fmt.Println("[Step 1] Initializing new OCFL Repository...")
		sr, err := ocfl.InitStorageRoot(ctx, storageRootFS, nil, ocflVer, digestAlgo, nil, logger)
		if err != nil {
			log.Fatalf("failed to initialize storage root: %v", err)
		}
		sr = sr.WithReadFS(storageRootFS)
		repo = repository.New(sr, logger,
			repository.WithObjectLock(lock.NewInMemoryObjectLock()),
			repository.WithInventoryCache(cache.NewInMemoryCache(cache.WithMemoryCapacity(100))),
			repository.WithUpgradeOnWrite(),
		)
		fmt.Printf("  Storage Root and Namaste conformance file (0=ocfl_%s) created.\n", ocflVer)
	}
	defer func() { _ = repo.Close() }()

	// --- Step 5: Repository Configuration Summary ---
	fmt.Println()
	fmt.Println("[Step 2] Repository Configuration Summary:")
	fmt.Printf("  Storage Root Path     : %s\n", srPath)
	fmt.Printf("  OCFL Specification    : %s\n", repo.StorageRoot().GetOCFLVersion())
	ids, err := repo.ListObjectIDs(ctx)
	if err != nil {
		log.Fatalf("failed to list object IDs: %v", err)
	}
	fmt.Printf("  Current Object Count  : %d\n", len(ids))

	// --- Step 6: Validate Repository Conformance ---
	fmt.Println()
	fmt.Println("[Step 3] Validating Repository Conformance...")
	if err := repo.ValidateRepository(ctx); err != nil {
		fmt.Printf("  Validation Result: INVALID (%v)\n", err)
	} else {
		fmt.Println("  Validation Result: VALID (0 errors)")
	}

	fmt.Println()
	fmt.Println("Repository operation finished successfully.")
}
