package ext_0001_digest_algorithms

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"path"
	"testing"

	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v3/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v3/pkg/ocfl/extension/extensionimpl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v3/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/test"
	"github.com/stretchr/testify/require"
)

func TestNewDigestAlgorithms(t *testing.T) {
	env := test.SetupTestEnv(t)
	digestAlgorithmsConfig := &DigestAlgorithmsConfig{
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
		"sha256",
		"sha512",
	}
	var digestStrings []string
	for _, d := range digests {
		digestStrings = append(digestStrings, string(d))
	}
	for _, expected := range expectedDigests {
		require.Contains(t, digestStrings, expected)
	}
	require.Equal(t, len(expectedDigests), len(digestStrings), "Digests should match the ones in 0001-digest-algorithms.md")
}
