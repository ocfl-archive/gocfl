package ext_NNNN_indexer

import (
	"regexp"
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-extensions/pkg/extension/detectprg"
	ironmaiden "github.com/ocfl-archive/indexer/v3/pkg/indexer"
)

func TestIndexerAutoconfig(t *testing.T) {
	// Register a mock tool in detectprg to verify it detects properly
	detectprg.DefaultDetector.RegisterProgram(detectprg.ProgramFFProbe, detectprg.ProgramDef{
		Name:   []string{"non_existing_ffprobe_mock"},
		Param:  []string{"-version"},
		Result: regexp.MustCompile(`.*`),
	})

	conf := &ironmaiden.Config{
		FFMPEG: ironmaiden.ConfigFFMPEG{
			Enabled: true,
		},
		ImageMagick: ironmaiden.ConfigImageMagick{
			Enabled: true,
		},
		Siegfried: ironmaiden.ConfigSiegfried{
			Enabled: true,
		},
		Tika: ironmaiden.ConfigTika{
			Enabled:     true,
			AddressMeta: "http://127.0.0.1:59999/unreachable", // Unreachable endpoint
		},
	}

	mini, err := Autoconfig(conf, nil)
	if err != nil {
		t.Fatalf("Autoconfig failed: %v", err)
	}

	if mini == nil {
		t.Fatalf("expected non-nil miniConfig")
	}

	// Tika should be disabled because endpoint was unreachable
	if conf.Tika.Enabled {
		t.Errorf("expected Tika to be disabled due to unreachable endpoint")
	}

	// Siegfried signature file should be set
	if conf.Siegfried.SignatureFile == "" {
		t.Errorf("expected Siegfried signature file to be set")
	}

	conf2 := &ironmaiden.Config{
		FFMPEG: ironmaiden.ConfigFFMPEG{
			Enabled: true,
		},
		Tika: ironmaiden.ConfigTika{
			Enabled:     true,
			AddressMeta: "http://127.0.0.1:59999/unreachable",
		},
	}
	ext := &Indexer{indexerActionConfig: conf2}
	res, err := ext.Autoconfig(nil)
	if err != nil {
		t.Fatalf("(*Indexer).Autoconfig failed: %v", err)
	}
	if res == nil {
		t.Fatalf("expected non-nil AutoconfigResult")
	}
	if !res.HasWarnings() {
		t.Errorf("expected warnings in AutoconfigResult for missing ffprobe and unreachable tika")
	}
	foundTika := false
	for _, n := range res.Notices {
		if n.Component == "tika" && n.Level == "warning" {
			foundTika = true
		}
	}
	if !foundTika {
		t.Errorf("expected warning notice for tika, got: %+v", res.Notices)
	}
}
