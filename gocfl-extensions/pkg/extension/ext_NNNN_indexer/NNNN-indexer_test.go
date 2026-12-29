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

package ext_NNNN_indexer

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"io/fs"
	"path"
	"path/filepath"
	"testing"

	"github.com/ocfl-archive/filesystem/pkg/aferoFS"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/test"
	ironmaiden "github.com/ocfl-archive/indexer/v3/pkg/indexer"
	"github.com/rs/zerolog"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
)

func TestIndexer_AddObject(t *testing.T) {
	logger := new(zerolog.New(zerolog.NewConsoleWriter()))
	configFS, err := aferoFS.NewFS(afero.NewMemMapFs(), logger)
	require.NoError(t, err)

	// Konfiguration wie in ../gocfl-cli/internal/extensions/object/NNNN-indexer/config.json
	type indexerConfigInternal struct {
		ExtensionName string   `json:"extensionName"`
		StorageType   string   `json:"storageType"`
		StorageName   string   `json:"storageName"`
		Actions       []string `json:"actions"`
		Compress      string   `json:"compress"`
	}
	cfgData := indexerConfigInternal{
		ExtensionName: IndexerName,
		StorageType:   "extension",
		StorageName:   "metadata",
		Actions:       []string{"siegfried"},
		Compress:      "none", // "none" für einfachere Verifikation im ersten Schritt
	}

	configData, err := json.Marshal(cfgData, jsontext.WithIndent("  "))
	require.NoError(t, err)
	_, err = writefs.WriteFile(configFS, path.Join("object", IndexerName, "config.json"), configData)
	require.NoError(t, err)

	// Testdaten erstellen
	testContent := "This is a test file content."
	_, err = writefs.WriteFile(configFS, "temp/test.txt", []byte(testContent))
	require.NoError(t, err)

	objectExtensionFS, err := fs.Sub(configFS, "object")
	require.NoError(t, err)
	tempFS, err := fs.Sub(configFS, "temp")
	require.NoError(t, err)

	indexerConf := ironmaiden.GetDefaultConfig()
	// Wir nutzen einen OCFLLogger für die Initialisierung
	ocflLogger := ocfl.NewOCFLLogger(t.Context(), logger, nil, "1.1", nil)

	Init(indexerConf, false, ocflLogger)

	env := test.SetupFullTestEnv(t, nil, tempFS, nil, objectExtensionFS)

	objID := "test-object-indexer"
	obj, objFS := test.CreateTestObject(t, env, objID)

	versionWriter, err := obj.StartUpdate("initial index", "John Doe", "mailto:john@example.com", false)
	require.NoError(t, err)

	err = versionWriter.AddFile(tempFS, "test.txt", false, "test.txt", false, false)
	require.NoError(t, err)

	err = versionWriter.Close()
	require.NoError(t, err)

	// Verifikation: Prüfen ob Indexer-Datei existiert
	indexerPath := "extensions/NNNN-indexer/metadata/indexer_v1.jsonl"
	data, err := fs.ReadFile(objFS, indexerPath)
	require.NoError(t, err, "Indexer output file should exist at %s", indexerPath)

	// Prüfen ob Inhalt gültiges JSONL ist und den Pfad enthält
	require.Contains(t, string(data), "test.txt")
}

func TestIndexer_Obfuscate(t *testing.T) {
	rawResult := ironmaiden.NewResultV2()
	rawResult.Mimetype = "text/plain"
	rawResult.Pronom = "x-fmt/111"
	rawResult.Metadata = map[string]any{"secret": "sensitive data"}
	rawResult.Errors = map[string]string{"err": "path /secret/file"}

	wrapper := &Result{ResultV2: rawResult}

	fms := inventory.FilesMetadata{
		"file1": &inventory.FileMetadata{
			InternalName: []string{"v1/content/test.txt"},
			VersionName:  map[string][]string{"v1": {"test.txt"}},
			Extension: map[string]any{
				IndexerName: wrapper,
			},
		},
	}

	err := fms.Obfuscate()
	require.NoError(t, err)

	require.Len(t, fms, 1)
	for _, fm := range fms {
		require.Contains(t, fm.Extension, IndexerName)
		idxRes, ok := fm.Extension[IndexerName].(*Result)
		require.True(t, ok)
		require.Empty(t, idxRes.Metadata)
		require.Empty(t, idxRes.Errors)
		require.Equal(t, "text/plain", idxRes.Mimetype)
		require.Equal(t, "x-fmt/111", idxRes.Pronom)
	}
}

