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

package storageroot

import (
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	extensiontypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
)

// ExtensionStorageRootPath is an interface for extensions that can build storage root paths (layouts).
type ExtensionStorageRootPath interface {
	extensiontypes.Extension
	// WriteLayout writes the layout configuration to the storage root.
	WriteLayout(fsys appendfs.FS) error
	// BuildStorageRootPath builds a storage root path from an object ID.
	BuildStorageRootPath(storageRoot StorageRoot, id string) (string, error)
}
