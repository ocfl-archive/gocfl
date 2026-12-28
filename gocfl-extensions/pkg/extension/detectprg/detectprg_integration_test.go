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

package detectprg_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/je4/utils/v2/pkg/zLogger"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/detectprg"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_indexer"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_thumbnail"
	ironmaiden "github.com/ocfl-archive/indexer/v3/pkg/indexer"
	"github.com/rs/zerolog"
)

var (
	mockBinaryPath string
	buildOnce      sync.Once
	buildErr       error
)

// buildMockHelper compiles a mock CLI tool binary that mimics ffmpeg, ffprobe, magick, convert, identify, gs, etc.
func buildMockHelper(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		tmpDir, err := os.MkdirTemp("", "mock_detectprg_build_*")
		if err != nil {
			buildErr = err
			return
		}

		srcPath := filepath.Join(tmpDir, "main.go")
		exeName := "mock_helper"
		if runtime.GOOS == "windows" {
			exeName += ".exe"
		}
		outPath := filepath.Join(tmpDir, exeName)

		source := `package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	exe := strings.ToLower(filepath.Base(os.Args[0]))
	exe = strings.TrimSuffix(exe, ".exe")
	args := os.Args[1:]
	argsJoined := strings.Join(args, " ")

	if strings.Contains(exe, "failing") || strings.Contains(argsJoined, "--fail") {
		fmt.Fprintln(os.Stderr, "error: command failed intentionally")
		os.Exit(1)
	}

	if strings.Contains(exe, "slow") || strings.Contains(argsJoined, "--sleep") {
		time.Sleep(1500 * time.Millisecond)
		fmt.Println("slow command finished")
		return
	}

	if strings.Contains(exe, "invalid_version") {
		fmt.Println("some random unknown software v0.0.1")
		return
	}

	switch {
	case strings.HasPrefix(exe, "ffmpeg"):
		if containsAny(args, "-version", "--version") {
			fmt.Println("ffmpeg version 6.1.1-full_build Copyright (c) 2000-2023 the FFmpeg developers")
			return
		}
		fmt.Printf("ffmpeg executed with args: %s\n", argsJoined)

	case strings.HasPrefix(exe, "ffprobe"):
		if containsAny(args, "-version", "--version") {
			fmt.Println("ffprobe version 6.1.1-full_build Copyright (c) 2000-2023 the FFmpeg developers")
			return
		}
		fmt.Printf("ffprobe executed with args: %s\n", argsJoined)

	case strings.HasPrefix(exe, "magick"):
		if len(args) > 0 && (args[0] == "convert" || args[0] == "identify") {
			sub := args[0]
			subArgs := args[1:]
			if containsAny(subArgs, "-version", "--version") {
				fmt.Println("Version: ImageMagick 7.1.1-20 Q16-HDRI x64 https://imagemagick.org")
				return
			}
			fmt.Printf("magick %s executed with args: %s\n", sub, strings.Join(subArgs, " "))
			return
		}
		if containsAny(args, "-version", "--version") {
			fmt.Println("Version: ImageMagick 7.1.1-20 Q16-HDRI x64 https://imagemagick.org")
			return
		}
		fmt.Printf("magick executed with args: %s\n", argsJoined)

	case strings.HasPrefix(exe, "convert"):
		if containsAny(args, "-version", "--version") {
			fmt.Println("Version: ImageMagick 6.9.12-93 Q16 x86_64")
			return
		}
		fmt.Printf("convert executed with args: %s\n", argsJoined)

	case strings.HasPrefix(exe, "identify"):
		if containsAny(args, "-version", "--version") {
			fmt.Println("Version: ImageMagick 6.9.12-93 Q16 x86_64")
			return
		}
		fmt.Printf("identify executed with args: %s\n", argsJoined)

	case strings.HasPrefix(exe, "gswin") || strings.HasPrefix(exe, "gs"):
		if containsAny(args, "-v", "-version", "--version") {
			fmt.Println("GPL Ghostscript 10.02.0 (2023-09-13)\nCopyright (C) 2023 Artifex Software, Inc.")
			return
		}
		fmt.Printf("ghostscript executed with args: %s\n", argsJoined)

	case strings.HasPrefix(exe, "custom"):
		if containsAny(args, "--version", "-version") {
			fmt.Println("CustomTool version 1.0.0")
			return
		}
		fmt.Printf("custom tool executed with args: %s\n", argsJoined)

	default:
		if containsAny(args, "--version", "-version", "-v") {
			fmt.Printf("%s version 1.0\n", exe)
			return
		}
		fmt.Printf("%s executed with args: %s\n", exe, argsJoined)
	}
}

func containsAny(slice []string, items ...string) bool {
	for _, s := range slice {
		for _, item := range items {
			if s == item {
				return true
			}
		}
	}
	return false
}
`
		if err := os.WriteFile(srcPath, []byte(source), 0644); err != nil {
			buildErr = err
			return
		}

		cmd := exec.Command("go", "build", "-o", outPath, srcPath)
		var out bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &out
		if err := cmd.Run(); err != nil {
			buildErr = fmt.Errorf("go build mock_helper failed: %w, output: %s", err, out.String())
			return
		}

		mockBinaryPath = outPath
	})

	if buildErr != nil {
		t.Fatalf("failed to build mock helper: %v", buildErr)
	}
	return mockBinaryPath
}

