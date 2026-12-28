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

// Package ext_NNNN_metafile implementiert die OCFL-Erweiterung NNNN-metafile.
//
// Diese Erweiterung bietet Unterstützung für die Verwaltung von Metadaten-Dateien.
package ext_NNNN_metafile

import (
	"bytes"
	"embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"emperror.dev/errors"
	"github.com/BurntSushi/toml"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	extensiontypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	ext "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension"
	"github.com/santhosh-tekuri/jsonschema/v5"
	"go.yaml.in/yaml/v3"
)

const MetaFileName = "NNNN-metafile"

//go:embed NNNN-metafile.md
var MetaFileDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

func init() {
	extension.RegisterExtensionObject(MetaFileName, func() (extensiontypes.Extension, error) {
		return NewMetaFile(nil, nil)
	}, GetMetaFileParams, &MetaFileDoc)
}

func Init(fSys fs.FS, logger ocfllogger.OCFLLogger) {
	extension.RegisterExtensionObject(MetaFileName, func() (extensiontypes.Extension, error) {
		return NewMetaFile(fSys, logger)
	}, GetMetaFileParams, &MetaFileDoc)
}

var _ = Init

func GetMetaFileParams() ([]*extension.ExternalParam, error) {
	return []*extension.ExternalParam{
		{
			ExtensionName: MetaFileName,
			Functions:     []string{"add", "update", "create"},
			Param:         "source",
			//File:          "Source",
			Description: "url with metadata file. $ID will be replaced with object ID i.e. file:///c:/temp/$ID.json",
		},
		{
			ExtensionName: MetaFileName,
			Functions:     []string{"extract", "objectextension"},
			Param:         "target",
			//File:          "Target",
			Description: "url with metadata target folder",
		},
	}, nil
}

func NewMetaFile(fSys fs.FS, logger ocfllogger.OCFLLogger) (extensiontypes.Extension, error) {
	var config = &MetaFileConfig{
		Config: &extensiontypes.Config{
			ExtensionName: MetaFileName,
		},
	}
	sl := &MetaFile{
		MetaFileConfig: config,
		//schema:         schema,
		info:   map[string][]byte{},
		fSys:   fSys,
		logger: logger,
	}
	return sl, nil
}

type MetaFileConfig struct {
	*extensiontypes.Config
	StorageType   string `json:"storageType"`
	StorageName   string `json:"storageName"`
	MetaName      string `json:"name,omitempty"`
	MetaSchema    string `json:"schema,omitempty"`
	MetaSchemaUrl string `json:"schemaUrl,omitempty"`
}
type MetaFile struct {
	*MetaFileConfig
	schema         []byte
	metadataSource *url.URL
	compiledSchema *jsonschema.Schema
	stored         bool
	info           map[string][]byte
	logger         ocfllogger.OCFLLogger
	fSys           fs.FS
}

func (sl *MetaFile) WithLogger(logger ocfllogger.OCFLLogger) extensiontypes.Extension {
	sl.logger = logger.With("extension", MetaFileName)
	return sl
}

func (sl *MetaFile) Load(data jsontext.Value, extFS fs.FS) error {
	if err := json.Unmarshal(data, sl.MetaFileConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal MetaFileConfig '%s'", string(data))
	}
	if extFS != nil {
		if sl.MetaSchema != "" {
			var err error
			sl.schema, err = fs.ReadFile(extFS, sl.MetaSchema)
			if err != nil {
				return errors.Wrapf(err, "cannot read schema from %v/%s", extFS, sl.MetaSchema)
			}
		}
	}
	if sl.schema == nil && sl.MetaSchemaUrl != "" {
		var err error
		sl.schema, err = downloadFile(sl.MetaSchemaUrl)
		if err != nil {
			return errors.Wrapf(err, "cannot download schema from %s", sl.MetaSchemaUrl)
		}
	}
	if sl.schema != nil {
		compiler := jsonschema.NewCompiler()
		if err := compiler.AddResource("schema.json", bytes.NewReader(sl.schema)); err != nil {
			return errors.Wrapf(err, "cannot add schema resource")
		}
		var err error
		sl.compiledSchema, err = compiler.Compile("schema.json")
		if err != nil {
			return errors.Wrapf(err, "cannot compile schema")
		}
	}

	return nil
}

