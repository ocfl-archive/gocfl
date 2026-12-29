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

package cmd

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-cli/v4/config"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	ironmaiden "github.com/ocfl-archive/indexer/v3/pkg/indexer"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
	"go.ub.unibas.ch/config/pkg/types"
)

func TestPromptConfigFolder(t *testing.T) {
	homeDir, err := os.UserHomeDir()
	require.NoError(t, err)
	cwd, err := os.Getwd()
	require.NoError(t, err)

	origDefaultPath := config.DefaultPath
	config.DefaultPath = []string{"~/.gocfl/gocfl.toml", "/etc/gocfl.toml", "/opt/gocfl/gocfl.toml"}
	t.Cleanup(func() { config.DefaultPath = origDefaultPath })

	expectedHome := filepath.ToSlash(filepath.Join(homeDir, ".gocfl"))

	t.Run("select first default config folder resolves tilde", func(t *testing.T) {
		var out bytes.Buffer
		folder, err := promptConfigFolder(strings.NewReader("1\n"), &out)
		require.NoError(t, err)
		require.Equal(t, expectedHome, folder)
		require.NotContains(t, out.String(), "~")
		require.Contains(t, out.String(), "Default config folder: "+expectedHome)
		require.Contains(t, out.String(), "Default config folder: /etc")
		require.Contains(t, out.String(), "Default config folder: /opt/gocfl")
		require.Contains(t, out.String(), "Current folder:")
	})

	t.Run("select second default config folder", func(t *testing.T) {
		var out bytes.Buffer
		folder, err := promptConfigFolder(strings.NewReader("2\n"), &out)
		require.NoError(t, err)
		require.Equal(t, "/etc", folder)
	})

	t.Run("select third default config folder", func(t *testing.T) {
		var out bytes.Buffer
		folder, err := promptConfigFolder(strings.NewReader("3\n"), &out)
		require.NoError(t, err)
		require.Equal(t, "/opt/gocfl", folder)
	})

	t.Run("select current folder", func(t *testing.T) {
		var out bytes.Buffer
		folder, err := promptConfigFolder(strings.NewReader("4\n"), &out)
		require.NoError(t, err)
		require.Equal(t, filepath.ToSlash(cwd), folder)
	})

	t.Run("select custom path", func(t *testing.T) {
		var out bytes.Buffer
		custom := filepath.ToSlash(filepath.Join(t.TempDir(), "custom"))
		folder, err := promptConfigFolder(strings.NewReader("5\n"+custom+"\n"), &out)
		require.NoError(t, err)
		require.Equal(t, custom, folder)
		require.Contains(t, out.String(), "Enter config folder path:")
	})

	t.Run("enter direct path", func(t *testing.T) {
		var out bytes.Buffer
		custom := filepath.ToSlash(filepath.Join(t.TempDir(), "direct"))
		folder, err := promptConfigFolder(strings.NewReader(custom+"\n"), &out)
		require.NoError(t, err)
		require.Equal(t, custom, folder)
	})

	t.Run("cancel option", func(t *testing.T) {
		var out bytes.Buffer
		_, err := promptConfigFolder(strings.NewReader("6\n"), &out)
		require.Error(t, err)
		require.Contains(t, err.Error(), "aborted")
	})

	t.Run("empty input returns error", func(t *testing.T) {
		var out bytes.Buffer
		_, err := promptConfigFolder(strings.NewReader(""), &out)
		require.Error(t, err)
		require.Contains(t, err.Error(), "gocfl initconfig <path>")
	})

	t.Run("custom path empty returns error", func(t *testing.T) {
		var out bytes.Buffer
		_, err := promptConfigFolder(strings.NewReader("5\n\n"), &out)
		require.Error(t, err)
	})
}