// setupMockBinDirectory creates a bin directory with mock executable copies/symlinks and configures PATH.
func setupMockBinDirectory(t *testing.T, names ...string) string {
	t.Helper()
	srcBinary := buildMockHelper(t)
	binDir := t.TempDir()

	for _, name := range names {
		dst := filepath.Join(binDir, name)
		if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(dst), ".exe") {
			dst += ".exe"
		}
		copyMockExecutable(t, srcBinary, dst)
	}

	// Update PATH for the test
	origPath := os.Getenv("PATH")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+origPath)

	return binDir
}

func copyMockExecutable(t *testing.T, src, dst string) {
	t.Helper()
	in, err := os.Open(src)
	if err != nil {
		t.Fatalf("failed to open src %s: %v", src, err)
	}
	defer func(in *os.File) {
		err := in.Close()
		if err != nil {

		}
	}(in)

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		t.Fatalf("failed to create dst %s: %v", dst, err)
	}
	defer func(out *os.File) {
		err := out.Close()
		if err != nil {

		}
	}(out)

	if _, err := io.Copy(out, in); err != nil {
		t.Fatalf("failed to copy binary from %s to %s: %v", src, dst, err)
	}
}

func createTestLogger(t *testing.T, buf *bytes.Buffer) (zLogger.ZLogger, ocfllogger.OCFLLogger) {
	t.Helper()
	zlogger := zerolog.New(buf)
	var _zlogger zLogger.ZLogger = &zlogger
	logger := ocfl.NewOCFLLogger(t.Context(), &zlogger, nil, version.V11, nil)
	return _zlogger, logger
}

func TestIntegration_DetectStandardProgramsInPath(t *testing.T) {
	// Set up mock binaries for all standard tools
	var toolNames []string
	if runtime.GOOS == "windows" {
		toolNames = []string{"ffmpeg.exe", "ffprobe.exe", "magick.exe", "gswin64c.exe"}
	} else {
		toolNames = []string{"ffmpeg", "ffprobe", "magick", "gs"}
	}
	setupMockBinDirectory(t, toolNames...)

	detector := detectprg.NewDetector()

	programs := []string{
		detectprg.ProgramFFMpeg,
		detectprg.ProgramFFProbe,
		detectprg.ProgramMagickConvert,
		detectprg.ProgramMagickIdentify,
		detectprg.ProgramGhostscript,
	}

	var logBuf bytes.Buffer
	_, ocflLog := createTestLogger(t, &logBuf)

	detected := detector.DetectPrograms(programs, ocflLog)

	for _, progKey := range programs {
		prog, found := detected[progKey]
		if !found {
			t.Errorf("expected program %s to be detected", progKey)
			continue
		}
		if prog.Path == "" {
			t.Errorf("expected non-empty Path for %s", progKey)
		}
		if prog.Prg == "" {
			t.Errorf("expected non-empty Prg for %s", progKey)
		}

		// Verify subcommand structure for magick tools
		if progKey == detectprg.ProgramMagickConvert {
			if prog.SubCommand != "convert" {
				t.Errorf("expected SubCommand 'convert' for %s, got '%s'", progKey, prog.SubCommand)
			}
		} else if progKey == detectprg.ProgramMagickIdentify {
			if prog.SubCommand != "identify" {
				t.Errorf("expected SubCommand 'identify' for %s, got '%s'", progKey, prog.SubCommand)
			}
		}

		// Verify real command execution via BuildCommand
		cmd := prog.BuildCommand("--test-arg", "sample.txt")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Errorf("executing BuildCommand for %s failed: %v, output: %s", progKey, err, string(out))
		}
		if !strings.Contains(string(out), "executed with args") {
			t.Errorf("unexpected output from BuildCommand for %s: %s", progKey, string(out))
		}
	}

	// Verify logging
	logOutput := logBuf.String()
	for _, progKey := range programs {
		if !strings.Contains(logOutput, fmt.Sprintf("External tool '%s' found at:", progKey)) {
			t.Errorf("expected log to mention found tool %s, logs:\n%s", progKey, logOutput)
		}
	}
}

