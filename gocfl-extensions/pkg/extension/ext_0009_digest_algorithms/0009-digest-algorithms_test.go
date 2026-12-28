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

package ext_0009_digest_algorithms

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"path"
	"testing"

	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension/extensionimpl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_0001_digest_algorithms"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/test"
	"github.com/stretchr/testify/require"
)

func TestNewDigestAlgorithms(t *testing.T) {
	env := test.SetupTestEnv(t)
	digestAlgorithmsConfig := &ext_0001_digest_algorithms.DigestAlgorithmsConfig{
		Config: &extension.Config{ExtensionName: DigestAlgorithmsName},
	}
	data, err := json.Marshal(digestAlgorithmsConfig, jsontext.WithIndent("  "))
	require.NoError(t, err)
	_, err = writefs.WriteFile(env.ConfigFS, path.Join(DigestAlgorithmsName, "config.json"), data)
	require.NoError(t, err)
	extensionFactory, err := extensionimpl.NewFactory[object.ExtensionManager](nil, env.Logger)
	require.NoError(t, err)
	testFixityDigest, err := extensionFactory.LoadExtensionManager(env.ConfigFS)
	require.NoError(t, err)

	digests := testFixityDigest.GetFixityDigests()
	expectedDigests := []string{
		"blake2b-160",
		"blake2b-256",
		"blake2b-384",
		"blake2b-512",
		"md5",
		"sha512",
		"sha256",
		"sha1",
		"size",
	}
	var digestStrings []string
	for _, d := range digests {
		digestStrings = append(digestStrings, string(d))
	}
	for _, expected := range expectedDigests {
		require.Contains(t, digestStrings, expected)
	}
	require.Equal(t, len(expectedDigests), len(digestStrings), "Digests should match the ones in 0009-digest-algorithms.md")
}
