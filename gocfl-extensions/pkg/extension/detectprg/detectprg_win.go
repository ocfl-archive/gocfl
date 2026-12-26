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