func (sl *MetaFile) Terminate() error {
	return nil
}

func (sl *MetaFile) GetConfig() any {
	return sl.MetaFileConfig
}

func (sl *MetaFile) IsRegistered() bool {
	return false
}

var winDriveRegexp = regexp.MustCompile(`^[A-Za-z]:`)

func (sl *MetaFile) SetParams(params map[string]string) error {
	if params != nil {
		name := fmt.Sprintf("ext-%s-%s", MetaFileName, "source")
		urlString, ok := params[name]
		urlString = strings.TrimSpace(urlString)
		if !ok || urlString == "" {
			sl.metadataSource = nil
			return nil //errors.Errorf("no source (--%s) configured", name)
		}
		if winDriveRegexp.MatchString(urlString) {
			urlString = "file://" + filepath.ToSlash(urlString)
		}
		u, err := url.Parse(urlString)
		if err != nil || u.Scheme == "" {
			if urlString[0] == '/' {
				u, err = url.Parse("file://" + urlString)
				if err != nil {
					return errors.Wrapf(err, "cannot parse '%s'", urlString)
				}
			} else {
				d, err := os.Getwd()
				if err != nil {
					return errors.Wrap(err, "cannot get working directory")
				}
				u, err = url.Parse("file://" + filepath.ToSlash(filepath.Join(d, urlString)))
				if err != nil {
					return errors.Wrapf(err, "cannot parse '%s'", urlString)
				}
			}
		}
		sl.metadataSource = u
	}
	return nil
}

func (sl *MetaFile) GetName() string { return MetaFileName }

