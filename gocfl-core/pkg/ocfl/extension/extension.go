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

// Package extension provides the basic interfaces and structures for OCFL extensions.
// It defines how extensions are loaded, configured, and managed within the gocfl ecosystem.
package extension

import (
	"encoding/json/jsontext"
	"io/fs"
	"strings"

	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

// Config represents the base configuration for any OCFL extension,
// containing at least the extension name.
type Config struct {
	ExtensionName string `json:"extensionName"`
}

// Extension is the core interface that all OCFL extensions must implement.
// It provides methods for lifecycle management, configuration, and logging.
type Extension interface {
	// WithLogger returns a new instance of the extension with the provided logger.
	WithLogger(logger ocfllogger.OCFLLogger) Extension
	// GetName returns the unique name of the extension.
	GetName() string
	// Load initializes the extension with the provided configuration data and filesystem access.
	Load(data jsontext.Value, extFS fs.FS) error
	// SetParams allows setting external parameters for the extension.
	SetParams(params map[string]string) error
	// WriteConfig persists the extension's configuration to the provided filesystem.
	WriteConfig(fsys appendfs.FS) error
	// GetConfig returns the current configuration of the extension.
	GetConfig() any
	// IsRegistered returns true if the extension is properly registered in the system.
	IsRegistered() bool
	// Terminate performs any necessary cleanup when the extension is no longer needed.
	Terminate() error
}

// NoticeLevel describes the severity of a diagnostic notice emitted during autoconfiguration or initconfig.
type NoticeLevel string

const (
	// NoticeInfo represents an informational notice (e.g., falling back to a built-in default).
	NoticeInfo NoticeLevel = "info"
	// NoticeWarning represents a non-fatal issue (e.g., a missing optional tool or unreachable service).
	NoticeWarning NoticeLevel = "warning"
	// NoticeError represents a failure affecting a specific script, function, or component.
	NoticeError NoticeLevel = "error"
)

// ConfigNotice represents a single structured diagnostic hint returned by
// autoconfiguration or config initialization. Callers can inspect Level to
// decide how to log or surface the notice to users (for example, printing
// warnings when an optional external tool or service is unavailable).
type ConfigNotice struct {
	// Level is the severity of the notice (info, warning, or error).
	Level NoticeLevel `json:"level"`
	// Component identifies the affected subsystem or extension feature
	// (e.g. "siegfried", "ffmpeg", "imagemagick", "tika", "function.pdf").
	Component string `json:"component,omitempty"`
	// Message describes the condition or fallback that occurred.
	Message string `json:"message"`
	// Hint provides optional actionable context such as an expected file path,
	// missing executable name, or unreachable endpoint URL.
	Hint string `json:"hint,omitempty"`
}

// String formats the notice for human-readable output or logging.
func (n ConfigNotice) String() string {
	var b strings.Builder
	if n.Level != "" {
		b.WriteString(string(n.Level))
		b.WriteString(": ")
	}
	if n.Component != "" {
		b.WriteString("[")
		b.WriteString(n.Component)
		b.WriteString("] ")
	}
	b.WriteString(n.Message)
	if n.Hint != "" {
		b.WriteString(" (")
		b.WriteString(n.Hint)
		b.WriteString(")")
	}
	return b.String()
}

// AutoconfigResult holds the generated runtime configuration key-value pairs
// along with optional structured diagnostic notices emitted during probing or
// initialization.
type AutoconfigResult struct {
	// Values contains flattened configuration entries (e.g. "tika.enabled": "false")
	// intended to be merged into the host application's configuration under an
	// extension-specific prefix.
	Values map[string]string `json:"values,omitempty"`
	// Notices contains informational messages, warnings, and component-level
	// errors discovered while probing tools, services, or embedded scripts.
	Notices []ConfigNotice `json:"notices,omitempty"`
}

// AddNotice appends a diagnostic notice to the result.
func (r *AutoconfigResult) AddNotice(level NoticeLevel, component, message, hint string) {
	r.Notices = append(r.Notices, ConfigNotice{
		Level:     level,
		Component: component,
		Message:   message,
		Hint:      hint,
	})
}

// AddInfo appends an informational notice to the result.
func (r *AutoconfigResult) AddInfo(component, message, hint string) {
	r.AddNotice(NoticeInfo, component, message, hint)
}

// AddWarning appends a warning notice to the result.
func (r *AutoconfigResult) AddWarning(component, message, hint string) {
	r.AddNotice(NoticeWarning, component, message, hint)
}

// AddError appends an error notice to the result.
func (r *AutoconfigResult) AddError(component, message, hint string) {
	r.AddNotice(NoticeError, component, message, hint)
}

// HasWarnings reports whether the result contains any warning or error notices.
func (r *AutoconfigResult) HasWarnings() bool {
	if r == nil {
		return false
	}
	for _, n := range r.Notices {
		if n.Level == NoticeWarning || n.Level == NoticeError {
			return true
		}
	}
	return false
}

// Autoconfigurable represents an extension or component that supports automated
// runtime configuration based on available system tools and environment probing.
// Unlike InitializableConfig, Autoconfig does not extract scripts or files to
// disk. It returns adjusted configuration values together with structured
// ConfigNotice entries describing unavailable tools, fallbacks, or unreachable
// services.
type Autoconfigurable interface {
	Autoconfig(logger ocfllogger.OCFLLogger) (*AutoconfigResult, error)
}

// InitializableConfig represents an extension that supports generating default
// runtime configurations, extracting embedded helper scripts, or preparing
// templates during environment initialization (e.g. `gocfl initconfig --scripts`).
// Implementations write any bundled helper scripts into scriptFolder and return
// the resulting configuration values plus diagnostic notices in AutoconfigResult.
type InitializableConfig interface {
	InitConfig(scriptFolder string, logger ocfllogger.OCFLLogger) (*AutoconfigResult, error)
}

// DefaultConfigProvider represents an extension that provides embedded default
// OCFL extension configuration files (typically stored under
// data/defaults/storageroot/<extensionName>/ and/or
// data/defaults/object/<extensionName>/).
//
// The returned fs.FS must contain "storageroot" and/or "object" subdirectories
// at its root. Supporting files (such as JSON schemas) placed next to
// config.json are preserved when consumers copy the defaults to disk.
type DefaultConfigProvider interface {
	GetDefaultConfigs() (fs.FS, error)
}
