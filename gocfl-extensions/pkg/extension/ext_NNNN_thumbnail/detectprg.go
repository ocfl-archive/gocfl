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

import (
	"github.com/je4/utils/v2/pkg/zLogger"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/detectprg"
)

// Program is an alias to detectprg.Program for backward compatibility.
type Program = detectprg.Program

// DetectPrg detects external tools required for thumbnail generation using the deduplicated detector.
func DetectPrg(logger zLogger.ZLogger) map[string]Program {
	prgNames := []string{
		detectprg.ProgramGhostscript,
		detectprg.ProgramMagickConvert,
		detectprg.ProgramFFMpeg,
	}
	res := detectprg.DetectPrograms(prgNames, nil)
	if logger != nil {
		for _, name := range prgNames {
			if p, ok := res[name]; ok {
				logger.Info().Msgf("%s found as '%s'", name, p.Path)
			} else {
				logger.Error().Msgf("%s not found", name)
			}
		}
	}
	return res
}

// SWAvailable checks whether all tool placeholders in str can be satisfied.
func SWAvailable(str string, prgs map[string]Program, logger zLogger.ZLogger) bool {
	if !detectprg.SWAvailable(str, prgs, nil) {
		if logger != nil {
			logger.Error().Msgf("required software missing for '%s'", str)
		}
		return false
	}
	return true
}

// SWDoReplace replaces tool placeholders with the detected tool paths and options.
func SWDoReplace(str string, prgs map[string]Program) string {
	return detectprg.SWDoReplace(str, prgs)
}
