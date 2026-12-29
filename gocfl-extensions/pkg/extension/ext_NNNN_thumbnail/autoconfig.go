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
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/je4/utils/v2/pkg/zLogger"
	extensiontypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	thumbnaildata "github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_thumbnail/data"
	"github.com/rs/zerolog"
	"go.ub.unibas.ch/config/pkg/types"
)

func quoteShellArg(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

// formatScriptCommand builds the shell command used to invoke an extracted helper script.
// On Windows it invokes PowerShell with the normalized script path; on Unix-like systems
// it quotes the extracted scriptPath inside scriptFolder for "bash -c".
func formatScriptCommand(goos, script, scriptPath, fnCommand string) string {
	if goos == "windows" {
		args := ""
		if len(fnCommand) > len(script)+1 {
			args = fnCommand[len(script)+1:]
		}
		return fmt.Sprintf("powershell -File \"%s\" %s", filepath.ToSlash(scriptPath), args)
	}
	args := ""
	if len(fnCommand) > len(script) {
		args = fnCommand[len(script):]
	}
	return "bash -c " + quoteShellArg(quoteShellArg(scriptPath)+args)
}

func usesGoVips() bool {
	return hasGoVips || registeredImageThumbnailProvider() != nil
}

func removeImageMagickFunctions(conf *ConfigThumbnail, logger zLogger.ZLogger) []extensiontypes.ConfigNotice {
	if !usesGoVips() || conf == nil {
		return nil
	}
	var removed []string
	for key := range conf.Function {
		if strings.EqualFold(key, "Images") || strings.EqualFold(key, "CR2") {
			delete(conf.Function, key)
			removed = append(removed, key)
		}
	}
	if len(removed) == 0 {
		return nil
	}
	if logger != nil {
		logger.Info().Msg("govips enabled - skipping ImageMagick-based image thumbnail functions")
	}
	return []extensiontypes.ConfigNotice{{
		Level:     extensiontypes.NoticeInfo,
		Component: "govips",
		Message:   "govips enabled - skipping ImageMagick-based image thumbnail functions",
	}}
}

// Autoconfig decodes the embedded thumbnail.toml definition and filters configured functions
// against the software detected on the host. It does not extract scripts to disk.
func Autoconfig(conf *ConfigThumbnail, scripts map[string]string, logger zLogger.ZLogger) (types.MiniConfig, error) {
	mini, _, err := autoconfigWithNotices(conf, scripts, logger)
	return mini, err
}

// autoconfigWithNotices performs the same checks as Autoconfig and also returns structured
// ConfigNotice entries for any removed functions.
func autoconfigWithNotices(conf *ConfigThumbnail, scripts map[string]string, logger zLogger.ZLogger) (types.MiniConfig, []extensiontypes.ConfigNotice, error) {
	if logger == nil {
		l := zerolog.Nop()
		logger = &l
	}
	prgs := DetectPrg(logger)
	if conf == nil {
		conf = &ConfigThumbnail{}
	}
	miniConfig := types.MiniConfig{}
	var notices []extensiontypes.ConfigNotice

	if _, err := toml.Decode(thumbnaildata.ThumbnailConfigString, conf); err != nil {
		logger.Fatal().Err(err).Msg("cannot decode internal:thumbnail/thumbnail.toml")
	}
	notices = append(notices, removeImageMagickFunctions(conf, logger)...)
	for key, fn := range conf.Function {
		if !SWAvailable(fn.Command, prgs, logger) {
			logger.Info().Msgf("removing function %s", key)
			notices = append(notices, extensiontypes.ConfigNotice{
				Level:     extensiontypes.NoticeWarning,
				Component: "function." + strings.ToLower(key),
				Message:   fmt.Sprintf("function %s removed - required software not available", key),
			})
			delete(conf.Function, key)
			continue
		}
		var isScript bool
		for script := range scripts {
			if strings.HasPrefix(fn.Command, script) {
				isScript = true
			}
		}
		if !isScript {
			if !strings.HasPrefix(fn.Command, "%%") {
				logger.Info().Msgf("removing function %s - no script and no prefix %%", key)
				notices = append(notices, extensiontypes.ConfigNotice{
					Level:     extensiontypes.NoticeWarning,
					Component: "function." + strings.ToLower(key),
					Message:   fmt.Sprintf("function %s removed - no script and no software prefix", key),
				})
				delete(conf.Function, key)
				continue
			} else {
				conf.Function[key].Command = SWDoReplace(fn.Command, prgs)
			}
			miniConfig[fmt.Sprintf("function.%s.command", strings.ToLower(key))] = fn.Command
		}
	}
	return miniConfig, notices, nil
}

// InitConfig initializes thumbnail configuration by extracting available embedded helper
// scripts into scriptFolder (replacing tool placeholders and rewriting commands), removing
// functions whose required software is missing, and returning the updated config and MiniConfig.
func InitConfig(conf *ConfigThumbnail, scriptFolder string, logger zLogger.ZLogger) (*ConfigThumbnail, types.MiniConfig, error) {
	newConf, mini, _, err := initConfigWithNotices(conf, scriptFolder, logger)
	return newConf, mini, err
}

// initConfigWithNotices performs the same initialization as InitConfig and also returns
// structured ConfigNotice entries for skipped scripts and removed functions.
func initConfigWithNotices(conf *ConfigThumbnail, scriptFolder string, logger zLogger.ZLogger) (*ConfigThumbnail, types.MiniConfig, []extensiontypes.ConfigNotice, error) {
	if logger == nil {
		l := zerolog.Nop()
		logger = &l
	}
	prgs := DetectPrg(logger)
	var scripts = map[string]string{}
	miniConfig := types.MiniConfig{}
	var notices []extensiontypes.ConfigNotice

	//newConf := &config.Thumbnail{Function: map[string]*config.ThumbnailFunction{}}
	if _, err := toml.Decode(thumbnaildata.ThumbnailConfigString, conf); err != nil {
		logger.Error().Err(err).Msg("cannot decode thumbnail config")
		notices = append(notices, extensiontypes.ConfigNotice{
			Level:     extensiontypes.NoticeError,
			Component: "config",
			Message:   "cannot decode embedded thumbnail config",
			Hint:      err.Error(),
		})
	}
	notices = append(notices, removeImageMagickFunctions(conf, logger)...)
	/*
		for key, fn := range newConf.Function {
			conf.Function[key] = fn
		}
	*/

	// get all script files
	files, err := fs.ReadDir(thumbnaildata.ThumbnailFS, "scripts")
	if err != nil {
		logger.Fatal().Err(err).Msg("cannot read internal:thumbnail/scripts")
	}
	if len(files) > 0 {
		if err := os.MkdirAll(scriptFolder, 0755); err != nil {
			logger.Fatal().Err(err).Msgf("cannot create script folder: %s", scriptFolder)
		}
	}
	// copy the script files while replacing software variables
	for _, f := range files {
		script := f.Name()
		contentBytes, err := fs.ReadFile(thumbnaildata.ThumbnailFS, path.Join("scripts", script))
		if err != nil {
			logger.Fatal().Err(err).Msgf("cannot read script %s", script)
		}
		contentStr := string(contentBytes)
		// ignore script, if we do not have the software for it
		if !SWAvailable(contentStr, prgs, logger) {
			logger.Info().Msgf("ignoring script %s", script)
			notices = append(notices, extensiontypes.ConfigNotice{
				Level:     extensiontypes.NoticeWarning,
				Component: "script." + script,
				Message:   fmt.Sprintf("script %s ignored - required software not available", script),
			})
			continue
		}
		contentStr = SWDoReplace(contentStr, prgs)
		logger.Info().Msgf("storing script %s", path.Join(scriptFolder, script))
		if err := os.WriteFile(path.Join(scriptFolder, script), []byte(contentStr), 0755); err != nil {
			logger.Error().Msgf("cannot write script file: %v", err)
			notices = append(notices, extensiontypes.ConfigNotice{
				Level:     extensiontypes.NoticeError,
				Component: "script." + script,
				Message:   fmt.Sprintf("cannot write script %s", script),
				Hint:      err.Error(),
			})
			continue
		}
		scripts[script] = path.Join(scriptFolder, script)
	}
	for key, fn := range conf.Function {
		if !SWAvailable(fn.Command, prgs, logger) {
			logger.Info().Msgf("removing function %s", key)
			notices = append(notices, extensiontypes.ConfigNotice{
				Level:     extensiontypes.NoticeWarning,
				Component: "function." + strings.ToLower(key),
				Message:   fmt.Sprintf("function %s removed - required software not available", key),
			})
			delete(conf.Function, key)
			continue
		}
		//		var isScript bool
		for script, p := range scripts {
			if strings.HasPrefix(fn.Command, script) {
				//				isScript = true
				conf.Function[key].Command = formatScriptCommand(runtime.GOOS, script, p, fn.Command)
				miniConfig[fmt.Sprintf("function.%s.command", strings.ToLower(key))] = conf.Function[key].Command
				break
			}
		}
		/*
			if !isScript && !strings.HasPrefix(fn.Command, "%%") {
				logger.Info().Msgf("removing function %s - no script and no prefix %%", key)
				delete(conf.Function, key)
				continue
			}
		*/
		conf.Function[key].Command = SWDoReplace(fn.Command, prgs)
		miniConfig[fmt.Sprintf("function.%s.command", strings.ToLower(key))] = conf.Function[key].Command
		miniConfig[fmt.Sprintf("function.%s.id", strings.ToLower(key))] = conf.Function[key].ID
		miniConfig[fmt.Sprintf("function.%s.title", strings.ToLower(key))] = conf.Function[key].Title
		miniConfig[fmt.Sprintf("function.%s.pronoms", strings.ToLower(key))] = conf.Function[key].Pronoms
		miniConfig[fmt.Sprintf("function.%s.mime", strings.ToLower(key))] = conf.Function[key].Mime
		miniConfig[fmt.Sprintf("function.%s.types", strings.ToLower(key))] = conf.Function[key].Types
		miniConfig[fmt.Sprintf("function.%s.timeout", strings.ToLower(key))] = conf.Function[key].Timeout.String()

	}
	return conf, miniConfig, notices, nil
}

var (
	_ = Autoconfig
	_ = InitConfig
)
