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

package inventory

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"emperror.dev/errors"
	"github.com/google/uuid"
	"github.com/je4/utils/v2/pkg/checksum"
)

// Obfuscatable is an interface for metadata elements or extension data that support obfuscating sensitive information.
type Obfuscatable interface {
	Obfuscate() error
}

// FileMetadata contains metadata for a specific file across its versions.
type FileMetadata struct {
	Checksums    map[checksum.DigestAlgorithm]string // Additional fixity checksums
	InternalName []string                            // Physical file paths
	VersionName  map[string][]string                 // Logical file names per version
	Extension    map[string]any                      // Extension metadata
}

// FilesMetadata is a map of file IDs to their metadata.
type FilesMetadata map[string]*FileMetadata

// Obfuscate replaces sensitive file names with random UUIDs and removes sensitive parts of metadata.
func (fms FilesMetadata) Obfuscate() error {
	var stringMap = map[string]string{}
	var errs []error
	for _, fm := range fms {
		var names []string
		for _, str := range fm.InternalName {
			parts := strings.SplitN(str, "/", 3)
			if len(parts) != 3 {
				return errors.Errorf("invalid version filename '%s'", str)
			}
			replace, ok := stringMap[parts[2]]
			if !ok {
				replace = uuid.New().String()
				stringMap[parts[2]] = replace
			}
			names = append(names, strings.Join([]string{parts[0], parts[1], replace}, "/"))
		}
		fm.InternalName = names
	}
	//clear(stringMap)
	for _, fm := range fms {
		for key := range fm.VersionName {
			strs := fm.VersionName[key]
			var names []string
			for _, str := range strs {
				replace, ok := stringMap[str]
				if !ok {
					replace = uuid.New().String()
					stringMap[str] = replace
				}
				names = append(names, replace)
			}
			fm.VersionName[key] = names
		}
	}
	for _, fm := range fms {
		newExt := map[string]any{}
		for extName, extData := range fm.Extension {
			if obfuscatable, ok := extData.(Obfuscatable); ok {
				if err := obfuscatable.Obfuscate(); err != nil {
					errs = append(errs, errors.Wrapf(err, "cannot obfuscate extension '%s' for file", extName))
				}
				newExt[extName] = obfuscatable
			}
		}
		fm.Extension = newExt
	}
	for _, fm := range fms {
		fm.Checksums = map[checksum.DigestAlgorithm]string{}
	}
	newMeta := FilesMetadata{}
	for _, fm := range fms {
		newMeta[uuid.New().String()] = fm
	}
	clear(fms)
	for key, fm := range newMeta {
		fms[key] = fm
	}
	return errors.Combine(errs...)
}

// VersionMetadata contains metadata for a specific OCFL version.
type VersionMetadata struct {
	Created time.Time // Creation timestamp
	Message string    // Version message
	Name    string    // User name
	Address string    // User address
}

// Metadata represents the flattened metadata of an OCFL object.
type Metadata struct {
	ID              string                      // Object ID
	DigestAlgorithm checksum.DigestAlgorithm    // Primary digest algorithm
	Head            *VersionNumber              // Current head version
	Versions        map[string]*VersionMetadata // Version metadata by version number string
	Files           FilesMetadata               // File metadata by file ID
	Extension       any                         // Object level extension metadata
}

// Obfuscate sensitive information in the object metadata.
func (om *Metadata) Obfuscate() error {
	var errs []error
	if obfuscatable, ok := om.Extension.(Obfuscatable); ok {
		if err := obfuscatable.Obfuscate(); err != nil {
			errs = append(errs, errors.Wrap(err, "cannot obfuscate object extension"))
		}
	} else if extMap, ok := om.Extension.(map[string]any); ok {
		newExt := map[string]any{}
		for extName, extData := range extMap {
			if obfuscatable, ok := extData.(Obfuscatable); ok {
				if err := obfuscatable.Obfuscate(); err != nil {
					errs = append(errs, errors.Wrapf(err, "cannot obfuscate extension '%s' for object", extName))
				}
				newExt[extName] = obfuscatable
			}
		}
		om.Extension = newExt
	} else {
		om.Extension = nil
	}
	if err := om.Files.Obfuscate(); err != nil {
		errs = append(errs, err)
	}
	return errors.Combine(errs...)
}

func (om *Metadata) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Object ID: %s\n", om.ID))
	sb.WriteString(fmt.Sprintf("Digest Algorithm: %s\n", om.DigestAlgorithm))
	if om.Head != nil {
		sb.WriteString(fmt.Sprintf("Head: %s\n", om.Head.String()))
	}

	sb.WriteString("\nVersions:\n")
	vKeys := make([]string, 0, len(om.Versions))
	for k := range om.Versions {
		vKeys = append(vKeys, k)
	}
	sort.Strings(vKeys)
	for _, k := range vKeys {
		v := om.Versions[k]
		sb.WriteString(fmt.Sprintf("  %s:\n", k))
		sb.WriteString(fmt.Sprintf("    Created: %s\n", v.Created.Format(time.RFC3339)))
		if v.Message != "" {
			sb.WriteString(fmt.Sprintf("    Message: %s\n", v.Message))
		}
		if v.Name != "" || v.Address != "" {
			sb.WriteString(fmt.Sprintf("    User: %s <%s>\n", v.Name, v.Address))
		}
	}

	sb.WriteString("\nFiles:\n")
	fKeys := make([]string, 0, len(om.Files))
	for k := range om.Files {
		fKeys = append(fKeys, k)
	}
	sort.Strings(fKeys)
	for _, k := range fKeys {
		fm := om.Files[k]
		sb.WriteString(fmt.Sprintf("  [%s]:\n", k))
		if len(fm.InternalName) > 0 {
			sb.WriteString(fmt.Sprintf("    Physical: %s\n", strings.Join(fm.InternalName, ", ")))
		}
		vkNames := make([]string, 0, len(fm.VersionName))
		for vk := range fm.VersionName {
			vkNames = append(vkNames, vk)
		}
		sort.Strings(vkNames)
		for _, vk := range vkNames {
			sb.WriteString(fmt.Sprintf("    Version %s: %s\n", vk, strings.Join(fm.VersionName[vk], ", ")))
		}
	}

	return sb.String()
}

// StorageRootMetadata contains metadata for all objects in a storage root.
type StorageRootMetadata struct {
	Objects map[string]*Metadata // Metadata map by object ID
}

// Obfuscate sensitive information in the storage root metadata.
func (srm *StorageRootMetadata) Obfuscate() error {
	var errs []error
	for _, om := range srm.Objects {
		if err := om.Obfuscate(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Combine(errs...)
}
