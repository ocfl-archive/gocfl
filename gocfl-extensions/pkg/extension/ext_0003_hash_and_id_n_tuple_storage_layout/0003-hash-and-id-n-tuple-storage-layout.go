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

// Package ext_0003_hash_and_id_n_tuple_storage_layout implementiert die OCFL-Erweiterung 0003-hash-and-id-n-tuple-storage-layout.
//
// Diese Erweiterung bietet ein Speicherlayout, das auf Hashes und ID-n-Tupeln basiert.
package ext_0003_hash_and_id_n_tuple_storage_layout

import (
	"embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io/fs"

	"hash"
	"strings"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

const StorageLayoutHashAndIdNTupleName = "0003-hash-and-id-n-tuple-storage-layout"
const StorageLayoutHashAndIdNTupleDescription = "Hashed Truncated N-tuple Trees with Object ID Encapsulating Directory for OCFL Storage Hierarchies"

//go:embed 0003-hash-and-id-n-tuple-storage-layout.md
var StorageLayoutHashAndIdNTupleDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

func init() {
	extension.RegisterExtensionStorageRoot(StorageLayoutHashAndIdNTupleName, NewStorageLayoutHashAndIdNTuple, nil, &StorageLayoutHashAndIdNTupleDoc)
}

func NewStorageLayoutHashAndIdNTuple() (extension.Extension, error) {
	config := &StorageLayoutHashAndIdNTupleConfig{
		Config:          &extension.Config{ExtensionName: StorageLayoutHashAndIdNTupleName},
		DigestAlgorithm: string(checksum.DigestSHA512),
		TupleSize:       0,
		NumberOfTuples:  0,
	}
	sl := &StorageLayoutHashAndIdNTuple{StorageLayoutHashAndIdNTupleConfig: config}
	var err error
	if sl.hash, err = checksum.GetHash(checksum.DigestAlgorithm(config.DigestAlgorithm)); err != nil {
		return nil, errors.Wrapf(err, "cannot get hash for %s", config.DigestAlgorithm)
	}
	return sl, nil
}

func (sl *StorageLayoutHashAndIdNTuple) WithLogger(logger ocfllogger.OCFLLogger) extension.Extension {
	sl.logger = logger.With("extension", StorageLayoutHashAndIdNTupleName)
	return sl
}

func (sl *StorageLayoutHashAndIdNTuple) Load(data jsontext.Value, _ fs.FS) error {
	if err := json.Unmarshal(data, sl.StorageLayoutHashAndIdNTupleConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal StorageLayoutHashAndIdNTupleConfig '%s'", string(data))
	}
	if sl.NumberOfTuples > 32 {
		sl.NumberOfTuples = 32
	}
	if sl.TupleSize > 32 {
		sl.TupleSize = 32
	}
	if sl.TupleSize == 0 || sl.NumberOfTuples == 0 {
		sl.NumberOfTuples = 0
		sl.TupleSize = 0
	}
	if h, err2 := checksum.GetHash(checksum.DigestAlgorithm(sl.DigestAlgorithm)); err2 != nil {
		return errors.Wrapf(err2, "invalid hash %s", sl.DigestAlgorithm)
	} else {
		sl.hash = h
	}
	return nil
}

type StorageLayoutHashAndIdNTupleConfig struct {
	*extension.Config
	DigestAlgorithm string `json:"digestAlgorithm"`
	TupleSize       int    `json:"tupleSize"`
	NumberOfTuples  int    `json:"numberOfTuples"`
}

type StorageLayoutHashAndIdNTuple struct {
	*StorageLayoutHashAndIdNTupleConfig
	hash   hash.Hash
	logger ocfllogger.OCFLLogger
}

func (sl *StorageLayoutHashAndIdNTuple) Terminate() error {
	return nil
}

func (sl *StorageLayoutHashAndIdNTuple) GetConfig() any {
	return sl.StorageLayoutHashAndIdNTupleConfig
}

func (sl *StorageLayoutHashAndIdNTuple) IsRegistered() bool {
	return true
}

func (sl *StorageLayoutHashAndIdNTuple) GetName() string {
	return StorageLayoutHashAndIdNTupleName
}

func (sl *StorageLayoutHashAndIdNTuple) SetParams(map[string]string) error {
	return nil
}

func (sl *StorageLayoutHashAndIdNTuple) WriteConfig(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot open config.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, sl.StorageLayoutHashAndIdNTupleConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

func escape(str string) string {
	var result []byte
	for _, c := range []byte(str) {
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '-' || c == '_' {
			result = append(result, c)
			continue
		}
		result = append(result, '%')
		result = append(result, fmt.Sprintf("%x", c)...)
	}
	return string(result)
}

func (sl *StorageLayoutHashAndIdNTuple) BuildStorageRootPath(_ storageroot.StorageRoot, id string) (string, error) {
	path := escape(id)
	sl.hash.Reset()
	if _, err := sl.hash.Write([]byte(id)); err != nil {
		return "", errors.Wrapf(err, "cannot hash %s", id)
	}
	digestBytes := sl.hash.Sum(nil)
	digest := fmt.Sprintf("%x", digestBytes)
	if len(digest) < sl.TupleSize*sl.NumberOfTuples {
		return "", errors.New(fmt.Sprintf("digest %s to short for %v tuples of %v chars", sl.DigestAlgorithm, sl.NumberOfTuples, sl.TupleSize))
	}
	var dirparts []string
	for i := 0; i < sl.NumberOfTuples; i++ {
		dirparts = append(dirparts, digest[i*sl.TupleSize:(i+1)*sl.TupleSize])
	}
	if len(path) > 100 {
		path = string([]rune(path)[0:100])
		path += "-" + digest
	}
	dirparts = append(dirparts, path)
	return strings.Join(dirparts, "/"), nil
}

func (sl *StorageLayoutHashAndIdNTuple) WriteLayout(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "ocfl_layout.json")
	if err != nil {
		return errors.Wrap(err, "cannot open ocfl_layout.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, struct {
		Extension   string `json:"extension"`
		Description string `json:"description"`
	}{
		Extension:   StorageLayoutHashAndIdNTupleName,
		Description: StorageLayoutHashAndIdNTupleDescription,
	}, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (sl *StorageLayoutHashAndIdNTuple) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

// check interface satisfaction
var (
	_ extension.Extension                  = &StorageLayoutHashAndIdNTuple{}
	_ extension.DefaultConfigProvider      = &StorageLayoutHashAndIdNTuple{}
	_ storageroot.ExtensionStorageRootPath = &StorageLayoutHashAndIdNTuple{}
)
