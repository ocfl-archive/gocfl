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
	"fmt"
	"io/fs"
	"strings"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_indexer"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_metafile"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_migration"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_ro_crate"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_thumbnail"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:     "add [path to ocfl structure]",
	Aliases: []string{},
	Short:   "adds new object to existing ocfl structure",
	Long:    "opens an existing ocfl structure and adds a new object. if an object with the given id already exists, an error is produced",
	Example: "gocfl add ./archive.zip /tmp/testdata -u 'Jane Doe' -a 'mailto:user@domain' -m 'initial add' -object-id 'id:abc123'",
	Args:    cobra.MinimumNArgs(2),
	RunE:    doAdd,
}

// initAdd initializes the gocfl add command
func initAdd() {
	addCmd.Flags().StringVar(&flagProfile, "profile", "", profileFlagUsage())
	addCmd.Flags().StringVarP(&flagObjectID, "object-id", "i", "", "object id to update (required)")
	_ = addCmd.MarkFlagRequired("object-id")
	addCmd.Flags().String("object-extension-folder", "", "folder with initial extension configurations for new OCFL objects")
	addCmd.Flags().StringP("message", "m", "", "message for new object version (required)")
	addCmd.Flags().StringP("user-name", "u", "", "user name for new object version (required)")
	addCmd.Flags().StringP("user-address", "a", "", "user address for new object version (required)")
	addCmd.Flags().StringP("fixity", "f", "", "comma separated list of digest algorithms for fixity")
	addCmd.Flags().StringP("digest", "d", "", "digest to use for ocfl checksum")
	addCmd.Flags().Bool("deduplicate", false, "force deduplication (slower)")
	addCmd.Flags().Bool("no-compress", false, "do not compress data in zip file")
}

// doAddConf updates the configuration based on the command line flags for the 'add' command.
func doAddConf(cmd *cobra.Command) error {
	if str := getFlagString(cmd, "fixity"); str != "" {
		for part := range strings.SplitSeq(str, ",") {
			conf.Add.Fixity = append(conf.Add.Fixity, strings.TrimSpace(part))
		}
	}
	for _, alg := range conf.Add.Fixity {
		alg = strings.TrimSpace(strings.ToLower(alg))
		if alg == "" {
			continue
		}
		if _, err := checksum.GetHash(checksum.DigestAlgorithm(alg)); err != nil {
			return errors.Errorf("invalid fixity '%s' for flag 'fixity' or 'Add.Fixity' config file entry", alg)
		}
	}

	if str := getFlagString(cmd, "user-name"); str != "" {
		conf.Add.User.Name = str
	}
	if str := getFlagString(cmd, "user-address"); str != "" {
		conf.Add.User.Address = str
	}
	if str := getFlagString(cmd, "message"); str != "" {
		conf.Add.Message = str
	}
	if str := getFlagString(cmd, "object-extension-folder"); str != "" {
		if err := conf.Add.ObjectExtensionFolder.UnmarshalText([]byte(str)); err != nil {
			return errors.Errorf("invalid object-extension-folder '%s' for flag 'object-extension-folder' or 'Add.ObjectExtensionFolder' config file entry", str)
		}
	}
	if b, ok := getFlagBool(cmd, "deduplicate"); ok {
		conf.Add.Deduplicate = b
	}
	if b, ok := getFlagBool(cmd, "no-compress"); ok {
		conf.Add.NoCompress = b
	}

	if str := getFlagString(cmd, "digest"); str != "" {
		conf.Add.Digest = checksum.DigestAlgorithm(str)
	}
	if conf.Add.Digest == "" {
		conf.Add.Digest = checksum.DigestSHA512
	}
	if _, err := checksum.GetHash(conf.Add.Digest); err != nil {
		return errors.Errorf("invalid digest '%s' for flag 'digest' or 'Init.DigestAlgorithm' config file entry", conf.Add.Digest)
	}
	return nil
}

