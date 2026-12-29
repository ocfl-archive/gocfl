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

package cmd

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"emperror.dev/errors"
	"github.com/BurntSushi/toml"
	"github.com/ocfl-archive/gocfl/gocfl-cli/v4/config"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/util"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_indexer"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_thumbnail"
	"github.com/spf13/cobra"
	"go.ub.unibas.ch/config/pkg/types"
)

var initConfigCmd = &cobra.Command{
	Use:     "initconfig [path to config folder]",
	Aliases: []string{},
	Short:   "store configuration of gocfl in toml format",
	//Long:    "an utterly useless command for testing",
	Example: "gocfl initconfig ~/.gocfl",
	Args:    cobra.MaximumNArgs(1),
	RunE:    doInitConfig,
}

func initInitConfig() {
	initConfigCmd.Flags().StringVar(&flagProfile, "profile", "", profileFlagUsage())
	initConfigCmd.Flags().String("toml", "", "name of toml config file")
	initConfigCmd.Flags().String("extension-folder", "", "folder for extension templates")
	initConfigCmd.Flags().String("script-folder", "", "folder for extension scripts")
	initConfigCmd.Flags().Bool("fullconfig", false, "store all configuration options instead of minimal configuration")
	initConfigCmd.Flags().Bool("extensions", false, "extract extension templates")
	initConfigCmd.Flags().Bool("scripts", false, "extract extension scripts")
	initConfigCmd.Flags().StringSlice("storageroot-extensions", nil, "comma-separated list of storage root default extensions (use '*' for all)")
	initConfigCmd.Flags().StringSlice("object-extensions", nil, "comma-separated list of object default extensions (use '*' for all)")
}

// doInitConfigConf updates the configuration based on the command line flags for the 'initconfig' command.
func doInitConfigConf(cmd *cobra.Command) error {
	if str := getFlagString(cmd, "toml"); str != "" {
		conf.InitConfig.TOMLFile = str
	}
	if str := getFlagString(cmd, "extension-folder"); str != "" {
		conf.InitConfig.ExtensionFolder = str
	}
	if str := getFlagString(cmd, "script-folder"); str != "" {
		conf.InitConfig.ScriptFolder = str
	}
	if b, ok := getFlagBool(cmd, "fullconfig"); ok {
		conf.InitConfig.FullConfig = b
	}
	if b, ok := getFlagBool(cmd, "extensions"); ok {
		conf.InitConfig.Extensions = b
	}
	if b, ok := getFlagBool(cmd, "scripts"); ok {
		conf.InitConfig.Scripts = b
	}
	if cmd.Flags().Changed("storageroot-extensions") {
		vals, err := cmd.Flags().GetStringSlice("storageroot-extensions")
		if err != nil {
			return errors.Wrap(err, "invalid storageroot-extensions flag")
		}
		conf.DefaultExtensions.StorageRoot = vals
	}
	if cmd.Flags().Changed("object-extensions") {
		vals, err := cmd.Flags().GetStringSlice("object-extensions")
		if err != nil {
			return errors.Wrap(err, "invalid object-extensions flag")
		}
		conf.DefaultExtensions.Object = vals
	}
	return nil
}

