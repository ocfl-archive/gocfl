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
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"emperror.dev/errors"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/filesystem/pkg/zipfs"
	fixturetest "github.com/ocfl-archive/gocfl/gocfl-cli/v4/gocfl/cmd/test"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/spf13/cobra"
)

var testCmd = &cobra.Command{
	Use:     "test [path or url to test fixtures]",
	Aliases: []string{"fixtures"},
	Short:   "check ocfl fixtures",
	Long:    "check gocfl against a folder, .zip archive, or HTTP(S) .zip URL with OCFL test fixtures. Supports a fixture root (with 1.0/1.1), a single version folder (with good-objects, warn-objects, bad-objects, content), GitHub archive wrapper folders, or a flat folder of fixture objects.",
	Example: "gocfl test <path or url to ocfl test fixtures>",
	Args:    cobra.MaximumNArgs(1),
	RunE:    doTest,
}

func initTest() {
	testCmd.Flags().StringP("object-path", "p", "", "filter to a single fixture folder name")
	testCmd.Flags().Bool("skip-content", false, "skip content fixture create/extract tests")
	testCmd.Flags().String("report-md", "", "write a Markdown test report (in English) to the given file path")
}

// doTestConf updates the configuration based on the command line flags for the 'test' command.
func doTestConf(cmd *cobra.Command) error {
	if str := getFlagString(cmd, "object-path"); str != "" {
		if err := conf.Test.ObjectPath.UnmarshalText([]byte(str)); err != nil {
			logger.Error().Err(err).Msgf("invalid object-path '%s' for flag 'object-path' or 'Test.ObjectPath' config file entry", str)
			return errors.Wrapf(err, "invalid object-path '%s'", str)
		}
	}
	return nil
}

