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

// Package detectprg provides centralized, thread-safe and deduplicated detection
// and verification of external software binaries and tools required by OCFL extensions.
package detectprg

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

// Standard program identifiers used across OCFL extensions.
const (
	ProgramGhostscript    = "ghostscript"
	ProgramMagickConvert  = "magickconvert"
	ProgramMagickIdentify = "magickidentify"
	ProgramFFMpeg         = "ffmpeg"
	ProgramFFProbe        = "ffprobe"
)

// Program contains resolved execution details for an external binary.
type Program struct {
	Path       string // Full path to the executable binary file (e.g. "C:\Program Files\...\magick.exe" or "/usr/bin/convert")
	SubCommand string // Subcommand if any (e.g. "convert" for IM7, or "" if none)
	Prg        string // Full command string including binary and subcommand (e.g. "magick.exe convert")
	Params     string // Default parameters, if any
}

// BuildCommand creates an exec.Cmd with Path and optional SubCommand prepended to args.
func (p Program) BuildCommand(args ...string) *exec.Cmd {
	var cmdArgs []string
	if p.SubCommand != "" {
		cmdArgs = append(cmdArgs, strings.Fields(p.SubCommand)...)
	}
	cmdArgs = append(cmdArgs, args...)
	return exec.Command(p.Path, cmdArgs...)
}

// BuildCommandContext creates an exec.Cmd with context, Path and optional SubCommand prepended to args.
func (p Program) BuildCommandContext(ctx context.Context, args ...string) *exec.Cmd {
	var cmdArgs []string
	if p.SubCommand != "" {
		cmdArgs = append(cmdArgs, strings.Fields(p.SubCommand)...)
	}
	cmdArgs = append(cmdArgs, args...)
	return exec.CommandContext(ctx, p.Path, cmdArgs...)
}

// ProgramDef defines how a specific tool is searched and verified.
type ProgramDef struct {
	Name   []string       // Candidate executable names or command strings
	Param  []string       // CLI arguments passed to verify version (e.g. ["-version"])
	Result *regexp.Regexp // Regular expression expected in stdout/stderr
}

type checkResult struct {
	path       string
	subCommand string
	prg        string
	ok         bool
}

// Detector manages external software discovery with built-in result caching (deduplication)
// to prevent redundant process executions across multiple extensions.
type Detector struct {
	mu       sync.RWMutex
	cache    map[string]checkResult
	programs map[string]ProgramDef
}

// NewDetector creates a new Detector initialized with default platform program definitions.
func NewDetector() *Detector {
	d := &Detector{
		cache:    make(map[string]checkResult),
		programs: make(map[string]ProgramDef),
	}
	maps.Copy(d.programs, defaultProgramList)
	return d
}

// DefaultDetector is the global singleton detector used across extensions.
var DefaultDetector = NewDetector()

// RegisterProgram registers or overrides a program definition in the detector.
func (d *Detector) RegisterProgram(name string, def ProgramDef) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.programs[name] = def
}

// ClearCache clears all cached detection results. Useful for testing or re-probing environment.
func (d *Detector) ClearCache() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.cache = make(map[string]checkResult)
}

// parseCandidate splits a candidate name into executable path/name and subcommand.
// It handles paths containing spaces as well as subcommands like "magick convert".
func parseCandidate(name string) (prg string, subCommand string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ""
	}
	// Case 1: The entire name resolves directly to an executable
	if _, err := exec.LookPath(name); err == nil {
		return name, ""
	}
	// Case 2: Check if splitting at the last space gives a resolvable executable
	if idx := strings.LastIndex(name, " "); idx != -1 {
		candidatePrg := strings.TrimSpace(name[:idx])
		candidateSub := strings.TrimSpace(name[idx+1:])
		if _, err := exec.LookPath(candidatePrg); err == nil {
			return candidatePrg, candidateSub
		}
	}
	// Case 3: Fall back to first field as executable, rest as subcommand
	fields := strings.Fields(name)
	if len(fields) > 1 {
		return fields[0], strings.Join(fields[1:], " ")
	}
	return name, ""
}

// doCheck searches for the given program in PATH / filesystem and verifies its output against resultRegex.
func doCheck(prg string, params []string, resultRegex *regexp.Regexp) (string, bool) {
	exePath, err := exec.LookPath(prg)
	if err != nil {
		return "", false
	}
	if absPath, err := filepath.Abs(exePath); err == nil {
		exePath = absPath
	}

	var outb, errb bytes.Buffer
	cmd := exec.Command(exePath, params...)
	cmd.Stdout = &outb
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return "", false
	}
	if resultRegex == nil || resultRegex.Match(outb.Bytes()) || resultRegex.Match(errb.Bytes()) {
		return exePath, true
	}
	return "", false
}

