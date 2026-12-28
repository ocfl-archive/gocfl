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

package ext_NNNN_indexer

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/detectprg"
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

func TestIndexerAutoconfigGoVips(t *testing.T) {
	// Ensure CLI probes would fail if executed.
	detectprg.DefaultDetector.ClearCache()
	detectprg.DefaultDetector.RegisterProgram(detectprg.ProgramMagickConvert, detectprg.ProgramDef{
		Name:   []string{"non_existing_convert_mock"},
		Param:  []string{"-version"},
		Result: regexp.MustCompile(`.*`),
	})
	detectprg.DefaultDetector.RegisterProgram(detectprg.ProgramMagickIdentify, detectprg.ProgramDef{
		Name:   []string{"non_existing_identify_mock"},
		Param:  []string{"-version"},
		Result: regexp.MustCompile(`.*`),
	})

	conf := &ironmaiden.Config{
		ImageMagick: ironmaiden.ConfigImageMagick{
			Enabled: true,
		},
	}

	mini, notices, err := autoconfigWithNotices(conf, nil)
	if err != nil {
		t.Fatalf("autoconfigWithNotices failed: %v", err)
	}

	if hasGoVips {
		if !conf.ImageMagick.Enabled {
			t.Errorf("expected ImageMagick.Enabled to stay true when govips is enabled")
		}
		if mini["imagemagick.enabled"] != true {
			t.Errorf("expected miniConfig[imagemagick.enabled] to be true, got: %v", mini["imagemagick.enabled"])
		}
		foundInfo := false
		for _, n := range notices {
			if n.Component == "imagemagick" && n.Level == "info" {
				foundInfo = true
			}
		}
		if !foundInfo {
			t.Errorf("expected info notice for imagemagick/govips, got: %+v", notices)
		}
	} else {
		if conf.ImageMagick.Enabled {
			t.Errorf("expected ImageMagick.Enabled to be false when govips is disabled and CLI binaries are missing")
		}
		foundWarn := false
		for _, n := range notices {
			if n.Component == "imagemagick" && n.Level == "warning" {
				foundWarn = true
			}
		}
		if !foundWarn {
			t.Errorf("expected warning notice for missing imagemagick, got: %+v", notices)
		}
	}
}

func TestIndexerAutoconfigTikaMetadata(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		wantEnabled bool
		wantHint    string
	}{
		{
			name:        "legacy lowercase keys",
			body:        `{"width":"10","height":"10"}`,
			wantEnabled: true,
		},
		{
			name:        "legacy uppercase keys",
			body:        `{"Width":"10","Height":"10"}`,
			wantEnabled: true,
		},
		{
			name:        "tika img prefix keys",
			body:        `{"img:width":"10","img:height":"10","Content-Type":"image/png","X-TIKA:Parsed-By":["org.apache.tika.parser.image.ImageParser"]}`,
			wantEnabled: true,
		},
		{
			name:        "tika tiff prefix keys",
			body:        `{"tiff:ImageWidth":"10","tiff:ImageLength":"10"}`,
			wantEnabled: true,
		},
		{
			name:        "tika img and tiff keys together",
			body:        `{"img:width":"10","img:height":"10","tiff:ImageWidth":"10","tiff:ImageLength":"10"}`,
			wantEnabled: true,
		},
		{
			name:        "unexpected dimensions",
			body:        `{"img:width":"20","img:height":"10"}`,
			wantEnabled: false,
			wantHint:    "unexpected metadata response from ",
		},
		{
			name:        "missing dimension keys",
			body:        `{"Content-Type":"image/png"}`,
			wantEnabled: false,
			wantHint:    "unexpected metadata response from ",
		},
		{
			name:        "invalid json",
			body:        `{not json`,
			wantEnabled: false,
			wantHint:    "invalid JSON response from ",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPut {
					t.Errorf("expected PUT request, got %s", r.Method)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			conf := &ironmaiden.Config{
				Tika: ironmaiden.ConfigTika{
					Enabled:     true,
					AddressMeta: srv.URL,
				},
			}

			mini, notices, err := autoconfigWithNotices(conf, nil)
			if err != nil {
				t.Fatalf("autoconfigWithNotices failed: %v", err)
			}
			if conf.Tika.Enabled != tc.wantEnabled {
				t.Errorf("conf.Tika.Enabled = %v, want %v (notices: %+v)", conf.Tika.Enabled, tc.wantEnabled, notices)
			}
			if mini["tika.enabled"] != tc.wantEnabled {
				t.Errorf("mini[tika.enabled] = %v, want %v", mini["tika.enabled"], tc.wantEnabled)
			}
			if !tc.wantEnabled {
				found := false
				for _, n := range notices {
					if n.Component == "tika" && n.Level == "warning" && strings.HasPrefix(n.Hint, tc.wantHint) {
						found = true
					}
				}
				if !found {
					t.Errorf("expected tika warning notice with hint prefix %q, got: %+v", tc.wantHint, notices)
				}
			}
		})
	}
}