func promptConfigFolder(in io.Reader, out io.Writer) (string, error) {
	defaultFolders := config.DefaultConfigFolders()
	cwd, cwdErr := os.Getwd()
	cwdOption := ""
	if cwdErr == nil && cwd != "" {
		cwdOption = filepath.ToSlash(cwd)
	}

	_, _ = fmt.Fprintln(out, "No config folder specified. Where should the configuration files be saved?")
	optionIdx := 1
	for _, folder := range defaultFolders {
		_, _ = fmt.Fprintf(out, "  %d) Default config folder: %s\n", optionIdx, folder)
		optionIdx++
	}
	cwdIdx := optionIdx
	if cwdOption != "" {
		_, _ = fmt.Fprintf(out, "  %d) Current folder: %s\n", cwdIdx, cwdOption)
	} else {
		_, _ = fmt.Fprintf(out, "  %d) Current folder (unavailable)\n", cwdIdx)
	}
	optionIdx++
	customIdx := optionIdx
	_, _ = fmt.Fprintf(out, "  %d) Custom path\n", customIdx)
	optionIdx++
	cancelIdx := optionIdx
	_, _ = fmt.Fprintf(out, "  %d) Cancel\n", cancelIdx)
	_, _ = fmt.Fprintf(out, "Select an option [1-%d] or enter a path: ", cancelIdx)

	reader := bufio.NewReader(in)
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", errors.Wrap(err, "cannot read config folder selection")
	}
	choice := strings.TrimSpace(line)
	if choice == "" {
		return "", errors.New("no config folder specified; provide a path argument: gocfl initconfig <path>")
	}

	switch strings.ToLower(choice) {
	case "q", "quit", "cancel":
		return "", errors.New("initconfig aborted by user")
	}

	if idx, err := strconv.Atoi(choice); err == nil {
		switch {
		case idx >= 1 && idx <= len(defaultFolders):
			return defaultFolders[idx-1], nil
		case idx == cwdIdx:
			if cwdOption == "" {
				return "", errors.New("cannot determine current directory; please specify a path argument: gocfl initconfig <path>")
			}
			return cwdOption, nil
		case idx == customIdx:
			_, _ = fmt.Fprint(out, "Enter config folder path: ")
			customLine, err := reader.ReadString('\n')
			if err != nil && !errors.Is(err, io.EOF) {
				return "", errors.Wrap(err, "cannot read custom config folder path")
			}
			customPath := strings.TrimSpace(customLine)
			if customPath == "" {
				return "", errors.New("no config folder path entered; aborting")
			}
			return customPath, nil
		case idx == cancelIdx:
			return "", errors.New("initconfig aborted by user")
		}
	}

	return choice, nil
}

// extensionConfigPrefix maps well-known extension names to their legacy TOML
// configuration section prefixes, keeping generated gocfl.toml files compatible.
func extensionConfigPrefix(extName string) string {
	switch extName {
	case ext_NNNN_thumbnail.ThumbnailName:
		return "thumbnail"
	case ext_NNNN_indexer.IndexerName:
		return "indexer"
	default:
		return extName
	}
}

// parseStringSliceValue parses a serialized slice string (e.g. "[a b]") into a
// Go string slice for TOML output.
func parseStringSliceValue(val string) []string {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" || trimmed == "[]" {
		return nil
	}
	if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
		inner := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
		if inner == "" {
			return nil
		}
		return strings.Fields(inner)
	}
	return []string{trimmed}
}

// applyExtensionMiniConfig merges flattened AutoconfigResult values into target
// under prefix, converting boolean strings and thumbnail mime/pronoms lists back
// into their native TOML types.
func applyExtensionMiniConfig(prefix string, raw map[string]string, target types.MiniConfig) {
	for k, v := range raw {
		if prefix == "thumbnail" && (strings.HasSuffix(k, ".mime") || strings.HasSuffix(k, ".pronoms")) {
			sliceVal := parseStringSliceValue(v)
			if len(sliceVal) == 0 {
				continue
			}
			target[prefix+"."+k] = sliceVal
			continue
		}
		switch v {
		case "true":
			target[prefix+"."+k] = true
		case "false":
			target[prefix+"."+k] = false
		default:
			target[prefix+"."+k] = v
		}
	}
}

