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

// Package ext_NNNN_thumbnail implementiert die OCFL-Erweiterung NNNN-thumbnail.
//
// Diese Erweiterung bietet Unterstützung für die automatische Generierung von Vorschaubildern.
package ext_NNNN_thumbnail

import (
	"bufio"
	"bytes"
	"embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"image"
	_ "image/gif"
	"io"
	"io/fs"
	"math/rand"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"slices"

	"emperror.dev/errors"
	"github.com/andybalholm/brotli"
	"github.com/je4/utils/v2/pkg/zLogger"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	extensiontypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	inventorytypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	ext "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_indexer"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/riff"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/vp8"
	_ "golang.org/x/image/vp8l"
	_ "golang.org/x/image/webp"
)

const ThumbnailName = "NNNN-thumbnail"

//go:embed NNNN-thumbnail.md
var ThumbnailDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

func init() {
	extension.RegisterExtensionObject(ThumbnailName, func() (extensiontypes.Extension, error) {
		return NewThumbnail(nil), nil
	}, nil, &ThumbnailDoc)
}

func Init(thumbnailConf *ConfigThumbnail, sourceFS fs.FS, logger ocfllogger.OCFLLogger) {
	extension.RegisterExtensionObject(ThumbnailName, func() (extensiontypes.Extension, error) {
		thumb, err := getThumbnails(thumbnailConf)
		if err != nil {
			logger.Error().Err(err).Msg("cannot get thumbnails")
			return nil, errors.Wrap(err, "cannot get thumbnails")
		}
		thumb.SetSourceFS(sourceFS)
		return NewThumbnail(thumb), nil
	}, nil, &ThumbnailDoc)
}

var _ = Init

func NewThumbnail(thumb *engine) *Thumbnail {
	config := &ThumbnailConfig{
		Config:          &extensiontypes.Config{ExtensionName: ThumbnailName},
		StorageType:     "extension",
		StorageName:     "data",
		Ext:             "png",
		Width:           256,
		Height:          256,
		Compress:        "gzip",
		SingleDirectory: false,
	}
	sl := &Thumbnail{
		ThumbnailConfig: config,
		thumbnail:       thumb,
		buffer:          map[string]*bytes.Buffer{},
		counter:         map[string]int64{},
		streamInfo:      map[string]map[string]*ThumbnailResult{},
		streamImg:       map[string]map[string]image.Image{},
		streamBytes:     map[string]map[string][]byte{},
		streamID:        map[string]map[string]string{},
	}
	//	sl.writer = brotli.NewWriter(sl.buffer)
	if thumb != nil {
		sl.sourceFS = thumb.SourceFS
	}
	return sl
}

type ThumbnailConfig struct {
	*extensiontypes.Config
	Compress        string `json:"compress"`
	ShortFilename   bool   `json:"shortFilename"`
	Ext             string `json:"ext"`
	Width           uint64 `json:"width"`
	Height          uint64 `json:"height"`
	SingleDirectory bool   `json:"singleDirectory"`
	StorageType     string `json:"storageType"`
	StorageName     string `json:"storageName"`
}

type ThumbnailTarget struct {
	Name           string
	Strategy       string        // add or replace
	FilenameRegexp regexp.Regexp // target expression
	Command        string        // command to execute (stdin --> stdout)
}

type ThumbnailResult struct {
	Ext          string   `json:"ext,omitempty"`
	Error        string   `json:"error,omitempty"`
	ID           string   `json:"id,omitempty"`
	Filename     string   `json:"filename,omitempty"`
	StorageType  string   `json:"storageType,omitempty"`
	ThumbDigest  string   `json:"thumbDigest,omitempty"`
	SourceDigest string   `json:"sourceDigest,omitempty"`
	SourceName   []string `json:"sourceName,omitempty"`
}

// ThumbnailMap maps pronom to thumbnail.
type ThumbnailMap map[string]*ThumbnailTarget

type Thumbnail struct {
	*ThumbnailConfig
	logger ocfllogger.OCFLLogger
	//fsys        appendfs.FS
	lastHead    string
	thumbnail   *engine
	buffer      map[string]*bytes.Buffer
	writer      *brotli.Writer
	sourceFS    fs.FS
	currentHead string
	done        bool
	counter     map[string]int64
	streamInfo  map[string]map[string]*ThumbnailResult
	streamImg   map[string]map[string]image.Image
	streamBytes map[string]map[string][]byte
	streamID    map[string]map[string]string
}

