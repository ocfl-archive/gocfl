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

// Package ext_NNNN_uri_direct_storage_layout implements the OCFL community extension NNNN-uri-direct-storage-layout.
//
// This extension provides a transparent OCFL storage layout for objects whose identifiers are URIs.
// The parts of each identifier are mapped directly to a multi-level directory path under the OCFL storage root,
// ensuring the storage hierarchy mirrors the structure of the URI identifiers while preventing object nesting.
package ext_NNNN_uri_direct_storage_layout

import (
	"embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"unicode/utf8"

	"emperror.dev/errors"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	extensiontypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	"golang.org/x/text/unicode/norm"
)

// StorageLayoutURIDirectName is the official name of this extension.
const StorageLayoutURIDirectName = "NNNN-uri-direct-storage-layout"

// StorageLayoutURIDirectDescription is the human-readable description of this extension.
const StorageLayoutURIDirectDescription = "URI direct storage layout"

// DefaultSuffix is the default suffix appended to the mapped path to mark the object root.
const DefaultSuffix = "/__object__"

// StorageLayoutURIDirectDoc embeds the markdown specification of the extension.
//
//go:embed NNNN-uri-direct-storage-layout.md
var StorageLayoutURIDirectDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

func init() {
	extensiontypes.RegisterExtensionStorageRoot(StorageLayoutURIDirectName, NewStorageLayoutURIDirect, nil, &StorageLayoutURIDirectDoc)
}

// validateSuffix validates the suffix against the extension specification constraints:
// - MUST NOT be empty.
// - MUST be either '/' followed by a name, or a name alone.
// - The name MUST NOT be empty, MUST use only [A-Za-z0-9._-], and MUST NOT end with '.'.
// - After a leading '/', the name MUST NOT start with '.'.
func validateSuffix(suffix string) error {
	if suffix == "" {
		return errors.New("suffix must not be empty")
	}
	hasLeadingSlash := false
	name := suffix
	if strings.HasPrefix(suffix, "/") {
		hasLeadingSlash = true
		name = suffix[1:]
	}
	if name == "" {
		return errors.New("suffix name must not be empty")
	}
	if hasLeadingSlash && strings.HasPrefix(name, ".") {
		return errors.New("suffix name after leading '/' must not start with '.'")
	}
	if strings.HasSuffix(name, ".") {
		return errors.New("suffix name must not end with '.'")
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		isAllowed := (c >= 'A' && c <= 'Z') ||
			(c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') ||
			c == '.' || c == '_' || c == '-'
		if !isAllowed {
			return errors.Errorf("suffix name contains invalid character '%c'", c)
		}
	}
	return nil
}

// toLowerASCII converts ASCII uppercase letters [A-Z] to lowercase without modifying other bytes.
func toLowerASCII(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b.WriteByte(c)
	}
	return b.String()
}

// hexVal converts an ASCII hexadecimal character into its byte value (0-15).
func hexVal(c byte) byte {
	if c >= '0' && c <= '9' {
		return c - '0'
	}
	if c >= 'A' && c <= 'F' {
		return c - 'A' + 10
	}
	return 0
}

// StorageLayoutURIDirectConfig represents the serialized configuration of the URI direct storage layout.
type StorageLayoutURIDirectConfig struct {
	*extensiontypes.Config
	// Suffix is appended to the path mapped from the URI identifier to form the object root path.
	// Default is "/__object__".
	Suffix string `json:"suffix"`
}

// StorageLayoutURIDirect implements the ExtensionStorageRootPath interface for mapping URI identifiers to storage paths.
type StorageLayoutURIDirect struct {
	*StorageLayoutURIDirectConfig
	logger ocfllogger.OCFLLogger
}

// NewStorageLayoutURIDirect creates a new URI direct storage layout extension instance with default configuration.
func NewStorageLayoutURIDirect() (extensiontypes.Extension, error) {
	config := &StorageLayoutURIDirectConfig{
		Config: &extensiontypes.Config{
			ExtensionName: StorageLayoutURIDirectName,
		},
		Suffix: DefaultSuffix,
	}
	sl := &StorageLayoutURIDirect{
		StorageLayoutURIDirectConfig: config,
	}
	return sl, nil
}

