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

package util

import (
	"errors"
	"io/fs"
	"os"
	"testing"
)

func TestEmptyFS_Open(t *testing.T) {
	fsys := EmptyFS{}

	t.Run("valid path", func(t *testing.T) {
		_, err := fsys.Open("anyfile.txt")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
			if !errors.Is(pathErr.Err, os.ErrNotExist) {
				t.Errorf("expected os.ErrNotExist, got %v", pathErr.Err)
			}
		} else {
			t.Fatalf("expected fs.PathError, got %T", err)
		}
	})

	t.Run("invalid path", func(t *testing.T) {
		_, err := fsys.Open("/absolute/path")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
			if !errors.Is(pathErr.Err, fs.ErrInvalid) {
				t.Errorf("expected fs.ErrInvalid, got %v", pathErr.Err)
			}
		} else {
			t.Fatalf("expected fs.PathError, got %T", err)
		}
	})
}
