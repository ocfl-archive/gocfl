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

package defaultobjectextensions

import "embed"

//go:embed NNNN-filesystem/config.json
//go:embed NNNN-indexer/config.json
//go:embed 0011-direct-clean-path-layout/config.json
//go:embed 0001-digest-algorithms/config.json
//go:embed NNNN-thumbnail/config.json
//go:embed initial/config.json
//go:embed NNNN-gocfl-extension-manager/config.json
//go:embed NNNN-ro-crate/config.json
var DefaultObjectExtensionFS embed.FS
