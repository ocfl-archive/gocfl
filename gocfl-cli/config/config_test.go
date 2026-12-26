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
