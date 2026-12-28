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

// Package ext_0009_digest_algorithms implementiert die OCFL-Erweiterung 0009-digest-algorithms.
//
// Diese Erweiterung bietet ein kontrolliertes Vokabular von Digest-Algorithmus-Namen.
package ext_0009_digest_algorithms

import (
	"embed"
	"io/fs"

	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_0001_digest_algorithms"
)

const DigestAlgorithmsName = "0009-digest-algorithms"

//go:embed 0009-digest-algorithms.md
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
	checksum.DigestBlake2b512,
	checksum.DigestMD5,
	checksum.DigestSHA512,
	checksum.DigestSHA256,
	checksum.DigestSHA1,
	checksum.DigestSize,
}

func NewDigestAlgorithms() (extension.Extension, error) {
	var config = &ext_0001_digest_algorithms.DigestAlgorithmsConfig{
		Config: &extension.Config{
			ExtensionName: DigestAlgorithmsName,
		},
	}
	sl := &DigestAlgorithms{
		&ext_0001_digest_algorithms.DigestAlgorithms{DigestAlgorithmsConfig: config},
	}
	return sl, nil
}

type DigestAlgorithms struct {
	*ext_0001_digest_algorithms.DigestAlgorithms
}

func (sl *DigestAlgorithms) WithLogger(logger ocfllogger.OCFLLogger) extension.Extension {
	sl.DigestAlgorithms.WithLogger(logger)
	return sl
}

func (sl *DigestAlgorithms) IsRegistered() bool {
	return true
}

func (sl *DigestAlgorithms) GetFixityDigests() []checksum.DigestAlgorithm {
	return algorithms
}

func (sl *DigestAlgorithms) GetName() string { return DigestAlgorithmsName }

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (sl *DigestAlgorithms) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

// check interface satisfaction
var (
	_ extension.Extension             = &DigestAlgorithms{}
	_ object.ExtensionFixityDigest    = &DigestAlgorithms{}
	_ extension.DefaultConfigProvider = &DigestAlgorithms{}
)
