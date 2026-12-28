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

package inventoryimpl

import (
	"encoding/json/v2"
	"fmt"
	"iter"
	"slices"
	"strings"

	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/util"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/validation"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func NewManifestBase(logger ocfllogger.OCFLLogger) *ManifestBase {
	return &ManifestBase{
		manifest: map[string][]string{},
		logger:   logger,
	}
}

type ManifestBase struct {
	manifest map[string][]string
	err      error
	logger   ocfllogger.OCFLLogger
}

func (manifest *ManifestBase) GetFilesFlat() iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, internal := range manifest.Iterate() {
			for _, file := range internal {
				if !yield(file) {
					return
				}
			}
		}
	}
}

func (manifest *ManifestBase) AddFile(filename string, digest string) (bool, error) {
	if _, ok := manifest.manifest[digest]; !ok {
		manifest.manifest[digest] = []string{}
	}
	if slices.Contains(manifest.manifest[digest], filename) {
		return false, nil
	}
	manifest.manifest[digest] = append(manifest.manifest[digest], filename)
	return true, nil
}

func (manifest *ManifestBase) GetDuplicates(digest string) []string {
	// not necessary but fast...
	if digest == "" {
		return nil
	}
	for cs, files := range manifest.Iterate() {
		if cs == digest {
			return files
		}
	}
	return nil
}

func (manifest *ManifestBase) Finalize(_ bool) error {
	if manifest.manifest == nil {
		manifest.manifest = map[string][]string{}
	}
	return nil
}

func (manifest *ManifestBase) Check(csFiles map[string][]string, versionDigests []string) error {
	if manifest.Err() != nil {
		return errors.Wrap(manifest.Err(), "manifest has errors")
	}
	if csFiles != nil {
		for digest, files := range manifest.Iterate() {
			csFilenames, ok := csFiles[strings.ToLower(digest)]
			if !ok {
				manifest.logger.ValidationError(validation.E092, "digest '%s' for file(s) %v not found in content", digest, files)
				continue
			}
			for _, file := range files {
				if !slices.Contains(csFilenames, file) {
					manifest.logger.ValidationError(validation.E092, "invalid digest for file '%s'", file)
				}
			}
		}
	}
	slices.Sort(versionDigests)
	versionDigests = slices.Compact(versionDigests)
	versionDigestsLower := make([]string, 0, len(versionDigests))
	for _, digest := range versionDigests {
		versionDigestsLower = append(versionDigestsLower, strings.ToLower(digest))
	}
	slices.Sort(versionDigestsLower)
	versionDigestsLower = slices.Compact(versionDigestsLower)

	var digests []string
	var allPaths []string
	var manifests []string
	for digest, paths := range manifest.Iterate() {
		//		digest = strings.ToLower(digest)
		if slices.Contains(digests, digest) {
			manifest.logger.ValidationError(validation.E096, "manifest digest '%s' is duplicate", digest)
		} else {
			digests = util.SliceInsertSorted(digests, digest)
			if _, found := slices.BinarySearch(versionDigestsLower, strings.ToLower(digest)); !found {
				manifest.logger.ValidationError(validation.E107, "digest '%s' does not appear in any version", digest)
			}
		}
		for _, path := range paths {
			allPaths = append(allPaths, path)
			if path[0] == '/' || path[len(path)-1] == '/' {
				manifest.logger.ValidationError(validation.E100, "invalid path '%s' in manifest", path)
			}
			if path == "" {
				manifest.logger.ValidationError(validation.E099, "empty path in manifest")
			}
			path2 := path
			if path[0] == '/' {
				path2 = path[1:]
			}
			elements := strings.Split(path2, "/")
			for _, element := range elements {
				if slices.Contains([]string{"", ".", ".."}, element) {
					manifest.logger.ValidationError(validation.E099, "invalid path '%s' in manifest", path)
				}
			}

		}
		digest = strings.ToLower(digest)
		if _, found := slices.BinarySearch(manifests, digest); found {
			manifest.logger.ValidationError(validation.E096, "digest '%s' is a duplicate", digest)
		} else {
			manifests = util.SliceInsertSorted(manifests, digest)
		}

	}
	util.CheckPrefix(allPaths, "/", func(str1, str2 string) bool {
		manifest.logger.ValidationError(validation.E101, "content path '%s' is prefix or equal to '%s' in manifest", str1, str2)
		return true
	})
	slices.Sort(allPaths)
	for cs, paths := range csFiles {
		if !slices.Contains(versionDigestsLower, strings.ToLower(cs)) {
			continue
		}
		for _, path := range paths {
			if strings.Count(path, "/") == 1 {
				continue
			}
			if _, found := slices.BinarySearch(allPaths, path); !found {
				manifest.logger.ValidationError(validation.E023, "'%s' not found in manifest", path)
			}
		}

	}
	return nil
}

func (manifest *ManifestBase) CopyFrom(manifest2 inventory.Manifest) inventory.Manifest {
	manifest.err = manifest2.Err()

	manifest.manifest = make(map[string][]string)
	for k, vs := range manifest2.Iterate() {
		newVs := make([]string, len(vs))
		copy(newVs, vs)
		manifest.manifest[k] = newVs
	}
	return manifest
}

func (manifest *ManifestBase) Err() error {
	if manifest == nil {
		return nil
	}
	return manifest.err
}

func (manifest *ManifestBase) Equals(manifest2 inventory.Manifest) bool {
	if manifest == nil || manifest2 == nil {
		return false
	}
	manifest2B, ok := manifest2.(*ManifestBase)
	if !ok {
		return false
	}
	if (manifest.Err() == nil && manifest2.Err() != nil) || (manifest.Err() != nil && manifest2.Err() == nil) {
		return false
	}
	if (manifest.Err() != nil && manifest2.Err() != nil) && manifest.Err().Error() != manifest2.Err().Error() {
		return false
	}
	if len(manifest.manifest) != len(manifest2B.manifest) {
		return false
	}
	for k, v := range manifest.manifest {
		v2, ok := manifest2B.manifest[k]
		if !ok {
			return false
		}
		if slices.Compare(v, v2) != 0 {
			return false
		}
	}
	return true
}

func (manifest *ManifestBase) String() string {
	var num int64
	var unique int64
	for _, v := range manifest.manifest {
		unique++
		num += int64(len(v))
	}
	return fmt.Sprintf("%d files (%d unique)", num, unique)
}

func (manifest *ManifestBase) Iterate() func(yield func(digest string, internal []string) bool) {
	return func(yield func(digest string, external []string) bool) {
		for digest, files := range manifest.manifest {
			if !yield(digest, files) {
				return
			}
		}
	}
}

func (manifest *ManifestBase) GetFiles(digest string) ([]string, error) {
	files, ok := manifest.manifest[digest]
	if !ok {
		return nil, errors.Wrapf(inventory.DigestNotFound, "digest %s", digest)
	}
	return files, nil
}

func (manifest *ManifestBase) UnmarshalJSON(data []byte) error {
	manifest.manifest = map[string][]string{}
	if err := json.Unmarshal(data, &manifest.manifest); err != nil {
		manifest.err = errors.Wrapf(err, "cannot unmarshal state %s", string(data))
		return nil
	}
	return nil
}

func (manifest *ManifestBase) MarshalJSON() ([]byte, error) {
	return json.Marshal(manifest.manifest)
}

var _ inventory.Manifest = (*ManifestBase)(nil)
