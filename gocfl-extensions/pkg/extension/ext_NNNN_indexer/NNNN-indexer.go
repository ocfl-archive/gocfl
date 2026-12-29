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

// Package ext_NNNN_indexer implementiert die OCFL-Erweiterung NNNN-indexer.
//
// Diese Erweiterung bietet Unterstützung für die Indizierung von Inhalten.
package ext_NNNN_indexer

import (
	"bufio"
	"bytes"
	"context"
	"embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"slices"

	"emperror.dev/errors"
	"github.com/andybalholm/brotli"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	extensiontypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	ext "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension"
	ironmaiden "github.com/ocfl-archive/indexer/v3/pkg/indexer"
	indexerutil "github.com/ocfl-archive/indexer/v3/pkg/util"
)

var _ extensiontypes.Autoconfigurable = (*Indexer)(nil)

const IndexerName = "NNNN-indexer"

//go:embed NNNN-indexer.md
var IndexerDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

func init() {
	extension.RegisterExtensionObject(IndexerName, func() (extensiontypes.Extension, error) {
		return NewIndexer(&ironmaiden.Config{}, false), nil
	}, GetIndexerParams, &IndexerDoc)
}

func Init(conf *ironmaiden.Config, localCache bool, logger ocfllogger.OCFLLogger) {
	extension.RegisterExtensionObject(IndexerName, func() (extensiontypes.Extension, error) {
		indexer := NewIndexer(conf, localCache)
		indexer.WithLogger(logger)
		if indexer.indexerInitError != nil {
			return nil, indexer.indexerInitError
		}
		return indexer, nil
	}, GetIndexerParams, &IndexerDoc)
}

// Result wraps ironmaiden.ResultV2 to provide OCFL-specific metadata behavior such as obfuscation.
type Result struct {
	*ironmaiden.ResultV2
}

// Obfuscate clears sensitive metadata and error details to protect privacy in exported or shared inventories.
func (r *Result) Obfuscate() error {
	if r == nil || r.ResultV2 == nil {
		return nil
	}
	r.Metadata = map[string]any{}
	r.Errors = map[string]string{}
	return nil
}

// UnwrapResult extracts the underlying ResultV2 from either *Result, Result, or *ironmaiden.ResultV2.
func UnwrapResult(v any) (*ironmaiden.ResultV2, bool) {
	switch r := v.(type) {
	case *Result:
		if r == nil || r.ResultV2 == nil {
			return nil, false
		}
		return r.ResultV2, true
	case Result:
		if r.ResultV2 == nil {
			return nil, false
		}
		return r.ResultV2, true
	case *ironmaiden.ResultV2:
		if r == nil {
			return nil, false
		}
		return r, true
	default:
		return nil, false
	}
}

type indexerLine struct {
	Path    string               `json:"path"`
	Indexer *ironmaiden.ResultV2 `json:"indexer"`
}

var actions = []string{"siegfried", "ffprobe", "identify", "exif", "tika", "fulltext", "xml", "json", "checksum", "yarax"}
var compress = []string{"brotli", "gzip", "none"}

func GetIndexerParams() ([]*extension.ExternalParam, error) {
	return []*extension.ExternalParam{}, nil
}

func NewIndexer(conf *ironmaiden.Config, localCache bool) *Indexer {
	var config = &IndexerConfig{
		Config: &extensiontypes.Config{
			ExtensionName: IndexerName,
		},
		Actions:  []string{},
		Compress: "none",
	}
	sl := &Indexer{
		IndexerConfig:       config,
		buffer:              map[string]*bytes.Buffer{},
		active:              true,
		localCache:          localCache,
		indexerActionConfig: conf,
	}

	return sl
}

type IndexerConfig struct {
	*extensiontypes.Config
	StorageType string   `json:"storageType"`
	StorageName string   `json:"storageName"`
	Actions     []string `json:"actions"`
	Compress    string   `json:"compress"`
}
type Indexer struct {
	*IndexerConfig
	buffer              map[string]*bytes.Buffer
	writer              *brotli.Writer
	active              bool
	indexerActions      *ironmaiden.ActionDispatcher
	currentHead         string
	localCache          bool
	fsys                appendfs.FS
	logger              ocfllogger.OCFLLogger
	availableActions    []string
	indexerCloser       io.Closer
	indexerActionConfig *ironmaiden.Config
	indexerInitError    error
}

func (sl *Indexer) WithLogger(logger ocfllogger.OCFLLogger) extensiontypes.Extension {
	sl.logger = logger.With("extension", IndexerName)
	if sl.indexerActions == nil {
		indexerActions, availableActions, indexerCloser, err := indexerutil.InitIndexer(sl.indexerActionConfig, sl.logger.Logger())
		sl.indexerInitError = err
		if err == nil {
			sl.indexerActions = indexerActions.ActionDispatcher()
			sl.availableActions = availableActions
			sl.indexerCloser = indexerCloser
		}
	}
	return sl
}

