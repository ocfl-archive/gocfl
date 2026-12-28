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

package ext_NNNN_uri_direct_storage_layout

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"path"
	"strings"
	"testing"

	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension/extensionimpl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/test"
	"github.com/stretchr/testify/require"
)

func TestStorageLayoutURIDirect_Example1(t *testing.T) {
	env := test.SetupTestEnv(t)

	type testCase struct {
		id   string
		path string
	}

	cases := []testCase{
		{"arcp://name,corpus-a", "arcp_name_corpus-a/__object__"},
		{"arcp://name,corpus-a/item-1", "arcp_name_corpus-a/item-1/__object__"},
		{"arcp://name,doi10.25910%2Fjkwy-wk76/InteractiveDiscourse/6375", "arcp_name_doi10.25910%2Fjkwy-wk76/InteractiveDiscourse/6375/__object__"},
		{"arcp://name,smith,jones/letters", "arcp_name_smith,jones/letters/__object__"},
		{"arcp://name,corpus;v2/item", "arcp_name_corpus;v2/item/__object__"},
		{"arcp://ni,sha-256;f4OxZX_x_FO5LcGBSKHWXfwtSx-j1ncoSt3SABJtkGk/", "arcp_ni_sha-256/f4OxZX_x_FO5LcGBSKHWXfwtSx-j1ncoSt3SABJtkGk/__object__"},
		{"ARCP://name,AuTS/Item", "arcp_name_AuTS/Item/__object__"},
		{"HTTPS://Example.COM/a/B.c", "https_example.com/a/B.c/__object__"},
		{"https://doi.org/10.3897/rio.8.e93937", "https_doi.org/10.3897/rio.8.e93937/__object__"},
		{"https://bücher.example/a", "https_bücher.example/a/__object__"},
		{"file:///data/a/b", "file/data/a/b/__object__"},
		{"file://temp/a/b", "file_temp/a/b/__object__"},
		{"urn:isbn:9780141036144", "urn/isbn:9780141036144/__object__"},
	}

	config := &StorageLayoutURIDirectConfig{
		Config: &extension.Config{ExtensionName: StorageLayoutURIDirectName},
		Suffix: DefaultSuffix,
	}

	data, err := json.Marshal(config, jsontext.WithIndent("  "))
	require.NoError(t, err)
	configPath := path.Join(StorageLayoutURIDirectName, "config.json")
	_, err = writefs.WriteFile(env.ConfigFS, configPath, data)
	require.NoError(t, err)

	extensionFactory, err := extensionimpl.NewFactory[storageroot.ExtensionManager](nil, env.Logger)
	require.NoError(t, err)

	sl, err := extensionFactory.LoadExtensionManager(env.ConfigFS)
	require.NoError(t, err)

	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			p, err := sl.BuildStorageRootPath(nil, tc.id)
			require.NoError(t, err)
			require.Equal(t, tc.path, p)
		})
	}
}

func TestStorageLayoutURIDirect_Example2(t *testing.T) {
	ext, err := NewStorageLayoutURIDirect()
	require.NoError(t, err)

	sl, ok := ext.(*StorageLayoutURIDirect)
	require.True(t, ok)

	err = sl.SetParams(map[string]string{"suffix": ".object"})
	require.NoError(t, err)

	p, err := sl.BuildStorageRootPath(nil, "https://example.org/a")
	require.NoError(t, err)
	require.Equal(t, "https_example.org/a.object", p)

	p, err = sl.BuildStorageRootPath(nil, "https://example.org/a/b")
	require.NoError(t, err)
	require.Equal(t, "https_example.org/a/b.object", p)

	p, err = sl.BuildStorageRootPath(nil, "https://example.org/a/b/c")
	require.NoError(t, err)
	require.Equal(t, "https_example.org/a/b/c.object", p)

	_, err = sl.BuildStorageRootPath(nil, "https://example.org/a/b.object/c")
	require.Error(t, err)
}