func TestIntegration_FallbackCandidateResolution(t *testing.T) {
	// Test candidate fallback:
	// 1) First candidate binary produces invalid version output (fails regex)
	// 2) Second candidate fails execution (non-zero exit)
	// 3) Third candidate succeeds with valid version regex
	binDir := t.TempDir()
	srcBinary := buildMockHelper(t)

	candInvalid := "invalid_version_tool"
	candFailing := "failing_cand_tool"
	candValid := "custom_valid_tool"
	if runtime.GOOS == "windows" {
		candInvalid += ".exe"
		candFailing += ".exe"
		candValid += ".exe"
	}

	copyMockExecutable(t, srcBinary, filepath.Join(binDir, candInvalid))
	copyMockExecutable(t, srcBinary, filepath.Join(binDir, candFailing))
	copyMockExecutable(t, srcBinary, filepath.Join(binDir, candValid))

	origPath := os.Getenv("PATH")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+origPath)

	detector := detectprg.NewDetector()
	detector.RegisterProgram("fallback_test_tool", detectprg.ProgramDef{
		Name:   []string{"non_existing_cand", candInvalid, candFailing, candValid},
		Param:  []string{"--version"},
		Result: regexp.MustCompile(`^CustomTool version `),
	})

	prg, ok := detector.GetProgram("fallback_test_tool", "", nil)
	if !ok {
		t.Fatalf("expected fallback candidate to be resolved and found")
	}

	expectedPath := filepath.Join(binDir, candValid)
	if prg.Path != expectedPath {
		t.Errorf("expected resolved path '%s', got '%s'", expectedPath, prg.Path)
	}

	// Verify the detected fallback tool executes properly
	cmd := prg.BuildCommand("run-fallback")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to execute resolved fallback tool: %v", err)
	}
	if !strings.Contains(string(out), "custom tool executed") {
		t.Errorf("unexpected output from fallback tool: %s", string(out))
	}
}

func TestIntegration_CommandContextCancellation(t *testing.T) {
	setupMockBinDirectory(t, "slow_tool")

	detector := detectprg.NewDetector()
	detector.RegisterProgram("slow_tool", detectprg.ProgramDef{
		Name:  []string{"slow_tool"},
		Param: []string{"--version"},
	})

	prg, ok := detector.GetProgram("slow_tool", "", nil)
	if !ok {
		t.Fatalf("failed to detect slow_tool")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	cmd := prg.BuildCommandContext(ctx, "--sleep")
	err := cmd.Run()
	elapsed := time.Since(start)

	if err == nil {
		t.Fatalf("expected command execution to fail due to context timeout")
	}
	if elapsed > 1200*time.Millisecond {
		t.Fatalf("command was not cancelled in time, took %v", elapsed)
	}
}

func TestIntegration_GuessPathWithSpaces(t *testing.T) {
	// Test detecting a tool by providing an explicit guess path, including paths with spaces
	baseDir := t.TempDir()
	folderWithSpaces := filepath.Join(baseDir, "Program Files Custom", "Tool Dir")
	if err := os.MkdirAll(folderWithSpaces, 0755); err != nil {
		t.Fatalf("failed to create directory with spaces: %v", err)
	}

	srcBinary := buildMockHelper(t)
	customToolName := "custom_tool"
	if runtime.GOOS == "windows" {
		customToolName += ".exe"
	}
	customPath := filepath.Join(folderWithSpaces, customToolName)
	copyMockExecutable(t, srcBinary, customPath)

	detector := detectprg.NewDetector()

	// Guess with full path
	resolvedPath, ok := detector.CheckProgram("custom_tool", customPath)
	if !ok {
		t.Fatalf("expected custom tool to be found via guess path: %s", customPath)
	}
	if resolvedPath != customPath {
		t.Errorf("expected resolved path '%s', got '%s'", customPath, resolvedPath)
	}

	// Guess with subcommand in path with spaces e.g. "C:\...\custom_tool.exe subcommand"
	guessWithSub := customPath + " mysubcommand"
	resolvedWithSub, ok := detector.CheckProgram("custom_with_sub", guessWithSub)
	if !ok {
		t.Fatalf("expected custom tool with subcommand to be found: %s", guessWithSub)
	}
	expectedFullPrg := customPath + " mysubcommand"
	if resolvedWithSub != expectedFullPrg {
		t.Errorf("expected '%s', got '%s'", expectedFullPrg, resolvedWithSub)
	}
}

func TestIntegration_ConcurrentDeduplication(t *testing.T) {
	setupMockBinDirectory(t, "ffmpeg", "ffprobe", "magick", "gs", "gswin64c")

	detector := detectprg.NewDetector()

	var wg sync.WaitGroup
	workers := 8
	iterations := 5

	for i := range workers {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for range iterations {
				_, _ = detector.GetProgram(detectprg.ProgramFFMpeg, "", nil)
				_, _ = detector.GetProgram(detectprg.ProgramFFProbe, "", nil)
				_, _ = detector.GetProgram(detectprg.ProgramMagickConvert, "", nil)
				_, _ = detector.GetProgram(detectprg.ProgramGhostscript, "", nil)
				_, _ = detector.GetProgram("non_existent_tool", "", nil)
			}
		}(i)
	}
	wg.Wait()
}

