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

package ext_NNNN_thumbnail

import "go.ub.unibas.ch/config/pkg/types"

type ConfigThumbnailFunction struct {
	ID      string         `toml:"id"`
	Title   string         `toml:"title"`
	Command string         `toml:"command"`
	Timeout types.Duration `toml:"timeout"`
	Pronoms []string       `toml:"pronoms"`
	Mime    []string       `toml:"mime"`
	Types   []string       `toml:"types"`
}

type ConfigThumbnail struct {
	Enabled    bool                                `toml:"enabled"`
	Background string                              `toml:"background"`
	Function   map[string]*ConfigThumbnailFunction `toml:"function"`
}
