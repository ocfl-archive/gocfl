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
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"emperror.dev/errors"
	archiveerror "github.com/ocfl-archive/error/pkg/error"
	"github.com/ocfl-archive/filesystem/pkg/vfsrw"
	"github.com/ocfl-archive/gocfl/gocfl-cli/v4/config"
	"github.com/ocfl-archive/gocfl/gocfl-cli/v4/info"
	"github.com/ocfl-archive/gocfl/gocfl-cli/v4/internal"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/util"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.ub.unibas.ch/config/pkg/types"
)

// all possible flags of all modules go here
var persistentFlagConfigFile string

var persistentFlagErrorConfig string

var persistentFlagLogfile string
var persistentFlagLoglevel string

var persistenFlagS3Endpoint string
var persistenFlagS3AccessKeyID string
var persistenFlagS3SecretAccessKey string
var persistentFlagS3Region string

var persistentFlagAutoconfig bool
var persistentFlagLazyExtensionConfig bool

var flagObjectID string
var flagProfile string

var conf *config.GOCFLConfig
var ErrorFactory = archiveerror.NewFactory("gocfl")

var areaPathRegexp = regexp.MustCompile("^([a-z]{2,}):(.*)$")

var (
	ctx     context.Context
	logger  ocfllogger.OCFLLogger
	closers []io.Closer
	vfs     vfsrw.VFSRW
	t       *timer
)

var appname = "gocfl"

var miniConfig = types.MiniConfig{}
var initOnce sync.Once

func resetCmdFlags(cmd *cobra.Command) {
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		_ = f.Value.Set(f.DefValue)
		f.Changed = false
	})
	for _, subCmd := range cmd.Commands() {
		resetCmdFlags(subCmd)
	}
}

func ResetForTest() {
	initOnce = sync.Once{}
	ErrorFactory = archiveerror.NewFactory("gocfl")
	vfs = nil
	for _, closer := range closers {
		_ = closer.Close()
	}
	closers = nil
	conf = &config.GOCFLConfig{}
	miniConfig = types.MiniConfig{}
	resetCmdFlags(rootCmd)
}

var rootCmd = &cobra.Command{
	Use:   appname,
	Short: "gocfl is a fast ocfl creator/extractor/validator with focus on zip containers",
	Long: `A fast and reliable OCFL creator, extractor and validator.
source code is available at: https://github.com/ocfl-archive/gocfl/gocfl-cli

by Jürgen Enge (University Library Basel, juergen@info-age.net)`,
	Version:      info.Version,
	SilenceUsage: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		ctx = context.TODO()
		var err error
		logger, closers, err = setupLogger(ctx, version.Default)
		if err != nil {
			return err
		}
		vfs, err = setupVFS(logger)
		if err != nil {
			return err
		}
		closers = append(closers, vfs)
		t = startTimer()
		return nil
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		if t != nil {
			fmt.Printf("Duration: %s\n", t.String())
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		//cmd.Version = info.Version
		_ = cmd.Help()
	},
}

func getFlagString(cmd *cobra.Command, flag string) string {
	str, err := cmd.Flags().GetString(flag)
	if err != nil {
		cobra.CheckErr(errors.Errorf("canot get flag %s: %v", flag, err))
	}
	return str
}

func GetFlagStringSlice(cmd *cobra.Command, flag string) []string {
	strs, err := cmd.Flags().GetStringSlice(flag)
	if err != nil {
		cobra.CheckErr(errors.Errorf("canot get flag %s: %v", flag, err))
	}
	return strs
}

func getFlagBool(cmd *cobra.Command, flag string) (value bool, ok bool) {
	f := cmd.Flags().Lookup(flag)
	if f == nil || !f.Changed {
		return false, false
	}
	b, err := cmd.Flags().GetBool(flag)
	if err != nil {
		cobra.CheckErr(errors.Errorf("canot get flag %s: %v", flag, err))
	}
	return b, true
}

