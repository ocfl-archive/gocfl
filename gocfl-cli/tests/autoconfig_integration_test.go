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

package tests

import (
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-cli/v4/gocfl/cmd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupAutoconfigTestSourceDir prepares a temporary source directory containing various file types
// (text files, structured JSON data, and a valid PNG image) to verify thumbnail and indexer autoconfiguration.
func setupAutoconfigTestSourceDir(t *testing.T, baseDir string, folderName string) string {
	t.Helper()
	srcDir := filepath.Join(baseDir, folderName)
	require.NoError(t, os.MkdirAll(filepath.Join(srcDir, "subfolder"), 0755))

	// Create text document
	require.NoError(t, os.WriteFile(
		filepath.Join(srcDir, "document.txt"),
		[]byte("Integration test for gocfl autoconfig functionality.\nThis file tests text indexing and metadata extraction."),
		0644,
	))

	// Create structured JSON document
	sampleJSON := map[string]any{
		"title":       "Autoconfig Integration Test",
		"description": "Tests automatic configuration for OCFL extensions such as thumbnail and indexer",
		"version":     "1.0.0",
		"tags":        []string{"ocfl", "autoconfig", "integration", "test"},
	}
	jsonData, err := json.MarshalIndent(sampleJSON, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(srcDir, "metadata.json"), jsonData, 0644))

	// Create nested CSV file
	require.NoError(t, os.WriteFile(
		filepath.Join(srcDir, "subfolder", "data.csv"),
		[]byte("id,name,category,value\n1,Alpha,test,10.5\n2,Beta,test,20.0\n3,Gamma,test,35.2\n"),
		0644,
	))

	// Create valid PNG image for thumbnail and image-indexer autoconfig testing
	img := image.NewRGBA(image.Rect(0, 0, 320, 240))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{R: 50, G: 120, B: 200, A: 255}}, image.Point{}, draw.Src)
	imgFile, err := os.Create(filepath.Join(srcDir, "sample_image.png"))
	require.NoError(t, err)
	require.NoError(t, png.Encode(imgFile, img))
	require.NoError(t, imgFile.Close())

	return srcDir
}

