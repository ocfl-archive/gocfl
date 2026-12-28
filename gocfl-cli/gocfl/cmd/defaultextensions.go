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

package cmd

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing/fstest"

	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

// parseSelectedExtensions normalizes an extension selection list and reports
// whether the wildcard "*" is present.
func parseSelectedExtensions(selected []string) (includeAll bool, want map[string]struct{}) {
	want = make(map[string]struct{}, len(selected))
	for _, raw := range selected {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if name == "*" {
			return true, nil
		}
		want[name] = struct{}{}
	}
	return false, want
}

// buildDefaultExtensionFS builds an in-memory fs.FS rooted at "<extensionName>/..."
// containing embedded data/defaults/<scope>/ files from registered extensions
// implementing extension.DefaultConfigProvider.
//
// scope must be "storageroot" or "object". Passing "*" in selected includes all
// registered extensions that provide defaults for that scope.
func buildDefaultExtensionFS(scope string, selected []string, log ocfllogger.OCFLLogger) (fs.FS, error) {
	includeAll, want := parseSelectedExtensions(selected)
	result := fstest.MapFS{}
	if !includeAll && len(want) == 0 {
		return result, nil
	}

	seen := make(map[string]struct{})
	found := make(map[string]struct{})
	for reg, err := range extension.GetRegisteredExtensions(log) {
		if err != nil {
			return nil, errors.Wrap(err, "cannot iterate registered extensions")
		}
		if _, dup := seen[reg.Name]; dup {
			continue
		}
		seen[reg.Name] = struct{}{}
		provider, ok := reg.Extension.(extension.DefaultConfigProvider)
		if !ok {
			continue
		}
		extFS, err := provider.GetDefaultConfigs()
		if err != nil {
			if log != nil {
				log.Error().Err(err).Msgf("cannot get default configs for extension: %s", reg.Name)
			}
			return nil, errors.Wrapf(err, "cannot get default configs for extension %s", reg.Name)
		}
		scopeFS, err := fs.Sub(extFS, scope)
		if err != nil {
			continue
		}
		entries, err := fs.ReadDir(scopeFS, ".")
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, errors.Wrapf(err, "cannot read %s defaults for extension %s", scope, reg.Name)
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			dirName := entry.Name()
			if !includeAll {
				if _, ok := want[dirName]; !ok {
					continue
				}
			}
			found[dirName] = struct{}{}
			if err := fs.WalkDir(scopeFS, dirName, func(p string, d fs.DirEntry, err error) error {
				if err != nil {
					return errors.WithStack(err)
				}
				if d.IsDir() {
					return nil
				}
				data, err := fs.ReadFile(scopeFS, p)
				if err != nil {
					return errors.Wrapf(err, "cannot read default config %s:%s/%s", reg.Name, scope, p)
				}
				result[p] = &fstest.MapFile{Data: data, Mode: 0644}
				return nil
			}); err != nil {
				return nil, errors.Wrapf(err, "cannot walk %s defaults for extension %s", scope, reg.Name)
			}
		}
	}

	if !includeAll && log != nil {
		missing := make([]string, 0)
		for name := range want {
			if _, ok := found[name]; !ok {
				missing = append(missing, name)
			}
		}
		slices.Sort(missing)
		for _, name := range missing {
			log.Warn().Msgf("requested %s default extension '%s' not found among registered extensions", scope, name)
		}
	}

	return result, nil
}

// getStorageRootExtensionFS returns the configured storage root extension folder
// if set, or builds an in-memory fs.FS from conf.DefaultExtensions.StorageRoot.
func getStorageRootExtensionFS(log ocfllogger.OCFLLogger) (fs.FS, error) {
	if conf.Init.StorageRootExtensionFolder != "" {
		return os.DirFS(conf.Init.StorageRootExtensionFolder.String()), nil
	}
	return buildDefaultExtensionFS("storageroot", conf.DefaultExtensions.StorageRoot, log)
}

// getObjectExtensionFS returns the configured object extension folder if set,
// or builds an in-memory fs.FS from conf.DefaultExtensions.Object.
func getObjectExtensionFS(log ocfllogger.OCFLLogger) (fs.FS, error) {
	if conf.Add.ObjectExtensionFolder != "" {
		return os.DirFS(conf.Add.ObjectExtensionFolder.String()), nil
	}
	return buildDefaultExtensionFS("object", conf.DefaultExtensions.Object, log)
}

// writeDefaultExtensionConfigs extracts the selected embedded data/defaults/
// files for storageroot and object scopes into extensionFolder.
func writeDefaultExtensionConfigs(extensionFolder string, storageRootExts, objectExts []string, log ocfllogger.OCFLLogger) error {
	scopes := []struct {
		name     string
		selected []string
	}{
		{name: "storageroot", selected: storageRootExts},
		{name: "object", selected: objectExts},
	}

	for _, sc := range scopes {
		extFS, err := buildDefaultExtensionFS(sc.name, sc.selected, log)
		if err != nil {
			return err
		}
		if err := fs.WalkDir(extFS, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return errors.WithStack(err)
			}
			if d.IsDir() {
				return nil
			}
			target := filepath.Join(extensionFolder, sc.name, filepath.FromSlash(p))
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return errors.Wrapf(err, "cannot create directory: %s", filepath.Dir(target))
			}
			src, err := extFS.Open(p)
			if err != nil {
				return errors.Wrapf(err, "cannot open file: %s/%s", sc.name, p)
			}
			defer func(src fs.File) {
				if err := src.Close(); err != nil && log != nil {
					log.Error().Err(err).Msgf("cannot close file: %s/%s", sc.name, p)
				}
			}(src)
			out, err := os.Create(target)
			if err != nil {
				return errors.Wrapf(err, "cannot create file: %s", target)
			}
			defer func(out *os.File) {
				if err := out.Close(); err != nil && log != nil {
					log.Error().Err(err).Msgf("cannot close file: %s", target)
				}
			}(out)
			if log != nil {
				log.Info().Msgf("copying extension config: %s/%s -> %s", sc.name, p, target)
			}
			if _, err := io.Copy(out, src); err != nil {
				return errors.Wrapf(err, "cannot copy file: %s/%s -> %s", sc.name, p, target)
			}
			return nil
		}); err != nil {
			return errors.Wrapf(err, "cannot write %s default configs", sc.name)
		}
	}
	return nil
}