// doTest is the main function for the 'test' command.
// It runs validation and content tests against OCFL test fixtures in a folder, .zip archive, or HTTP(S) .zip URL.
func doTest(cmd *cobra.Command, args []string) error {
	var fixtureSource string
	if len(args) > 0 && len(args[0]) > 0 {
		fixtureSource = strings.TrimSpace(args[0])
		if !fixturetest.IsHTTPURL(fixtureSource) {
			if err := conf.Test.FixturePath.UnmarshalText([]byte(fixtureSource)); err != nil {
				logger.Error().Err(err).Msgf("invalid fixture-path '%s' for flag 'fixture-path' or 'Test.FixturePath' config file entry", fixtureSource)
				return errors.Wrapf(err, "invalid fixture-path '%s'", fixtureSource)
			}
			fixtureSource = conf.Test.FixturePath.String()
		}
	} else {
		fixtureSource = conf.Test.FixturePath.String()
	}

	if err := doTestConf(cmd); err != nil {
		return err
	}

	skipContent, _ := getFlagBool(cmd, "skip-content")
	reportMD := strings.TrimSpace(getFlagString(cmd, "report-md"))

	rawSource := fixtureSource
	isURL := fixturetest.IsHTTPURL(fixtureSource)
	isZipSource := isURL || strings.HasSuffix(strings.ToLower(fixtureSource), ".zip")
	sourceType := "directory"
	if isURL {
		sourceType = "url-zip"
	} else if isZipSource {
		sourceType = "zip"
	}

	if isURL {
		fmt.Printf("Downloading fixtures from %s ...\n", fixtureSource)
		logger.Info().Msgf("downloading fixtures from '%s'", fixtureSource)
		localZipPath, cleanup, err := fixturetest.DownloadFixtureZip(ctx, fixtureSource)
		if err != nil {
			logger.Error().Err(err).Msgf("cannot download fixtures from '%s'", fixtureSource)
			return errors.Wrapf(err, "cannot download fixtures from '%s'", fixtureSource)
		}
		defer cleanup()
		fixtureSource = localZipPath
	}

	windowsWarn := runtime.GOOS == "windows" && !isZipSource
	if windowsWarn {
		fmt.Println("WARNING: running OCFL fixture tests on Windows. If fixtures were checked out with Git core.autocrlf=true, text file checksums may fail. For byte-exact reference runs, use Linux/WSL with core.autocrlf=false or a GitHub .zip archive.")
	}

	fixturePath := writefs.RealPath(vfs, fixtureSource)
	logger.Info().Msgf("vfs created : %v", vfs)
	logger.Info().Msgf("opening '%s'", fixturePath)

	var fixtureFS fs.FS = vfs
	fixtureRoot := fixturePath
	if isZipSource {
		zipFS, err := zipfs.NewFSFile(vfs, fixturePath, logger.Logger())
		if err != nil {
			logger.Error().Err(err).Msgf("cannot open zip filesystem for '%s'", fixturePath)
			return errors.Wrapf(err, "cannot open zip filesystem for '%s'", fixturePath)
		}
		defer func() {
			if err := writefs.Close(zipFS); err != nil {
				logger.Error().Err(err).Msgf("cannot close zip filesystem for '%s'", fixturePath)
			}
		}()
		fixtureFS = zipFS
		fixtureRoot = "."
	}

	extensionParams, err := getExtensionParams(cmd)
	if err != nil {
		logger.Error().Err(err).Msg("cannot get extension params")
		return errors.Wrap(err, "cannot get extension params")
	}

	_, _, err = ocfl.SetupExtensionManager[object.ExtensionManager](extensionParams, nil, logger)
	if err != nil {
		logger.Error().Err(err).Msg("cannot setup object extension manager")
		return errors.Wrap(err, "cannot setup object extension manager")
	}

	plan, err := fixturetest.DiscoverPlan(fixtureFS, fixtureRoot)
	if err != nil {
		logger.Error().Err(err).Msgf("cannot discover fixtures in '%s'", fixturePath)
		return errors.Wrapf(err, "cannot discover fixtures in '%s'", fixturePath)
	}

	runner := &fixturetest.Runner{
		Ctx:             ctx,
		VFS:             vfs,
		FixtureFS:       fixtureFS,
		Logger:          logger,
		ExtensionParams: extensionParams,
	}

	filter := strings.TrimSpace(getFlagString(cmd, "object-path"))
	if filter == "" && conf.Test.ObjectPath != "" {
		filter = path.Base(filepath.ToSlash(conf.Test.ObjectPath.String()))
	}
	var passed, failed, skipped int
	var results []fixturetest.Result

	for _, fixture := range plan.Validation {
		label := fixturetest.FormatLabel(fixture)
		if filter != "" && fixture.Name != filter {
			logger.Debug().Msgf("ignoring fixture '%s'", fixture.Name)
			skipped++
			results = append(results, fixturetest.Result{
				Kind:     "validation",
				Version:  fixture.Version,
				Category: fixture.Category,
				Name:     fixture.Name,
				Label:    label,
				Status:   "SKIP",
				Detail:   fmt.Sprintf("filtered out by -p %s", filter),
			})
			continue
		}
		if diags, err := runner.RunValidation(fixture); err != nil {
			fmt.Printf("FAIL [validation] %s: %v\n", label, err)
			failed++
			results = append(results, fixturetest.Result{
				Kind:        "validation",
				Version:     fixture.Version,
				Category:    fixture.Category,
				Name:        fixture.Name,
				Label:       label,
				Status:      "FAIL",
				Diagnostics: diags,
				Detail:      err.Error(),
			})
		} else {
			fmt.Printf("PASS [validation] %s\n", label)
			passed++
			results = append(results, fixturetest.Result{
				Kind:        "validation",
				Version:     fixture.Version,
				Category:    fixture.Category,
				Name:        fixture.Name,
				Label:       label,
				Status:      "PASS",
				Diagnostics: diags,
			})
		}
	}

	if !skipContent {
		for _, fixture := range plan.Content {
			label := fmt.Sprintf("%s/content/%s", fixture.Version, fixture.Name)
			if filter != "" && fixture.Name != filter {
				logger.Debug().Msgf("ignoring content fixture '%s'", fixture.Name)
				skipped++
				results = append(results, fixturetest.Result{
					Kind:     "content/create-and-extract",
					Version:  fixture.Version,
					Category: fixturetest.Category("content"),
					Name:     fixture.Name,
					Label:    label,
					Status:   "SKIP",
					Detail:   fmt.Sprintf("filtered out by -p %s", filter),
				})
				continue
			}
			if diags, err := runner.RunContent(fixture); err != nil {
				fmt.Printf("FAIL [content/create-and-extract] %s: %v\n", label, err)
				failed++
				results = append(results, fixturetest.Result{
					Kind:        "content/create-and-extract",
					Version:     fixture.Version,
					Category:    fixturetest.Category("content"),
					Name:        fixture.Name,
					Label:       label,
					Status:      "FAIL",
					Diagnostics: diags,
					Detail:      err.Error(),
				})
			} else {
				fmt.Printf("PASS [content/create-and-extract] %s\n", label)
				passed++
				results = append(results, fixturetest.Result{
					Kind:        "content/create-and-extract",
					Version:     fixture.Version,
					Category:    fixturetest.Category("content"),
					Name:        fixture.Name,
					Label:       label,
					Status:      "PASS",
					Diagnostics: diags,
				})
			}
			refRan, refDiags, refErr := runner.RunReference(fixture)
			if refErr != nil {
				fmt.Printf("FAIL [content/reference-extract] %s: %v\n", label, refErr)
				failed++
				results = append(results, fixturetest.Result{
					Kind:        "content/reference-extract",
					Version:     fixture.Version,
					Category:    fixturetest.Category("content"),
					Name:        fixture.Name,
					Label:       label,
					Status:      "FAIL",
					Diagnostics: refDiags,
					Detail:      refErr.Error(),
				})
			} else if refRan {
				fmt.Printf("PASS [content/reference-extract] %s\n", label)
				passed++
				results = append(results, fixturetest.Result{
					Kind:        "content/reference-extract",
					Version:     fixture.Version,
					Category:    fixturetest.Category("content"),
					Name:        fixture.Name,
					Label:       label,
					Status:      "PASS",
					Diagnostics: refDiags,
				})
			}
		}
	}

	fmt.Printf("\nFixture test summary: %d passed, %d failed, %d skipped\n", passed, failed, skipped)

	if reportMD != "" {
		meta := fixturetest.ReportMeta{
			GeneratedAt: time.Now().UTC(),
			Source:      rawSource,
			SourceType:  sourceType,
			Platform:    runtime.GOOS + "/" + runtime.GOARCH,
			GoVersion:   runtime.Version(),
			Filter:      filter,
			SkipContent: skipContent,
			WindowsWarn: windowsWarn,
		}
		if err := fixturetest.WriteMarkdownReport(reportMD, meta, results, passed, failed, skipped); err != nil {
			logger.Error().Err(err).Msgf("cannot write markdown report to '%s'", reportMD)
			return errors.Wrapf(err, "cannot write markdown report to '%s'", reportMD)
		}
		fmt.Printf("Markdown report written to %s\n", reportMD)
	}

	if failed > 0 {
		return errors.Errorf("fixture tests failed: %d passed, %d failed, %d skipped", passed, failed, skipped)
	}
	return nil
}