func (sl *Indexer) Load(data jsontext.Value, _ fs.FS) error {
	if err := json.Unmarshal(data, sl.IndexerConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal IndexerConfig '%s'", string(data))
	}
	// Normalize and validate actions
	if sl.IndexerConfig.Actions == nil {
		sl.IndexerConfig.Actions = []string{}
	}
	as := make([]string, 0, len(sl.IndexerConfig.Actions))
	for _, a := range sl.IndexerConfig.Actions {
		a = strings.ToLower(a)
		if !slices.Contains(actions, a) {
			return errors.Errorf("invalid action '%s' in config file", a)
		}
		as = append(as, a)
	}
	sl.IndexerConfig.Actions = as
	// Normalize and validate compression
	if sl.IndexerConfig.Compress == "" {
		sl.IndexerConfig.Compress = "none"
	}
	c := strings.ToLower(sl.IndexerConfig.Compress)
	if !slices.Contains(compress, c) {
		return errors.Errorf("invalid compression '%s' in config file", c)
	}
	sl.IndexerConfig.Compress = c
	return nil
}

func (sl *Indexer) Terminate() error {
	return nil
}

func (sl *Indexer) GetConfig() any {
	return sl.IndexerConfig
}

func (sl *Indexer) IsRegistered() bool { return false }

func (sl *Indexer) GetName() string { return IndexerName }

func (sl *Indexer) SetFS(fsys fs.FS, _ bool) {
	if sfs, ok := fsys.(appendfs.FS); ok {
		sl.fsys = sfs
	}
}

func (sl *Indexer) GetFS() fs.FS {
	return sl.fsys
}

func (sl *Indexer) SetParams(map[string]string) error {
	return nil
}