func initConfig() {
	initOnce.Do(func() {
		// load config file
		if persistentFlagConfigFile != "" {
			var err error
			persistentFlagConfigFile, err = util.Fullpath(persistentFlagConfigFile)
			if err != nil {
				cobra.CheckErr(errors.Errorf("cannot convert '%s' to absolute path: %v", persistentFlagConfigFile, err))
				return
			}
			log.Info().Msgf("loading configuration from %s", persistentFlagConfigFile)
		} else {
			log.Info().Msg("loading default configuration")
		}
		if flagProfile != "" {
			log.Info().Msgf("applying embedded profile '%s'", flagProfile)
		}
		var err error
		conf, err = config.LoadGOCFLConfigWithProfile(persistentFlagConfigFile, flagProfile)
		if err != nil {
			cobra.CheckErr(errors.Errorf("cannot load configuration from '%s': %v", persistentFlagConfigFile, err))
			return
		}

		// overwrite config file with command line data
		if persistentFlagErrorConfig != "" {
			conf.ErrorConfig = persistentFlagErrorConfig
		}
		if persistentFlagLogfile != "" {
			conf.Log.File = persistentFlagLogfile
		}
		if persistentFlagLoglevel != "" {
			conf.Log.Level = persistentFlagLoglevel
		}
		if persistenFlagS3Endpoint != "" {
			conf.S3.Endpoint = types.EnvString(persistenFlagS3Endpoint)
		}
		if persistentFlagS3Region != "" {
			conf.S3.Region = types.EnvString(persistentFlagS3Region)
		}
		if persistenFlagS3AccessKeyID != "" {
			conf.S3.AccessKeyID = types.EnvString(persistenFlagS3AccessKeyID)
		}
		if persistenFlagS3SecretAccessKey != "" {
			conf.S3.AccessKey = types.EnvString(persistenFlagS3SecretAccessKey)
		}
		//todo: we do not see, whether there's an active false flag at cmd
		if persistentFlagAutoconfig {
			conf.Autoconfig = true
			if conf.Indexer != nil {
				conf.Indexer.Optimize = true
			}
		}
		if f := rootCmd.PersistentFlags().Lookup("lazy-extension-config"); f != nil && f.Changed {
			conf.LazyExtensionConfig = persistentFlagLazyExtensionConfig
		}

		consoleLogger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stderr})
		ocflConsoleLogger := ocfl.NewOCFLLogger(context.Background(), &consoleLogger, nil, version.Default, nil)
		if err := runExtensionsAutoconfig(miniConfig, ocflConsoleLogger); err != nil {
			log.Fatal().Err(err).Msg("cannot autoconfig extensions")
		}

		var archiveErrs []*archiveerror.Error
		if conf.ErrorConfig != "" {
			errorExt := filepath.Ext(conf.ErrorConfig)
			var err error
			switch errorExt {
			case ".toml":
				archiveErrs, err = archiveerror.LoadTOMLFile(conf.ErrorConfig)
			case ".yaml":
				archiveErrs, err = archiveerror.LoadYAMLFile(conf.ErrorConfig)
			default:
				err = errors.Errorf("unknown error config file extension %s", errorExt)
			}
			if err != nil {
				log.Fatal().Err(err).Msgf("cannot load error config file %s", conf.ErrorConfig)
			}
		} else {
			var err error
			archiveErrs, err = archiveerror.LoadTOMLFileFS(internal.FS, "errors.toml")
			if err != nil {
				log.Fatal().Err(err).Msg("cannot load error config file")
			}
		}
		if err := ErrorFactory.RegisterErrors(archiveErrs); err != nil {
			log.Fatal().Err(err).Msg("cannot register errors")
		}
		return
	})
}

func profileFlagUsage() string {
	profiles, err := config.ListProfiles()
	if err != nil || len(profiles) == 0 {
		return "built-in extension profile"
	}
	return fmt.Sprintf("built-in extension profile (%s)", strings.Join(profiles, ", "))
}

func setExtensionFlags(commands ...*cobra.Command) {
	extensionParams, err := extension.GetExternalParams()
	if err != nil {
		log.Fatal().Err(err).Msg("cannot get extension params")
	}
	for _, cmd := range commands {
		for _, param := range extensionParams {
			param.SetParam(cmd.Name(), func(name string, defaultValue string, description string) {
				if cmd.Flags().Lookup(name) == nil {
					cmd.Flags().String(name, defaultValue, description)
				}
			})
		}
	}
}

func init() {

	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&persistentFlagConfigFile, "config", "", "config file (default is embedded)")
	rootCmd.PersistentFlags().StringVar(&persistentFlagErrorConfig, "error-config", "", "error config file (default is embedded)")
	rootCmd.PersistentFlags().StringVar(&persistentFlagLogfile, "log-file", "", "log output file (default is console)")
	rootCmd.PersistentFlags().StringVar(&persistentFlagLoglevel, "log-level", "", "log level (CRITICAL|ERROR|WARNING|NOTICE|INFO|DEBUG)")
	rootCmd.PersistentFlags().StringVar(&persistenFlagS3Endpoint, "s3-endpoint", "", "Endpoint for S3 Buckets")
	rootCmd.PersistentFlags().StringVar(&persistenFlagS3AccessKeyID, "s3-access-key-id", "", "Access Key ID for S3 Buckets")
	rootCmd.PersistentFlags().StringVar(&persistenFlagS3SecretAccessKey, "s3-secret-access-key", "", "Secret Access Key for S3 Buckets")
	rootCmd.PersistentFlags().StringVar(&persistentFlagS3Region, "s3-region", "", "Region for S3 Access")
	rootCmd.PersistentFlags().BoolVar(&persistentFlagAutoconfig, "autoconfig", false, "enable automatic configuration")
	rootCmd.PersistentFlags().BoolVar(&persistentFlagLazyExtensionConfig, "lazy-extension-config", false, "disable strict extension config validation and allow lazy mode")

	initValidate()
	initInit()
	initCreate()
	initAdd()
	initUpdate()
	initStat()
	initExtract()
	initExtractMeta()
	initDisplay()
	initTest()
	initInitConfig()
	initVersion()

	setExtensionFlags(validateCmd, initCmd, createCmd, addCmd, updateCmd, statCmd, extractCmd, extractMetaCmd, displayCmd, testCmd, initConfigCmd)
	rootCmd.AddCommand(validateCmd, initCmd, createCmd, addCmd, updateCmd, statCmd, extractCmd, extractMetaCmd, displayCmd, testCmd, initConfigCmd, versionCmd)
}

func GetRootCmd() *cobra.Command {
	return rootCmd
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, closer := range closers {
		_ = closer.Close()
	}
}
