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

package test

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/validation"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

type Runner struct {
	Ctx             context.Context
	VFS             fs.FS
	FixtureFS       fs.FS
	Logger          ocfllogger.OCFLLogger
	ExtensionParams map[string]string
}

func (r *Runner) RunValidation(fixture Fixture) ([]string, error) {
	r.Logger.ClearValidationErrors()
	defer r.Logger.ClearValidationErrors()

	objFsys, err := writefs.Sub(r.FixtureFS, fixture.Path)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot open ocfl filesystem '%s'", fixture.Path)
	}

	var failures []string
	obj, loadErr := ocfl.LoadObject(r.Ctx, objFsys, r.ExtensionParams, r.Logger)
	diagnostics := r.collectValidationDiagnostics()
	if loadErr != nil {
		if fixture.Category != CategoryBad {
			failures = append(failures, fmt.Sprintf("unexpected load error: %v", loadErr))
		}
	}
	if obj == nil && loadErr == nil {
		failures = append(failures, "LoadObject returned no object and no error")
	}

	if obj != nil && loadErr == nil {
		checker := obj.GetValidator()
		if validateErr := checker.Validate(); validateErr != nil {
			failures = append(failures, fmt.Sprintf("validate operation error: %v", validateErr))
		}
		diagnostics = append(diagnostics, r.collectValidationDiagnostics()...)
		if closeErr := checker.Close(); closeErr != nil {
			failures = append(failures, fmt.Sprintf("validator close error: %v", closeErr))
		}
	}
	if obj != nil {
		if closeErr := obj.Close(); closeErr != nil {
			failures = append(failures, fmt.Sprintf("object close error: %v", closeErr))
		}
	}
	diagnostics = append(diagnostics, r.collectValidationDiagnostics()...)
	codes := diagnosticCodes(diagnostics)

	failures = append(failures, FixtureDiagnosticFailures(fixture, diagnostics)...)
	if len(failures) > 0 {
		return codes, errors.New(strings.Join(failures, "; "))
	}
	return codes, nil
}

func (r *Runner) collectValidationDiagnostics() []*validation.Error {
	diagnostics := append([]*validation.Error(nil), r.Logger.ValidationErrors()...)
	r.Logger.ClearValidationErrors()
	return diagnostics
}

func diagnosticCodes(diagnostics []*validation.Error) []string {
	seen := make(map[string]bool, len(diagnostics))
	var codes []string
	for _, diagnostic := range diagnostics {
		if diagnostic == nil {
			continue
		}
		code := strings.TrimSpace(string(diagnostic.Code))
		if code == "" || seen[code] {
			continue
		}
		seen[code] = true
		codes = append(codes, code)
	}
	sort.Strings(codes)
	return codes
}

func (r *Runner) RunContent(fixture ContentFixture) (codes []string, err error) {
	r.Logger.ClearValidationErrors()
	defer func() {
		codes = diagnosticCodes(r.collectValidationDiagnostics())
	}()

	tmpDir, err := os.MkdirTemp("", "gocfl-fixture-*")
	if err != nil {
		return nil, errors.Wrap(err, "cannot create temp dir")
	}
	defer func() {
		_ = os.RemoveAll(tmpDir)
	}()

	storageDir := writefs.RealPath(r.VFS, filepath.Join(tmpDir, "storage"))
	_storageFS, err := writefs.SubCreate(r.VFS, storageDir)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot create temp storage fs '%s'", storageDir)
	}
	storageFS, ok := _storageFS.(appendfs.FS)
	if !ok {
		return nil, errors.Errorf("temp storage filesystem '%s' is not writeable", storageDir)
	}
	defer func() {
		_ = writefs.Close(storageFS)
	}()

	sr, err := ocfl.InitStorageRoot(r.Ctx, storageFS, nil, fixture.Version, checksum.DigestSHA512, r.ExtensionParams, r.Logger)
	if err != nil {
		return nil, errors.Wrap(err, "cannot init temp storage root")
	}
	defer func() {
		_ = sr.Close()
	}()

	objectID := "fixture-" + fixture.Name
	objectFolder, err := sr.IdToFolder(objectID)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot map object id '%s' to folder", objectID)
	}
	objectWriteFS, objCloser, err := appendfs.Sub(sr.GetWriteFS(), objectFolder)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot open object write fs for '%s'", objectID)
	}
	defer func() {
		_ = objCloser.Close()
	}()

	obj, err := ocfl.InitObject(r.Ctx, objectWriteFS, nil, fixture.Version, objectID, checksum.DigestSHA512, r.ExtensionParams, r.Logger)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot init object '%s'", objectID)
	}
	objClosed := false
	defer func() {
		if !objClosed {
			_ = obj.Close()
		}
	}()

	for _, versionName := range fixture.Versions {
		versionPath := path.Join(fixture.Path, versionName)
		sourceFS, err := writefs.Sub(r.FixtureFS, versionPath)
		if err != nil {
			return nil, errors.Wrapf(err, "phase=%s/source: cannot open '%s'", versionName, versionPath)
		}
		writer, err := obj.StartUpdate("fixture "+versionName, "gocfl fixtures", "mailto:fixtures@example.org", true)
		if err != nil {
			return nil, errors.Wrapf(err, "phase=%s/start-update", versionName)
		}
		addErr := writer.AddFolder(sourceFS, false, "")
		closeErr := writer.Close()
		if addErr != nil {
			return nil, errors.Wrapf(addErr, "phase=%s/add-folder", versionName)
		}
		if closeErr != nil {
			return nil, errors.Wrapf(closeErr, "phase=%s/update-close", versionName)
		}
	}

	if err := obj.Close(); err != nil {
		objClosed = true
		return nil, errors.Wrap(err, "phase=object-close")
	}
	objClosed = true

	readObjPath := writefs.RealPath(r.VFS, filepath.Join(tmpDir, "storage", filepath.FromSlash(objectFolder)))
	readObjFS, err := writefs.Sub(r.VFS, readObjPath)
	if err != nil {
		return nil, errors.Wrapf(err, "phase=reload/filesystem: '%s'", readObjPath)
	}
	loaded, err := ocfl.LoadObject(r.Ctx, readObjFS, r.ExtensionParams, r.Logger)
	if err != nil {
		return nil, errors.Wrap(err, "phase=reload")
	}
	defer func() {
		_ = loaded.Close()
	}()

	for _, versionName := range fixture.Versions {
		if err := r.extractFixtureVersion(loaded, tmpDir, versionName); err != nil {
			return nil, err
		}
	}
	return nil, nil
}