func (thumb *Thumbnail) WithLogger(logger ocfllogger.OCFLLogger) extensiontypes.Extension {
	thumb.logger = logger.With("extension", ThumbnailName)
	return thumb
}

func (thumb *Thumbnail) Load(data jsontext.Value, _ fs.FS) error {
	if err := json.Unmarshal(data, thumb.ThumbnailConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal ThumbnailConfig '%s'", string(data))
	}
	if thumb.Ext == "" {
		thumb.Ext = "png"
	} else {
		thumb.Ext = strings.ToLower(thumb.Ext)
	}
	if thumb.Width == 0 {
		thumb.Width = 256
	}
	if thumb.Height == 0 {
		thumb.Height = 256
	}
	return nil
}

func (thumb *Thumbnail) Terminate() error {
	return nil
}

func (thumb *Thumbnail) GetConfig() any {
	return thumb.ThumbnailConfig
}

func (thumb *Thumbnail) IsRegistered() bool { return false }

func (thumb *Thumbnail) GetName() string { return ThumbnailName }

func (thumb *Thumbnail) SetParams(map[string]string) error {
	return nil
}

func (thumb *Thumbnail) WriteConfig(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot open config.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, thumb.ThumbnailConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

func (thumb *Thumbnail) storeThumbnail(obj object.VersionWriter, head *inventorytypes.VersionNumber, mFile io.ReadCloser) (target string, digest string, err error) {
	var targetName string
	subfolder := thumb.StorageName
	if thumb.StorageType == "area" {
		subfolder = "thumbnails"
	}
	if thumb.SingleDirectory {
		targetName = fmt.Sprintf("%s/%s/%05d.%s", subfolder, head, thumb.counter[head.String()], strings.ToLower(thumb.ThumbnailConfig.Ext))
	} else {
		cs := fmt.Sprintf("%02x", rand.Intn(64))
		targetName = fmt.Sprintf("%s/%s/%s/%s/%05d.%s", subfolder, head, string([]rune(cs)[0]), string([]rune(cs)[1]), thumb.counter[head.String()], strings.ToLower(thumb.ThumbnailConfig.Ext))
	}
	switch strings.ToLower(thumb.StorageType) {
	case "area":
		if digest, err = obj.AddReader(mFile, []string{targetName}, thumb.StorageName, true, false); err != nil {
			return "", "", errors.Wrapf(err, "cannot write '%s'", targetName)
		}
		areaPath, err := obj.GetObject().GetExtensionManager().GetAreaPath(thumb.StorageName)
		if err != nil {
			return "", "", errors.Wrapf(err, "cannot get area path for '%s'", thumb.StorageName)
		}
		return fmt.Sprintf("%s/%s", areaPath, targetName), digest, nil
	case "path":
		pathName, err := obj.GetObject().GetExtensionManager().GetAreaPath("content")
		if err != nil {
			return "", "", errors.Wrapf(err, "cannot get area path for '%s'", "content")
		}
		targetname := strings.TrimLeft(filepath.ToSlash(filepath.Join(pathName, thumb.StorageName, targetName)), "/")

		//targetname := fmt.Sprintf("%s/%s_%s.jsonl%s", name, storageName, head, ext)
		if digest, err = obj.AddReader(mFile, []string{targetname}, "", true, false); err != nil {
			return "", "", errors.Wrapf(err, "cannot write '%s'", targetname)
		}
		return targetname, digest, nil
	case "extension":
		fsys := obj.GetObject().GetWriteFS()
		extFS, err := writefs.Sub(fsys, path.Join("extensions", thumb.GetName()))
		if err != nil {
			return "", "", errors.Wrapf(err, "cannot create subfs %v/%s", fsys, path.Join("extensions", thumb.GetName()))
		}
		fp, err := writefs.Create(extFS, targetName)
		if err != nil {
			return "", "", errors.Wrapf(err, "cannot create file '%s/%s'", fsys, targetName)
		}
		if _, err := io.Copy(fp, mFile); err != nil {
			err := fp.Close()
			if err != nil {
				thumb.logger.Error().Err(err).Msgf("cannot close file %v/%s", extFS, targetName)
			}
			return "", "", errors.Wrapf(err, "cannot write file '%v/%s'", extFS, targetName)
		}
		if err := fp.Close(); err != nil {
			return "", "", errors.Wrapf(err, "cannot close file '%v/%s'", fsys, targetName)
		}
		return targetName, "", nil
	default:
		return "", "", errors.Errorf("unsupported storage type '%s'", thumb.StorageType)
	}
}

func (thumb *Thumbnail) DoThumbnail(obj object.VersionWriter, head *inventorytypes.VersionNumber, thumbFunc *function, ext string, file io.ReadCloser) (string, string, error) {
	tmpFile, err := os.CreateTemp(os.TempDir(), "gocfl_*"+ext)
	if err != nil {
		return "", "", errors.Wrap(err, "cannot create temp file")
	}
	if _, err := io.Copy(tmpFile, file); err != nil {
		_ = tmpFile.Close()
		return "", "", errors.Wrap(err, "cannot copy file")
	}
	if err := file.Close(); err != nil {
		_ = tmpFile.Close()
		return "", "", errors.Wrap(err, "cannot close file")
	}
	thumb.counter[head.String()]++
	tmpFilename := filepath.ToSlash(tmpFile.Name())
	targetTempName := filepath.ToSlash(
		filepath.Join(
			filepath.Dir(tmpFilename),
			fmt.Sprintf("target.%s.%s", filepath.Base(tmpFilename), strings.ToLower(thumb.ThumbnailConfig.Ext)),
		))

	if err := tmpFile.Close(); err != nil {
		return "", "", errors.Wrap(err, "cannot close temp file")
	}
	// todo: make it better, there should be no warnings
	defer func() {
		if err := os.Remove(tmpFilename); err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				thumb.logger.Warn().Err(err).Msgf("cannot remove temp file '%s'", tmpFilename)
			}
		}
		if err := os.Remove(targetTempName); err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				thumb.logger.Warn().Err(err).Msgf("cannot remove temp file '%s'", targetTempName)
			}
		}
	}()
	if err := thumbFunc.Thumbnail(tmpFilename, targetTempName, thumb.ThumbnailConfig.Width, thumb.ThumbnailConfig.Height, thumb.logger); err != nil {
		//_ = os.Remove(tmpFilename)
		return "", "", errors.Wrapf(err, "cannot create thumbnail file '%v' to object '%s'", targetTempName, obj.GetID())
	}

	mFile, err := os.Open(targetTempName)
	if err != nil {
		return "", "", errors.Wrapf(err, "cannot open file '%s'", targetTempName)
	}
	defer func() {
		if err := mFile.Close(); err != nil {
			thumb.logger.Error().Err(err).Msgf("cannot close file '%s'", targetTempName)
		}
	}()

	targetFile, digest, err := thumb.storeThumbnail(obj, head, mFile)

	return targetFile, digest, errors.Wrap(err, "cannot store thumbnail")
}

