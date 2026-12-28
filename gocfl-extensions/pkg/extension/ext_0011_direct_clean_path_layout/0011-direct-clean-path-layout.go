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

// Package ext_0011_direct_clean_path_layout implementiert die OCFL-Erweiterung 0011-direct-clean-path-layout.
//
// Diese Erweiterung bietet ein direktes, bereinigtes Pfad-Layout.
package ext_0011_direct_clean_path_layout

import (
	"embed"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"hash"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	extensiontypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

const DirectCleanName = "0011-direct-clean-path-layout"

func init() {
	extension.RegisterExtensionStorageRoot(DirectCleanName, NewDirectClean, nil, &DirectCleanDoc)
	extension.RegisterExtensionObject(DirectCleanName, NewDirectClean, nil, &DirectCleanDoc)
}

const DirectCleanDescription = "Maps OCFL object identifiers to storage paths or as an object extension that maps logical paths to content paths. This is done by replacing or removing \"dangerous characters\" from names"

//go:embed 0011-direct-clean-path-layout.md
var DirectCleanDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

var directCleanRuleAll = regexp.MustCompile("[\u0000-\u001f\u007f\u0020\u0085\u00a0\u1680\u2000-\u200f\u2028\u2029\u202f\u205f\u3000\n\t*?:\\[\\]\"<>|(){}&'!\\;#@]")
var directCleanRuleWhitespace = regexp.MustCompile("[\u0009\u000a-\u000d\u0020\u0085\u00a0\u1680\u2000-\u200f\u2028\u2029\u202f\u205f\u3000]")
var directCleanRuleEqual = regexp.MustCompile("=(u[a-zA-Z0-9]{4})")
var directCleanRule15 = regexp.MustCompile("[\u0000-\u001F\u007F\n\r\t*?:\\[\\]\"<>|(){}&'!\\;#@]")
var directCleanRule246 = regexp.MustCompile("^[\\-~\u0009\u000a-\u000d\u0020\u0085\u00a0\u1680\u2000-\u200f\u2028\u2029\u202f\u205f\u3000]*(.*?)[\u0009\u000a-\u000d\u0020\u0085\u00a0\u1680\u2000-\u20a0\u2028\u2029\u202f\u205f\u3000]*$")
var directCleanRulePeriods = regexp.MustCompile("^\\.+$")

func NewDirectClean() (extensiontypes.Extension, error) {
	config := &DirectCleanConfig{
		Config:                      &extensiontypes.Config{ExtensionName: DirectCleanName},
		MaxPathnameLen:              32000,
		MaxPathSegmentLen:           127,
		FallbackDigestAlgorithm:     checksum.DigestSHA512,
		FallbackFolder:              "fallback",
		NumberOfFallbackTuples:      0,
		FallbackTupleSize:           0,
		ReplacementString:           "",
		WhitespaceReplacementString: "",
	}
	sl := &DirectClean{DirectCleanConfig: config}
	var err error
	if sl.hash, err = checksum.GetHash(config.FallbackDigestAlgorithm); err != nil {
		return nil, errors.Wrapf(err, "cannot get hash for %s", config.FallbackDigestAlgorithm)
	}
	return sl, nil
}

func encodeUTFCode(s string) string {
	return "=u" + strings.Trim(fmt.Sprintf("%U", []rune(s)), "U+[]")
}

type DirectCleanConfig struct {
	*extensiontypes.Config
	MaxPathnameLen              int                      `json:"maxPathnameLen"`
	MaxPathSegmentLen           int                      `json:"maxPathSegmentLen"`
	ReplacementString           string                   `json:"replacementString"`
	WhitespaceReplacementString string                   `json:"whitespaceReplacementString"`
	UTFEncode                   bool                     `json:"utfEncode"`
	FallbackDigestAlgorithm     checksum.DigestAlgorithm `json:"fallbackDigestAlgorithm"`
	FallbackFolder              string                   `json:"fallbackFolder"`
	NumberOfFallbackTuples      int                      `json:"numberOfFallbackTuples"`
	FallbackTupleSize           int                      `json:"fallbackTupleSize"`

	// compatibility with old config
	MaxFilenameLen     int `json:"maxFilenameLen,omitempty"`
	FallbackSubFolders int `json:"fallbackSubdirs,omitempty"`
}

type DirectClean struct {
	*DirectCleanConfig
	hash      hash.Hash
	hashMutex sync.Mutex
	logger    ocfllogger.OCFLLogger
}

func (sl *DirectClean) WithLogger(logger ocfllogger.OCFLLogger) extensiontypes.Extension {
	sl.logger = logger.With("extension", DirectCleanName)
	return sl
}

func (sl *DirectClean) Load(data jsontext.Value, _ fs.FS) error {
	if err := json.Unmarshal(data, sl.DirectCleanConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal DirectCleanConfig '%s'", string(data))
	}
	// compatibility with old config
	if sl.MaxFilenameLen > 0 && sl.MaxPathnameLen == 0 {
		sl.MaxPathnameLen = sl.MaxFilenameLen
		sl.MaxFilenameLen = 0
	}
	if sl.FallbackSubFolders > 0 && sl.NumberOfFallbackTuples == 0 {
		sl.NumberOfFallbackTuples = sl.FallbackSubFolders
		sl.FallbackSubFolders = 0
	}
	var err error
	// defaults
	if sl.MaxPathnameLen == 0 {
		sl.MaxPathnameLen = 32000
	}
	if sl.MaxPathSegmentLen == 0 {
		sl.MaxPathSegmentLen = 127
	}
	if sl.FallbackDigestAlgorithm == "" {
		sl.FallbackDigestAlgorithm = checksum.DigestSHA512
	}
	if sl.FallbackFolder == "" {
		sl.FallbackFolder = "fallback"
	}
	// prepare hash
	if sl.hash, err = checksum.GetHash(sl.FallbackDigestAlgorithm); err != nil {
		return errors.Wrapf(err, "hash %s not supported", sl.FallbackDigestAlgorithm)
	}
	return nil
}

func (sl *DirectClean) Terminate() error {
	return nil
}

func (sl *DirectClean) GetConfig() any {
	return sl.DirectCleanConfig
}

// interface Extension

func (sl *DirectClean) IsRegistered() bool {
	return true
}

func (sl *DirectClean) GetName() string { return DirectCleanName }

func (sl *DirectClean) SetParams(map[string]string) error {
	return nil
}

func (sl *DirectClean) WriteConfig(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot open config.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, sl.DirectCleanConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

func (sl *DirectClean) WriteLayout(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "ocfl_layout.json")
	if err != nil {
		return errors.Wrap(err, "cannot open ocfl_layout.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, struct {
		Extension   string `json:"extension"`
		Description string `json:"description"`
	}{
		Extension:   DirectCleanName,
		Description: DirectCleanDescription,
	}, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

// BuildStorageRootPath builds the storage root path for the given id.
func (sl *DirectClean) BuildStorageRootPath(_ storageroot.StorageRoot, id string) (string, error) {
	return sl.build(id)
}

func (sl *DirectClean) BuildObjectManifestPath(originalPath string, _ string) (string, error) {
	return sl.build(originalPath)
}

func (sl *DirectClean) fallback(fname string) (string, error) {
	// internal mutex for reusing the hash object
	sl.hashMutex.Lock()

	// reset hash function
	sl.hash.Reset()
	// add path
	if _, err := sl.hash.Write([]byte(fname)); err != nil {
		sl.hashMutex.Unlock()
		return "", errors.Wrapf(err, "cannot hash path '%s'", fname)
	}
	sl.hashMutex.Unlock()

	// get digest and encode it
	digestString := hex.EncodeToString(sl.hash.Sum(nil))

	// check whether digest fits in filename length
	parts := len(digestString) / sl.MaxPathSegmentLen
	rest := len(digestString) % sl.MaxPathSegmentLen
	if rest > 0 {
		parts++
	}
	// cut the digest if it's too long for filename length
	result := ""
	for i := 0; i < parts; i++ {
		result = filepath.Join(result, digestString[i*sl.MaxPathSegmentLen:min((i+1)*sl.MaxPathSegmentLen, len(digestString))])
	}

	// add all necessary subfolders
	for i := 0; i < sl.NumberOfFallbackTuples; i++ {
		// paranoia, but safe
		result = filepath.Join(string(([]rune(digestString))[sl.NumberOfFallbackTuples-i-1:sl.NumberOfFallbackTuples-i-1+sl.FallbackTupleSize]), result)
	}
	result = strings.TrimLeft(filepath.ToSlash(filepath.Clean(filepath.Join(sl.FallbackFolder, result))), "/")
	if len(result) > sl.MaxPathnameLen {
		return result, errors.Errorf("result has length of %d which is more than max allowed length of %d", len(result), sl.MaxPathnameLen)
	}
	return result, nil
}

func (sl *DirectClean) build(fname string) (string, error) {

	fname = strings.ToValidUTF8(fname, sl.ReplacementString)

	names := strings.Split(fname, "/")
	var result []string

	for _, n := range names {
		if len(n) == 0 {
			continue
		}
		if sl.UTFEncode {
			n = directCleanRuleEqual.ReplaceAllString(n, "=u003D$1")
			n = directCleanRuleAll.ReplaceAllStringFunc(n, encodeUTFCode)
			if n[0] == '~' || directCleanRulePeriods.MatchString(n) {
				n = encodeUTFCode(string(n[0])) + n[1:]
			}
		} else {
			n = directCleanRuleWhitespace.ReplaceAllString(n, sl.WhitespaceReplacementString)
			n = directCleanRule15.ReplaceAllString(n, sl.ReplacementString)
			n = directCleanRule246.ReplaceAllString(n, "$1")
			if directCleanRulePeriods.MatchString(n) {
				n = sl.ReplacementString + n[1:]
			}
		}

		lenN := len(n)
		if lenN > sl.MaxPathSegmentLen {
			return sl.fallback(fname)
			//return "", errors.Wrapf(directCleanErrFilenameTooLong, "filename: %s", n)
		}

		if lenN > 0 {
			result = append(result, n)
		}
	}

	fname = strings.Join(result, "/")

	if len(fname) > sl.MaxPathnameLen {
		return sl.fallback(fname)
		//return "", errors.Wrapf(directCleanErrPathnameTooLong, "pathname: %s", fname)
	}

	return fname, nil
}

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (sl *DirectClean) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

// check interface satisfaction
var (
	_ extensiontypes.Extension             = &DirectClean{}
	_ storageroot.ExtensionStorageRootPath = &DirectClean{}
	_ object.ExtensionObjectContentPath    = &DirectClean{}
	_ extensiontypes.DefaultConfigProvider = &DirectClean{}
)
