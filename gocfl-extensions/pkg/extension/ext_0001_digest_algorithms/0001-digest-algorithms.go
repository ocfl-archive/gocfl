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

// Package ext_0001_digest_algorithms implementiert die OCFL-Erweiterung 0001-digest-algorithms.
//
// Diese Erweiterung bietet ein kontrolliertes Vokabular von Digest-Algorithmus-Namen,
// die zur Angabe des jeweiligen Algorithmus in Fixity-Blöcken von OCFL-Objekten verwendet werden können.
package ext_0001_digest_algorithms

import (
	"embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io/fs"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

const DigestAlgorithmsName = "0001-digest-algorithms"

//go:embed 0001-digest-algorithms.md
var DigestAlgorithmsDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

func init() {
	extension.RegisterExtensionStorageRoot(DigestAlgorithmsName, NewDigestAlgorithms, nil, &DigestAlgorithmsDoc)
	extension.RegisterExtensionObject(DigestAlgorithmsName, NewDigestAlgorithms, nil, &DigestAlgorithmsDoc)
}

var algorithms = []checksum.DigestAlgorithm{
	checksum.DigestBlake2b160,
	checksum.DigestBlake2b256,
	checksum.DigestBlake2b384,
	//	checksum.DigestBlake2b512,
	//	checksum.DigestMD5,
	checksum.DigestSHA512,
	checksum.DigestSHA256,
	//	checksum.DigestSHA1,
}

func NewDigestAlgorithms() (extension.Extension, error) {
	var config = &DigestAlgorithmsConfig{
		Config: &extension.Config{
			ExtensionName: DigestAlgorithmsName,
		},
	}
	sl := &DigestAlgorithms{
		DigestAlgorithmsConfig: config,
	}
	return sl, nil
}

type DigestAlgorithmsConfig struct {
	*extension.Config
}
type DigestAlgorithms struct {
	*DigestAlgorithmsConfig
	logger ocfllogger.OCFLLogger
}

func (sl *DigestAlgorithms) WithLogger(logger ocfllogger.OCFLLogger) extension.Extension {
	sl.logger = logger.With("extension", DigestAlgorithmsName)
	return sl
}

func (sl *DigestAlgorithms) Load(data jsontext.Value, _ fs.FS) error {
	if err := json.Unmarshal(data, sl.DigestAlgorithmsConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal DigestAlgorithmsConfig0001 '%s'", string(data))
	}
	return nil
}

func (sl *DigestAlgorithms) Terminate() error {
	return nil
}

func (sl *DigestAlgorithms) GetConfig() any {
	return sl.DigestAlgorithmsConfig
}

func (sl *DigestAlgorithms) IsRegistered() bool {
	return true
}

func (sl *DigestAlgorithms) GetFixityDigests() []checksum.DigestAlgorithm {
	return algorithms
}

func (sl *DigestAlgorithms) GetName() string { return DigestAlgorithmsName }

func (sl *DigestAlgorithms) SetParams(map[string]string) error {
	return nil
}

func (sl *DigestAlgorithms) WriteConfig(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot open config.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, sl.DigestAlgorithmsConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (sl *DigestAlgorithms) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

// check interface satisfaction
var (
	_ extension.Extension             = &DigestAlgorithms{}
	_ extension.DefaultConfigProvider = &DigestAlgorithms{}
	_ object.ExtensionFixityDigest    = &DigestAlgorithms{}
)