func (sl *MetaFile) WriteConfig(fsys appendfs.FS) error {
	if sl.metadataSource == nil {
		sl.logger.Warn().Msg("metadata source is empty - no config file written")
		return nil
	}
	if sl.MetaSchema != "" && sl.schema != nil {
		if _, err := writefs.WriteFile(fsys, sl.MetaSchema, sl.schema); err != nil {
			return errors.Wrapf(err, "cannot write schema to %v/%s", fsys, sl.MetaSchema)
		}
	}
	configWriter, err := writefs.Create(fsys, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot open config.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, sl.MetaFileConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

func toStringKeys(val any) (any, error) {
	var err error
	switch val := val.(type) {
	case map[any]any:
		m := make(map[string]any)
		for k, v := range val {
			k, ok := k.(string)
			if !ok {
				return nil, errors.New("found non-string key")
			}
			m[k], err = toStringKeys(v)
			if err != nil {
				return nil, err
			}
		}
		return m, nil
	case []any:
		var l = make([]any, len(val))
		for i, v := range val {
			l[i], err = toStringKeys(v)
			if err != nil {
				return nil, err
			}
		}
		return l, nil
	default:
		return val, nil
	}
}

func (sl *MetaFile) UpdateObjectBefore(obj object.VersionWriter) error {
	inv := obj.GetObject().GetInventory()
	if inv == nil {
		return errors.New("no inventory available")
	}
	if sl.metadataSource == nil || sl.metadataSource.Path == "" {
		sl.info[inv.GetHead().String()] = nil
		return nil
	}
	if sl.stored {
		return nil
	}
	sl.stored = true
	var err error
	if sl.metadataSource == nil {
		// only a problem, if first version
		if len(slices.Collect(inv.GetVersions().GetVersionNumbers())) < 2 {
			return errors.New("no metadata source configured")
		}
		return nil
	}
	var rc io.ReadCloser
	var fname string
	switch strings.ToLower(sl.metadataSource.Scheme) {
	case "http":
		fname = strings.Replace(sl.metadataSource.String(), "$ID", obj.GetID(), -1)
		if sl.logger != nil {
			sl.logger.Info().Msgf("downloading metafile from%s", fname)
		}
		resp, err := http.Get(fname)
		if err != nil {
			return errors.Wrapf(err, "cannot get '%s'", fname)
		}
		rc = resp.Body
	case "https":
		fname = strings.Replace(sl.metadataSource.String(), "$ID", obj.GetID(), -1)
		if sl.logger != nil {
			sl.logger.Info().Msgf("downloading metafile from%s", fname)
		}
		resp, err := http.Get(fname)
		if err != nil {
			return errors.Wrapf(err, "cannot get '%s'", fname)
		}
		rc = resp.Body
	case "file":
		fname = strings.Replace(sl.metadataSource.Path, "$ID", obj.GetID(), -1)
		if sl.logger != nil {
			sl.logger.Info().Msgf("reading metafile from%s", fname)
		}
		fname = "/" + strings.TrimLeft(fname, "/")
		if windowsPathWithDrive.Match([]byte(fname)) {
			fname = strings.TrimLeft(fname, "/")
		}
		rc, err = os.Open(fname)
		if err != nil {
			return errors.Wrapf(err, "cannot open '%s'", fname)
		}
	case "vfs":
		if sl.fSys == nil {
			return errors.New("no file system configured")
		}
		fname = strings.Replace(sl.metadataSource.String(), "$ID", obj.GetID(), -1)
		if sl.logger != nil {
			sl.logger.Info().Msgf("reading metafile from%s", fname)
		}
		rc, err = sl.fSys.Open(fname)
		if err != nil {
			return errors.Wrapf(err, "cannot open '%s'", fname)
		}
	case "":
		fname = strings.Replace(sl.metadataSource.Path, "$ID", obj.GetID(), -1)
		fname = "/" + strings.TrimLeft(fname, "/")
		if sl.logger != nil {
			sl.logger.Info().Msgf("reading metafile from%s", fname)
		}
		rc, err = os.Open(fname)
		if err != nil {
			return errors.Wrapf(err, "cannot open '%s'", fname)
		}
	default:
		return errors.Errorf("url scheme '%s' not supported", sl.metadataSource.Scheme)
	}
	defer func() { _ = rc.Close() }()

	var infoData []byte
	var info any

	switch strings.ToLower(filepath.Ext(fname)) {
	case ".json":
		if err := json.UnmarshalRead(rc, &info); err != nil {
			return errors.Wrap(err, "cannot decode info file")
		}
		if err := sl.compiledSchema.Validate(info); err != nil {
			return errors.Wrap(err, "cannot validate info file")
		}
	case ".yaml":
		jr := yaml.NewDecoder(rc)
		if err := jr.Decode(&info); err != nil {
			return errors.Wrap(err, "cannot decode info file")
		}
		info, err = toStringKeys(info)
		if err != nil {
			return errors.Wrap(err, "cannot convert map[any]any to map[string]any")
		}
		if err := sl.compiledSchema.Validate(info); err != nil {
			return errors.Wrap(err, "cannot validate info file")
		}
	case ".toml":
		jr := toml.NewDecoder(rc)
		if _, err := jr.Decode(&info); err != nil {
			return errors.Wrap(err, "cannot decode info file")
		}
		info, err = toStringKeys(info)
		if err != nil {
			return errors.Wrap(err, "cannot convert map[any]any to map[string]any")
		}
		if err := sl.compiledSchema.Validate(info); err != nil {
			return errors.Wrap(err, "cannot validate info file")
		}
	default:
		return errors.Errorf("unknown file extension in '%s' only .json, .toml and .yaml supported", fname)
	}

	infoData, err = json.Marshal(info, jsontext.WithIndent("  "))
	if err != nil {
		return errors.Wrap(err, "cannot marshal info json")
	}

	switch strings.ToLower(sl.StorageType) {
	case "area":
		targetname := strings.TrimLeft(sl.MetaName, "/")
		if _, err := obj.AddReader(io.NopCloser(bytes.NewBuffer(infoData)), []string{targetname}, sl.StorageName, true, false); err != nil {
			return errors.Wrapf(err, "cannot write '%s'", targetname)
		}
	case "path":
		path, err := obj.GetObject().GetExtensionManager().GetAreaPath("content")
		if err != nil {
			return errors.Wrapf(err, "cannot get area path for '%s'", "content")
		}
		targetname := strings.TrimLeft(filepath.ToSlash(filepath.Join(path, sl.StorageName, sl.MetaName)), "/")

		//targetname := fmt.Sprintf("%s/%s_%s.jsonl%s", name, storageName, head, ext)
		if _, err := obj.AddReader(io.NopCloser(bytes.NewBuffer(infoData)), []string{targetname}, "", true, false); err != nil {
			return errors.Wrapf(err, "cannot write '%s'", targetname)
		}
	case "extension":
		targetname := strings.TrimLeft(filepath.ToSlash(filepath.Join("extensions", sl.GetName(), sl.StorageName, sl.MetaName)), "/")
		if _, err := writefs.WriteFile(obj.GetObject().GetWriteFS(), targetname, infoData); err != nil {
			return errors.Wrapf(err, "cannot write file '%v/%s'", obj.GetObject().GetWriteFS(), targetname)
		}
	default:
		return errors.Errorf("unsupported storage type '%s'", sl.StorageType)
	}

	// remember the content
	sl.info[inv.GetHead().String()] = infoData
	return nil
}

func downloadFile(u string) ([]byte, error) {
	resp, err := http.Get(u)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot get '%s'", u)
	}
	defer func() { _ = resp.Body.Close() }()
	metadata, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot read body from '%s'", u)
	}
	return metadata, nil
}

