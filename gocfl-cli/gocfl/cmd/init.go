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
	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:     "init [path to ocfl structure]",
	Aliases: []string{},
	Short:   "initializes an empty ocfl structure",
	Long:    "initializes an empty ocfl structure",
	Example: "gocfl init ./archive.zip",
	Args:    cobra.ExactArgs(1),
	RunE:    doInit,
}

func initInit() {
	initCmd.Flags().StringVar(&flagProfile, "profile", "", profileFlagUsage())
	initCmd.Flags().String("storageroot-extension-folder", "", "folder with initial extension configurations for new OCFL Storage Root")
	initCmd.Flags().String("ocfl-version", "", "ocfl version for new storage root")
	initCmd.Flags().StringP("digest", "d", "", "digest to use for ocfl checksum")
	initCmd.Flags().Bool("no-compress", false, "do not compress data in zip file")
}

// doInitConf updates the configuration based on the command line flags for the 'init' command.
func doInitConf(cmd *cobra.Command) error {
	if str := getFlagString(cmd, "storageroot-extension-folder"); str != "" {
		if err := conf.Init.StorageRootExtensionFolder.UnmarshalText([]byte(str)); err != nil {
			logger.Error().Err(err).Msgf("invalid storageroot-extension-folder '%s' for flag 'storageroot-extension-folder' or 'Init.StorageRootExtensionFolder' config file entry", str)
			return errors.Wrapf(err, "invalid storageroot-extension-folder '%s'", str)
		}
	}

	if str := getFlagString(cmd, "ocfl-version"); str != "" {
		conf.Init.OCFLVersion = str
	}

	if str := getFlagString(cmd, "digest"); str != "" {
		conf.Init.Digest = checksum.DigestAlgorithm(str)
	}
	if conf.Init.Digest != "" {
		if _, err := checksum.GetHash(conf.Init.Digest); err != nil {
			return errors.Errorf("invalid digest '%s' for flag 'digest' or 'Init.DigestAlgorithm' config file entry", conf.Init.Digest)
		}
	}
	return nil
}

// doInit is the main function for the 'init' command.
// It initializes a new, empty OCFL storage root at the specified path.
func doInit(cmd *cobra.Command, args []string) error {
	ocflPath := args[0]

	// Update configuration based on flags
	if err := doInitConf(cmd); err != nil {
		return err
	}

	logger.Info().Msgf("creating '%s'", ocflPath)

	ocflPath = writefs.RealPath(vfs, ocflPath)

	// Prepare access to the OCFL directory
	_destFS, err := writefs.SubCreate(vfs, ocflPath)
	if err != nil {
		logger.Error().Err(err).Msgf("cannot get filesystem for '%s'", ocflPath)
		return errors.Wrapf(err, "cannot get filesystem for '%s'", ocflPath)
	}
	destFS, ok := _destFS.(appendfs.FS)
	if !ok {
		logger.Error().Msgf("filesystem for '%s' is not writable", ocflPath)
		return errors.Errorf("filesystem for '%s' is not writable", ocflPath)
	}
	defer func() {
		if err := writefs.Close(destFS); err != nil {
			logger.Error().Err(err).Msgf("cannot close filesystem '%s'", destFS)
		}
	}()

	extensionParams, err := getExtensionParams(cmd)
	if err != nil {
		logger.Error().Err(err).Msg("cannot get extension params")
		return errors.Wrap(err, "cannot get extension params")
	}

	storageRootExtensionFS, err := getStorageRootExtensionFS(logger)
	if err != nil {
		logger.Error().Err(err).Msg("cannot get storageroot default extensions")
		return errors.Wrap(err, "cannot get storageroot default extensions")
	}

	// Create the storage root
	if _, err := CreateStorageRoot(
		ctx,
		destFS,
		storageRootExtensionFS,
		version.OCFLVersion(conf.Init.OCFLVersion),
		conf.Init.Digest,
		extensionParams, logger,
	); err != nil {
		logger.Error().Err(err).Msgf("cannot create new storageroot")
		return errors.Wrap(err, "cannot create new storageroot")
	}

	if showStatus(logger) {
		return errors.New("init failed")
	}
	return nil
}
