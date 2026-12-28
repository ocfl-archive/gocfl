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

package inventory_test

import (
	"strings"
	"testing"
	"time"

	"emperror.dev/errors"
	"github.com/google/uuid"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockObfuscatable is a test helper implementing inventory.Obfuscatable.
type mockObfuscatable struct {
	data       map[string]any
	shouldFail bool
}

func (m *mockObfuscatable) Obfuscate() error {
	if m.shouldFail {
		return errors.New("obfuscation failed")
	}
	m.data = map[string]any{"cleaned": true}
	return nil
}

func TestFilesMetadata_Obfuscate(t *testing.T) {
	t.Run("successful obfuscation with obfuscatable and non-obfuscatable extensions", func(t *testing.T) {
		mockExt := &mockObfuscatable{data: map[string]any{"secret": "123"}}
		fms := inventory.FilesMetadata{
			"file-id-1": &inventory.FileMetadata{
				Checksums: map[checksum.DigestAlgorithm]string{
					checksum.DigestSHA512: "some-checksum",
				},
				InternalName: []string{"v1/content/doc1.pdf", "v2/content/doc1.pdf"},
				VersionName: map[string][]string{
					"v1": {"folder/doc1.pdf"},
					"v2": {"folder/doc1.pdf"},
				},
				Extension: map[string]any{
					"custom-ext": mockExt,
					"unsupported-ext": map[string]string{
						"secret": "leak",
					},
				},
			},
		}

		err := fms.Obfuscate()
		require.NoError(t, err)

		// Checksums should be cleared
		require.Len(t, fms, 1)
		var obfuscatedFM *inventory.FileMetadata
		for k, fm := range fms {
			// Key should be replaced by a UUID
			_, parseErr := uuid.Parse(k)
			assert.NoError(t, parseErr)
			obfuscatedFM = fm
		}
		require.NotNil(t, obfuscatedFM)
		assert.Empty(t, obfuscatedFM.Checksums)

		// Internal paths should have their filename replaced with UUID while keeping v1/content/ prefix
		for _, name := range obfuscatedFM.InternalName {
			parts := strings.Split(name, "/")
			require.Len(t, parts, 3)
			assert.Equal(t, "content", parts[1])
			_, parseErr := uuid.Parse(parts[2])
			assert.NoError(t, parseErr)
		}

		// Version names should be replaced by UUID
		for _, names := range obfuscatedFM.VersionName {
			for _, name := range names {
				_, parseErr := uuid.Parse(name)
				assert.NoError(t, parseErr)
			}
		}

		// Obfuscatable extension should be retained and cleaned
		assert.Contains(t, obfuscatedFM.Extension, "custom-ext")
		assert.Equal(t, map[string]any{"cleaned": true}, mockExt.data)

		// Non-obfuscatable extension should be dropped
		assert.NotContains(t, obfuscatedFM.Extension, "unsupported-ext")
	})

	t.Run("invalid internal filename returns error", func(t *testing.T) {
		fms := inventory.FilesMetadata{
			"file-id-1": &inventory.FileMetadata{
				InternalName: []string{"invalid_path_without_slashes"},
				VersionName:  map[string][]string{},
				Extension:    map[string]any{},
			},
		}
		err := fms.Obfuscate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid version filename")
	})

	t.Run("extension obfuscation failure is propagated", func(t *testing.T) {
		fms := inventory.FilesMetadata{
			"file-id-1": &inventory.FileMetadata{
				InternalName: []string{"v1/content/doc1.pdf"},
				VersionName:  map[string][]string{},
				Extension: map[string]any{
					"failing-ext": &mockObfuscatable{shouldFail: true},
				},
			},
		}
		err := fms.Obfuscate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot obfuscate extension 'failing-ext'")
	})
}

func TestMetadata_Obfuscate(t *testing.T) {
	t.Run("obfuscates object metadata with Obfuscatable extension map", func(t *testing.T) {
		mockObjExt := &mockObfuscatable{data: map[string]any{"secret": "val"}}
		om := &inventory.Metadata{
			ID:              "test-id",
			DigestAlgorithm: checksum.DigestSHA512,
			Extension: map[string]any{
				"obj-ext":         mockObjExt,
				"unsupported-ext": "unsupported",
			},
			Files: inventory.FilesMetadata{
				"f1": &inventory.FileMetadata{
					InternalName: []string{"v1/content/test.txt"},
					VersionName:  map[string][]string{"v1": {"test.txt"}},
					Extension:    map[string]any{},
				},
			},
		}

		err := om.Obfuscate()
		require.NoError(t, err)

		extMap, ok := om.Extension.(map[string]any)
		require.True(t, ok)
		assert.Contains(t, extMap, "obj-ext")
		assert.NotContains(t, extMap, "unsupported-ext")
		assert.Equal(t, map[string]any{"cleaned": true}, mockObjExt.data)
	})

	t.Run("obfuscates object metadata when Extension directly implements Obfuscatable", func(t *testing.T) {
		mockObjExt := &mockObfuscatable{data: map[string]any{"direct": "ext"}}
		om := &inventory.Metadata{
			ID:        "test-id",
			Extension: mockObjExt,
			Files:     inventory.FilesMetadata{},
		}

		err := om.Obfuscate()
		require.NoError(t, err)
		assert.Equal(t, map[string]any{"cleaned": true}, mockObjExt.data)
	})

	t.Run("clears extension when it is neither Obfuscatable nor map[string]any", func(t *testing.T) {
		om := &inventory.Metadata{
			ID:        "test-id",
			Extension: "plain-string-extension",
			Files:     inventory.FilesMetadata{},
		}

		err := om.Obfuscate()
		require.NoError(t, err)
		assert.Nil(t, om.Extension)
	})
}

func TestStorageRootMetadata_Obfuscate(t *testing.T) {
	srm := &inventory.StorageRootMetadata{
		Objects: map[string]*inventory.Metadata{
			"obj1": {
				ID: "obj1",
				Files: inventory.FilesMetadata{
					"f1": {
						InternalName: []string{"v1/content/a.txt"},
						VersionName:  map[string][]string{"v1": {"a.txt"}},
						Extension:    map[string]any{},
					},
				},
			},
			"obj2": {
				ID: "obj2",
				Files: inventory.FilesMetadata{
					"f2": {
						InternalName: []string{"v1/content/b.txt"},
						VersionName:  map[string][]string{"v1": {"b.txt"}},
						Extension:    map[string]any{},
					},
				},
			},
		},
	}

	err := srm.Obfuscate()
	require.NoError(t, err)
}

func TestMetadata_String(t *testing.T) {
	vNum := inventory.NewVersionNumber().WithString("v1")

	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	om := &inventory.Metadata{
		ID:              "urn:test:1",
		DigestAlgorithm: checksum.DigestSHA512,
		Head:            vNum,
		Versions: map[string]*inventory.VersionMetadata{
			"v1": {
				Created: now,
				Message: "Initial version",
				Name:    "Alice",
				Address: "alice@example.com",
			},
		},
		Files: inventory.FilesMetadata{
			"f1": {
				InternalName: []string{"v1/content/file.txt"},
				VersionName: map[string][]string{
					"v1": {"file.txt"},
				},
			},
		},
	}

	str := om.String()
	assert.Contains(t, str, "Object ID: urn:test:1")
	assert.Contains(t, str, "Digest Algorithm: sha512")
	assert.Contains(t, str, "Head: v1")
	assert.Contains(t, str, "Initial version")
	assert.Contains(t, str, "Alice <alice@example.com>")
	assert.Contains(t, str, "Physical: v1/content/file.txt")
	assert.Contains(t, str, "Version v1: file.txt")
}
