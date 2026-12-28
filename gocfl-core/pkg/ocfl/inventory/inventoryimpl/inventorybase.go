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

package inventoryimpl

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/je4/utils/v2/pkg/uri"
	factorytypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/validation"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func NewInventoryBase(ctx context.Context, f factorytypes.Object, version version.OCFLVersion, spec inventory.Spec, logger ocfllogger.OCFLLogger) *InventoryBase {
	i := &InventoryBase{
		ctx:     ctx,
		factory: f,
		//object:                 object,
		version: version,
		//folder:  objectFolder,
		//paddingLength: 0,
		//fixityDigestAlgorithms: []checksum.DigestAlgorithm{},
		Type:             spec,
		Head:             inventory.NewVersionNumber(),
		ContentDirectory: "content",
		Manifest:         f.NewManifest(ctx),
		Versions:         f.NewVersions(ctx),
		Fixity:           f.NewFixity(ctx),
		logger:           logger.With("component", "inventorybase"),
	}
	return i

}

type InventoryBase struct {
	factory factorytypes.Object
	ctx     context.Context
	//folder  string
	//object                 ocfl.Object
	version   version.OCFLVersion
	modified  bool
	writeable bool
	//paddingLength int
	//versionValue           map[string]uint
	//fixityDigestAlgorithms []checksum.DigestAlgorithm
	Id               string                   `json:"id"`
	Type             inventory.Spec           `json:"type"`
	DigestAlgorithm  checksum.DigestAlgorithm `json:"digestAlgorithm"`
	Head             *inventory.VersionNumber `json:"head"` // caveat: only for json marshalling
	ContentDirectory string                   `json:"contentDirectory,omitempty"`
	Manifest         inventory.Manifest       `json:"manifest,omitempty"`
	Versions         inventory.Versions       `json:"versions,omitempty"`
	Fixity           inventory.Fixity         `json:"fixity,omitempty"`
	logger           ocfllogger.OCFLLogger
}

func (i *InventoryBase) GetOCFLVersion() version.OCFLVersion {
	return i.version
}

func (i *InventoryBase) Bytes() (inventoryBytes []byte, checksumString string, err error) {
	inventoryBytes, err = json.Marshal(i, jsontext.WithIndent("   "))
	if err != nil {
		return nil, "", errors.Wrap(err, "cannot marshal inventory")
	}
	h, err := checksum.GetHash(i.GetDigestAlgorithm())
	if err != nil {
		return nil, "", errors.Wrapf(err, "invalid digest algorithm '%s'", string(i.GetDigestAlgorithm()))
	}
	if _, err := h.Write(inventoryBytes); err != nil {
		return nil, "", errors.Wrapf(err, "cannot create checksum of manifest")
	}
	checksumBytes := h.Sum(nil)
	checksumString = fmt.Sprintf("%x", checksumBytes)
	return

}

func (i *InventoryBase) WithVersions(versions inventory.Versions) inventory.Inventory {
	i.Versions = versions
	return i
}
func (i *InventoryBase) GetVersions() inventory.Versions {
	if i.Versions == nil {
		i.logger.Logger().Fatal().Msgf("no versions available for inventory '%s'", i.Id)
		return nil
	}
	return i.Versions
}

func (i *InventoryBase) WithManifest(manifest inventory.Manifest) inventory.Inventory {
	i.Manifest = manifest
	return i
}
func (i *InventoryBase) GetManifest() inventory.Manifest {
	if i.Manifest == nil {
		i.logger.Logger().Fatal().Msgf("no manifest available for inventory '%s'", i.Id)
		return nil
	}
	return i.Manifest
}

func (i *InventoryBase) WithFixity(fixity inventory.Fixity) inventory.Inventory {
	i.Fixity = fixity
	return i
}
func (i *InventoryBase) GetFixity() inventory.Fixity {
	if i.Fixity == nil {
		i.logger.Logger().Fatal().Msgf("no fixity available for inventory '%s'", i.Id)
		return nil
	}
	return i.Fixity
}

func (i *InventoryBase) WithID(id string) inventory.Inventory {
	i.Id = id
	i.logger = i.logger.With("id", id)
	return i
}
func (i *InventoryBase) GetID() string { return i.Id }

func (i *InventoryBase) WithDigestAlgorithm(algorithm checksum.DigestAlgorithm) inventory.Inventory {
	i.DigestAlgorithm = algorithm
	return i
}
func (i *InventoryBase) GetDigestAlgorithm() checksum.DigestAlgorithm { return i.DigestAlgorithm }