func (thumb *Thumbnail) UpdateObjectBefore(object.VersionWriter) error {
	return nil
}

func (thumb *Thumbnail) UpdateObjectAfter(obj object.VersionWriter) error {
	inventory := obj.GetObject().GetInventory()
	head := inventory.GetHead()
	thumb.buffer[head.String()] = &bytes.Buffer{}
	thumb.writer = brotli.NewWriter(thumb.buffer[head.String()])

	if _, ok := thumb.counter[head.String()]; !ok {
		thumb.counter[head.String()] = 0
	}

	// first get the metadata from the object
	extractor := obj.GetObject().GetExtractor()
	defer func() { _ = extractor.Close() }()
	meta, err := extractor.GetMetadata()
	if err != nil {
		return errors.Wrapf(err, "cannot get metadata from object %s", obj.GetID())
	}
	for cs, m := range meta.Files {
		var found *ThumbnailResult = nil
		for name, info := range thumb.streamInfo[head.String()] {
			if slices.Contains(m.InternalName, name) {
				found = info
				found.SourceDigest = cs
				break
			}
		}
		if found == nil {
			_, ok := m.Extension[ThumbnailName]
			if ok {
				continue
			}
			indexerMetaAny, ok := m.Extension[ext_NNNN_indexer.IndexerName]
			if !ok {
				continue
			}
			indexerMeta, ok := ext_NNNN_indexer.UnwrapResult(indexerMetaAny)
			if !ok {
				continue
			}
			thumbnailFunction, err := thumb.thumbnail.GetFunctionByPronom(indexerMeta.Pronom)
			if err != nil {
				thumbnailFunction, err = thumb.thumbnail.GetFunctionByMimetype(indexerMeta.Mimetype)
				if err != nil {
					thumbnailFunction, err = thumb.thumbnail.GetFunctionByType(indexerMeta.Type)
					if err != nil {
						continue
					}
				}
			}

			var file io.ReadCloser
			var fExt string
			if thumb.sourceFS != nil {
				thumb.logger.Info().Msgf("create thumbnail for %s", m.InternalName[0])
				stateFiles, err := inventory.GetVersions().GetVersion(inventory.GetHead()).GetState().GetFiles(cs)
				if err != nil {
					return errors.Wrapf(err, "cannot get state files for checksum '%s' in object '%s'", cs, obj.GetID())
				}
				if len(stateFiles) == 0 {
					return errors.Errorf("zero state file for checksum '%s' in object '%s'", cs, obj.GetID())
				}
				external, err := obj.GetObject().GetExtensionManager().BuildObjectExtractPath(stateFiles[len(stateFiles)-1], "")
				if err != nil {
					return errors.Wrapf(err, "cannot build external path for file '%s' in object '%s'", stateFiles[len(stateFiles)-1], obj.GetObject().GetID())
				}
				file, err = thumb.sourceFS.Open(external)
				if err != nil {
					continue
					// return errors.Wrapf(err, "cannot open file '%v/%s' in source filesystem", thumb.sourceFS, external)
				}
				fExt = filepath.Ext(external)
			}
			if file != nil {
				//var ml *ThumbnailResult
				var errStr string
				targetFile, digest, err := thumb.DoThumbnail(obj, head, thumbnailFunction, fExt, file)
				if err != nil {
					errStr = err.Error()
				}
				found = &ThumbnailResult{
					SourceDigest: cs,
					Filename:     targetFile,
					Ext:          thumb.ThumbnailConfig.Ext,
					Error:        errStr,
					ID:           thumbnailFunction.GetID(),
					ThumbDigest:  digest,
				}
			}
		}
		if found != nil {
			data, err := json.Marshal(found)
			if err != nil {
				return errors.Wrapf(err, "cannot marshal thumbnail line for file '%s' in object '%s'", found.Filename, obj.GetID())
			}
			if _, err := thumb.writer.Write(append(data, []byte("\n")...)); err != nil {
				return errors.Wrapf(err, "cannot write thumbnail line for file '%s' in object '%s'", found.Filename, obj.GetID())
			}
		}

	}
	if err := thumb.writer.Flush(); err != nil {
		thumb.logger.Error().Err(err).Msg("cannot flush thumbnail buffer")
	}
	if err := thumb.writer.Close(); err != nil {
		thumb.logger.Error().Err(err).Msg("cannot close thumbnail writer")
	}
	thumb.writer = nil
	buffer, ok := thumb.buffer[head.String()]
	if !ok {
		return nil
	}
	if err := ext.WriteJsonL(
		thumb.GetName(),
		obj,
		"thumbnail",
		buffer.Bytes(),
		thumb.ThumbnailConfig.Compress,
		thumb.StorageType,
		thumb.StorageName,
	); err != nil {
		return errors.Wrap(err, "cannot write jsonl")
	}

	return nil
}