func (sl *Indexer) WriteConfig(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot open config.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, sl.IndexerConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

func (sl *Indexer) UpdateObjectBefore(object.VersionWriter) error {
	return nil
}

func (sl *Indexer) indexerUnavailableError() error {
	if sl.indexerInitError != nil {
		return errors.Wrap(sl.indexerInitError, "cannot initialize indexer actions")
	}
	return errors.New("Please enable indexer in config file")
}

func (sl *Indexer) UpdateObjectAfter(object object.VersionWriter) error {
	if sl.indexerActions == nil {
		return sl.indexerUnavailableError()
	}

	if sl.writer == nil {
		return nil
	}
	//var err error
	//	sl.active = false
	if err := sl.writer.Flush(); err != nil {
		return errors.Wrap(err, "cannot flush brotli writer")
	}
	if err := sl.writer.Close(); err != nil {
		return errors.Wrap(err, "cannot close brotli writer")
	}
	sl.writer = nil
	head := object.GetObject().GetInventory().GetHead()
	if !head.IsValid() {
		return errors.Errorf("no head for object '%s'", object.GetObject().GetID())
	}
	buffer, ok := sl.buffer[head.String()]
	if !ok {
		return nil
	}
	if err := ext.WriteJsonL(
		sl.GetName(),
		object,
		"indexer",
		buffer.Bytes(),
		sl.IndexerConfig.Compress,
		sl.StorageType,
		sl.StorageName,
	); err != nil {
		return errors.Wrap(err, "cannot write jsonl")
	}
	return nil
}

func (sl *Indexer) GetMetadata(sourceFS fs.FS, obj object.Object) (map[string]any, error) {
	var err error
	var result = map[string]any{}

	inv := obj.GetInventory()
	manifest := inv.GetManifest()
	path2digest := map[string]string{}
	for checksum, names := range manifest.Iterate() {
		for _, name := range names {
			path2digest[name] = checksum
		}
	}
	for v, ver := range inv.GetVersions().Iterate() {
		//for v := range inventory.GetVersions().GetVersionNumbers() {
		if ver.InCreation() {
			continue
		}
		var data []byte
		if buf, ok := sl.buffer[v.String()]; ok {
			if buf.Len() > 0 {
				//		if v == inventory.GetHead() && sl.buffer.Len() > 0 {
				// need a new reader on the buffer
				reader := brotli.NewReader(bytes.NewBuffer(buf.Bytes()))
				data, err = io.ReadAll(reader)
				if err != nil {
					return nil, errors.Wrapf(err, "cannot read buffer for '%s' '%s'", obj.GetID(), v)
				}
			} else {
				data = nil
			}
		} else {
			data, err = ext.ReadJsonL(sl.GetName(), sourceFS, obj, v, "indexer", sl.IndexerConfig.Compress, sl.StorageType, sl.StorageName)
			if err != nil {
				return nil, errors.Wrapf(err, "cannot read jsonl for '%s' version '%s'", obj.GetID(), v)
			}
		}

		if data != nil {
			reader := bytes.NewReader(data)
			r := bufio.NewScanner(reader)
			r.Buffer(make([]byte, 128*1024), 16*1024*1024)
			r.Split(bufio.ScanLines)
			for r.Scan() {
				line := r.Text()
				var meta = indexerLine{}
				if err := json.Unmarshal([]byte(line), &meta); err != nil {
					return nil, errors.Wrapf(err, "cannot unmarshal line from for '%s' %s - [%s]", obj.GetID(), v, line)
				}
				result[path2digest[meta.Path]] = &Result{ResultV2: meta.Indexer}
			}
			if err := r.Err(); err != nil {
				return nil, errors.Wrapf(err, "cannot scan lines for '%s' %s", obj.GetID(), v)
			}
		}
	}
	return result, nil
}

func (sl *Indexer) StreamObject(object object.VersionWriter, reader io.Reader, stateFiles []string, dest string) error {
	if !sl.active {
		return nil
	}
	if sl.indexerActions == nil {
		return sl.indexerUnavailableError()
	}

	inv := object.GetObject().GetInventory()
	head := inv.GetHead()
	if _, ok := sl.buffer[head.String()]; !ok {
		sl.buffer[head.String()] = &bytes.Buffer{}
	}
	if head.String() == "" || sl.currentHead != head.String() {
		sl.writer = brotli.NewWriter(sl.buffer[head.String()])
		sl.currentHead = head.String()
	}

	var result *ironmaiden.ResultV2
	var err error
	if sl.localCache {
		if len(stateFiles) == 0 {
			return errors.Wrapf(err, "no statefiles")
		}
		tmpFile, err := os.CreateTemp(os.TempDir(), "gocfl_*"+filepath.Ext(stateFiles[0]))
		if err != nil {
			return errors.Wrapf(err, "cannot create temp file")
		}
		fi, err := tmpFile.Stat()
		if err != nil {
			_ = tmpFile.Close()
			return errors.Wrapf(err, "cannot stat tempfile")
		}
		tmpFilename := filepath.ToSlash(filepath.Join(os.TempDir(), fi.Name()))
		if _, err := io.Copy(tmpFile, reader); err != nil {
			_ = tmpFile.Close()
			return errors.Wrapf(err, "cannot write to tempfile")
		}
		_ = tmpFile.Close()
		result, err = sl.indexerActions.DoV2Context(context.Background(), tmpFilename, stateFiles, sl.Actions)
		_ = os.Remove(tmpFilename)
	} else {
		result, err = sl.indexerActions.StreamContext(context.Background(), reader, stateFiles, sl.Actions)
	}
	if err != nil {
		return errors.Wrapf(err, "cannot index '%s'", stateFiles)
	}
	if result != nil && sl.writer != nil {
		var indexerline = indexerLine{
			Path:    filepath.ToSlash(inv.BuildManifestName(dest)),
			Indexer: result,
		}
		data, err := json.Marshal(indexerline)
		if err != nil {
			return errors.Errorf("cannot marshal result %v", indexerline)
		}
		if _, err := sl.writer.Write(append(data, []byte("\n")...)); err != nil {
			return errors.Errorf("cannot brotli %s", string(data))
		}
	}
	return nil
}

// Autoconfig optimizes the indexer extension configuration based on host software and service capabilities.
func (sl *Indexer) Autoconfig(logger ocfllogger.OCFLLogger) (*extensiontypes.AutoconfigResult, error) {
	if sl.indexerActionConfig == nil {
		return nil, nil
	}
	mini, notices, err := autoconfigWithNotices(sl.indexerActionConfig, logger)
	if err != nil {
		return nil, err
	}
	res := make(map[string]string)
	for k, v := range mini {
		res[k] = fmt.Sprint(v)
	}
	return &extensiontypes.AutoconfigResult{
		Values:  res,
		Notices: notices,
	}, nil
}

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (sl *Indexer) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

var (
	_ extensiontypes.Extension             = &Indexer{}
	_ extensiontypes.Autoconfigurable      = &Indexer{}
	_ extensiontypes.DefaultConfigProvider = &Indexer{}
	//	_ ocfl.ExtensionContentChange = &Indexer{}
	_ object.ExtensionObjectChange = &Indexer{}
	_ object.ExtensionMetadata     = &Indexer{}
	_ object.ExtensionStream       = &Indexer{}
	_ inventory.Obfuscatable       = &Result{}
)