func (i *InventoryBase) WithContentDir(contentDir string) inventory.Inventory {
	if contentDir == "" {
		contentDir = "content"
	}
	i.ContentDirectory = contentDir
	return i
}
func (i *InventoryBase) GetContentDir() string {
	if i.ContentDirectory == "" {
		return "content"
	}
	return i.ContentDirectory
}
func (i *InventoryBase) GetRealContentDir() string {
	return i.ContentDirectory
}

func (i *InventoryBase) Equals(invent inventory.Inventory) bool {

	i2, ok := invent.(*InventoryBase)
	if !ok {
		return false
	}

	if i.Type != i2.Type {
		return false
	}
	if !i.Head.Equal(i2.Head) {
		return false
	}
	if i.ContentDirectory != i2.ContentDirectory {
		return false
	}
	if (i.Manifest == nil && i2.Manifest != nil) || (i.Manifest != nil && i2.Manifest == nil) {
		return false
	}
	if i.Manifest != nil {
		if !i.Manifest.Equals(invent.GetManifest()) {
			return false
		}
	}
	if (i.Versions == nil && i2.Versions != nil) || (i.Versions != nil && i2.Versions == nil) {
		return false
	}
	if i.Versions != nil {
		if !i.Versions.Equals(i2.Versions) {
			return false
		}
	}
	return true
}

func (i *InventoryBase) Finalize(inCreation bool) (err error) {
	if i.Manifest == nil {
		if !inCreation {
			i.logger.ValidationError(validation.E041, "manifest is missing")
		}
		i.Manifest = i.factory.NewManifest(i.ctx)
	}
	if err := i.Manifest.Finalize(inCreation); err != nil {
		return errors.Wrap(err, "error finalizing manifest")
	}

	if i.Versions == nil {
		if !inCreation {
			i.logger.ValidationError(validation.E041, "versions is missing")
		}
		i.Versions = i.factory.NewVersions(i.ctx)
	}
	if err := i.Versions.Finalize(inCreation); err != nil {
		return errors.Wrap(err, "error finalizing versions")
	}

	if err := i.Fixity.Finalize(inCreation); err != nil {
		return errors.Wrap(err, "error finalizing fixity")
	}
	if i.Versions.GetVersion(i.Head) == nil {
		i.logger.ValidationError(validation.E040, "head version '%s' is not in versions %v", i.Head, slices.Collect(i.Versions.GetVersionNumbers()))
	}

	/*
		if !inCreation {
				if err := i.check(); err != nil {
					return errors.WithStack(err)
				}
		}
	*/
	return nil
}

func (i *InventoryBase) GetHead() *inventory.VersionNumber {
	return i.GetVersions().LatestVersionNumber()
}
func (i *InventoryBase) GetSpec() inventory.Spec { return i.Type }

func (i *InventoryBase) WithSpec(spec inventory.Spec) inventory.Inventory {
	i.Type = spec
	return i
}

func (i *InventoryBase) WithWriteable() inventory.Inventory {
	i.writeable = true
	return i
}
func (i *InventoryBase) IsWriteable() bool { return i.writeable }
func (i *InventoryBase) IsModified() bool  { return i.modified }

func (i *InventoryBase) IterateFiles(version *inventory.VersionNumber, fn inventory.StateFileCallback) error {
	if !version.IsValid() {
		version = i.GetHead()
	}
	ver := i.Versions.GetVersion(version)
	if ver == nil {
		return errors.Errorf("invalid version '%s'", version)
	}
	state := ver.GetState()
	if state == nil {
		return errors.Errorf("cannot get state for '%s'", version)
	}
	for digest, externalNames := range state.Iterate() {
		internalNames, err := i.Manifest.GetFiles(digest)
		if err != nil {
			return errors.Wrapf(err, "no manifest for [%s]%v", digest, externalNames)
		}
		if len(internalNames) == 0 {
			return errors.Errorf("invalid manifest for digest [%s]", digest)
		}
		if err := errors.WithStack(fn(internalNames, externalNames, digest)); err != nil {
			return errors.WithStack(err)
		}
	}
	return nil
}

