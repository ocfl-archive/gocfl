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

package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/je4/utils/v2/pkg/stashconfig"
	"github.com/ocfl-archive/filesystem/pkg/vfsrw"
	"github.com/ocfl-archive/gocfl/gocfl-cli/v4/internal"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/util"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_migration"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_thumbnail"
	"github.com/ocfl-archive/indexer/v3/pkg/indexer"
	"go.ub.unibas.ch/config/pkg/loader"
	"go.ub.unibas.ch/config/pkg/types"
)

//const DefaultPath = "~/.gocfl/gocfl.toml"

var DefaultPath = []string{"~/.gocfl/gocfl.toml", "/etc/gocfl.toml", "/opt/gocfl/gocfl.toml"}

// DefaultConfigFolders returns the unique parent directories of DefaultPath
// with leading ~ resolved via util.Fullpath.
func DefaultConfigFolders() []string {
	folders := make([]string, 0, len(DefaultPath))
	for _, def := range DefaultPath {
		full, err := util.Fullpath(def)
		if err != nil {
			continue
		}
		dir := filepath.ToSlash(filepath.Dir(full))
		if !slices.Contains(folders, dir) {
			folders = append(folders, dir)
		}
	}
	return folders
}

type InitConfig struct {
	OCFLVersion                string                   `toml:"ocflversion"`
	StorageRootExtensionFolder types.Path               `toml:"storagerootextensions"`
	Digest                     checksum.DigestAlgorithm `toml:"digest"`
}

type AddConfig struct {
	Deduplicate           bool                     `toml:"deduplicate"`
	NoCompress            bool                     `toml:"nocompress"`
	ObjectExtensionFolder types.Path               `toml:"objectextensions"`
	User                  *UserConfig              `toml:"user"`
	Digest                checksum.DigestAlgorithm `toml:"digest"`
	Fixity                []string                 `toml:"fixity"`
	Message               string                   `toml:"message"`
}

type UpdateConfig struct {
	Deduplicate bool                     `toml:"deduplicate"`
	NoCompress  bool                     `toml:"nocompress"`
	User        *UserConfig              `toml:"user"`
	Echo        bool                     `toml:"echo"`
	Message     string                   `toml:"message"`
	Digest      checksum.DigestAlgorithm `toml:"digest"`
}

type AESConfig struct {
	Enabled      bool            `toml:"enabled"`
	Key          types.EnvString `toml:"key"`
	KeepassFile  types.Path      `toml:"keepassfile"`
	KeepassEntry types.EnvString `toml:"keepassentry"`
	KeepassKey   types.EnvString `toml:"keepasskey"`
	IV           types.EnvString `toml:"iv"`
}

type DisplayConfig struct {
	Addr        string     `toml:"addr"`
	AddrExt     string     `toml:"addrext"`
	CertFile    types.Path `toml:"certfile"`
	KeyFile     types.Path `toml:"keyfile"`
	Templates   types.Path `toml:"templates"`
	Obfuscate   bool       `toml:"obfuscate"`
	Report      types.Path `toml:"report"`
	Id          string     `toml:"id"`
	ReportAreas []string   `toml:"reportareas"`
}
type ExtractConfig struct {
	Manifest   bool       `toml:"manifest"`
	Version    string     `toml:"version"`
	ObjectPath types.Path `toml:"objectpath"`
	ObjectID   string     `toml:"objectid"`
	Area       string     `toml:"area"`
}

type ValidateConfig struct {
	ObjectPath types.Path `toml:"objectpath"`
	ObjectID   string     `toml:"objectid"`
}

type ExtractMetaConfig struct {
	Version    string     `toml:"version"`
	Format     string     `toml:"format"`
	Output     string     `toml:"output"`
	ObjectPath types.Path `toml:"objectpath"`
	ObjectID   string     `toml:"objectid"`
	Obfuscate  bool       `toml:"obfuscate"`
}

type StatConfig struct {
	Info       []string   `toml:"info"`
	ObjectPath types.Path `toml:"objectpath"`
	ObjectID   string     `toml:"objectid"`
}

type TestConfig struct {
	FixturePath types.Path `toml:"fixturepath"`
	ObjectPath  types.Path `toml:"objectpath"`
}

type UserConfig struct {
	Name    string `toml:"name"`
	Address string `toml:"address"`
}

type S3Config struct {
	Endpoint    types.EnvString `toml:"endpoint"`
	AccessKeyID types.EnvString `toml:"accesskeyid"`
	AccessKey   types.EnvString `toml:"accesskey"`
	Region      types.EnvString `toml:"region"`
}

