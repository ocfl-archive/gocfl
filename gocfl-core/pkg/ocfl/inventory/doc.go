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

// Package inventory defines the structures and interfaces for the OCFL (Oxford Common File Layout) Inventory.
//
// The inventory is the central management unit of an OCFL object and contains all metadata
// about the object's versions, files, and fixity information.
//
// The inventory structure is divided into several modules:
//   - Inventory: The central management unit.
//   - Versions: Management of the version history and the state of each version.
//   - Manifest: Mapping of content digests to physical file paths.
//   - Fixity: Optional additional fixity information for physical files.
//
// For a visual overview of the architecture, see docs/architecture.md.
//
// It is recommended to use the factory in pkg/ocfl/factory to create inventory components,
// as it ensures correct creation according to the desired OCFL version.
package inventory