var windowsPathWithDrive = regexp.MustCompile("^/[a-zA-Z]:")

func (sl *MetaFile) UpdateObjectAfter(object.VersionWriter) error {
	return nil
}

func (sl *MetaFile) GetMetadata(sourceFS fs.FS, obj object.Object) (map[string]any, error) {
	var err error
	var result = map[string]any{}
	inv := obj.GetInventory()

	// walk through versions and get the latest info.json
	var versions []*inventory.VersionNumber
	for v := range inv.GetVersions().GetVersionNumbers() {
		versions = append(versions, v)
	}
	slices.SortFunc(versions, func(a, b *inventory.VersionNumber) int {
		if a.Equal(b) {
			return 0
		}
		if a.Less(b) {
			return 1
		}
		return -1
	})

	var metadata []byte
	var found bool
	for _, ver := range versions {
		var ok bool
		if metadata, ok = sl.info[ver.String()]; ok {
			found = true
			break
		}
		if metadata, err = ext.ReadFile(sl.GetName(), sourceFS, obj, sl.MetaName, ver, sl.StorageType, sl.StorageName); err == nil {
			found = true
			break
		}
	}
	if metadata == nil {
		if found {
			return result, nil
		}
		return nil, errors.Wrapf(err, "cannot read %s", sl.MetaName)
	}
	var metaStruct = map[string]any{}
	if err := json.Unmarshal(metadata, &metaStruct); err != nil {
		return nil, errors.Wrapf(err, "cannot unmarshal '%s'", sl.MetaName)
	}
	result[""] = metaStruct
	return result, nil
}

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (sl *MetaFile) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

// check interface satisfaction
var (
	_ extensiontypes.Extension             = &MetaFile{}
	_ extensiontypes.DefaultConfigProvider = &MetaFile{}
	_ object.ExtensionObjectChange         = &MetaFile{}
	_ object.ExtensionMetadata             = &MetaFile{}
)
