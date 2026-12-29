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

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadGOCFLConfig_Default(t *testing.T) {
	// Loading with empty filename should return default embedded config when no default file exists on disk
	conf, err := LoadGOCFLConfig("")
	require.NoError(t, err)
	require.NotNil(t, conf)
	require.Equal(t, "content", conf.DefaultArea)
}

func TestLoadGOCFLConfig_Override(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "custom.toml")
	err := os.WriteFile(configFile, []byte(`defaultarea = "custom-area"`), 0644)
	require.NoError(t, err)

	conf, err := LoadGOCFLConfig(configFile)
	require.NoError(t, err)
	require.NotNil(t, conf)
	require.Equal(t, "custom-area", conf.DefaultArea)
}

func TestLoadGOCFLConfig_NonExistent(t *testing.T) {
	conf, err := LoadGOCFLConfig("non_existent_config_file_12345.toml")
	require.Error(t, err)
	require.Nil(t, conf)
}

func TestListProfiles(t *testing.T) {
	profiles, err := ListProfiles()
	require.NoError(t, err)
	require.Contains(t, profiles, "default")
	require.Contains(t, profiles, "minimal")
	require.Contains(t, profiles, "full")
}

func withEmptyDefaultPaths(t *testing.T) {
	t.Helper()
	orig := DefaultPath
	DefaultPath = nil
	t.Cleanup(func() { DefaultPath = orig })
}

func TestLoadGOCFLConfigWithProfile_Minimal(t *testing.T) {
	withEmptyDefaultPaths(t)
	conf, err := LoadGOCFLConfigWithProfile("", "minimal")
	require.NoError(t, err)
	require.NotNil(t, conf)
	require.Equal(t, []string{
		"initial",
		"0009-digest-algorithms",
		"NNNN-gocfl-extension-manager",
	}, conf.DefaultExtensions.Object)
	require.False(t, conf.Indexer.Enabled)
	require.False(t, conf.Autoconfig)
	require.False(t, conf.Thumbnail.Enabled)
	// Values not specified in the profile keep base.toml settings.
	require.Equal(t, "content", conf.DefaultArea)
}

func TestLoadGOCFLConfigWithProfile_Full(t *testing.T) {
	withEmptyDefaultPaths(t)
	conf, err := LoadGOCFLConfigWithProfile("", "full")
	require.NoError(t, err)
	require.NotNil(t, conf)
	require.Equal(t, []string{
		"initial",
		"0009-digest-algorithms",
		"0011-direct-clean-path-layout",
		"NNNN-gocfl-extension-manager",
		"NNNN-content-subpath",
		"NNNN-filesystem",
		"NNNN-indexer",
		"NNNN-thumbnail",
	}, conf.DefaultExtensions.Object)
	require.True(t, conf.Indexer.Enabled)
	require.True(t, conf.Autoconfig)
	require.True(t, conf.Thumbnail.Enabled)
}

func TestLoadGOCFLConfigWithProfile_ConfigFileOverridesProfile(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "override.toml")
	err := os.WriteFile(configFile, []byte(`
[Thumbnail]
Enabled = true
`), 0644)
	require.NoError(t, err)

	conf, err := LoadGOCFLConfigWithProfile(configFile, "minimal")
	require.Error(t, err)
	require.Nil(t, conf)
	require.Contains(t, err.Error(), "minimal")
	require.Contains(t, err.Error(), filepath.ToSlash(configFile))
	require.Contains(t, err.Error(), "thumbnail.enabled")
}

func TestLoadGOCFLConfigWithProfile_NonOverlappingConfigFile(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "custom.toml")
	err := os.WriteFile(configFile, []byte(`defaultarea = "custom-area"`), 0644)
	require.NoError(t, err)

	conf, err := LoadGOCFLConfigWithProfile(configFile, "minimal")
	require.NoError(t, err)
	require.NotNil(t, conf)
	require.Equal(t, "custom-area", conf.DefaultArea)
	require.False(t, conf.Indexer.Enabled)
	require.False(t, conf.Thumbnail.Enabled)
	require.Equal(t, []string{
		"initial",
		"0009-digest-algorithms",
		"NNNN-gocfl-extension-manager",
	}, conf.DefaultExtensions.Object)
}

func TestLoadGOCFLConfigWithProfile_DefaultPathOverridesProfile(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "gocfl.toml")
	err := os.WriteFile(configFile, []byte(`
[defaultextensions]
object = ["initial"]
`), 0644)
	require.NoError(t, err)

	orig := DefaultPath
	DefaultPath = []string{configFile}
	t.Cleanup(func() { DefaultPath = orig })

	conf, err := LoadGOCFLConfigWithProfile("", "minimal")
	require.Error(t, err)
	require.Nil(t, conf)
	require.Contains(t, err.Error(), "minimal")
	require.Contains(t, err.Error(), filepath.ToSlash(configFile))
	require.Contains(t, err.Error(), "defaultextensions.object")
}

func TestLoadGOCFLConfigWithProfile_Unknown(t *testing.T) {
	conf, err := LoadGOCFLConfigWithProfile("", "does-not-exist")
	require.Error(t, err)
	require.Nil(t, conf)
	require.Contains(t, err.Error(), "unknown profile 'does-not-exist'")
	require.Contains(t, err.Error(), "minimal")
}

func TestLoadGOCFLConfigWithProfile_InvalidName(t *testing.T) {
	conf, err := LoadGOCFLConfigWithProfile("", "../default")
	require.Error(t, err)
	require.Nil(t, conf)
	require.Contains(t, err.Error(), "invalid profile name")
}

func TestDefaultConfigFolders(t *testing.T) {
	homeDir, err := os.UserHomeDir()
	require.NoError(t, err)

	orig := DefaultPath
	DefaultPath = []string{
		"~/.gocfl/gocfl.toml",
		"~/.gocfl/other.toml",
		"/etc/gocfl.toml",
		"/opt/gocfl/gocfl.toml",
	}
	t.Cleanup(func() { DefaultPath = orig })

	folders := DefaultConfigFolders()
	require.Equal(t, []string{
		filepath.ToSlash(filepath.Join(homeDir, ".gocfl")),
		"/etc",
		"/opt/gocfl",
	}, folders)
}