func (i *InventoryBase) check() error {
	var manifestDigest []string
	var alg = i.GetDigestAlgorithm()
	var fileManifestDigest = map[checksum.DigestAlgorithm]map[string][]string{alg: {}}
	for digest, files := range i.GetManifest().Iterate() {
		manifestDigest = append(manifestDigest, digest)
		fileManifestDigest[alg] = map[string][]string{digest: files}
	}
	if err := i.GetVersions().Check(manifestDigest); err != nil {
		return errors.WithStack(err)
	}
	var versionDigests []string
	for versionNumber, ver := range i.Versions.Iterate() {
		state := ver.GetState()
		if state == nil {
			return errors.Errorf("cannot get state for version '%s'", versionNumber)
		}
		for digest := range state.Iterate() {
			versionDigests = append(versionDigests, digest)
		}
	}
	/*
		todo: repair this
			if err := i.GetManifest().Check(i, nil, versionDigests); err != nil {
				return errors.WithStack(err)
			}
	*/
	if err := i.GetFixity().Check(fileManifestDigest); err != nil {
		return errors.WithStack(err)
	}
	if i.Id == "" {
		i.logger.ValidationError(validation.E036, "id is invalid")
	}
	if i.Id != "" {
		if _, err := uri.Parse(i.Id); err != nil {
			i.logger.ValidationError(validation.W005, "cannot parse id '%s': %v", i.Id, err)
		} /* else {
			if u.Scheme == "" {
				i.AddValidationWarning(W005, "id '%s' is not an uri", i.Id)
			}
		}
		*/
	}
	if !i.Head.IsValid() {
		i.logger.ValidationError(validation.E040, "invalid field \"head\" for object")
	}
	if i.Type == "" {
		i.logger.ValidationError(validation.E036, "type is invalid")
	}
	if i.DigestAlgorithm == "" {
		i.logger.ValidationError(validation.E036, "digest algorithm is invalid")
	}

	if !slices.Contains([]checksum.DigestAlgorithm{checksum.DigestSHA512, checksum.DigestSHA256}, i.DigestAlgorithm) {
		i.logger.ValidationError(validation.E025, "digest algorithm '%s' is not supported", i.DigestAlgorithm)
	} else {
		if slices.Contains([]checksum.DigestAlgorithm{checksum.DigestSHA256}, i.DigestAlgorithm) {
			i.logger.ValidationError(validation.W004, "digest algorithm '%s' is not suggested", i.DigestAlgorithm)
		}
	}

	if i.ContentDirectory != "" {
		if slices.Contains([]string{"", ".", ".."}, i.ContentDirectory) || strings.Contains(i.ContentDirectory, "/") {
			i.logger.ValidationError(validation.E017, "content directory '%s' is invalid", i.ContentDirectory)
		}
	}

	return nil
}

func (i *InventoryBase) CheckFiles(fileManifest map[checksum.DigestAlgorithm]map[string][]string) error {
	i.logger.Debug().Msgf("[%s] checkFiles", i.GetID())
	defer i.logger.Debug().Msgf("[%s] checkFiles done", i.GetID())

	if i.Id == "" {
		i.logger.ValidationError(validation.E036, "id is invalid")
	}
	if i.Id != "" {
		if _, err := uri.Parse(i.Id); err != nil {
			i.logger.ValidationError(validation.W005, "cannot parse id '%s': %v", i.Id, err)
		} /* else {
			if u.Scheme == "" {
				i.AddValidationWarning(W005, "id '%s' is not an uri", i.Id)
			}
		}
		*/
	}
	if !i.Head.IsValid() {
		i.logger.ValidationError(validation.E040, "invalid field \"head\" for object")
	}
	if i.Head.String() == "" {
		i.logger.ValidationError(validation.E036, "no \"head\" for object")
	}
	if i.Type == "" {
		i.logger.ValidationError(validation.E036, "type is invalid")
	}
	if i.DigestAlgorithm == "" {
		i.logger.ValidationError(validation.E036, "digest algorithm is invalid")
	}
	if strings.ContainsAny(i.ContentDirectory, "/") {
		i.logger.ValidationError(validation.E017, "content directory must not contain '/'")
	}
	if slices.Contains([]string{".", ".."}, i.ContentDirectory) {
		i.logger.ValidationError(validation.E017, "content directory must not be '.' or '..'")
	}
	if !slices.Contains([]checksum.DigestAlgorithm{checksum.DigestSHA512, checksum.DigestSHA256}, i.DigestAlgorithm) {
		i.logger.ValidationError(validation.E025, "digest algorithm '%s' is not supported", i.DigestAlgorithm)
	} else {
		if slices.Contains([]checksum.DigestAlgorithm{checksum.DigestSHA256}, i.DigestAlgorithm) {
			i.logger.ValidationError(validation.W004, "digest algorithm '%s' is not suggested", i.DigestAlgorithm)
		}
	}
	if i.Head.Less(i.Versions.LatestVersionNumber()) {
		i.logger.ValidationError(validation.E040, "head version '%s' is less than latest version '%s'", i.Head, i.Versions.LatestVersionNumber())
	}

	csFiles, ok := fileManifest[i.GetDigestAlgorithm()]
	if !ok {
		csFiles = map[string][]string{}
		/*
			if len(fileManifest) == 0 {
				return nil
			}
			return errors.Errorf("checksum for '%s' not created", i.GetDigestAlgorithm())
		*/
	}
	var versionDigests []string
	for _, ver := range i.GetVersions().Iterate() {
		for digest := range ver.GetState().Iterate() {
			versionDigests = append(versionDigests, digest)
		}
	}
	slices.Sort(versionDigests)
	versionDigests = slices.Compact(versionDigests)
	if err := i.Manifest.Check(csFiles, versionDigests); err != nil {
		return errors.Wrap(err, "manifest check failed")
	}
	if err := i.Fixity.Check(fileManifest); err != nil {
		return errors.Wrap(err, "fixity check failed")
	}
	var manifestDigests []string
	for digest := range i.Manifest.Iterate() {
		manifestDigests = append(manifestDigests, digest)
	}
	slices.Sort(manifestDigests)
	if err := i.Versions.Check(manifestDigests); err != nil {
		return errors.Wrap(err, "versions check failed")
	}
	return nil
}