func (r *Runner) RunReference(fixture ContentFixture) (ran bool, codes []string, err error) {
	// The upstream README documents cf1 -> of1 and equal-name mappings.
	objectName := fixture.Name
	if fixture.Name == "cf1" {
		objectName = "of1"
	}

	var objectPath string
	for _, dir := range []string{"good-objects", "objects"} {
		candidate := path.Join(fixture.RootPath, dir, objectName)
		if info, err := fs.Stat(r.FixtureFS, candidate); err == nil && info.IsDir() {
			objectPath = candidate
			break
		}
	}
	if objectPath == "" {
		return false, nil, nil
	}

	r.Logger.ClearValidationErrors()
	defer func() {
		codes = diagnosticCodes(r.collectValidationDiagnostics())
	}()

	tmpDir, err := os.MkdirTemp("", "gocfl-ref-fixture-*")
	if err != nil {
		return true, nil, errors.Wrap(err, "cannot create temp dir")
	}
	defer func() {
		_ = os.RemoveAll(tmpDir)
	}()

	objFS, err := writefs.Sub(r.FixtureFS, objectPath)
	if err != nil {
		return true, nil, errors.Wrapf(err, "phase=reference-filesystem: '%s'", objectPath)
	}
	obj, err := ocfl.LoadObject(r.Ctx, objFS, r.ExtensionParams, r.Logger)
	if err != nil {
		return true, nil, errors.Wrap(err, "phase=reference-load")
	}
	defer func() {
		_ = obj.Close()
	}()

	var versionNames []string
	for versionNumber := range obj.GetInventory().GetVersions().GetVersionNumbers() {
		versionNames = append(versionNames, versionNumber.String())
	}
	sort.Strings(versionNames)
	for _, versionName := range versionNames {
		if err := r.extractFixtureVersion(obj, tmpDir, versionName); err != nil {
			return true, nil, err
		}
	}
	return true, nil, nil
}

func (r *Runner) extractFixtureVersion(obj object.Object, tmpDir, versionName string) error {
	destPath := writefs.RealPath(r.VFS, filepath.Join(tmpDir, "extract", versionName))
	_destFS, err := writefs.SubCreate(r.VFS, destPath)
	if err != nil {
		return errors.Wrapf(err, "phase=%s/extract-filesystem", versionName)
	}
	destFS, ok := _destFS.(appendfs.FS)
	if !ok {
		return errors.Errorf("phase=%s/extract-filesystem: '%s' is not writeable", versionName, destPath)
	}
	defer func() {
		_ = writefs.Close(destFS)
	}()

	extractor := obj.GetExtractor().WithDestFS(destFS)
	err = extractor.Extract(inventory.NewVersionNumber().WithString(versionName), false, "")
	closeErr := extractor.Close()
	if err != nil {
		return errors.Wrapf(err, "phase=%s/extract", versionName)
	}
	if closeErr != nil {
		return errors.Wrapf(closeErr, "phase=%s/extractor-close", versionName)
	}
	return nil
}

func FixtureDiagnosticFailures(fixture Fixture, diagnostics []*validation.Error) []string {
	var failures []string
	actualCodes := make(map[validation.ErrorCode]bool, len(diagnostics))
	var errorsFound bool
	for _, diagnostic := range diagnostics {
		if diagnostic == nil {
			continue
		}
		actualCodes[diagnostic.Code] = true
		if strings.HasPrefix(string(diagnostic.Code), "E") {
			errorsFound = true
		}
	}

	switch fixture.Category {
	case CategoryGood:
		if errorsFound {
			failures = append(failures, "valid object reported OCFL error diagnostics")
		}
	case CategoryWarn:
		if errorsFound {
			failures = append(failures, "warning fixture reported OCFL error diagnostics")
		}
		failures = append(failures, missingExpectedFixtureCodes(fixture.Name, 'W', actualCodes)...)
	case CategoryBad:
		failures = append(failures, missingExpectedFixtureCodes(fixture.Name, 'E', actualCodes)...)
	}
	return failures
}

func missingExpectedFixtureCodes(name string, severity byte, actual map[validation.ErrorCode]bool) []string {
	expected := expectedFixtureCodes(name, severity)
	if len(expected) == 0 {
		return []string{fmt.Sprintf("no expected %c-code prefix found in fixture name", severity)}
	}
	var failures []string
	for _, code := range expected {
		if !actual[code] {
			failures = append(failures, fmt.Sprintf("missing expected diagnostic code %s", code))
		}
	}
	return failures
}