func TestIndexerLoad_YaraXAction(t *testing.T) {
	indexer := NewIndexer(&ironmaiden.Config{}, false)
	err := indexer.Load(jsontext.Value(`{"actions":["yarax"]}`), nil)
	require.NoError(t, err)
	require.Equal(t, []string{"yarax"}, indexer.Actions)
}

func TestIndexerLoad_ExifAction(t *testing.T) {
	indexer := NewIndexer(&ironmaiden.Config{}, false)
	err := indexer.Load(jsontext.Value(`{"actions":["exif"]}`), nil)
	require.NoError(t, err)
	require.Equal(t, []string{"exif"}, indexer.Actions)
}

func TestIndexer_ExifInitialization(t *testing.T) {
	conf := &ironmaiden.Config{}
	conf.Exif.Enabled = true
	indexer := NewIndexer(conf, false)
	logger := ocfl.NewOCFLLogger(t.Context(), new(zerolog.New(io.Discard)), nil, "1.1", nil)
	indexer.WithLogger(logger)

	require.NoError(t, indexer.indexerInitError)
	require.NotNil(t, indexer.indexerActions)
	require.Contains(t, indexer.availableActions, ironmaiden.NameExif)
}

func TestIndexer_YaraXInitializationError(t *testing.T) {
	conf := &ironmaiden.Config{}
	conf.YaraX.Enabled = true
	indexer := NewIndexer(conf, false)
	logger := ocfl.NewOCFLLogger(t.Context(), new(zerolog.New(io.Discard)), nil, "1.1", nil)
	indexer.WithLogger(logger)

	require.ErrorIs(t, indexer.indexerInitError, ironmaiden.ErrYaraXCgoRequired)
	require.ErrorIs(t, indexer.StreamObject(nil, nil, nil, ""), ironmaiden.ErrYaraXCgoRequired)
	require.ErrorIs(t, indexer.UpdateObjectAfter(nil), ironmaiden.ErrYaraXCgoRequired)
}

func TestIndexer_OtherInitializationError(t *testing.T) {
	conf := &ironmaiden.Config{
		NSRL: ironmaiden.ConfigNSRL{
			Enabled: true,
			Badger:  filepath.Join(t.TempDir(), "missing-nsrl-db"),
		},
	}
	indexer := NewIndexer(conf, false)
	logger := ocfl.NewOCFLLogger(t.Context(), new(zerolog.New(io.Discard)), nil, "1.1", nil)
	indexer.WithLogger(logger)

	require.Error(t, indexer.indexerInitError)
	require.ErrorIs(t, indexer.indexerInitError, fs.ErrNotExist)
	require.ErrorIs(t, indexer.StreamObject(nil, nil, nil, ""), fs.ErrNotExist)
}

func TestIndexer_StandardInitializationAndRetry(t *testing.T) {
	conf := &ironmaiden.Config{}
	conf.YaraX.Enabled = true
	indexer := NewIndexer(conf, false)
	logger := ocfl.NewOCFLLogger(t.Context(), new(zerolog.New(io.Discard)), nil, "1.1", nil)
	indexer.WithLogger(logger)
	require.ErrorIs(t, indexer.indexerInitError, ironmaiden.ErrYaraXCgoRequired)

	indexer.indexerActionConfig = &ironmaiden.Config{}
	indexer.WithLogger(logger)
	require.NoError(t, indexer.indexerInitError)
	require.NotNil(t, indexer.indexerActions)
	require.Empty(t, indexer.availableActions)
}

