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

package ext_NNNN_migration

import "go.ub.unibas.ch/config/pkg/types"

type ConfigMigrationFunction struct {
	ID                  string         `toml:"id"`
	Title               string         `toml:"title"`
	Command             string         `toml:"command"`
	Strategy            string         `toml:"strategy"`
	FilenameRegexp      string         `toml:"filenameregexp"`
	FilenameReplacement string         `toml:"filenamereplacement"`
	Timeout             types.Duration `toml:"timeout"`
	Pronoms             []string       `toml:"pronoms"`
}

type ConfigMigration struct {
	Enabled  bool                                `toml:"enabled"`
	Function map[string]*ConfigMigrationFunction `toml:"function"`
}