// applyThumbnailConfig mirrors flattened thumbnail function entries back into
// conf.Thumbnail so that `gocfl initconfig --fullconfig` includes them.
func applyThumbnailConfig(thumbConf *ext_NNNN_thumbnail.ConfigThumbnail, raw map[string]string) {
	if thumbConf == nil {
		return
	}
	if thumbConf.Function == nil {
		thumbConf.Function = map[string]*ext_NNNN_thumbnail.ConfigThumbnailFunction{}
	}
	for k, v := range raw {
		parts := strings.SplitN(k, ".", 3)
		if len(parts) != 3 || parts[0] != "function" {
			continue
		}
		fnKey := parts[1]
		field := parts[2]
		fn := thumbConf.Function[fnKey]
		if fn == nil {
			fn = &ext_NNNN_thumbnail.ConfigThumbnailFunction{}
			thumbConf.Function[fnKey] = fn
		}
		switch field {
		case "command":
			fn.Command = v
		case "id":
			fn.ID = v
		case "title":
			fn.Title = v
		case "pronoms":
			fn.Pronoms = parseStringSliceValue(v)
		case "mime":
			fn.Mime = parseStringSliceValue(v)
		case "timeout":
			if d, err := time.ParseDuration(v); err == nil {
				fn.Timeout = types.Duration(d)
			}
		}
	}
}

// logAutoconfigNotices writes structured diagnostic notices emitted by
// InitConfig or Autoconfig at the log level matching each notice's severity.
func logAutoconfigNotices(extName string, notices []extension.ConfigNotice, log ocfllogger.OCFLLogger) {
	if log == nil {
		return
	}
	for _, n := range notices {
		msg := fmt.Sprintf("[%s] %s", extName, n.String())
		switch n.Level {
		case extension.NoticeError:
			log.Error().Msg(msg)
		case extension.NoticeWarning:
			log.Warn().Msg(msg)
		default:
			log.Info().Msg(msg)
		}
	}
}

// runIndexerAutoconfigStep executes Autoconfig for the indexer extension directly on
// conf.Indexer without triggering InitIndexer first, so InitIndexer subsequently sees
// the probed and updated configuration exactly once.
func runIndexerAutoconfigStep(target types.MiniConfig, log ocfllogger.OCFLLogger) error {
	indexer := ext_NNNN_indexer.NewIndexer(conf.Indexer, false)
	res, err := indexer.Autoconfig(log)
	if err != nil {
		return errors.Wrapf(err, "cannot autoconfig extension %s", ext_NNNN_indexer.IndexerName)
	}
	if res == nil {
		return nil
	}
	logAutoconfigNotices(ext_NNNN_indexer.IndexerName, res.Notices, log)
	if len(res.Values) == 0 {
		return nil
	}
	prefix := extensionConfigPrefix(ext_NNNN_indexer.IndexerName)
	applyExtensionMiniConfig(prefix, res.Values, target)
	return nil
}

// runExtensionsAutoconfig iterates all registered extensions and invokes
// Autoconfigurable.Autoconfig for enabled extensions without extracting scripts
// or default config.json files.
func runExtensionsAutoconfig(target types.MiniConfig, log ocfllogger.OCFLLogger) error {
	runIndexerAutoconfig := conf.Indexer != nil && conf.Indexer.Enabled && conf.Autoconfig
	if runIndexerAutoconfig {
		if err := runIndexerAutoconfigStep(target, log); err != nil {
			return err
		}
		ext_NNNN_indexer.Init(conf.Indexer, false, log)
	}
	for reg, err := range extension.GetRegisteredExtensions(log) {
		if err != nil {
			return errors.Wrap(err, "cannot get registered extensions")
		}
		if reg.Name == ext_NNNN_indexer.IndexerName {
			continue
		}
		ac, ok := reg.Extension.(extension.Autoconfigurable)
		if !ok {
			continue
		}
		if !conf.Autoconfig {
			continue
		}
		res, err := ac.Autoconfig(log)
		if err != nil {
			return errors.Wrapf(err, "cannot autoconfig extension %s", reg.Name)
		}
		if res == nil {
			continue
		}
		logAutoconfigNotices(reg.Name, res.Notices, log)
		if len(res.Values) == 0 {
			continue
		}
		prefix := extensionConfigPrefix(reg.Name)
		applyExtensionMiniConfig(prefix, res.Values, target)
	}
	return nil
}