// doAdd is the main function for the 'add' command.
// It initializes the logger, sets up the virtual file system (VFS), loads extension managers,
// and adds a new object to an existing OCFL structure.
func doAdd(cmd *cobra.Command, args []string) error {
	if err := cmd.ValidateRequiredFlags(); err != nil {
		return errors.WithStack(err)
	}

	ocflPath := args[0]
	srcPath := args[1]

	// Update configuration based on flags
	if err := doAddConf(cmd); err != nil {
		return err
	}

	var localCache bool

	fmt.Printf("opening '%s'\n", ocflPath)
	logger.Info().Msgf("opening '%s'", ocflPath)

	var fixityAlgs []checksum.DigestAlgorithm
	for _, alg := range conf.Add.Fixity {
		alg = strings.TrimSpace(strings.ToLower(alg))
		if alg == "" {
			continue
		}
		fixityAlgs = append(fixityAlgs, checksum.DigestAlgorithm(alg))
	}

	ocflPath = writefs.RealPath(vfs, ocflPath)
	srcPath = writefs.RealPath(vfs, srcPath)

	if _, err := fs.Stat(vfs, srcPath); err != nil {
		logger.Error().Err(err).Msgf("cannot stat '%s'", srcPath)
		return errors.Wrapf(err, "cannot stat '%s'", srcPath)
	}

	// Prepare source and destination filesystems
	sourceFS, err := writefs.Sub(vfs, srcPath)
	if err != nil {
		logger.Error().Err(err).Msgf("cannot get filesystem for '%s'", srcPath)
		return errors.Wrapf(err, "cannot get filesystem for '%s'", srcPath)
	}
	_destFS, err := writefs.Sub(vfs, ocflPath)
	if err != nil {
		logger.Error().Err(err).Msgf("cannot get filesystem for '%s'", ocflPath)
		return errors.Wrapf(err, "cannot get filesystem for '%s'", ocflPath)
	}
	destFS, ok := _destFS.(appendfs.FS)
	if !ok {
		logger.Error().Msgf("filesystem for '%s' is not writeable", ocflPath)
		return errors.Errorf("filesystem for '%s' is not writeable", ocflPath)
	}
	defer func() {
		if err := writefs.Close(destFS); err != nil {
			logger.Error().Err(err).Msgf("error closing filesystem '%s'", destFS)
		}
	}()

	area := conf.DefaultArea
	if area == "" {
		area = "content"
	}
	var areaPaths = map[string]fs.FS{}
	for i := 2; i < len(args); i++ {
		matches := areaPathRegexp.FindStringSubmatch(args[i])
		if matches == nil {
			logger.Error().Msgf("no area given in areapath '%s'", args[i])
			continue
		}
		areaPaths[matches[1]], err = writefs.Sub(vfs, matches[2])
		if err != nil {
			logger.Error().Err(err).Msgf("cannot get filesystem for '%s'", args[i])
			return errors.Wrapf(err, "cannot get filesystem for '%s'", args[i])
		}
	}

	ext_NNNN_migration.Init(&conf.Migration, sourceFS, logger)
	ext_NNNN_thumbnail.Init(conf.Thumbnail, sourceFS, logger)
	ext_NNNN_indexer.Init(conf.Indexer, localCache, logger)
	ext_NNNN_metafile.Init(vfs, logger)
	ext_NNNN_ro_crate.Init(vfs, logger)

	extensionParams, err := getExtensionParams(cmd)
	if err != nil {
		logger.Error().Err(err).Msg("cannot get extension params")
		return errors.Wrap(err, "cannot get extension params")
	}

	logger.Debug().Msgf("initializing ExtensionFactory")

	// Load storage root
	storageRoot, err := ocfl.LoadStorageRoot(ctx, destFS, extensionParams, nil, logger)
	if err != nil {
		logger.Error().Err(err).Msg("cannot open storage root")
		return errors.Wrap(err, "cannot open storage root")
	}
	defer func() {
		_ = storageRoot.Close()
	}()
	if storageRoot.GetDigest() == "" {
		storageRoot.SetDigest(conf.Add.Digest)
	} else {
		if storageRoot.GetDigest() != conf.Add.Digest {
			logger.Error().Msgf("storageroot already uses digest '%s' not '%s'", storageRoot.GetDigest(), conf.Add.Digest)
			return errors.Errorf("storageroot already uses digest '%s' not '%s'", storageRoot.GetDigest(), conf.Add.Digest)
		}
	}

	exists, err := storageRoot.ObjectExists(flagObjectID)
	if err != nil {
		logger.Error().Err(err).Msgf("cannot check for object '%s'", flagObjectID)
		return errors.Wrapf(err, "cannot check for object '%s'", flagObjectID)
	}
	if exists {
		logger.Error().Msgf("object '%s' already exists", flagObjectID)
		return errors.Errorf("object '%s' already exists", flagObjectID)
	}

	objectExtensionFS, err := getObjectExtensionFS(logger)
	if err != nil {
		logger.Error().Err(err).Msg("cannot get object default extensions")
		return errors.Wrap(err, "cannot get object default extensions")
	}

	// Add the object to the storage root
	_, err = addObjectByPath(
		ctx,
		storageRoot,
		fixityAlgs,
		extensionParams,
		conf.Add.Deduplicate,
		flagObjectID,
		conf.Add.User.Name,
		conf.Add.User.Address,
		conf.Add.Message,
		sourceFS,
		objectExtensionFS,
		area,
		areaPaths,
		false,
		logger)
	if err != nil {
		logger.Error().Err(err).Msgf("error adding content to storageroot filesystem '%s'", destFS)
		return errors.Wrapf(err, "error adding content to storageroot filesystem '%s'", destFS)
	}
	if showStatus(logger) {
		return errors.New("add failed")
	}
	return nil
}