func (thumb *Thumbnail) GetMetadata(sourceFS fs.FS, obj object.Object) (map[string]any, error) {
	var err error
	var result = map[string]any{}

	inventory := obj.GetInventory()
	manifest := inventory.GetManifest()
	/*
		path2digest := map[string]string{}
		for checksum, names := range manifest {
			for _, name := range names {
				path2digest[name] = checksum
			}
		}
	*/
	versions := inventory.GetVersions()
	for v := range versions.GetVersionNumbers() {
		var data []byte
		if buf, ok := thumb.buffer[v.String()]; ok && buf.Len() > 0 {
			//		if v == inventory.GetHead() && sl.buffer.Len() > 0 {
			// need a new reader on the buffer
			reader := brotli.NewReader(bytes.NewBuffer(buf.Bytes()))
			data, err = io.ReadAll(reader)
			if err != nil {
				return nil, errors.Wrapf(err, "cannot read buffer for '%s' '%s'", obj.GetID(), v)
			}
		} else {
			data, err = ext.ReadJsonL(thumb.GetName(), sourceFS, obj, v, "thumbnail", thumb.ThumbnailConfig.Compress, thumb.StorageType, thumb.StorageName)
			if err != nil {
				continue
				// return nil, errors.Wrapf(err, "cannot read jsonl for '%s' version '%s'", obj.GetID(), v)
			}
		}

		reader := bytes.NewReader(data)
		r := bufio.NewScanner(reader)
		r.Buffer(make([]byte, 128*1024), 16*1024*1024)
		r.Split(bufio.ScanLines)
		for r.Scan() {
			line := r.Text()
			var meta = ThumbnailResult{}
			if err := json.Unmarshal([]byte(line), &meta); err != nil {
				return nil, errors.Wrapf(err, "cannot unmarshal line from for '%s' %s - [%s]", obj.GetID(), v, line)
			}
			meta.SourceDigest = strings.ToLower(meta.SourceDigest) // paranoia
			meta.ThumbDigest = strings.ToLower(meta.ThumbDigest)   // paranoia
			meta.StorageType = thumb.StorageType

			// just to make sure, that we have a corresponding file in manifest

			if _, err := manifest.GetFiles(meta.SourceDigest); err != nil {
				return nil, errors.Errorf("cannot find checksum for file '%s' in object '%s'", meta.SourceDigest, obj.GetID())
			}

			if _, err := manifest.GetFiles(meta.ThumbDigest); err != nil {
				source := ""
				ver := inventory.GetVersions().GetVersion(inventory.GetHead())
				if ver == nil {
					return nil, errors.Wrapf(err, "cannot find latest version %s for file '%s' in object '%s'", inventory.GetHead(), meta.SourceDigest, obj.GetID())
				}
				externalFiles, err := ver.GetState().GetFiles(meta.SourceDigest)
				if err != nil {
					return nil, errors.Wrapf(err, "cannot find state file for file '%s' in object '%s'", meta.SourceDigest, obj.GetID())
				}
				if len(externalFiles) > 0 {
					source = externalFiles[0]
				}
				if meta.SourceName == nil {
					meta.SourceName = []string{}
				}
				meta.SourceName = append(meta.SourceName, source)
				result[meta.ThumbDigest] = meta
			}
			// old versions do not have a filename
			if meta.Filename == "" {
				meta.Filename = fmt.Sprintf("data/%s/%s/%s.%s", string([]rune(meta.SourceDigest)[0]), string([]rune(meta.SourceDigest)[1]), meta.SourceDigest, strings.ToLower(thumb.ThumbnailConfig.Ext))
			}
			switch strings.ToLower(thumb.StorageType) {
			case "area":
				areaPath, err := obj.GetExtensionManager().GetAreaPath(thumb.StorageName)
				if err != nil {
					return nil, errors.Wrapf(err, "cannot get area path for '%s'", thumb.StorageName)
				}
				meta.Filename = fmt.Sprintf("%s/%s", areaPath, meta.Filename)
			case "path":
				areaPath, err := obj.GetExtensionManager().GetAreaPath("content")
				if err != nil {
					return nil, errors.Wrapf(err, "cannot get area path for '%s'", thumb.StorageName)
				}
				if areaPath == "" {
					meta.Filename = fmt.Sprintf("%s/%s", thumb.StorageName, meta.Filename)
				} else {
					meta.Filename = fmt.Sprintf("%s/%s/%s", areaPath, thumb.StorageName, meta.Filename)
				}
			case "extension":
				//				meta.Filename = fmt.Sprintf("extension/%s", meta.Filename)
			default:
				return nil, errors.Errorf("unsupported storage type '%s'", thumb.StorageType)
			}

			meta.StorageType = thumb.StorageType
			result[meta.SourceDigest] = &meta
		}
		if err := r.Err(); err != nil {
			return nil, errors.Wrapf(err, "cannot scan lines for '%s' %s", obj.GetID(), v)
		}
	}
	return result, nil
}

