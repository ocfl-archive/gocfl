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

// register all extensions here
import (
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_0001_digest_algorithms"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_0002_flat_direct_storage_layout"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_0003_hash_and_id_n_tuple_storage_layout"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_0004_hashed_n_tuple_storage_layout"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_0006_flat_omit_prefix_storage_layout"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_0007_n_tuple_omit_prefix_storage_layout"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_0009_digest_algorithms"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_0010_differential_n_tuple_omit_prefix_storage_layout"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_0011_direct_clean_path_layout"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_0012_hash_and_no_prefix_id_n_tuple_storage_layout"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_content_subpath"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_direct_path_layout"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_filesystem"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_indexer"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_metafile"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_mets"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_migration"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_pairtree_storage_layout"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_ro_crate"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_thumbnail"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_timestamp"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_uri_direct_storage_layout"
)
