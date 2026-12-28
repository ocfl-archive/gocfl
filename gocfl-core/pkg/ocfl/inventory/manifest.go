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

package inventory

import (
	"iter"
)

//var DigestNotFound = errors.New("Digest not found")

// Manifest represents the mapping of digests to physical file paths.
type Manifest interface {
	// AddFile adds a mapping between a physical file and its digest.
	AddFile(filename string, digest string) (bool, error)

	// String returns a string representation of the manifest.
	String() string
	// Iterate returns an iterator for the manifest entries.
	Iterate() func(yield func(digest string, internal []string) bool)
	// GetFiles returns the physical file paths for a given digest.
	GetFiles(digest string) ([]string, error)
	// Err returns any error encountered during manifest operations.
	Err() error
	// Equals checks if two manifests are equal.
	Equals(manifest Manifest) bool
	// CopyFrom copies entries from another manifest.
	CopyFrom(manifest Manifest) Manifest
	// Check verifies the manifest integrity.
	Check(csFiles map[string][]string, versionDigests []string) error
	// Finalize completes the manifest creation or update.
	Finalize(creation bool) error
	// GetDuplicates returns a list of files that have the same digest.
	GetDuplicates(digest string) []string
	// GetFilesFlat returns an iterator for all physical file paths in the manifest.
	GetFilesFlat() iter.Seq[string]
}