func TestInitConfigCommand(t *testing.T) {
	t.Run("positional folder argument", func(t *testing.T) {
		tempDir := t.TempDir()
		var out bytes.Buffer

		ResetForTest()
		root := GetRootCmd()
		root.SetOut(&out)
		root.SetIn(strings.NewReader(""))
		root.SetArgs([]string{
			"initconfig",
			tempDir,
			"--extensions=false",
			"--scripts=false",
		})
		require.NoError(t, root.Execute())
		require.FileExists(t, filepath.Join(tempDir, "gocfl.toml"))
		require.Empty(t, out.String(), "should not prompt when positional argument is provided")
	})

	t.Run("no path and no input fails without writing to cwd", func(t *testing.T) {
		cwdDir := t.TempDir()
		origDir, err := os.Getwd()
		require.NoError(t, err)
		require.NoError(t, os.Chdir(cwdDir))
		t.Cleanup(func() {
			_ = os.Chdir(origDir)
		})

		var out bytes.Buffer
		ResetForTest()
		root := GetRootCmd()
		root.SetOut(&out)
		root.SetIn(strings.NewReader(""))
		root.SetArgs([]string{
			"initconfig",
			"--extensions=false",
			"--scripts=false",
		})
		err = root.Execute()
		require.Error(t, err)
		require.NoFileExists(t, filepath.Join(cwdDir, "gocfl.toml"))
	})

	t.Run("interactive prompt custom path creates config", func(t *testing.T) {
		targetDir := t.TempDir()
		var out bytes.Buffer

		ResetForTest()
		root := GetRootCmd()
		root.SetOut(&out)
		root.SetIn(strings.NewReader("3\n" + targetDir + "\n"))
		root.SetArgs([]string{
			"initconfig",
			"--extensions=false",
			"--scripts=false",
		})
		require.NoError(t, root.Execute())
		require.FileExists(t, filepath.Join(targetDir, "gocfl.toml"))
		require.Contains(t, out.String(), "No config folder specified.")
	})
}

func TestRunExtensionsAutoconfigOrder(t *testing.T) {
	t.Run("unreachable tika is disabled before InitIndexer", func(t *testing.T) {
		origConf := conf
		t.Cleanup(func() { conf = origConf })

		conf = &config.GOCFLConfig{
			Autoconfig: true,
			Indexer: &ironmaiden.Config{
				Enabled: true,
				Tika: ironmaiden.ConfigTika{
					Enabled:     true,
					AddressMeta: "http://127.0.0.1:59999/unreachable",
				},
			},
		}

		var buf bytes.Buffer
		zl := zerolog.New(&buf)
		ol := ocfl.NewOCFLLogger(context.Background(), &zl, nil, version.Default, nil)
		target := types.MiniConfig{}

		require.NoError(t, runExtensionsAutoconfig(target, ol))
		require.False(t, conf.Indexer.Tika.Enabled)
		require.Equal(t, false, target["indexer.tika.enabled"])
		require.NotContains(t, buf.String(), "indexer action tika added")
	})

	t.Run("reachable tika is added by InitIndexer", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"width":"10","height":"10"}`))
		}))
		defer srv.Close()

		origConf := conf
		t.Cleanup(func() { conf = origConf })

		conf = &config.GOCFLConfig{
			Autoconfig: true,
			Indexer: &ironmaiden.Config{
				Enabled: true,
				Tika: ironmaiden.ConfigTika{
					Enabled:     true,
					AddressMeta: srv.URL,
				},
			},
		}

		var buf bytes.Buffer
		zl := zerolog.New(&buf)
		ol := ocfl.NewOCFLLogger(context.Background(), &zl, nil, version.Default, nil)
		target := types.MiniConfig{}

		require.NoError(t, runExtensionsAutoconfig(target, ol))
		require.True(t, conf.Indexer.Tika.Enabled)
		require.Equal(t, true, target["indexer.tika.enabled"])
		require.Contains(t, buf.String(), "indexer action tika added")
	})

	t.Run("disabled indexer skips autoconfig even when autoconfig is true", func(t *testing.T) {
		origConf := conf
		t.Cleanup(func() { conf = origConf })

		conf = &config.GOCFLConfig{
			Autoconfig: true,
			Indexer: &ironmaiden.Config{
				Enabled: false,
				Tika: ironmaiden.ConfigTika{
					Enabled:     true,
					AddressMeta: "http://127.0.0.1:59999/unreachable",
				},
			},
		}

		var buf bytes.Buffer
		zl := zerolog.New(&buf)
		ol := ocfl.NewOCFLLogger(context.Background(), &zl, nil, version.Default, nil)
		target := types.MiniConfig{}

		require.NoError(t, runExtensionsAutoconfig(target, ol))
		require.True(t, conf.Indexer.Tika.Enabled)
		require.NotContains(t, target, "indexer.tika.enabled")
		require.NotContains(t, buf.String(), "indexer action tika added")
	})
}