// Autoconfig optimizes the thumbnail extension configuration based on available tools.
func (thumb *Thumbnail) Autoconfig(logger ocfllogger.OCFLLogger) (*extensiontypes.AutoconfigResult, error) {
	var zLog zLogger.ZLogger
	if logger != nil {
		zLog = logger.Logger()
	}
	mini, notices, err := autoconfigWithNotices(nil, map[string]string{}, zLog)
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

// InitConfig initializes the thumbnail extension configuration and scripts in the specified folder.
func (thumb *Thumbnail) InitConfig(scriptFolder string, logger ocfllogger.OCFLLogger) (*extensiontypes.AutoconfigResult, error) {
	var zLog zLogger.ZLogger
	if logger != nil {
		zLog = logger.Logger()
	}
	_, mini, notices, err := initConfigWithNotices(&ConfigThumbnail{Enabled: false}, scriptFolder, zLog)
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
func (thumb *Thumbnail) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

var (
	_ extensiontypes.Extension             = &Thumbnail{}
	_ extensiontypes.Autoconfigurable      = &Thumbnail{}
	_ extensiontypes.InitializableConfig   = &Thumbnail{}
	_ extensiontypes.DefaultConfigProvider = &Thumbnail{}
	_ object.ExtensionObjectChange         = &Thumbnail{}
	_ object.ExtensionMetadata             = &Thumbnail{}
)
