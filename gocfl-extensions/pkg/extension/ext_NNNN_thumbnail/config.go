package ext_NNNN_thumbnail

import "go.ub.unibas.ch/config/pkg/types"

type ConfigThumbnailFunction struct {
	ID      string         `toml:"id"`
	Title   string         `toml:"title"`
	Command string         `toml:"command"`
	Timeout types.Duration `toml:"timeout"`
	Pronoms []string       `toml:"pronoms"`
	Mime    []string       `toml:"mime"`
}

type ConfigThumbnail struct {
	Enabled    bool                                `toml:"enabled"`
	Background string                              `toml:"background"`
	Function   map[string]*ConfigThumbnailFunction `toml:"function"`
}
