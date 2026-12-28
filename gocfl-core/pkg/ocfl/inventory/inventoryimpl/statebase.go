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
	"slices"
	"strings"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/util"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/validation"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func NewStateBase(logger ocfllogger.OCFLLogger) inventory.State {
	return &stateBase{
		State:           map[string][]string{},
		err:             nil,
		digestAlgorithm: "",
		logger:          logger,
	}
}

type stateBase struct {
	State           map[string][]string
	err             error
	digestAlgorithm checksum.DigestAlgorithm
	logger          ocfllogger.OCFLLogger
}

func (s *stateBase) WithDigestAlgorithm(dgst checksum.DigestAlgorithm) inventory.State {
	s.digestAlgorithm = dgst
	return s
}

func (s *stateBase) DeleteFile(stateFilename string) (bool, error) {
	// todo: optimize (reverse cache?)
	var newState = map[string][]string{}
	modified := false
	for cs, paths := range s.Iterate() {
		var newPaths = make([]string, 0, len(paths))
		for _, path := range paths {
			if path == stateFilename {
				modified = true
				continue
			}
			newPaths = append(newPaths, path)
		}
		if len(newPaths) > 0 {
			newState[cs] = newPaths
		}
	}
	if modified {
		s.State = newState
	}
	return modified, nil
}

func (s *stateBase) AddFile(stateFilename string, digest string) (bool, error) {
	digest = strings.ToLower(digest)
	if s.State[digest] == nil {
		s.State[digest] = []string{}
	}
	if slices.Contains(s.State[digest], stateFilename) {
		return false, nil
	}
	if _, err := s.DeleteFile(stateFilename); err != nil {
		return false, errors.Wrapf(err, "failed to delete file %s", stateFilename)
	}

	s.State[digest] = append(s.State[digest], stateFilename)
	return true, nil
}

func (s *stateBase) EchoDelete(existing []string, pathPrefix string) (bool, error) {
	var modified bool
	slices.Sort(existing)
	for _, paths := range s.State {
		for _, path := range paths {
			if !strings.HasPrefix(path, pathPrefix) {
				continue
			}
			if _, found := slices.BinarySearch(existing, path); !found {
				m, err := s.DeleteFile(path)
				if err != nil {
					return false, errors.Wrapf(err, "failed to delete file %s", path)
				}
				modified = modified || m
			}
		}
	}
	return modified, nil
}

func (s *stateBase) CopyFile(stateFilename, digest string) (bool, error) {
	if _, ok := s.State[digest]; !ok {
		return false, errors.Errorf("digest %s not found", digest)
	}
	return s.AddFile(stateFilename, digest)
}

func (s *stateBase) RenameFile(oldStateFilename, newStateFilename string) (bool, error) {
	if oldStateFilename == newStateFilename {
		return false, nil
	}
	// find digest of old file
	var oldDigest string
	for d, ps := range s.State {
		if slices.Contains(ps, oldStateFilename) {
			oldDigest = d
			break
		}
	}
	if oldDigest == "" {
		return false, nil
	}

	// remove old file
	if _, err := s.DeleteFile(oldStateFilename); err != nil {
		return false, errors.Wrapf(err, "failed to delete old file %s", oldStateFilename)
	}

	// add new file with old digest
	return s.AddFile(newStateFilename, oldDigest)
}

func (s *stateBase) FileChecksum(path string) string {
	for d, ps := range s.Iterate() {
		if slices.Contains(ps, path) {
			return d
		}
	}
	return ""
}

func (s *stateBase) Check(version *inventory.VersionNumber, manifestDigests []string, _ []string) error {
	var logPaths []string
	if s.Err() != nil {
		s.logger.ValidationError(validation.E050, "invalid state format in version '%s': %v", version, s.Err().Error())
	}
	for digest, paths := range s.Iterate() {
		// OCFL requires state digest keys to match manifest digest keys exactly (including letter case).
		if _, found := slices.BinarySearch(manifestDigests, digest); !found {
			s.logger.ValidationError(validation.E050, "digest not in manifest of versions '%s' - '%s'", version, digest)
		}
		for _, path := range paths {
			if path == "" {
				s.logger.ValidationError(validation.E051, "empty path in state for version '%s'", version)
				continue
			}
			logPaths = append(logPaths, path)
			if path[0] == '/' || path[len(path)-1] == '/' {
				s.logger.ValidationError(validation.E053, "invalid path '%s' in state for version '%s'", path, version)
			}
			path2 := path
			if path[0] == '/' {
				path2 = path[1:]
			}
			elements := strings.Split(path2, "/")
			for _, element := range elements {
				if slices.Contains([]string{"", ".", ".."}, element) {
					s.logger.ValidationError(validation.E052, "invalid path '%s' in state for version '%s'", path, version)
				}
			}
		}
	}
	// check logical paths for prefixes
	util.CheckPrefix(logPaths, "/", func(str1, str2 string) bool {
		s.logger.ValidationError(validation.E095, "logical path '%s' is prefix of '%s'", str1, str2)
		return true
	})
	return nil
}

func (s *stateBase) CopyFrom(state inventory.State) error {
	state2, ok := state.(*stateBase)
	if !ok {
		return errors.WithStack(inventory.StateTypeDifferent)
	}
	s.err = state2.Err()

	s.State = make(map[string][]string)
	for k, vs := range state2.Iterate() {
		newVs := make([]string, len(vs))
		copy(newVs, vs)
		s.State[k] = newVs
	}
	return nil
}

func (s *stateBase) Err() error {
	if s == nil {
		return nil
	}
	return s.err
}

func (s *stateBase) Equals(state inventory.State) bool {
	if s == nil || state == nil {
		return false
	}
	stateB, ok := state.(*stateBase)
	if !ok {
		return false
	}
	if !errors.Is(stateB.Err(), s.Err()) {
		return false
	}
	if len(s.State) != len(stateB.State) {
		return false
	}
	for k, v := range s.State {
		v2, ok := stateB.State[k]
		if !ok {
			return false
		}
		if slices.Compare(v, v2) != 0 {
			return false
		}
	}
	return true
}

func (s *stateBase) String() string {
	var num int64
	var unique int64
	for _, v := range s.State {
		unique++
		num += int64(len(v))
	}
	return fmt.Sprintf("%d files (%d unique)", num, unique)
}

func (s *stateBase) Iterate() func(yield func(digest string, external []string) bool) {
	return func(yield func(digest string, external []string) bool) {
		for digest, files := range s.State {
			if !yield(digest, files) {
				return
			}
		}
	}
}

func (s *stateBase) GetFiles(digest string) ([]string, error) {
	files, ok := s.State[digest]
	if !ok {
		return nil, errors.Wrapf(inventory.DigestNotFound, "digest %s", digest)
	}
	return files, nil
}

func (s *stateBase) UnmarshalJSON(data []byte) error {
	s.State = map[string][]string{}
	if err := json.Unmarshal(data, &s.State); err != nil {
		s.err = errors.Wrapf(err, "cannot unmarshal state %s", string(data))
		return nil
	}
	return nil
}

func (s *stateBase) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.State)
}

var _ inventory.State = (*stateBase)(nil)
