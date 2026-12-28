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

package ext_NNNN_metafile

import (
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path"
	"testing"

	"github.com/ocfl-archive/filesystem/pkg/aferoFS"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/test"
	"github.com/rs/zerolog"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
)

//go:embed gocfl-info-1.0.json
var metafileSchema []byte

func TestMetaFile_AddObject(t *testing.T) {
	// Content for the server to serve valid JSON when needed
	infoContent := `{
		"signature": "test-sig",
		"organisation_id": "test-org-id",
		"organisation": "test-org",
		"organisation_address": "test-org-addr",
		"title": "Test Object",
		"user": "test-user",
		"address": "test-addr",
		"created": "2026-05-06T12:00:00Z",
		"last_changed": "2026-05-06T12:00:00Z"
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if path.Base(r.URL.Path) == "hello.txt" {
			_, _ = fmt.Fprint(w, "Hello World!")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, infoContent)
	}))
	defer server.Close()

	logger := new(zerolog.New(zerolog.NewConsoleWriter()))
	configFS, err := aferoFS.NewFS(afero.NewMemMapFs(), logger)
	require.NoError(t, err)
	metafileConfig := &MetaFileConfig{
		Config:        &extension.Config{ExtensionName: MetaFileName},
		StorageType:   "extension",
		StorageName:   "",
		MetaName:      "info.json",
		MetaSchema:    "gocfl-info-1.0.json",
		MetaSchemaUrl: "https://raw.githubusercontent.com/ocfl-archive/gocfl/main/gocfl-info-1.0.json",
	}
	metafileConfigData, _ := json.Marshal(metafileConfig, jsontext.WithIndent("  "))
	_, err = writefs.WriteFile(configFS, path.Join("extensions", MetaFileName, "config.json"), metafileConfigData)
	require.NoError(t, err)
	_, err = writefs.WriteFile(configFS, path.Join("extensions", MetaFileName, "gocfl-info-1.0.json"), metafileSchema)
	require.NoError(t, err)

	// Temporäre Metadaten-Datei erstellen (muss gegen gocfl-info-1.0.json validieren)
	_, err = writefs.WriteFile(configFS, "temp/info.json", []byte(infoContent))
	require.NoError(t, err)
	_, err = writefs.WriteFile(configFS, "temp/data.txt", []byte("some data"))
	require.NoError(t, err)

	objectExtensionFS, err := fs.Sub(configFS, "extensions")
	require.NoError(t, err)
	tempFS, err := fs.Sub(configFS, "temp")
	require.NoError(t, err)
	env := test.SetupFullTestEnv(t, map[string]string{"ext-NNNN-metafile-source": server.URL + "/info.json"}, tempFS, nil, objectExtensionFS)

	// 4. Test-Objekt erstellen
	objID := "test-object"
	obj, objFS := test.CreateTestObject(t, env, objID)
	versionWriter, err := obj.StartUpdate("initial data", "Jane Doe", "mailto:dummy", false)
	require.NoError(t, err)
	err = versionWriter.AddFile(configFS, "temp/data.txt", false, "content", false, false)
	require.NoError(t, err)
	err = versionWriter.Close()
	require.NoError(t, err)

	// Prüfen, ob "extensions/NNNN-metafile/info.json" in objFS existiert und korrekt ist
	metaPath := path.Join("extensions", MetaFileName, "info.json")
	data, err := fs.ReadFile(objFS, metaPath)
	require.NoError(t, err, "file %s should exist in objFS", metaPath)

	var result map[string]any
	err = json.Unmarshal(data, &result)
	require.NoError(t, err, "should be valid JSON")

	var expected map[string]any
	err = json.Unmarshal([]byte(infoContent), &expected)
	require.NoError(t, err)

	require.Equal(t, expected, result, "content of %s should match infoContent", metaPath)
	/*
		fs.WalkDir(objFS, ".", func(path string, d fs.DirEntry, err error) error {
			logger.Info().Str("path", path).Msg("path")
			return nil
		})
	*/

}