// CheckProgram checks whether a program exists on the host and meets verification requirements.
// Results are cached to avoid redundant filesystem scans and subprocess spawns.
func (d *Detector) CheckProgram(command, guess string) (string, bool) {
	cacheKey := fmt.Sprintf("%s|%s", command, guess)

	d.mu.RLock()
	if res, exists := d.cache[cacheKey]; exists {
		d.mu.RUnlock()
		return res.prg, res.ok
	}
	d.mu.RUnlock()

	d.mu.Lock()
	defer d.mu.Unlock()

	// Double-check after acquiring write lock
	if res, exists := d.cache[cacheKey]; exists {
		return res.prg, res.ok
	}

	pw, ok := d.programs[command]
	if !ok {
		// If command is not a known identifier, treat command itself as the program name
		pw = ProgramDef{
			Name:   []string{command},
			Param:  []string{"--version"},
			Result: nil,
		}
	}

	names := pw.Name
	if guess != "" {
		names = append([]string{guess}, names...)
	}

	for _, name := range names {
		prg, subCommand := parseCandidate(name)
		var params []string
		if subCommand != "" {
			params = append(params, strings.Fields(subCommand)...)
		}
		params = append(params, pw.Param...)
		if binPath, found := doCheck(prg, params, pw.Result); found {
			fullPrg := binPath
			if subCommand != "" {
				fullPrg = binPath + " " + subCommand
			}
			res := checkResult{
				path:       binPath,
				subCommand: subCommand,
				prg:        fullPrg,
				ok:         true,
			}
			d.cache[cacheKey] = res
			return res.prg, true
		}
	}

	d.cache[cacheKey] = checkResult{path: "", subCommand: "", prg: "", ok: false}
	return "", false
}

// GetProgram resolves a single program by name and logs status via logger if provided.
func (d *Detector) GetProgram(command string, guess string, logger ocfllogger.OCFLLogger) (Program, bool) {
	cacheKey := fmt.Sprintf("%s|%s", command, guess)
	_, ok := d.CheckProgram(command, guess)
	if !ok {
		if logger != nil {
			logger.Info().Msgf("External tool '%s' not found on system", command)
		}
		return Program{}, false
	}

	d.mu.RLock()
	res := d.cache[cacheKey]
	d.mu.RUnlock()

	if logger != nil {
		logger.Info().Msgf("External tool '%s' found at: %s", command, res.prg)
	}

	return Program{
		Path:       res.path,
		SubCommand: res.subCommand,
		Prg:        res.prg,
		Params:     "",
	}, true
}

// DetectPrograms resolves a list of programs and returns a map of available programs.
func (d *Detector) DetectPrograms(commands []string, logger ocfllogger.OCFLLogger) map[string]Program {
	result := make(map[string]Program)
	for _, cmd := range commands {
		if p, ok := d.GetProgram(cmd, "", logger); ok {
			result[cmd] = p
		}
	}
	return result
}

// SWAvailable checks whether all tool placeholders referenced in str are satisfied by prgs.
func (d *Detector) SWAvailable(str string, prgs map[string]Program, logger ocfllogger.OCFLLogger) bool {
	var prgNames []string
	for k := range prgs {
		prgNames = append(prgNames, k)
	}

	if (strings.Contains(str, "%%FFMPEG%%") || strings.Contains(str, "%%FFMPEG_BIN%%")) && !slices.Contains(prgNames, ProgramFFMpeg) {
		if logger != nil {
			logger.Info().Msgf("FFmpeg not found - ignoring rule '%s'", str)
		}
		return false
	}
	if (strings.Contains(str, "%%FFPROBE%%") || strings.Contains(str, "%%FFPROBE_BIN%%")) && !slices.Contains(prgNames, ProgramFFProbe) {
		if logger != nil {
			logger.Info().Msgf("FFprobe not found - ignoring rule '%s'", str)
		}
		return false
	}
	if (strings.Contains(str, "%%CONVERT%%") || strings.Contains(str, "%%CONVERT_BIN%%")) && !slices.Contains(prgNames, ProgramMagickConvert) {
		if logger != nil {
			logger.Info().Msgf("ImageMagick convert not found - ignoring rule '%s'", str)
		}
		return false
	}
	if (strings.Contains(str, "%%IDENTIFY%%") || strings.Contains(str, "%%IDENTIFY_BIN%%")) && !slices.Contains(prgNames, ProgramMagickIdentify) {
		if logger != nil {
			logger.Info().Msgf("ImageMagick identify not found - ignoring rule '%s'", str)
		}
		return false
	}
	if (strings.Contains(str, "%%GHOSTSCRIPT%%") || strings.Contains(str, "%%GHOSTSCRIPT_BIN%%")) && !slices.Contains(prgNames, ProgramGhostscript) {
		if logger != nil {
			logger.Info().Msgf("Ghostscript not found - ignoring rule '%s'", str)
		}
		return false
	}
	return true
}

