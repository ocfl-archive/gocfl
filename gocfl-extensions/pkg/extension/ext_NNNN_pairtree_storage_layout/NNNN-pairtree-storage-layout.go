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

// Package ext_NNNN_pairtree_storage_layout implementiert die OCFL-Erweiterung NNNN-pairtree-storage-layout.
//
// Diese Erweiterung bietet ein Pairtree-Speicherlayout.
package ext_NNNN_pairtree_storage_layout

import (
	"embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"hash"
	"io/fs"
	"slices"

	"math"
	"strings"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	extensiontypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_0002_flat_direct_storage_layout"
)

const StorageLayoutPairTreeName = "NNNN-pairtree-storage-layout"

var StorageLayoutPairTreeDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

func init() {
	extension.RegisterExtensionStorageRoot(StorageLayoutPairTreeName, NewStorageLayoutPairTree, nil, &StorageLayoutPairTreeDoc)
}

/*
	https://pythonhosted.org/Pairtree/pairtree.pairtree_client.PairtreeStorageClient-class.html
*/

var rareChars = []rune{'"', '*', '+', 'c', '<', '=', '>', '?', '^', '|'}

var convert = map[rune]rune{
	'/': '=',
	':': '+',
	'.': ',',
}

type StorageLayoutPairTree struct {
	*StorageLayoutPairTreeConfig
	hash   hash.Hash
	logger ocfllogger.OCFLLogger
}

func (sl *StorageLayoutPairTree) WithLogger(logger ocfllogger.OCFLLogger) extensiontypes.Extension {
	sl.logger = logger.With("extension", StorageLayoutPairTreeName)
	return sl
}

func (sl *StorageLayoutPairTree) Load(data jsontext.Value, _ fs.FS) error {
	if err := json.Unmarshal(data, sl.StorageLayoutPairTreeConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal StorageLayoutPairTreeConfig '%s'", string(data))
	}
	var err error
	if sl.hash, err = checksum.GetHash(checksum.DigestAlgorithm(sl.DigestAlgorithm)); err != nil {
		return errors.Wrapf(err, "hash'%s'not found", sl.DigestAlgorithm)
	}
	return nil
}

func (sl *StorageLayoutPairTree) Terminate() error {
	return nil
}

func (sl *StorageLayoutPairTree) GetConfig() any {
	return sl.StorageLayoutPairTreeConfig
}

func (sl *StorageLayoutPairTree) GetFS() fs.FS {
	return nil
}

func (sl *StorageLayoutPairTree) IsRegistered() bool {
	return false
}

func (sl *StorageLayoutPairTree) WriteLayout(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "ocfl_layout.json")
	if err != nil {
		return errors.Wrap(err, "cannot open ocfl_layout.json")
	}
	defer func(configWriter writefs.FileWrite) {
		err := configWriter.Close()
		if err != nil {

		}
	}(configWriter)
	if err := json.MarshalWrite(configWriter, struct {
		Extension   string `json:"extension"`
		Description string `json:"description"`
	}{
		Extension:   ext_0002_flat_direct_storage_layout.StorageLayoutFlatDirectName,
		Description: ext_0002_flat_direct_storage_layout.StorageLayoutFlatDirectDescription,
	}, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

func (sl *StorageLayoutPairTree) SetFS(_ fs.FS, _ bool) {}

type StorageLayoutPairTreeConfig struct {
	*extensiontypes.Config
	UriBase         string `json:"uriBase"`
	StoreDir        string `json:"storeDir"`
	ShortyLength    int    `json:"shortyLength"`
	DigestAlgorithm string `json:"digestAlgorithm"`
}

func NewStorageLayoutPairTree() (extensiontypes.Extension, error) {
	config := &StorageLayoutPairTreeConfig{
		Config:          &extensiontypes.Config{ExtensionName: StorageLayoutPairTreeName},
		ShortyLength:    2,
		DigestAlgorithm: string(checksum.DigestSHA512),
	}
	sl := &StorageLayoutPairTree{
		StorageLayoutPairTreeConfig: config,
	}
	return sl, nil
}

func (sl *StorageLayoutPairTree) IsObjectExtension() bool      { return false }
func (sl *StorageLayoutPairTree) IsStorageRootExtension() bool { return true }
func (sl *StorageLayoutPairTree) GetName() string              { return StorageLayoutPairTreeName }

func (sl *StorageLayoutPairTree) SetParams(map[string]string) error {
	return nil
}

func (sl *StorageLayoutPairTree) WriteConfig(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot open config.json")
	}
	defer func(configWriter writefs.FileWrite) {
		err := configWriter.Close()
		if err != nil {

		}
	}(configWriter)
	if err := json.MarshalWrite(configWriter, sl.StorageLayoutPairTreeConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

func (sl *StorageLayoutPairTree) BuildStorageRootPath(_ storageroot.StorageRoot, id string) (string, error) {
	id = sl.idEncode(id)
	var dirparts []string
	numParts := int(math.Ceil(float64(len(id)) / float64(sl.ShortyLength)))
	for i := range numParts {
		left := i * sl.ShortyLength
		right := min((i+1)*sl.ShortyLength, len(id))
		dirparts = append(dirparts, id[left:right])
	}
	return strings.Join(dirparts, "/"), nil
}

func (sl *StorageLayoutPairTree) idEncode(str string) string {
	var result []rune
	for _, c := range []rune(str) {
		isVisible := 0x21 <= c && c <= 0x7e
		if isVisible {
			if slices.Contains(rareChars, c) {
				isVisible = false
			}
		}
		if isVisible {
			result = append(result, c)
		} else {
			result = append(result, '^')
			result = append(result, []rune(fmt.Sprintf("%x", c))...)
		}
	}
	str = string(result)
	result = []rune{}
	for _, c := range []rune(str) {
		doConvert := false
		for src, dest := range convert {
			if src == c {
				doConvert = true
				result = append(result, dest)
				break
			}
		}
		if !doConvert {
			result = append(result, c)
		}
	}
	return string(result)
}

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (sl *StorageLayoutPairTree) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

// check interface satisfaction
var (
	_ extensiontypes.Extension             = &StorageLayoutPairTree{}
	_ extensiontypes.DefaultConfigProvider = &StorageLayoutPairTree{}
	_ storageroot.ExtensionStorageRootPath = &StorageLayoutPairTree{}
)
