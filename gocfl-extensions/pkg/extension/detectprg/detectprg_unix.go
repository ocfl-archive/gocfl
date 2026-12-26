//go:build !windows

package detectprg

import "regexp"

var defaultProgramList = map[string]ProgramDef{
	ProgramGhostscript: {
		Name:   []string{"gs"},
		Param:  []string{"-v"},
		Result: regexp.MustCompile(`^GPL Ghostscript`),
	},
	ProgramMagickConvert: {
		Name:   []string{"magick convert", "convert"},
		Param:  []string{"-version"},
		Result: regexp.MustCompile(`^Version: ImageMagick `),
	},
	ProgramMagickIdentify: {
		Name:   []string{"magick identify", "identify"},
		Param:  []string{"-version"},
		Result: regexp.MustCompile(`^Version: ImageMagick `),
	},
	ProgramFFProbe: {
		Name:   []string{"ffprobe"},
		Param:  []string{"-version"},
		Result: regexp.MustCompile(`^ffprobe version `),
	},
	ProgramFFMpeg: {
		Name:   []string{"ffmpeg"},
		Param:  []string{"-version"},
		Result: regexp.MustCompile(`^ffmpeg version `),
	},
}