// runExtensionsInitConfig iterates all registered extensions for `gocfl initconfig`.
// When initScripts is true it prefers InitializableConfig.InitConfig(scriptFolder, log)
// and falls back to Autoconfigurable.Autoconfig(log) otherwise. Results are logged
// via logAutoconfigNotices and merged into target (and conf.Thumbnail for --fullconfig).
func runExtensionsInitConfig(scriptFolder string, initScripts bool, target types.MiniConfig, log ocfllogger.OCFLLogger) error {
	runIndexerAutoconfig := conf.Indexer != nil && conf.Indexer.Enabled && conf.Autoconfig
	if conf.Indexer != nil && conf.Indexer.Enabled {
		if runIndexerAutoconfig {
			if err := runIndexerAutoconfigStep(target, log); err != nil {
				return err
			}
		}
		ext_NNNN_indexer.Init(conf.Indexer, false, log)
	}
	for reg, err := range extension.GetRegisteredExtensions(log) {
		if err != nil {
			return errors.Wrap(err, "cannot get registered extensions")
		}
		var res *extension.AutoconfigResult
		if initScripts {
			if ic, ok := reg.Extension.(extension.InitializableConfig); ok {
				res, err = ic.InitConfig(scriptFolder, log)
				if err != nil {
					return errors.Wrapf(err, "cannot init extension %s", reg.Name)
				}
			}
		}
		if res == nil {
			ac, ok := reg.Extension.(extension.Autoconfigurable)
			if !ok {
				continue
			}
			shouldRun := conf.Autoconfig
			switch reg.Name {
			case ext_NNNN_indexer.IndexerName:
				shouldRun = false
			case ext_NNNN_thumbnail.ThumbnailName:
				shouldRun = conf.Autoconfig || !initScripts
			}
			if !shouldRun {
				continue
			}
			res, err = ac.Autoconfig(log)
			if err != nil {
				return errors.Wrapf(err, "cannot autoconfig extension %s", reg.Name)
			}
		}
		if res == nil {
			continue
		}
		logAutoconfigNotices(reg.Name, res.Notices, log)
		if len(res.Values) == 0 {
			continue
		}
		prefix := extensionConfigPrefix(reg.Name)
		applyExtensionMiniConfig(prefix, res.Values, target)
		if reg.Name == ext_NNNN_thumbnail.ThumbnailName {
			if conf.Thumbnail == nil {
				conf.Thumbnail = &ext_NNNN_thumbnail.ConfigThumbnail{}
			}
			applyThumbnailConfig(conf.Thumbnail, res.Values)
		}
	}
	return nil
}

