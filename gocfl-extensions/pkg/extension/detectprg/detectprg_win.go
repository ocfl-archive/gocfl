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

//go:build windows

package detectprg

import "regexp"

var defaultProgramList = map[string]ProgramDef{
	ProgramGhostscript: {
		Name:   []string{"gswin64c.exe", "gswin32c.exe", "gs.exe", "gs"},
		Param:  []string{"-v"},
		Result: regexp.MustCompile(`^GPL Ghostscript`),
	},
	ProgramMagickConvert: {
		Name:   []string{"magick.exe convert", "magick convert", "convert.exe", "convert"},
		Param:  []string{"-version"},
		Result: regexp.MustCompile(`^Version: ImageMagick `),
	},
	ProgramMagickIdentify: {
		Name:   []string{"magick.exe identify", "magick identify", "identify.exe", "identify"},
		Param:  []string{"-version"},
		Result: regexp.MustCompile(`^Version: ImageMagick `),
	},
	ProgramFFProbe: {
		Name:   []string{"ffprobe.exe", "ffprobe"},
		Param:  []string{"-version"},
		Result: regexp.MustCompile(`^ffprobe version `),
	},
	ProgramFFMpeg: {
		Name:   []string{"ffmpeg.exe", "ffmpeg"},
		Param:  []string{"-version"},
		Result: regexp.MustCompile(`^ffmpeg version `),
	},
}
