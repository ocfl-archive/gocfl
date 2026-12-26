// Package extension provides the basic interfaces and structures for OCFL extensions.
// It defines how extensions are loaded, configured, and managed within the gocfl ecosystem.
package extension

import (
	"encoding/json/jsontext"
	"io/fs"
	"strings"

	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfllogger"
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

// ConfigNotice represents a single structured hint returned by autoconfiguration or config initialization.
type ConfigNotice struct {
	Level     NoticeLevel `json:"level"`
	Component string      `json:"component,omitempty"`
	Message   string      `json:"message"`
	Hint      string      `json:"hint,omitempty"`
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

// AutoconfigResult holds the generated configuration values along with optional diagnostic notices.
type AutoconfigResult struct {
	Values  map[string]string `json:"values,omitempty"`
	Notices []ConfigNotice    `json:"notices,omitempty"`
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

// Autoconfigurable represents an extension or component that supports automated configuration
// based on available system tools and environment probing.
// Similar to Obfuscatable, extensions can optionally implement this interface to adapt their
// configuration dynamically to the host system.
type Autoconfigurable interface {
	Autoconfig(logger ocfllogger.OCFLLogger) (*AutoconfigResult, error)
}

// InitializableConfig represents an extension that supports generating default configurations,
// scripts, or templates during environment initialization (e.g. initconfig).
type InitializableConfig interface {
	InitConfig(scriptFolder string, logger ocfllogger.OCFLLogger) (*AutoconfigResult, error)
}

// DefaultConfigProvider represents an extension that provides embedded default
// OCFL extension configuration files (e.g. from data/defaults/storageroot/ and
// data/defaults/object/). The returned fs.FS must contain "storageroot" and/or
// "object" subdirectories at its root.
type DefaultConfigProvider interface {
	GetDefaultConfigs() (fs.FS, error)
}