func (i *InventoryBase) BuildManifestName(stateFilename string) string {
	return i.BuildManifestNameVersion(stateFilename, i.GetHead())
}

func (i *InventoryBase) BuildManifestNameVersion(stateFilename string, version *inventory.VersionNumber) string {
	return filepath.ToSlash(filepath.Clean(filepath.Join(version.String(), i.GetContentDir(), stateFilename)))
}

//var vRegexp *regexp.Regexp = regexp.MustCompile("^v(\\d+)$")

func (i *InventoryBase) AlreadyExists(stateFilename, checksum string) (bool, error) {
	return i.Versions.FileExists(stateFilename, checksum)
}

func (i *InventoryBase) IsUpdate(virtualFilename, checksum string) (bool, error) {
	found, err := i.Versions.FileExists(virtualFilename, checksum)
	return !found, errors.WithStack(err)
}

func (i *InventoryBase) EchoDelete(existing []string, pathPrefix string) error {
	modified, err := i.Versions.EchoDelete(existing, pathPrefix)
	if err != nil {
		return errors.WithStack(err)
	}
	i.modified = i.modified || modified
	return nil
}

func (i *InventoryBase) DeleteFile(stateFilename string) error {
	modified, err := i.Versions.DeleteFile(stateFilename)
	if err != nil {
		return errors.Wrapf(err, "cannot delete '%s'", stateFilename)
	}
	i.modified = i.modified || modified
	return nil
}

func (i *InventoryBase) RenameFile(stateSource, stateDest string) error {
	modified, err := i.Versions.RenameFile(stateSource, stateDest)
	if err != nil {
		return errors.Wrapf(err, "cannot rename '%s' to '%s'", stateSource, stateDest)
	}
	i.modified = i.modified || modified
	return nil
}

func (i *InventoryBase) CopyFile(dest string, digest string) error {
	i.logger.Info().Msgf("[%s] copying '%s' -> '%s'", i.GetID(), digest, dest)

	modified, err := i.Versions.CopyFile(dest, digest)
	if err != nil {
		return errors.Wrapf(err, "cannot copy '%s' to '%s'", digest, dest)
	}
	i.modified = i.modified || modified
	return nil
}

func retrieveDigestForFile(
	i *InventoryBase,
	checksums map[checksum.DigestAlgorithm]string,
) (string, error) {
	digest, ok := checksums[i.GetDigestAlgorithm()]
	if !ok {
		return "", errors.Errorf("no digest for '%s' in checksums", i.GetDigestAlgorithm())
	}
	digest = strings.ToLower(digest) // paranoia
	return digest, nil
}

func addToFixityManifest(
	i *InventoryBase,
	digest string,
	manifestFilename string,
	checksums map[checksum.DigestAlgorithm]string,
) (bool, error) {
	fixitydigests := map[checksum.DigestAlgorithm]string{}
	for alg, cs := range checksums {
		if alg == i.GetDigestAlgorithm() {
			continue
		}
		fixitydigests[alg] = cs
	}
	modified, err := i.Fixity.AddFile(manifestFilename, fixitydigests)
	if err != nil {
		return false, errors.Wrapf(err, "cannot add fixity '%s' to '%s'", digest, manifestFilename)
	}
	return modified, err
}

