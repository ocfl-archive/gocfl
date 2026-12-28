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

package ext_0002_flat_direct_storage_layout

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"path"
	"testing"

	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension/extensionimpl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/test"
	"github.com/stretchr/testify/require"
)

func TestNewStorageLayoutFlatDirect(t *testing.T) {
	env := test.SetupTestEnv(t)
	storageLayoutConfig := &StorageLayoutFlatDirectConfig{
		Config: &extension.Config{ExtensionName: StorageLayoutFlatDirectName},
	}
	data, _ := json.Marshal(storageLayoutConfig, jsontext.WithIndent("  "))
	_, err := writefs.WriteFile(env.ConfigFS, path.Join(StorageLayoutFlatDirectName, "config.json"), data)
	require.NoError(t, err)

	extensionFactory, err := extensionimpl.NewFactory[storageroot.ExtensionManager](nil, env.Logger)
	require.NoError(t, err)

	sl, err := extensionFactory.LoadExtensionManager(env.ConfigFS)
	require.NoError(t, err)

	testCases := []struct {
		id   string
		path string
	}{
		{"object-01", "object-01"},
		{"..hor_rib:lé-$id", "..hor_rib:lé-$id"},
		{"info:fedora/object-01", "info:fedora/object-01"},
		{"abcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghij", "abcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghij"},
	}

	for _, tc := range testCases {
		t.Run(tc.id, func(t *testing.T) {
			p, err := sl.BuildStorageRootPath(nil, tc.id)
			require.NoError(t, err)
			require.Equal(t, tc.path, p)
		})
	}
}