func TestIndexer_GetMetadata(t *testing.T) {
	logger := new(zerolog.New(zerolog.NewConsoleWriter()))
	configFS, err := aferoFS.NewFS(afero.NewMemMapFs(), logger)
	require.NoError(t, err)

	type indexerConfigInternal struct {
		ExtensionName string   `json:"extensionName"`
		StorageType   string   `json:"storageType"`
		StorageName   string   `json:"storageName"`
		Actions       []string `json:"actions"`
		Compress      string   `json:"compress"`
	}
	cfgData := indexerConfigInternal{
		ExtensionName: IndexerName,
		StorageType:   "extension",
		StorageName:   "metadata",
		Actions:       []string{"siegfried"},
		Compress:      "none",
	}

	configData, err := json.Marshal(cfgData, jsontext.WithIndent("  "))
	require.NoError(t, err)
	_, err = writefs.WriteFile(configFS, path.Join("object", IndexerName, "config.json"), configData)
	require.NoError(t, err)

	testContent := "Test content for GetMetadata"
	_, err = writefs.WriteFile(configFS, "temp/test.txt", []byte(testContent))
	require.NoError(t, err)

	objectExtensionFS, err := fs.Sub(configFS, "object")
	require.NoError(t, err)
	tempFS, err := fs.Sub(configFS, "temp")
	require.NoError(t, err)

	indexerConf := ironmaiden.GetDefaultConfig()
	ocflLogger := ocfl.NewOCFLLogger(t.Context(), logger, nil, "1.1", nil)

	Init(indexerConf, false, ocflLogger)

	env := test.SetupFullTestEnv(t, nil, tempFS, nil, objectExtensionFS)
	objID := "test-object-metadata"
	obj, objFS := test.CreateTestObject(t, env, objID)

	versionWriter, err := obj.StartUpdate("initial index", "John Doe", "mailto:john@example.com", false)
	require.NoError(t, err)
	err = versionWriter.AddFile(tempFS, "test.txt", false, "test.txt", false, false)
	require.NoError(t, err)
	err = versionWriter.Close()
	require.NoError(t, err)

	indexer := NewIndexer(&ironmaiden.Config{}, false)
	indexer.StorageType = "extension"
	indexer.StorageName = "metadata"
	metadata, err := indexer.GetMetadata(objFS, obj)
	require.NoError(t, err)
	require.NotEmpty(t, metadata)

	for _, v := range metadata {
		res, ok := v.(*Result)
		require.True(t, ok, "metadata item should be of type *Result")
		var _ inventory.Obfuscatable = res
		err := res.Obfuscate()
		require.NoError(t, err)
		require.Empty(t, res.Metadata)
		require.Empty(t, res.Errors)
	}
}

func TestUnwrapResult(t *testing.T) {
	inner := &ironmaiden.ResultV2{Mimetype: "video/mp4", Duration: 120}

	got, ok := UnwrapResult(&Result{ResultV2: inner})
	require.True(t, ok)
	require.Same(t, inner, got)

	got, ok = UnwrapResult(Result{ResultV2: inner})
	require.True(t, ok)
	require.Same(t, inner, got)

	got, ok = UnwrapResult(inner)
	require.True(t, ok)
	require.Same(t, inner, got)

	var nilWrapper *Result
	got, ok = UnwrapResult(nilWrapper)
	require.False(t, ok)
	require.Nil(t, got)

	got, ok = UnwrapResult(&Result{})
	require.False(t, ok)
	require.Nil(t, got)

	var nilInner *ironmaiden.ResultV2
	got, ok = UnwrapResult(nilInner)
	require.False(t, ok)
	require.Nil(t, got)

	got, ok = UnwrapResult("invalid")
	require.False(t, ok)
	require.Nil(t, got)
}
