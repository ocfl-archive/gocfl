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
	"io/fs"
	"path"
	"slices"
	"strings"

	"emperror.dev/errors"
	"github.com/BurntSushi/toml"
	"github.com/ocfl-archive/gocfl/gocfl-cli/v4/internal"
)

const profilesDir = "profiles"

// ListProfiles returns the sorted names of all built-in embedded profiles
// (without the ".toml" extension).
func ListProfiles() ([]string, error) {
	entries, err := fs.ReadDir(internal.FS, profilesDir)
	if err != nil {
		return nil, errors.Wrap(err, "cannot read embedded profiles directory")
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".toml") {
			continue
		}
		names = append(names, strings.TrimSuffix(name, ".toml"))
	}
	slices.Sort(names)
	return names, nil
}

// LoadProfileBytes reads the raw TOML bytes for the named embedded profile.
func LoadProfileBytes(name string) ([]byte, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("profile name must not be empty")
	}
	if strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return nil, errors.Errorf("invalid profile name '%s'", name)
	}
	profilePath := path.Join(profilesDir, name+".toml")
	data, err := fs.ReadFile(internal.FS, profilePath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			available, listErr := ListProfiles()
			if listErr != nil || len(available) == 0 {
				return nil, errors.Errorf("unknown profile '%s'", name)
			}
			return nil, errors.Errorf("unknown profile '%s' (available profiles: %s)", name, strings.Join(available, ", "))
		}
		return nil, errors.Wrapf(err, "cannot read embedded profile '%s'", name)
	}
	return data, nil
}

// findOverlappingTOMLKeys returns sorted, lowercased dotted key paths that are
// defined in both profileData and configData.
func findOverlappingTOMLKeys(profileData, configData []byte) ([]string, error) {
	var profileMap map[string]any
	if err := toml.Unmarshal(profileData, &profileMap); err != nil {
		return nil, errors.Wrap(err, "cannot parse profile TOML")
	}
	var configMap map[string]any
	if err := toml.Unmarshal(configData, &configMap); err != nil {
		return nil, errors.Wrap(err, "cannot parse external config TOML")
	}

	var conflicts []string
	collectOverlappingKeys("", profileMap, configMap, &conflicts)
	slices.Sort(conflicts)
	return conflicts, nil
}

func collectOverlappingKeys(prefix string, profileMap, configMap map[string]any, conflicts *[]string) {
	normConfig := make(map[string]any, len(configMap))
	for k, v := range configMap {
		normConfig[strings.ToLower(k)] = v
	}
	for k, pv := range profileMap {
		lk := strings.ToLower(k)
		cv, ok := normConfig[lk]
		if !ok {
			continue
		}
		keyPath := lk
		if prefix != "" {
			keyPath = prefix + "." + lk
		}
		pSub, pIsMap := pv.(map[string]any)
		cSub, cIsMap := cv.(map[string]any)
		if pIsMap && cIsMap {
			collectOverlappingKeys(keyPath, pSub, cSub, conflicts)
			continue
		}
		*conflicts = append(*conflicts, keyPath)
	}
}