func addToManifest(
	i *InventoryBase,
	digest string,
	manifestFilename string,
) (bool, error) {
	modified, err := i.Manifest.AddFile(manifestFilename, digest)
	if err != nil {
		return false, errors.Wrapf(err, "cannot add manifest '%s' to '%s'", digest, manifestFilename)
	}
	return modified, nil
}

func checkDuplicate(
	i *InventoryBase,
	virtualFilename string,
	digest string,
	stateFilenames []string,
) (bool, error) {
	dup, err := i.AlreadyExists(virtualFilename, digest)
	if err != nil {
		return false, errors.Wrapf(err, "cannot add for duplicate of '%s' [%s]", stateFilenames, digest)
	}
	if dup {
		i.logger.Debug().Msgf("'%s' is a duplicate", stateFilenames)
	}
	return dup, nil
}

func addVirtualFile(
	i *InventoryBase,
	virtualFilename string,
	digest string,
) (bool, error) {
	modified, err := i.Versions.AddFile(virtualFilename, digest)
	if err != nil {
		return modified, errors.Wrapf(err, "cannot add state '%s' to '%s'", digest, virtualFilename)
	}
	return modified, nil
}

func updateIfUpdate(
	i *InventoryBase,
	virtualFilename string,
	digest string,
	stateFilenames []string,
) (bool, error) {
	upd, err := i.IsUpdate(virtualFilename, digest)
	if err != nil {
		return false, errors.Wrapf(err, "cannot check for update of '%s' [%s]", stateFilenames, digest)
	}
	if upd {
		i.logger.Debug().Msgf("'%s' is an update - removing old version", stateFilenames)
		if err := i.DeleteFile(virtualFilename); err != nil {
			return false, errors.Wrapf(err, "cannot delete old version of '%s' [%s]", stateFilenames, digest)
		}
		return true, nil
	}
	return false, nil
}

func addIfNotDuplicate(
	i *InventoryBase,
	virtualFilename string,
	digest string,
	stateFilenames []string,
) (bool, error) {
	modified, err := i.Versions.AddFile(virtualFilename, digest)
	if err != nil {
		return false, errors.Wrapf(err, "cannot add version of '%s' [%s]", stateFilenames, digest)
	}
	return modified, nil
}

// AddFile checks whether a file exists in the 'virtual' inventory or
// can be added and modifies the inventory data accordingly.
func (i *InventoryBase) AddFile(stateFilenames []string, manifestFilename string, checksums map[checksum.DigestAlgorithm]string) error {
	i.logger.Debug().Msgf("[%s] adding '%s' -> '%s'", i.GetID(), stateFilenames, manifestFilename)
	digest, err := retrieveDigestForFile(i, checksums)
	if err != nil {
		return err
	}
	modified, err := addToFixityManifest(i, digest, manifestFilename, checksums)
	if err != nil {
		return err
	}
	i.modified = i.modified || modified
	if manifestFilename != "" { // if manifest is "" do we want to return an error?
		modified, err = addToManifest(i, digest, manifestFilename)
		if err != nil {
			return err
		}
		i.modified = i.modified || modified
	}
	for _, virtualFilename := range stateFilenames {
		dup, err := checkDuplicate(i, virtualFilename, digest, stateFilenames)
		if err != nil {
			return err
		}
		modified, err = addVirtualFile(i, virtualFilename, digest)
		if err != nil {
			return err
		}
		i.modified = i.modified || modified
		modified, err = updateIfUpdate(i, virtualFilename, digest, stateFilenames)
		if err != nil {
			return err
		}
		i.modified = i.modified || modified
		if !dup {
			modified, err = addIfNotDuplicate(i, virtualFilename, digest, stateFilenames)
			if err != nil {
				return err
			}
			i.modified = i.modified || modified
		}
	}
	return nil
}

// Clean clears unmodified version.
func (i *InventoryBase) Clean() error {
	i.logger.Debug()
	// read only means nothing to do
	if i.IsModified() {
		return nil
	}
	// only one version. could be empty
	if i.GetHead().String() == "v1" {
		return nil
	}
	i.logger.Debug().Msgf("deleting %v", i.GetHead())
	if _, err := i.Versions.Delete(i.GetHead()); err != nil {
		return errors.Wrapf(err, "cannot delete head version %v", i.GetHead())
	}
	lastVersion := i.Versions.LatestVersionNumber()
	if !lastVersion.IsValid() {
		return errors.New("cannot get last version")
	}
	i.Head = lastVersion
	return nil
}

func (i *InventoryBase) MarshalJSON() ([]byte, error) {
	i.Head = i.GetHead()
	type Alias InventoryBase
	return json.Marshal((*Alias)(i))
}

var _ inventory.Inventory = (*InventoryBase)(nil)
