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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPromptConfigFolder(t *testing.T) {
	homeDir, err := os.UserHomeDir()
	require.NoError(t, err)
	cwd, err := os.Getwd()
	require.NoError(t, err)

	t.Run("select home folder", func(t *testing.T) {
		var out bytes.Buffer
		folder, err := promptConfigFolder(strings.NewReader("1\n"), &out)
		require.NoError(t, err)
		require.Equal(t, filepath.ToSlash(filepath.Join(homeDir, "gocfl")), folder)
		require.Contains(t, out.String(), "Home folder:")
		require.Contains(t, out.String(), "Current folder:")
	})

	t.Run("select current folder", func(t *testing.T) {
		var out bytes.Buffer
		folder, err := promptConfigFolder(strings.NewReader("2\n"), &out)
		require.NoError(t, err)
		require.Equal(t, filepath.ToSlash(cwd), folder)
	})

	t.Run("select custom path", func(t *testing.T) {
		var out bytes.Buffer
		custom := filepath.ToSlash(filepath.Join(t.TempDir(), "custom"))
		folder, err := promptConfigFolder(strings.NewReader("3\n"+custom+"\n"), &out)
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
		_, err := promptConfigFolder(strings.NewReader("4\n"), &out)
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
		_, err := promptConfigFolder(strings.NewReader("3\n\n"), &out)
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
