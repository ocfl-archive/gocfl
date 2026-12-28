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

package detectprg

import (
	"regexp"
	"slices"
	"sync"
	"testing"
)

func TestDetectorCacheAndDeduplication(t *testing.T) {
	d := NewDetector()

	// Register a mock program
	d.RegisterProgram("testtool", ProgramDef{
		Name:   []string{"non_existent_tool_12345"},
		Param:  []string{"--version"},
		Result: regexp.MustCompile(`.*`),
	})

	// First check should miss cache and execute
	path1, ok1 := d.CheckProgram("testtool", "")
	if ok1 || path1 != "" {
		t.Fatalf("expected non_existent_tool to fail, got %s, %v", path1, ok1)
	}

	// Verify cache contains result
	cacheKey := "testtool|"
	d.mu.RLock()
	res, inCache := d.cache[cacheKey]
	d.mu.RUnlock()
	if !inCache {
		t.Fatalf("expected result to be in cache")
	}
	if res.ok || res.path != "" {
		t.Fatalf("cached result mismatch: %+v", res)
	}

	// Second check should hit cache
	path2, ok2 := d.CheckProgram("testtool", "")
	if ok2 || path2 != "" {
		t.Fatalf("expected cached failure, got %s, %v", path2, ok2)
	}

	// Test cache clear
	d.ClearCache()
	d.mu.RLock()
	if len(d.cache) != 0 {
		t.Fatalf("expected cache to be empty after ClearCache, got %d entries", len(d.cache))
	}
	d.mu.RUnlock()
}

func TestDetectorConcurrentAccess(t *testing.T) {
	d := NewDetector()
	var wg sync.WaitGroup
	workers := 10
	iterations := 20

	for range workers {
		wg.Go(func() {
			for range iterations {
				_, _ = d.CheckProgram(ProgramFFMpeg, "")
				_, _ = d.CheckProgram(ProgramGhostscript, "")
				_, _ = d.CheckProgram(ProgramMagickConvert, "")
				_, _ = d.CheckProgram("unknown_tool", "")
			}
		})
	}
	wg.Wait()
}

func TestSWAvailableAndReplace(t *testing.T) {
	prgs := map[string]Program{
		ProgramMagickConvert: {
			Path:       "/usr/bin/magick",
			SubCommand: "convert",
			Prg:        "/usr/bin/magick convert",
			Params:     "-quality 90",
		},
		ProgramFFMpeg: {
			Path:       "/usr/bin/ffmpeg",
			SubCommand: "",
			Prg:        "/usr/bin/ffmpeg",
			Params:     "-hide_banner",
		},
	}

	// Magick and FFmpeg available, Ghostscript missing
	if !SWAvailable("cmd %%CONVERT%% input.png", prgs, nil) {
		t.Errorf("expected convert to be available")
	}
	if !SWAvailable("cmd %%CONVERT_BIN%% input.png", prgs, nil) {
		t.Errorf("expected convert_bin to be available")
	}
	if !SWAvailable("cmd %%FFMPEG%% video.mp4", prgs, nil) {
		t.Errorf("expected ffmpeg to be available")
	}
	if !SWAvailable("cmd %%FFMPEG_BIN%% video.mp4", prgs, nil) {
		t.Errorf("expected ffmpeg_bin to be available")
	}
	if SWAvailable("cmd %%GHOSTSCRIPT%% doc.pdf", prgs, nil) {
		t.Errorf("expected ghostscript to be unavailable")
	}
	if SWAvailable("cmd %%GHOSTSCRIPT_BIN%% doc.pdf", prgs, nil) {
		t.Errorf("expected ghostscript_bin to be unavailable")
	}

	replaced := SWDoReplace("%%CONVERT%% %%CONVERT_PARAMS%% in.jpg out.png", prgs)
	expected := "/usr/bin/magick convert -quality 90 in.jpg out.png"
	if replaced != expected {
		t.Errorf("expected '%s', got '%s'", expected, replaced)
	}

	replacedPS := SWDoReplace("Start-Process -FilePath \"%%CONVERT_BIN%%\" -ArgumentList \"%%CONVERT_SUB%% %%CONVERT_PARAMS%% in.png out.png\"", prgs)
	expectedPS := "Start-Process -FilePath \"/usr/bin/magick\" -ArgumentList \"convert -quality 90 in.png out.png\""
	if replacedPS != expectedPS {
		t.Errorf("expected '%s', got '%s'", expectedPS, replacedPS)
	}
}

func TestBuildCommand(t *testing.T) {
	p1 := Program{
		Path:       "/usr/bin/magick",
		SubCommand: "convert",
		Prg:        "/usr/bin/magick convert",
	}
	cmd1 := p1.BuildCommand("in.png", "-resize", "100x100", "out.png")
	expectedArgs1 := []string{"/usr/bin/magick", "convert", "in.png", "-resize", "100x100", "out.png"}
	if !slices.Equal(cmd1.Args, expectedArgs1) {
		t.Errorf("expected cmd args %v, got %v", expectedArgs1, cmd1.Args)
	}

	p2 := Program{
		Path:       "/usr/bin/convert",
		SubCommand: "",
		Prg:        "/usr/bin/convert",
	}
	cmd2 := p2.BuildCommand("in.png", "-resize", "100x100", "out.png")
	expectedArgs2 := []string{"/usr/bin/convert", "in.png", "-resize", "100x100", "out.png"}
	if !slices.Equal(cmd2.Args, expectedArgs2) {
		t.Errorf("expected cmd args %v, got %v", expectedArgs2, cmd2.Args)
	}
}

func TestParseCandidate(t *testing.T) {
	tests := []struct {
		input       string
		expectedPrg string
		expectedSub string
	}{
		{"", "", ""},
		{"ffmpeg", "ffmpeg", ""},
		{"magick convert", "magick", "convert"},
		{"magick.exe convert", "magick.exe", "convert"},
		{"convert.exe", "convert.exe", ""},
		{"tool sub1 sub2", "tool", "sub1 sub2"},
	}

	for _, tt := range tests {
		prg, sub := parseCandidate(tt.input)
		if prg != tt.expectedPrg || sub != tt.expectedSub {
			t.Errorf("parseCandidate(%q) = (%q, %q), expected (%q, %q)",
				tt.input, prg, sub, tt.expectedPrg, tt.expectedSub)
		}
	}
}

func TestGlobalDeduplication(t *testing.T) {
	ClearCache()

	// Initial check caches result
	_, _ = CheckProgram(ProgramFFMpeg, "")

	// Check that cache is populated
	DefaultDetector.mu.RLock()
	cacheLen := len(DefaultDetector.cache)
	DefaultDetector.mu.RUnlock()

	if cacheLen == 0 {
		t.Errorf("expected global cache to contain at least 1 entry")
	}

	// Repeated checks from different simulated extensions reuse cache
	_, _ = CheckProgram(ProgramFFMpeg, "")
	_, _ = GetProgram(ProgramFFMpeg, "", nil)

	DefaultDetector.mu.RLock()
	cacheLenAfter := len(DefaultDetector.cache)
	DefaultDetector.mu.RUnlock()

	if cacheLenAfter != cacheLen {
		t.Errorf("expected cache length to remain %d, got %d", cacheLen, cacheLenAfter)
	}
}