func TestIntegration_IndexerAutoconfig(t *testing.T) {
	// Test integration between detectprg and ext_NNNN_indexer
	setupMockBinDirectory(t, "ffprobe", "magick")

	// Reset default detector cache to ensure fresh scan
	detectprg.ClearCache()

	conf := &ironmaiden.Config{
		FFMPEG: ironmaiden.ConfigFFMPEG{
			Enabled: true,
		},
		ImageMagick: ironmaiden.ConfigImageMagick{
			Enabled: true,
		},
	}

	var logBuf bytes.Buffer
	_, ocflLog := createTestLogger(t, &logBuf)

	mini, err := ext_NNNN_indexer.Autoconfig(conf, ocflLog)
	if err != nil {
		t.Fatalf("indexer.Autoconfig failed: %v", err)
	}

	if !conf.FFMPEG.Enabled {
		t.Errorf("expected FFMPEG to remain enabled when ffprobe is found")
	}
	if conf.FFMPEG.FFProbe == "" {
		t.Errorf("expected FFMPEG.FFProbe path to be set")
	}

	if !conf.ImageMagick.Enabled {
		t.Errorf("expected ImageMagick to remain enabled when convert and identify are found")
	}
	if conf.ImageMagick.Convert == "" || conf.ImageMagick.Identify == "" {
		t.Errorf("expected Convert (%s) and Identify (%s) paths to be set", conf.ImageMagick.Convert, conf.ImageMagick.Identify)
	}

	if mini == nil {
		t.Fatalf("expected non-nil miniConfig")
	}
	if mini["ffmpeg.enabled"] != true {
		t.Errorf("expected ffmpeg.enabled in miniConfig")
	}
	if mini["imagemagick.enabled"] != true {
		t.Errorf("expected imagemagick.enabled in miniConfig")
	}
}

func TestIntegration_ThumbnailAutoconfigAndScriptGeneration(t *testing.T) {
	// Test integration between detectprg and ext_NNNN_thumbnail
	setupMockBinDirectory(t, "ffmpeg", "magick", "gs", "gswin64c")

	detectprg.ClearCache()

	var logBuf bytes.Buffer
	zlog, _ := createTestLogger(t, &logBuf)

	// 1. Test Autoconfig
	thumbConf := &ext_NNNN_thumbnail.ConfigThumbnail{}
	mini, err := ext_NNNN_thumbnail.Autoconfig(thumbConf, map[string]string{}, zlog)
	if err != nil {
		t.Fatalf("thumbnail.Autoconfig failed: %v", err)
	}
	if mini == nil {
		t.Fatalf("expected non-nil miniConfig")
	}

	// 2. Test InitConfig which writes replaced scripts
	tmpScriptDir := filepath.Join(t.TempDir(), "scripts")
	newConf, miniInit, err := ext_NNNN_thumbnail.InitConfig(thumbConf, tmpScriptDir, zlog)
	if err != nil {
		t.Fatalf("thumbnail.InitConfig failed: %v", err)
	}
	if newConf == nil || miniInit == nil {
		t.Fatalf("expected non-nil newConf and miniInit")
	}

	// Check that scripts were generated and placeholders were replaced
	entries, err := os.ReadDir(tmpScriptDir)
	if err != nil {
		t.Fatalf("failed to read generated script directory: %v", err)
	}
	if len(entries) == 0 {
		t.Fatalf("expected generated scripts in %s, found none", tmpScriptDir)
	}

	for _, entry := range entries {
		scriptPath := filepath.Join(tmpScriptDir, entry.Name())
		content, err := os.ReadFile(scriptPath)
		if err != nil {
			t.Fatalf("failed to read script %s: %v", scriptPath, err)
		}
		scriptStr := string(content)

		// Placeholders should have been replaced
		if strings.Contains(scriptStr, "%%CONVERT%%") ||
			strings.Contains(scriptStr, "%%FFMPEG%%") ||
			strings.Contains(scriptStr, "%%GHOSTSCRIPT%%") {
			t.Errorf("script %s still contains unreplaced placeholders:\n%s", entry.Name(), scriptStr)
		}
	}
}

