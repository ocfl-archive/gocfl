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

package ext_NNNN_content_subpath

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"os"
	"path"
	"testing"

	"github.com/je4/utils/v2/pkg/zLogger"
	"github.com/ocfl-archive/filesystem/pkg/vfsrw"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/test"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestContentSubPath(t *testing.T) {
	// Setup custom configuration FS
	cfgVFS := vfsrw.Config{
		"config": &vfsrw.VFS{
			Name: "config",
			Type: "afero",
			Afero: &vfsrw.Afero{
				BaseDir: "mem://",
			},
		},
	}
	var _zlogger zLogger.ZLogger = new(zerolog.New(os.Stderr))
	vfs, err := vfsrw.NewFS(cfgVFS, _zlogger)
	require.NoError(t, err)
	configFS, err := writefs.Sub(vfs, "vfs://config")
	require.NoError(t, err)

	config := &ContentSubPathConfig{
		Config: &extension.Config{
			ExtensionName: ContentSubPathName,
		},
		Paths: map[string]ContentSubPathEntry{
			"content": {
				Path:        "data",
				Description: "Primary content area",
			},
			"metadata": {
				Path:        "meta",
				Description: "Metadata area",
			},
		},
	}

	data, err := json.Marshal(config, jsontext.WithIndent("  "))
	require.NoError(t, err)
	err = writefs.MkDir(configFS, ContentSubPathName)
	require.NoError(t, err)
	configPath := path.Join(ContentSubPathName, "config.json")
	_, err = writefs.WriteFile(configFS, configPath, data)
	require.NoError(t, err)

	env := test.SetupFullTestEnv(t, nil, nil, nil, configFS)

	createTestObjectWithFiles := func(t *testing.T, objID string) object.Object {
		obj, _ := test.CreateTestObject(t, env, objID)

		vw, err := obj.StartUpdate("initial version", "Junie", "junie@jetbrains.com", false)
		require.NoError(t, err)

		// Test file in default 'content' area
		err = vw.AddData([]byte("content data"), "file1.txt", true, "content", false, false)
		require.NoError(t, err)

		// Test file in 'metadata' area
		err = vw.AddData([]byte("metadata data"), "meta1.json", true, "metadata", false, false)
		require.NoError(t, err)

		// Test file in 'full' area (no subpath)
		err = vw.AddData([]byte("root data"), "root.txt", true, "full", false, false)
		require.NoError(t, err)

		err = vw.Close()
		require.NoError(t, err)

		loadedObj, _ := test.ReloadObject(t, env, objID)
		return loadedObj
	}

	t.Run("IntegrationWithObject", func(t *testing.T) {
		objID := "test-object"
		loadedObj := createTestObjectWithFiles(t, objID)
		inv := loadedObj.GetInventory()

		foundContent := false
		foundMetadata := false
		foundFull := false

		err = inv.IterateFiles(inv.GetHead(), func(internal []string, external []string, digest string) error {
			for i, ext := range external {
				switch ext {
				case "file1.txt", "data/file1.txt":
					require.Contains(t, internal[i], "data/file1.txt")
					foundContent = true
				case "meta1.json", "meta/meta1.json":
					require.Contains(t, internal[i], "meta/meta1.json")
					foundMetadata = true
				case "root.txt":
					require.Contains(t, internal[i], "root.txt")
					require.NotContains(t, internal[i], "data/")
					foundFull = true
				}
			}
			return nil
		})
		require.NoError(t, err)
		require.True(t, foundContent, "file1.txt not found")
		require.True(t, foundMetadata, "meta1.json not found")
		require.True(t, foundFull, "root.txt not found")

		// Verify README.md exists and contains the expected content
		foundREADME := false
		err = inv.IterateFiles(inv.GetHead(), func(internal []string, external []string, digest string) error {
			for i, ext := range external {
				if ext == "README.md" {
					foundREADME = true
					// Check if it's in the root (no subpath)
					require.NotContains(t, internal[i], "data/")
					require.NotContains(t, internal[i], "meta/")
				}
			}
			return nil
		})
		require.NoError(t, err)
		require.True(t, foundREADME, "README.md not found in inventory")
	})

	t.Run("GetMetadata", func(t *testing.T) {
		objID := "test-object-metadata"
		loadedObj := createTestObjectWithFiles(t, objID)

		csp := &ContentSubPath{
			ContentSubPathConfig: config,
		}
		meta, err := csp.GetMetadata(nil, loadedObj)
		require.NoError(t, err)
		require.NotNil(t, meta)

		// Base configuration returned under ""
		require.Equal(t, config.Paths, meta[""])

		inv := loadedObj.GetInventory()
		var file1Digest, meta1Digest, rootDigest, readmeDigest string
		err = inv.IterateFiles(inv.GetHead(), func(internal []string, external []string, digest string) error {
			for _, ext := range external {
				switch ext {
				case "file1.txt", "data/file1.txt":
					file1Digest = digest
				case "meta1.json", "meta/meta1.json":
					meta1Digest = digest
				case "root.txt":
					rootDigest = digest
				case "README.md":
					readmeDigest = digest
				}
			}
			return nil
		})
		require.NoError(t, err)
		require.NotEmpty(t, file1Digest)
		require.NotEmpty(t, meta1Digest)
		require.NotEmpty(t, rootDigest)
		require.NotEmpty(t, readmeDigest)

		require.Equal(t, []string{"content"}, meta[file1Digest])
		require.Equal(t, []string{"metadata"}, meta[meta1Digest])
		require.Nil(t, meta[rootDigest])
		require.Nil(t, meta[readmeDigest])
	})

	// Keep existing unit tests logic using the extension manager from env
	extManager := env.ObjectExtensionManager

	t.Run("BuildObjectManifestPath", func(t *testing.T) {
		testCases := []struct {
			name         string
			originalPath string
			area         string
			expected     string
			expectError  bool
		}{
			{"Default area (content)", "file.txt", "", "data/file.txt", false},
			{"Explicit content area", "file.txt", "content", "data/file.txt", false},
			{"Explicit metadata area", "doc.pdf", "metadata", "meta/doc.pdf", false},
			{"Full area (no prefix)", "anything.txt", "full", "anything.txt", false},
			{"Invalid area", "file.txt", "invalid", "", true},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				p, err := extManager.BuildObjectManifestPath(tc.originalPath, tc.area)
				if tc.expectError {
					require.Error(t, err)
				} else {
					require.NoError(t, err)
					require.Equal(t, tc.expected, p)
				}
			})
		}
	})

	t.Run("BuildObjectStatePath", func(t *testing.T) {
		p, err := extManager.BuildObjectStatePath("file.txt", "metadata")
		require.NoError(t, err)
		require.Equal(t, "meta/file.txt", p)
	})

	t.Run("BuildObjectExtractPath", func(t *testing.T) {
		testCases := []struct {
			name         string
			originalPath string
			area         string
			expected     string
			expectError  bool
		}{
			{"Extract from content", "data/file.txt", "content", "file.txt", false},
			{"Extract from metadata", "meta/doc.pdf", "metadata", "doc.pdf", false},
			{"Extract full", "any/path/file.txt", "full", "any/path/file.txt", false},
			{"Wrong area prefix", "data/file.txt", "metadata", "", true},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				p, err := extManager.BuildObjectExtractPath(tc.originalPath, tc.area)
				if tc.expectError {
					require.Error(t, err)
				} else {
					require.NoError(t, err)
					require.Equal(t, tc.expected, p)
				}
			})
		}
	})

	t.Run("GetAreaPath", func(t *testing.T) {
		p, err := extManager.GetAreaPath("content")
		require.NoError(t, err)
		require.Equal(t, "data", p)

		_, err = extManager.GetAreaPath("invalid")
		require.Error(t, err)
	})
}
