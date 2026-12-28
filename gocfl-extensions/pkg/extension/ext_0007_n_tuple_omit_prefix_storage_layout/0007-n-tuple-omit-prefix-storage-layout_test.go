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

package ext_0007_n_tuple_omit_prefix_storage_layout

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

func TestNTupleOmitPrefixStorageLayout(t *testing.T) {
	env := test.SetupTestEnv(t)

	type testCase struct {
		id   string
		path string
	}

	runTest := func(name string, config *NTupleOmitPrefixStorageLayoutConfig, cases []testCase) {
		t.Run(name, func(t *testing.T) {
			data, _ := json.Marshal(config, jsontext.WithIndent("  "))
			configPath := path.Join(NTupleOmitPrefixStorageLayoutName, "config.json")
			_, err := writefs.WriteFile(env.ConfigFS, configPath, data)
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
		})
	}

	// Example 1: delimiter ":", tupleSize 4, numberOfTuples 2, zeroPadding "left", reverseObjectRoot true
	runTest("Example1", &NTupleOmitPrefixStorageLayoutConfig{
		Config:            &extension.Config{ExtensionName: NTupleOmitPrefixStorageLayoutName},
		Delimiter:         ":",
		TupleSize:         4,
		NumberOfTuples:    2,
		ZeroPadding:       "left",
		ReverseObjectRoot: true,
	}, []testCase{
		{"namespace:12887296", "6927/8821/12887296"},
		{"urn:uuid:6e8bc430-9c3a-11d9-9669-0800200c9a66", "66a9/c002/6e8bc430-9c3a-11d9-9669-0800200c9a66"},
		{"abc123", "321c/ba00/abc123"},
	})

	// Example 2: delimiter "edu/", tupleSize 3, numberOfTuples 3, zeroPadding "right", reverseObjectRoot false
	runTest("Example2", &NTupleOmitPrefixStorageLayoutConfig{
		Config:            &extension.Config{ExtensionName: NTupleOmitPrefixStorageLayoutName},
		Delimiter:         "edu/",
		TupleSize:         3,
		NumberOfTuples:    3,
		ZeroPadding:       "right",
		ReverseObjectRoot: false,
	}, []testCase{
		{"https://institution.edu/3448793", "344/879/300/3448793"},
		{"https://institution.edu/abc/edu/f8.05v", "f8./05v/000/f8.05v"},
	})

	// Additional Test: No delimiter present
	runTest("NoDelimiter", &NTupleOmitPrefixStorageLayoutConfig{
		Config:            &extension.Config{ExtensionName: NTupleOmitPrefixStorageLayoutName},
		Delimiter:         ":",
		TupleSize:         3,
		NumberOfTuples:    3,
		ZeroPadding:       "left",
		ReverseObjectRoot: false,
	}, []testCase{
		{"object-01", "obj/ect/-01/object-01"},
	})
}