func TestStorageLayoutURIDirect_Example3_Errors(t *testing.T) {
	ext, err := NewStorageLayoutURIDirect()
	require.NoError(t, err)

	sl, ok := ext.(*StorageLayoutURIDirect)
	require.True(t, ok)

	errorCases := []struct {
		name string
		id   string
	}{
		{"Not a URI: no scheme", "a/b/c"},
		{"Disallowed char backslash", `C:\data\x`},
		{"Lone surrogate / invalid Unicode", "https://example.org/a\xed\xa0\x80"},
		{"Percent not followed by two hex digits", "https://example.org/a%2"},
		{"Percent escape with lower-case hex", "https://example.org/a%2fb"},
		{"Percent escape encoding unreserved char A (%41)", "https://example.org/a%41"},
		{"Percent escape encoding unreserved char dot (%2E)", "https://example.org/a%2E"},
		{"Has query", "https://example.org/a?v=1"},
		{"Has fragment", "https://example.org/a#frag"},
		{"Authority has port", "https://example.org:8080/a"},
		{"Authority has userinfo", "https://user@example.org/a"},
		{"Authority has IP-literal", "https://[::1]/a"},
		{"Empty path segment middle", "https://example.org/a//b"},
		{"Empty path segment start", "https://example.org//a"},
		{"Segment is ..", "https://example.org/a/../b"},
		{"Segment is .", "https://example.org/a/./b"},
		{"Arcp ni segment is ..", "arcp://ni,sha-256;.."},
		{"Empty arcp name value", "arcp://name,/a"},
		{"Empty arcp uuid value", "arcp://uuid,/a"},
		{"Arcp ni missing hash", "arcp://ni,sha-256;"},
		{"Arcp ni missing algo", "arcp://ni,;abc"},
		{"No host and no path", "urn:"},
		{"Empty host and empty path arcp", "arcp://"},
		{"Empty host and empty path file", "file:///"},
		{"Starts with ocfl_", "ocfl://layout.json"},
		{"First segment extensions", "extensions:something"},
		{"Not in NFC", "https://example.org/cafe\u0301"}, // e + combining acute accent (NFD)
		{"Segment exceeds 255 bytes", "arcp://name," + strings.Repeat("a", 251)},
		{"Directory above object root ends with suffix", "https://example.org/a/__object__/b"},
		{"Directory above object root ends with suffix case-insensitive", "https://example.org/a/__OBJECT__"},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := sl.BuildStorageRootPath(nil, tc.id)
			require.Error(t, err, "expected error for id: %s", tc.id)
		})
	}
}

func TestStorageLayoutURIDirect_SuffixValidation(t *testing.T) {
	validSuffixes := []string{
		"/__object__",
		".object",
		"object",
		"/object",
		"/a-b_c.d",
		"a-b_c.d",
	}

	for _, s := range validSuffixes {
		t.Run("valid_"+s, func(t *testing.T) {
			require.NoError(t, validateSuffix(s))
		})
	}

	invalidSuffixes := []string{
		"",
		"/",
		"/.object",
		"object.",
		"/object.",
		"/foo/bar",
		"/foo@bar",
		".",
		"/.",
	}

	for _, s := range invalidSuffixes {
		t.Run("invalid_"+s, func(t *testing.T) {
			require.Error(t, validateSuffix(s))
		})
	}
}

func TestStorageLayoutURIDirect_ConfigAndMethods(t *testing.T) {
	ext, err := NewStorageLayoutURIDirect()
	require.NoError(t, err)

	require.Equal(t, StorageLayoutURIDirectName, ext.GetName())
	require.False(t, ext.IsRegistered())
	require.NoError(t, ext.Terminate())
	require.NotNil(t, ext.GetConfig())

	// Test Load
	jsonData := []byte(`{"extensionName": "NNNN-uri-direct-storage-layout", "suffix": "/custom"}`)
	err = ext.Load(jsonData, nil)
	require.NoError(t, err)

	sl := ext.(*StorageLayoutURIDirect)
	require.Equal(t, "/custom", sl.Suffix)

	// Test SetParams with ext-...
	err = ext.SetParams(map[string]string{"ext-NNNN-uri-direct-storage-layout-suffix": "/other"})
	require.NoError(t, err)
	require.Equal(t, "/other", sl.Suffix)

	// Test invalid suffix load
	badData := []byte(`{"extensionName": "NNNN-uri-direct-storage-layout", "suffix": "invalid."}`)
	err = ext.Load(badData, nil)
	require.Error(t, err)
}