// SWDoReplace replaces placeholders in str with the resolved program paths and parameters.
func (d *Detector) SWDoReplace(str string, prgs map[string]Program) string {
	if prg, ok := prgs[ProgramMagickConvert]; ok {
		str = strings.ReplaceAll(str, "%%CONVERT%%", prg.Prg)
		str = strings.ReplaceAll(str, "%%CONVERT_BIN%%", prg.Path)
		str = strings.ReplaceAll(str, "%%CONVERT_SUB%%", prg.SubCommand)
		str = strings.ReplaceAll(str, "%%CONVERT_PARAMS%%", prg.Params)
	}
	if prg, ok := prgs[ProgramMagickIdentify]; ok {
		str = strings.ReplaceAll(str, "%%IDENTIFY%%", prg.Prg)
		str = strings.ReplaceAll(str, "%%IDENTIFY_BIN%%", prg.Path)
		str = strings.ReplaceAll(str, "%%IDENTIFY_SUB%%", prg.SubCommand)
		str = strings.ReplaceAll(str, "%%IDENTIFY_PARAMS%%", prg.Params)
	}
	if prg, ok := prgs[ProgramFFMpeg]; ok {
		str = strings.ReplaceAll(str, "%%FFMPEG%%", prg.Prg)
		str = strings.ReplaceAll(str, "%%FFMPEG_BIN%%", prg.Path)
		str = strings.ReplaceAll(str, "%%FFMPEG_SUB%%", prg.SubCommand)
		str = strings.ReplaceAll(str, "%%FFMPEG_PARAMS%%", prg.Params)
	}
	if prg, ok := prgs[ProgramFFProbe]; ok {
		str = strings.ReplaceAll(str, "%%FFPROBE%%", prg.Prg)
		str = strings.ReplaceAll(str, "%%FFPROBE_BIN%%", prg.Path)
		str = strings.ReplaceAll(str, "%%FFPROBE_SUB%%", prg.SubCommand)
		str = strings.ReplaceAll(str, "%%FFPROBE_PARAMS%%", prg.Params)
	}
	if prg, ok := prgs[ProgramGhostscript]; ok {
		str = strings.ReplaceAll(str, "%%GHOSTSCRIPT%%", prg.Prg)
		str = strings.ReplaceAll(str, "%%GHOSTSCRIPT_BIN%%", prg.Path)
		str = strings.ReplaceAll(str, "%%GHOSTSCRIPT_SUB%%", prg.SubCommand)
		str = strings.ReplaceAll(str, "%%GHOSTSCRIPT_PARAMS%%", prg.Params)
	}
	return str
}

// Package-level convenience functions delegating to DefaultDetector:

// CheckProgram checks if a program is available using the default detector with caching.
func CheckProgram(command, guess string) (string, bool) {
	return DefaultDetector.CheckProgram(command, guess)
}

// GetProgram returns resolved Program information using the default detector with caching.
func GetProgram(command string, guess string, logger ocfllogger.OCFLLogger) (Program, bool) {
	return DefaultDetector.GetProgram(command, guess, logger)
}

// DetectPrograms detects multiple programs using the default detector with caching.
func DetectPrograms(commands []string, logger ocfllogger.OCFLLogger) map[string]Program {
	return DefaultDetector.DetectPrograms(commands, logger)
}

// ClearCache clears cached results in the default detector.
func ClearCache() {
	DefaultDetector.ClearCache()
}

// SWAvailable checks placeholder compatibility using the default detector.
func SWAvailable(str string, prgs map[string]Program, logger ocfllogger.OCFLLogger) bool {
	return DefaultDetector.SWAvailable(str, prgs, logger)
}

// SWDoReplace performs placeholder substitution using the default detector.
func SWDoReplace(str string, prgs map[string]Program) string {
	return DefaultDetector.SWDoReplace(str, prgs)
}