// TestAutoconfigIntegration tests the comprehensive integration of the --autoconfig feature
// across various gocfl-cli workflows including storage root creation, multi-version lifecycle,
// config generation (initconfig), TOML config files, and ZIP container archival.
func TestAutoconfigIntegration(t *testing.T) {
	// =========================================================================
	// Scenario 1: Object Creation with --autoconfig on Folder Storage Root
	// =========================================================================
	t.Run("CreateAndExtractMeta_FolderRoot", func(t *testing.T) {
		t.Cleanup(cmd.ResetForTest)
		tempDir := t.TempDir()
		srcDir := setupAutoconfigTestSourceDir(t, tempDir, "src_autoconfig_01")
		ocflDir := filepath.Join(tempDir, "ocfl_storage_01")
		objectID := "test-autoconfig-obj-01"

		t.Log("[Scenario 1 / Step 1] Execute 'gocfl create' with --autoconfig flag...")
		cmd.ResetForTest()
		rootCmd := cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"create",
			ocflDir,
			srcDir,
			"--object-id", objectID,
			"-m", "Initial ingest with autoconfig enabled",
			"-u", "Autoconfig Tester",
			"-a", "mailto:autoconfig@example.org",
			"--autoconfig",
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl create with --autoconfig must succeed")

		t.Log("[Scenario 1 / Step 2] Verify storage root structure and extension presence...")
		var indexerConfigPath, thumbnailConfigPath string
		err := filepath.WalkDir(ocflDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				normalized := filepath.ToSlash(path)
				if strings.HasSuffix(normalized, "extensions/NNNN-indexer/config.json") {
					indexerConfigPath = path
				}
				if strings.HasSuffix(normalized, "extensions/NNNN-thumbnail/config.json") {
					thumbnailConfigPath = path
				}
			}
			return nil
		})
		require.NoError(t, err)
		require.NotEmpty(t, indexerConfigPath, "extensions/NNNN-indexer/config.json should be present in object")
		require.NotEmpty(t, thumbnailConfigPath, "extensions/NNNN-thumbnail/config.json should be present in object")

		// Verify indexer config contains expected extensionName
		indexerConfigBytes, err := os.ReadFile(indexerConfigPath)
		require.NoError(t, err)
		var indexerConfigMap map[string]any
		require.NoError(t, json.Unmarshal(indexerConfigBytes, &indexerConfigMap))
		assert.Equal(t, "NNNN-indexer", indexerConfigMap["extensionName"])

		// Verify thumbnail config contains expected extensionName
		thumbConfigBytes, err := os.ReadFile(thumbnailConfigPath)
		require.NoError(t, err)
		var thumbConfigMap map[string]any
		require.NoError(t, json.Unmarshal(thumbConfigBytes, &thumbConfigMap))
		assert.Equal(t, "NNNN-thumbnail", thumbConfigMap["extensionName"])

		t.Log("[Scenario 1 / Step 3] Execute 'gocfl validate' on storage root...")
		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"validate",
			ocflDir,
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl validate on autoconfigured storage root must pass")

		t.Log("[Scenario 1 / Step 4] Execute 'gocfl stat' on storage root and object...")
		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"stat",
			ocflDir,
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl stat on storage root must pass")

		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"stat",
			ocflDir,
			"--object-id", objectID,
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl stat for object must pass")

		t.Log("[Scenario 1 / Step 5] Execute 'gocfl extractmeta' and verify extracted metadata...")
		metaOutputFile := filepath.Join(tempDir, "extracted_meta_01.json")
		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"extractmeta",
			ocflDir,
			"--object-id", objectID,
			"--format", "json",
			"--output", metaOutputFile,
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl extractmeta must succeed")
		require.FileExists(t, metaOutputFile)

		extractedBytes, err := os.ReadFile(metaOutputFile)
		require.NoError(t, err)
		var metaOutput map[string]any
		require.NoError(t, json.Unmarshal(extractedBytes, &metaOutput))
		require.NotEmpty(t, metaOutput, "extracted metadata output should not be empty")
	})

	// =========================================================================
	// Scenario 2: Multi-Version Lifecycle (init -> add --autoconfig -> update --autoconfig)
	// =========================================================================
	t.Run("MultiVersionLifecycle_InitAddUpdate", func(t *testing.T) {
		t.Cleanup(cmd.ResetForTest)
		tempDir := t.TempDir()
		ocflDir := filepath.Join(tempDir, "ocfl_storage_02")
		objectID := "test-autoconfig-lifecycle-02"

		t.Log("[Scenario 2 / Step 1] Execute 'gocfl init' to initialize storage root...")
		cmd.ResetForTest()
		rootCmd := cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"init",
			ocflDir,
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl init must succeed")

		t.Log("[Scenario 2 / Step 2] Execute 'gocfl add' with --autoconfig for version 1...")
		srcDir := setupAutoconfigTestSourceDir(t, tempDir, "src_lifecycle")
		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"add",
			ocflDir,
			srcDir,
			"--object-id", objectID,
			"-m", "Version 1 ingest with autoconfig",
			"-u", "Lifecycle User",
			"-a", "mailto:lifecycle@example.org",
			"--autoconfig",
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl add with --autoconfig must succeed")

		t.Log("[Scenario 2 / Step 3] Validate storage root after v1 add...")
		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"validate",
			ocflDir,
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl validate after v1 add must pass")

		t.Log("[Scenario 2 / Step 4] Prepare version 2 modifications and execute 'gocfl update' with --autoconfig...")
		// Modify existing document.txt and add new_report.txt and a second image
		require.NoError(t, os.WriteFile(
			filepath.Join(srcDir, "document.txt"),
			[]byte("Version 2 updated content with autoconfig enabled."),
			0644,
		))
		require.NoError(t, os.WriteFile(
			filepath.Join(srcDir, "new_report.txt"),
			[]byte("New document added in version 2."),
			0644,
		))
		imgV2 := image.NewRGBA(image.Rect(0, 0, 160, 120))
		draw.Draw(imgV2, imgV2.Bounds(), &image.Uniform{C: color.RGBA{R: 200, G: 80, B: 50, A: 255}}, image.Point{}, draw.Src)
		imgFileV2, err := os.Create(filepath.Join(srcDir, "v2_image.png"))
		require.NoError(t, err)
		require.NoError(t, png.Encode(imgFileV2, imgV2))
		require.NoError(t, imgFileV2.Close())

		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"update",
			ocflDir,
			srcDir,
			"--object-id", objectID,
			"-m", "Version 2 update with autoconfig",
			"-u", "Lifecycle User",
			"-a", "mailto:lifecycle@example.org",
			"--autoconfig",
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl update with --autoconfig must succeed")

		t.Log("[Scenario 2 / Step 5] Validate storage root after v2 update...")
		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"validate",
			ocflDir,
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl validate after v2 update must pass")

		t.Log("[Scenario 2 / Step 6] Stat object to verify multi-version state...")
		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"stat",
			ocflDir,
			"--object-id", objectID,
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl stat for object must pass")
	})

	// =========================================================================
	// Scenario 3: InitConfig Command with --autoconfig and Subsequent Usage
	// =========================================================================
	t.Run("InitConfig_WithAutoconfig", func(t *testing.T) {
		t.Cleanup(cmd.ResetForTest)
		t.Cleanup(func() {
			_ = os.RemoveAll("extensions")
		})
		tempDir := t.TempDir()
		configDir := filepath.Join(tempDir, "config_out")
		tomlFileName := "generated_gocfl.toml"
		tomlFilePath := filepath.Join(configDir, tomlFileName)

		t.Log("[Scenario 3 / Step 1] Execute 'gocfl initconfig' with --autoconfig...")
		cmd.ResetForTest()
		rootCmd := cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"initconfig",
			configDir,
			"--autoconfig",
			"--toml", tomlFilePath,
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl initconfig with --autoconfig must succeed")
		require.FileExists(t, tomlFilePath, "generated TOML config file must exist")

		t.Log("[Scenario 3 / Step 2] Inspect generated TOML config contents...")
		tomlContent, err := os.ReadFile(tomlFilePath)
		require.NoError(t, err)
		tomlString := string(tomlContent)
		t.Logf("Generated TOML snippet:\n%s", tomlString)
		require.NotEmpty(t, tomlString, "TOML config should not be empty")

		t.Log("[Scenario 3 / Step 3] Create an OCFL storage root using the generated config file via --config...")
		srcDir := setupAutoconfigTestSourceDir(t, tempDir, "src_from_config")
		ocflDir := filepath.Join(tempDir, "ocfl_from_config")
		objectID := "test-autoconfig-from-config"

		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"create",
			ocflDir,
			srcDir,
			"--config", tomlFilePath,
			"--object-id", objectID,
			"-m", "Ingest using generated config file",
			"-u", "Config Ingestor",
			"-a", "mailto:config@example.org",
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl create using generated config must succeed")

		t.Log("[Scenario 3 / Step 4] Validate storage root created with generated config...")
		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"validate",
			ocflDir,
			"--config", tomlFilePath,
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl validate using generated config must pass")
	})

	// =========================================================================
	// Scenario 4: TOML Configuration with autoconfig = true
	// =========================================================================
	t.Run("TOMLConfigFile_AutoconfigEnabled", func(t *testing.T) {
		t.Cleanup(cmd.ResetForTest)
		tempDir := t.TempDir()
		customTomlPath := filepath.Join(tempDir, "custom_autoconfig.toml")
		customTomlContent := `
autoconfig = true

[log]
level = "DEBUG"

[add.user]
name = "TOML User"
address = "mailto:user@example.com"
`
		require.NoError(t, os.WriteFile(customTomlPath, []byte(customTomlContent), 0644))

		srcDir := setupAutoconfigTestSourceDir(t, tempDir, "src_toml_autoconfig")
		ocflDir := filepath.Join(tempDir, "ocfl_storage_toml")
		objectID := "test-autoconfig-toml"

		t.Log("[Scenario 4 / Step 1] Execute 'gocfl create' using TOML with autoconfig = true...")
		cmd.ResetForTest()
		rootCmd := cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"create",
			ocflDir,
			srcDir,
			"--config", customTomlPath,
			"--object-id", objectID,
		})
		require.NoError(t, rootCmd.Execute(), "gocfl create with TOML autoconfig=true must succeed")

		t.Log("[Scenario 4 / Step 2] Validate storage root created with TOML autoconfig...")
		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"validate",
			ocflDir,
			"--config", customTomlPath,
		})
		require.NoError(t, rootCmd.Execute(), "gocfl validate with TOML autoconfig must pass")

		t.Log("[Scenario 4 / Step 3] Extract metadata and verify JSON output...")
		metaOutputFile := filepath.Join(tempDir, "extracted_meta_toml.json")
		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"extractmeta",
			ocflDir,
			"--config", customTomlPath,
			"--object-id", objectID,
			"--format", "json",
			"--output", metaOutputFile,
		})
		require.NoError(t, rootCmd.Execute(), "gocfl extractmeta with TOML autoconfig must succeed")
		require.FileExists(t, metaOutputFile)
	})

	// =========================================================================
	// Scenario 5: Direct ZIP Container Creation with --autoconfig
	// =========================================================================
	t.Run("DirectZipContainer_WithAutoconfig", func(t *testing.T) {
		t.Cleanup(cmd.ResetForTest)
		tempDir := t.TempDir()
		srcDir := setupAutoconfigTestSourceDir(t, tempDir, "src_zip_autoconfig")
		zipPath := filepath.Join(tempDir, "autoconfig_archive.zip")
		objectID := "test-autoconfig-zip"

		t.Log("[Scenario 5 / Step 1] Execute 'gocfl create' to generate OCFL ZIP container with --autoconfig...")
		cmd.ResetForTest()
		rootCmd := cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"create",
			zipPath,
			srcDir,
			"--object-id", objectID,
			"-m", "ZIP container with autoconfig",
			"-u", "ZIP Creator",
			"-a", "mailto:zip@example.org",
			"--autoconfig",
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl create for ZIP archive with --autoconfig must succeed")
		require.FileExists(t, zipPath, "resulting ZIP container must exist")

		t.Log("[Scenario 5 / Step 2] Validate created ZIP container...")
		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"validate",
			zipPath,
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl validate on ZIP container must pass")

		t.Log("[Scenario 5 / Step 3] Stat created ZIP container...")
		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"stat",
			zipPath,
			"--object-id", objectID,
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl stat on ZIP container must pass")

		t.Log("[Scenario 5 / Step 4] Extract metadata from ZIP container...")
		metaOutputFile := filepath.Join(tempDir, "extracted_meta_zip.json")
		cmd.ResetForTest()
		rootCmd = cmd.GetRootCmd()
		rootCmd.SetArgs([]string{
			"extractmeta",
			zipPath,
			"--object-id", objectID,
			"--format", "json",
			"--output", metaOutputFile,
			"--log-level", "DEBUG",
		})
		require.NoError(t, rootCmd.Execute(), "gocfl extractmeta on ZIP container must succeed")
		require.FileExists(t, metaOutputFile)

		extractedBytes, err := os.ReadFile(metaOutputFile)
		require.NoError(t, err)
		var metaOutput map[string]any
		require.NoError(t, json.Unmarshal(extractedBytes, &metaOutput))
		require.NotEmpty(t, metaOutput, "extracted metadata from ZIP should not be empty")
	})
}