// WithLogger sets the logger for the extension instance.
func (sl *StorageLayoutURIDirect) WithLogger(logger ocfllogger.OCFLLogger) extensiontypes.Extension {
	sl.logger = logger.With("extension", StorageLayoutURIDirectName)
	return sl
}

// Load deserializes the extension configuration from raw JSON data and validates the configured suffix.
func (sl *StorageLayoutURIDirect) Load(data jsontext.Value, _ fs.FS) error {
	if err := json.Unmarshal(data, sl.StorageLayoutURIDirectConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal StorageLayoutURIDirectConfig '%s'", string(data))
	}
	if sl.Suffix == "" {
		sl.Suffix = DefaultSuffix
	}
	if err := validateSuffix(sl.Suffix); err != nil {
		return errors.Wrapf(err, "invalid suffix '%s'", sl.Suffix)
	}
	return nil
}

// Terminate closes and cleans up any resources held by the extension.
func (sl *StorageLayoutURIDirect) Terminate() error {
	return nil
}

// GetConfig returns the configuration object of the extension.
func (sl *StorageLayoutURIDirect) GetConfig() any {
	return sl.StorageLayoutURIDirectConfig
}

// IsRegistered returns false since NNNN-uri-direct-storage-layout is currently a community extension.
func (sl *StorageLayoutURIDirect) IsRegistered() bool {
	return false
}

// Stat emits statistical layout information (no-op for direct path layouts).
func (sl *StorageLayoutURIDirect) Stat(_ io.Writer, _ []object.StatInfo) error {
	return nil
}

// SetParams sets parameters from a key-value map, supporting "suffix" and "ext-NNNN-uri-direct-storage-layout-suffix".
func (sl *StorageLayoutURIDirect) SetParams(params map[string]string) error {
	if val, ok := params["suffix"]; ok {
		if err := validateSuffix(val); err != nil {
			return errors.Wrapf(err, "invalid suffix parameter '%s'", val)
		}
		sl.Suffix = val
	}
	name := fmt.Sprintf("ext-%s-suffix", StorageLayoutURIDirectName)
	if val, ok := params[name]; ok {
		if err := validateSuffix(val); err != nil {
			return errors.Wrapf(err, "invalid suffix parameter '%s'", val)
		}
		sl.Suffix = val
	}
	return nil
}

// GetName returns the unique extension name.
func (sl *StorageLayoutURIDirect) GetName() string {
	return StorageLayoutURIDirectName
}