// doInitConfig is the main function for the 'initconfig' command.
// It stores the current configuration of gocfl in TOML format and optionally extracts extension templates and scripts.
func doInitConfig(cmd *cobra.Command, args []string) error {
	// Update configuration based on flags
	if err := doInitConfigConf(cmd); err != nil {
		return err
	}

	var configFolder string
	var err error
	if len(args) > 0 && args[0] != "" {
		configFolder = args[0]
	} else {
		configFolder = conf.InitConfig.ConfigFolder
	}
	if configFolder == "" {
		configFolder, err = promptConfigFolder(cmd.InOrStdin(), cmd.OutOrStdout())
		if err != nil {
			return err
		}
	}
	configFolder, err = util.Fullpath(configFolder)
	if err != nil {
		logger.Error().Err(err).Msgf("cannot get full path to config folder '%s'", configFolder)
		return errors.Wrapf(err, "cannot get full path to config folder '%s'", configFolder)
	}
	configFolder = filepath.ToSlash(configFolder)
	logger.Info().Msgf("Config Folder: %s", configFolder)

	var scriptFolder = conf.InitConfig.ScriptFolder
	var extensionFolder = conf.InitConfig.ExtensionFolder
	var tomlPath = conf.InitConfig.TOMLFile
	if !filepath.IsAbs(scriptFolder) {
		scriptFolder = filepath.ToSlash(filepath.Join(configFolder, scriptFolder))
	}
	logger.Info().Msgf("Script Folder: %s", scriptFolder)
	if !filepath.IsAbs(extensionFolder) {
		extensionFolder = filepath.ToSlash(filepath.Join(configFolder, extensionFolder))
	}
	logger.Info().Msgf("Extension Folder: %s", extensionFolder)
	if !filepath.IsAbs(tomlPath) {
		tomlPath = filepath.ToSlash(filepath.Join(configFolder, tomlPath))
	}
	logger.Info().Msgf("TOML File: %s", tomlPath)

	//	scripts := []string{}
	newMiniConfig := types.MiniConfig{
		"log.level":      conf.Log.Level,
		"add.user":       conf.Add.User,
		"add.message":    conf.Add.Message,
		"update.user":    conf.Update.User,
		"update.message": conf.Update.Message,
	}

	if conf.InitConfig.Extensions {
		if err := os.MkdirAll(extensionFolder, 0755); err != nil {
			logger.Error().Err(err).Msgf("cannot create extension folder: %s", extensionFolder)
			return errors.Wrapf(err, "cannot create extension folder: %s", extensionFolder)
		}
		if err := writeDefaultExtensionConfigs(extensionFolder, conf.DefaultExtensions.StorageRoot, conf.DefaultExtensions.Object, logger); err != nil {
			return err
		}

		if err := conf.Init.StorageRootExtensionFolder.UnmarshalText([]byte(filepath.ToSlash(filepath.Join(extensionFolder, "storageroot")))); err != nil {
			logger.Error().Err(err).Msgf("invalid storagerootextensions '%s' for flag 'storagerootextensions' or 'Init.StorageRootExtensionFolder' config file entry", filepath.ToSlash(filepath.Join(extensionFolder, "storageroot")))
			return errors.Wrapf(err, "invalid storagerootextensions '%s'", filepath.ToSlash(filepath.Join(extensionFolder, "storageroot")))
		}
		newMiniConfig["init.storagerootextensions"] = conf.Init.StorageRootExtensionFolder

		if err := conf.Add.ObjectExtensionFolder.UnmarshalText([]byte(filepath.ToSlash(filepath.Join(extensionFolder, "object")))); err != nil {
			logger.Error().Err(err).Msgf("invalid objectextensions '%s' for flag 'objectextensions' or 'Add.ObjectExtensionFolder' config file entry", filepath.ToSlash(filepath.Join(extensionFolder, "object")))
			return errors.Wrapf(err, "invalid objectextensions '%s'", filepath.ToSlash(filepath.Join(extensionFolder, "object")))
		}
		newMiniConfig["add.objectextensions"] = conf.Add.ObjectExtensionFolder
	}
	if err := runExtensionsInitConfig(scriptFolder, conf.InitConfig.Scripts, newMiniConfig, logger); err != nil {
		logger.Error().Err(err).Msg("cannot init extensions")
		return err
	}
	if err := os.MkdirAll(filepath.Dir(tomlPath), 0755); err != nil {
		logger.Error().Err(err).Msgf("cannot create thumbnail directory: %s", filepath.Dir(tomlPath))
		return errors.Wrapf(err, "cannot create thumbnail directory: %s", filepath.Dir(tomlPath))
	}
	fp, err := os.Create(tomlPath)
	if err != nil {
		logger.Error().Err(err).Msgf("cannot create config file: %v", err)
		return errors.Wrapf(err, "cannot create config file: %s", tomlPath)
	}
	defer func(fp *os.File) {
		err := fp.Close()
		if err != nil {
			logger.Error().Msgf("cannot close config file: %v", err)
		}
	}(fp)
	maps.Copy(miniConfig, newMiniConfig)
	var buf []byte
	if conf.InitConfig.FullConfig {
		buf, err = toml.Marshal(conf)
		if err != nil {
			logger.Error().Err(err).Msgf("cannot encode config: %v", err)
			return errors.Wrapf(err, "cannot encode config")
		}
	} else {
		buf, err = toml.Marshal(miniConfig)
		if err != nil {
			logger.Error().Err(err).Msgf("cannot encode config: %v", err)
			return errors.Wrapf(err, "cannot encode config")
		}
	}
	if err := os.WriteFile(tomlPath, buf, 0644); err != nil {
		return errors.Wrapf(err, "cannot write config file: %s", tomlPath)
	}
	return nil
}