type InitConfigConfig struct {
	ConfigFolder    string `toml:"configfolder"`
	TOMLFile        string `toml:"tomlfile"`
	ExtensionFolder string `toml:"extensionfolder"`
	ScriptFolder    string `toml:"scriptfolder"`
	FullConfig      bool   `toml:"fullconfig"`
	Extensions      bool   `toml:"extensions"`
	Scripts         bool   `toml:"scripts"`
}

type DefaultExtensionsConfig struct {
	StorageRoot []string `toml:"storageroot"`
	Object      []string `toml:"object"`
}

type GOCFLConfig struct {
	LazyExtensionConfig bool                                `toml:"lazyextensionconfig" json:"lazyextensionconfig,omitempty"`
	ErrorTemplate       string                              `toml:"errortemplate"`
	ErrorConfig         string                              `toml:"errorconfig"`
	AccessLog           string                              `toml:"accesslog"`
	Autoconfig          bool                                `toml:"autoconfig"`
	Extension           map[string]map[string]string        `toml:"extension"`
	DefaultExtensions   DefaultExtensionsConfig             `toml:"defaultextensions"`
	Indexer             *indexer.Config                     `toml:"indexer"`
	Thumbnail           *ext_NNNN_thumbnail.ConfigThumbnail `toml:"thumbnail"`
	Migration           ext_NNNN_migration.ConfigMigration  `toml:"migration"`
	AES                 AESConfig                           `toml:"aes"`
	Init                InitConfig                          `toml:"init"`
	Add                 AddConfig                           `toml:"add"`
	Update              UpdateConfig                        `toml:"update"`
	Display             DisplayConfig                       `toml:"display"`
	Extract             ExtractConfig                       `toml:"extract"`
	ExtractMeta         ExtractMetaConfig                   `toml:"extractmeta"`
	Stat                StatConfig                          `toml:"stat"`
	Test                TestConfig                          `toml:"test"`
	Validate            ValidateConfig                      `toml:"validate"`
	InitConfig          InitConfigConfig                    `toml:"initconfig"`
	S3                  S3Config                            `toml:"s3"`
	DefaultArea         string                              `toml:"defaultarea"`
	VFS                 vfsrw.Config                        `toml:"vfs"`
	Log                 stashconfig.Config                  `toml:"log"`
}

func LoadGOCFLConfig(filename string) (*GOCFLConfig, error) {
	return LoadGOCFLConfigWithProfile(filename, "")
}

func LoadGOCFLConfigWithProfile(filename, profile string) (*GOCFLConfig, error) {
	if filename == "" {
		for _, def := range DefaultPath {
			full, err := util.Fullpath(def)
			if err == nil {
				if _, err := os.Stat(full); err == nil {
					filename = full
					break
				}
			}
		}
	} else {
		var err error
		filename, err = util.Fullpath(filename)
		if err != nil {
			return nil, errors.Wrapf(err, "error getting fullpath for '%s'", filename)
		}
	}

	initial := GOCFLConfig{
		Indexer:   indexer.GetDefaultConfig(),
		Thumbnail: &ext_NNNN_thumbnail.ConfigThumbnail{},
	}

	baseLoader := loader.New[GOCFLConfig]().
		WithDefault(initial).
		WithEmbed(internal.FS, "base.toml")

	var profileData []byte
	if profile != "" {
		var err error
		profileData, err = LoadProfileBytes(profile)
		if err != nil {
			return nil, err
		}
		baseLoader = baseLoader.WithOverrideBytes(profileData, loader.FormatTOML)
	}

	conf, err := baseLoader.Load()
	if err != nil {
		return nil, errors.Wrapf(err, "error loading GOCFL configuration (profile '%s')", profile)
	}

	if filename != "" {
		if profile != "" {
			configData, err := os.ReadFile(filename)
			if err != nil {
				return nil, errors.Wrapf(err, "error reading GOCFL configuration from '%s'", filename)
			}
			conflicts, err := findOverlappingTOMLKeys(profileData, configData)
			if err != nil {
				return nil, errors.Wrapf(err, "error checking profile '%s' conflicts with '%s'", profile, filename)
			}
			if len(conflicts) > 0 {
				return nil, errors.Errorf(
					"profile '%s' would be overridden by external config file '%s' (conflicting keys: %s)",
					profile,
					filename,
					strings.Join(conflicts, ", "),
				)
			}
		}

		conf, err = loader.New[GOCFLConfig]().
			WithTarget(conf).
			WithConfigFile(filename).
			Load()
		if err != nil {
			return nil, errors.Wrapf(err, "error loading GOCFL configuration from '%s'", filename)
		}
	}

	return conf, nil
}