func TestIntegration_MissingProgramLogging(t *testing.T) {
	detector := detectprg.NewDetector()

	var logBuf bytes.Buffer
	_, ocflLog := createTestLogger(t, &logBuf)

	prg, ok := detector.GetProgram("completely_nonexistent_binary_xyz", "", ocflLog)
	if ok || prg.Path != "" {
		t.Errorf("expected nonexistent program to not be found, got %+v", prg)
	}

	logOutput := logBuf.String()
	expectedLog := "External tool 'completely_nonexistent_binary_xyz' not found on system"
	if !strings.Contains(logOutput, expectedLog) {
		t.Errorf("expected log to contain %q, got:\n%s", expectedLog, logOutput)
	}
}

func TestIntegration_UnregisteredProgramDetection(t *testing.T) {
	setupMockBinDirectory(t, "custom_unregistered_tool")

	detector := detectprg.NewDetector()

	// Tool is not in defaultProgramList, but should be found via default fallback using --version
	prg, ok := detector.GetProgram("custom_unregistered_tool", "", nil)
	if !ok {
		t.Fatalf("expected unregistered tool to be found via default --version fallback")
	}

	if prg.Path == "" {
		t.Errorf("expected non-empty path for unregistered tool")
	}

	// Verify it can execute
	cmd := prg.BuildCommand("some", "arguments")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to execute unregistered tool: %v", err)
	}
	if !strings.Contains(string(out), "custom tool executed") {
		t.Errorf("unexpected output: %s", string(out))
	}
}

func TestIntegration_SWAvailableAndReplaceAllTokens(t *testing.T) {
	prgs := map[string]detectprg.Program{
		detectprg.ProgramMagickConvert: {
			Path:       "/usr/bin/magick",
			SubCommand: "convert",
			Prg:        "/usr/bin/magick convert",
			Params:     "-quality 85",
		},
		detectprg.ProgramMagickIdentify: {
			Path:       "/usr/bin/magick",
			SubCommand: "identify",
			Prg:        "/usr/bin/magick identify",
			Params:     "-verbose",
		},
		detectprg.ProgramFFMpeg: {
			Path:       "/usr/bin/ffmpeg",
			SubCommand: "",
			Prg:        "/usr/bin/ffmpeg",
			Params:     "-hide_banner",
		},
		detectprg.ProgramFFProbe: {
			Path:       "/usr/bin/ffprobe",
			SubCommand: "",
			Prg:        "/usr/bin/ffprobe",
			Params:     "-show_format",
		},
		detectprg.ProgramGhostscript: {
			Path:       "/usr/bin/gs",
			SubCommand: "",
			Prg:        "/usr/bin/gs",
			Params:     "-dQUIET",
		},
	}

	detector := detectprg.NewDetector()

	template := "%%CONVERT%% %%CONVERT_PARAMS%% -in in.pdf | %%IDENTIFY%% %%IDENTIFY_PARAMS%% | %%FFMPEG%% %%FFMPEG_PARAMS%% | %%FFPROBE%% %%FFPROBE_PARAMS%% | %%GHOSTSCRIPT%% %%GHOSTSCRIPT_PARAMS%%"
	if !detector.SWAvailable(template, prgs, nil) {
		t.Fatalf("expected template to be available with all tools provided")
	}

	replaced := detector.SWDoReplace(template, prgs)
	expected := "/usr/bin/magick convert -quality 85 -in in.pdf | /usr/bin/magick identify -verbose | /usr/bin/ffmpeg -hide_banner | /usr/bin/ffprobe -show_format | /usr/bin/gs -dQUIET"
	if replaced != expected {
		t.Errorf("SWDoReplace result mismatch.\nExpected: %s\nGot:      %s", expected, replaced)
	}

	// Missing one tool should cause SWAvailable to return false
	delete(prgs, detectprg.ProgramFFProbe)
	if detector.SWAvailable(template, prgs, nil) {
		t.Errorf("expected template to be unavailable when FFProbe is missing")
	}
}