// WriteConfig serializes the extension configuration to config.json in the extensions directory.
func (sl *StorageLayoutURIDirect) WriteConfig(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot open config.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, sl.StorageLayoutURIDirectConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

// WriteLayout writes the ocfl_layout.json declaration file to the storage root.
func (sl *StorageLayoutURIDirect) WriteLayout(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "ocfl_layout.json")
	if err != nil {
		return errors.Wrap(err, "cannot open ocfl_layout.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, struct {
		Extension   string `json:"extension"`
		Description string `json:"description"`
	}{
		Extension:   StorageLayoutURIDirectName,
		Description: StorageLayoutURIDirectDescription,
	}, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

// BuildStorageRootPath transforms an OCFL object URI identifier into a relative storage root path.
// It enforces all 14 error rules from the NNNN-uri-direct-storage-layout specification.
func (sl *StorageLayoutURIDirect) BuildStorageRootPath(_ storageroot.StorageRoot, id string) (string, error) {
	// Error 2 & 12: Unicode validity and NFC
	if !utf8.ValidString(id) {
		return "", errors.Errorf("identifier '%s' is not valid UTF-8/Unicode", id)
	}
	for _, r := range id {
		if r == utf8.RuneError || (r >= 0xD800 && r <= 0xDFFF) {
			return "", errors.Errorf("identifier '%s' contains invalid Unicode or lone surrogate", id)
		}
	}
	if !norm.NFC.IsNormalString(id) {
		return "", errors.Errorf("identifier '%s' is not in Unicode Normalization Form C (NFC)", id)
	}

	// Error 2 & 5: Disallowed characters in URI
	for _, r := range id {
		if r <= 0x1F || r == 0x7F ||
			r == ' ' || r == '"' || r == '<' || r == '>' ||
			r == '\\' || r == '^' || r == '`' ||
			r == '{' || r == '|' || r == '}' ||
			r == '?' || r == '#' ||
			r == '[' || r == ']' {
			return "", errors.Errorf("identifier '%s' contains disallowed character '%c'", id, r)
		}
	}

	// Error 3 & 4: Percent escapes
	for i := 0; i < len(id); i++ {
		if id[i] == '%' {
			if i+2 >= len(id) {
				return "", errors.Errorf("identifier '%s' contains '%%' not followed by two hex digits", id)
			}
			h1 := id[i+1]
			h2 := id[i+2]
			isHex1 := (h1 >= '0' && h1 <= '9') || (h1 >= 'A' && h1 <= 'F')
			isHex2 := (h2 >= '0' && h2 <= '9') || (h2 >= 'A' && h2 <= 'F')
			if !isHex1 || !isHex2 {
				return "", errors.Errorf("identifier '%s' contains percent escape with non-uppercase or invalid hex digits '%%%c%c'", id, h1, h2)
			}
			val := hexVal(h1)<<4 | hexVal(h2)
			if (val >= 'A' && val <= 'Z') ||
				(val >= 'a' && val <= 'z') ||
				(val >= '0' && val <= '9') ||
				val == '-' || val == '.' || val == '_' || val == '~' {
				return "", errors.Errorf("identifier '%s' contains percent escape '%%%c%c' for unreserved character '%c'", id, h1, h2, val)
			}
			i += 2
		}
	}

	// Error 1: Split scheme and validate RFC 3986 §3.1
	colonIdx := strings.IndexByte(id, ':')
	if colonIdx <= 0 {
		return "", errors.Errorf("identifier '%s' does not start with a scheme and ':'", id)
	}
	scheme := id[:colonIdx]
	firstChar := scheme[0]
	if !((firstChar >= 'A' && firstChar <= 'Z') || (firstChar >= 'a' && firstChar <= 'z')) {
		return "", errors.Errorf("scheme '%s' must start with an ASCII letter", scheme)
	}
	for i := 1; i < len(scheme); i++ {
		c := scheme[i]
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '+' || c == '-' || c == '.') {
			return "", errors.Errorf("scheme '%s' contains invalid character '%c'", scheme, c)
		}
	}

	rest := id[colonIdx+1:]
	var host string
	var hasHost bool
	var uriPath string

	if strings.HasPrefix(rest, "//") {
		hasHost = true
		authAndPath := rest[2:]
		slashIdx := strings.IndexByte(authAndPath, '/')
		if slashIdx >= 0 {
			host = authAndPath[:slashIdx]
			uriPath = authAndPath[slashIdx:]
		} else {
			host = authAndPath
			uriPath = ""
		}
	} else {
		hasHost = false
		host = ""
		uriPath = rest
	}

	// Error 6: Authority constraints
	if hasHost && strings.ContainsAny(host, "@:[]") {
		return "", errors.Errorf("authority '%s' must not contain userinfo, port, or IP-literal host", host)
	}

	// Error 7: Empty path segments
	p := uriPath
	if strings.HasPrefix(p, "/") {
		p = p[1:]
	}
	if p != "" {
		segs := strings.Split(p, "/")
		if len(segs) > 0 && segs[len(segs)-1] == "" {
			segs = segs[:len(segs)-1]
		}
		if slices.Contains(segs, "") {
			return "", errors.Errorf("path '%s' contains an empty segment", uriPath)
		}
	}

	// Step 2: Lower-case scheme (ASCII only)
	scheme = toLowerASCII(scheme)

	// Step 3: Lower-case host for http, https, ws, wss, ftp
	if scheme == "http" || scheme == "https" || scheme == "ws" || scheme == "wss" || scheme == "ftp" {
		host = toLowerASCII(host)
	}

	// Step 4 & Error 9: arcp scheme handling
	if scheme == "arcp" {
		hostLower := toLowerASCII(host)
		if strings.HasPrefix(hostLower, "name,") {
			if len(host) == len("name,") {
				return "", errors.Errorf("arcp URI has empty 'name,' value")
			}
			host = host[:4] + "_" + host[5:]
		} else if strings.HasPrefix(hostLower, "uuid,") {
			if len(host) == len("uuid,") {
				return "", errors.Errorf("arcp URI has empty 'uuid,' value")
			}
			host = host[:4] + "_" + host[5:]
		} else if strings.HasPrefix(hostLower, "ni,") {
			rest := host[3:]
			semiIdx := strings.IndexByte(rest, ';')
			if semiIdx <= 0 || semiIdx == len(rest)-1 {
				return "", errors.Errorf("arcp 'ni,' host must have non-empty hash algorithm and non-empty hash value")
			}
			host = "ni_" + rest[:semiIdx] + "/" + rest[semiIdx+1:]
		}
	}

	// Step 5: Start object root path with scheme and host
	var rootPrefix string
	if host != "" {
		rootPrefix = scheme + "_" + host
	} else {
		rootPrefix = scheme
	}

	// Step 6: Remove leading / and one trailing / from path
	trimmedPath := uriPath
	if strings.HasPrefix(trimmedPath, "/") {
		trimmedPath = trimmedPath[1:]
	}
	if strings.HasSuffix(trimmedPath, "/") {
		trimmedPath = trimmedPath[:len(trimmedPath)-1]
	}

	// Error 10: No host and empty path
	if host == "" && trimmedPath == "" {
		return "", errors.Errorf("identifier '%s' has no host and empty path", id)
	}

	var rootPath string
	if trimmedPath != "" {
		rootPath = rootPrefix + "/" + trimmedPath
	} else {
		rootPath = rootPrefix
	}

	// Step 7: Append suffix
	suffix := sl.Suffix
	if suffix == "" {
		suffix = DefaultSuffix
	}
	objectRootPath := rootPath + suffix

	// Error 8, 11, 13, 14
	segments := strings.Split(objectRootPath, "/")

	// Error 11: First segment reserved names
	firstSegLower := toLowerASCII(segments[0])
	if firstSegLower == "extensions" || strings.HasPrefix(firstSegLower, "ocfl_") {
		return "", errors.Errorf("first segment '%s' of object root path is reserved by OCFL", segments[0])
	}

	// Error 8 & Error 13: Segment checks
	for _, seg := range segments {
		if seg == "." || seg == ".." {
			return "", errors.Errorf("segment '%s' in object root path is '.' or '..'", seg)
		}
		if len(seg) > 255 {
			return "", errors.Errorf("segment in object root path exceeds 255 bytes (%d bytes)", len(seg))
		}
	}

	// Error 14: Directory above object root ends with suffix
	suffixLower := toLowerASCII(suffix)
	for k := 1; k < len(segments); k++ {
		parentDir := strings.Join(segments[:k], "/")
		if strings.HasSuffix(toLowerASCII(parentDir), suffixLower) {
			return "", errors.Errorf("directory '%s' above object root ends with suffix '%s'", parentDir, suffix)
		}
	}

	return objectRootPath, nil
}

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (sl *StorageLayoutURIDirect) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

// check interface satisfaction
var (
	_ extensiontypes.Extension             = &StorageLayoutURIDirect{}
	_ extensiontypes.DefaultConfigProvider = &StorageLayoutURIDirect{}
	_ storageroot.ExtensionStorageRootPath = &StorageLayoutURIDirect{}
)
