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

// Package ext_NNNN_gocfl_extension_manager implements the OCFL "NNNN-gocfl-extension-manager" extension.
// This extension manages sorted exclusion and sorted execution of other extensions.
package ext_NNNN_gocfl_extension_manager

import (
	"bufio"
	"cmp"
	"embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"io/fs"
	"slices"
	"sync"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	iou "github.com/je4/utils/v2/pkg/io"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

// GOCFLExtensionManagerName is the unique name of the extension.
const GOCFLExtensionManagerName = "NNNN-gocfl-extension-manager"

// GOCFLExtensionManagerDescription is a short description of the extension's purpose.
const GOCFLExtensionManagerDescription = "initial extension for sorted exclusion and sorted execution"

// GOCFLExtensionManagerDoc contains the documentation for the extension.
//
//go:embed NNNN-gocfl-extension-manager.md
var GOCFLExtensionManagerDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

// fullManager combines StorageRoot and Object extension manager interfaces.
type fullManager interface {
	storageroot.ExtensionManager
	object.ExtensionManager
}

func init() {
	extension.RegisterExtensionStorageRoot(GOCFLExtensionManagerName, NewGOCFLExtensionManager[fullManager], nil, &GOCFLExtensionManagerDoc)
	extension.RegisterExtensionObject(GOCFLExtensionManagerName, NewGOCFLExtensionManager[fullManager], nil, &GOCFLExtensionManagerDoc)
}

// NewGOCFLExtensionManager creates a new instance of the GOCFLExtensionManager.
func NewGOCFLExtensionManager[T extension.ManagerCore[T]]() (extension.Extension, error) {
	var config = &extension.ManagerConfig{
		Config: &extension.Config{
			ExtensionName: GOCFLExtensionManagerName,
		},
		Sort:      map[string][]string{},
		Exclusion: map[string][][]string{},
	}
	m := &GOCFLExtensionManager[T]{
		ManagerConfig:     config,
		extensions:        []extension.Extension{},
		storageRootPath:   []storageroot.ExtensionStorageRootPath{},
		objectContentPath: []object.ExtensionObjectContentPath{},
		objectChange:      []object.ExtensionObjectChange{},
		fixityDigest:      []object.ExtensionFixityDigest{},
		metadata:          []object.ExtensionMetadata{},
		area:              []object.ExtensionArea{},
	}
	return m, nil
}

// GOCFLExtensionManager is the implementation of the extension manager.
type GOCFLExtensionManager[T extension.ManagerCore[T]] struct {
	*extension.ManagerConfig
	extensions            []extension.Extension
	storageRootPath       []storageroot.ExtensionStorageRootPath
	objectContentPath     []object.ExtensionObjectContentPath
	objectExternalPath    []object.ExtensionObjectStatePath
	contentChange         []object.ExtensionContentChange
	objectChange          []object.ExtensionObjectChange
	fixityDigest          []object.ExtensionFixityDigest
	objectExtractPath     []object.ExtensionObjectExtractPath
	metadata              []object.ExtensionMetadata
	area                  []object.ExtensionArea
	stream                []object.ExtensionStream
	newVersion            []object.ExtensionNewVersion
	initial               extension.Initial
	strictExtensionConfig bool
	logger                ocfllogger.OCFLLogger
}

// As converts the manager to the specified core type.
func (manager *GOCFLExtensionManager[T]) As() (T, error) {
	t, ok := any(manager).(T)
	if !ok {
		var zero T
		return zero, errors.Wrapf(extension.ManagerTypeAssertionError, "cannot convert manager to type %T", (*T)(nil))
	}
	return t, nil
}

// WithLogger sets the logger for the manager and returns the manager itself.
func (manager *GOCFLExtensionManager[T]) WithLogger(logger ocfllogger.OCFLLogger) extension.Extension {
	manager.logger = logger.With("extension", GOCFLExtensionManagerName)
	return manager
}

// Load unmarshals the configuration and initializes the manager.
func (manager *GOCFLExtensionManager[T]) Load(data jsontext.Value, _ fs.FS) error {
	if err := extension.UnmarshalConfig(data, manager.ManagerConfig, manager.strictExtensionConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal ExtensionManagerConfig '%s'", string(data))
	}
	return nil
}

// Terminate shuts down all managed extensions.
func (manager *GOCFLExtensionManager[T]) Terminate() error {
	var errs []error
	for _, ext := range manager.extensions {
		if err := ext.Terminate(); err != nil {
			errs = append(errs, errors.Wrapf(err, "cannot terminate '%s'", ext.GetName()))
		}
	}
	return errors.Combine(errs...)
}

// SetInitial sets the initial extension for the manager.
func (manager *GOCFLExtensionManager[T]) SetInitial(initial extension.Initial) {
	manager.initial = initial
}

// GetExtensions returns the list of managed extensions.
func (manager *GOCFLExtensionManager[T]) GetExtensions() []extension.Extension {
	return manager.extensions
}

// GetConfig returns the manager's configuration.
func (manager *GOCFLExtensionManager[T]) GetConfig() any {
	return manager.ManagerConfig
}

// GetConfigName returns the configuration for a specific extension.
func (manager *GOCFLExtensionManager[T]) GetConfigName(extName string) (any, error) {
	for _, ext := range manager.extensions {
		if ext.GetName() == extName {
			return ext.GetConfig(), nil
		}
	}
	return nil, errors.Errorf("extension '%s' not active", extName)
}

// Add adds an extension to the manager and registers its supported interfaces.
func (manager *GOCFLExtensionManager[T]) Add(ext extension.Extension) error {
	// set extensionmanager config...
	if ext.GetName() == GOCFLExtensionManagerName {
		return errors.Errorf("cannot add extension '%s' to itself", GOCFLExtensionManagerName)
	}
	manager.extensions = append(manager.extensions, ext)

	if srp, ok := ext.(storageroot.ExtensionStorageRootPath); ok {
		manager.storageRootPath = append(manager.storageRootPath, srp)
	}
	if ocp, ok := ext.(object.ExtensionObjectContentPath); ok {
		manager.objectContentPath = append(manager.objectContentPath, ocp)
	}
	if occ, ok := ext.(object.ExtensionContentChange); ok {
		manager.contentChange = append(manager.contentChange, occ)
	}
	if occ, ok := ext.(object.ExtensionObjectChange); ok {
		manager.objectChange = append(manager.objectChange, occ)
	}
	if occ, ok := ext.(object.ExtensionFixityDigest); ok {
		manager.fixityDigest = append(manager.fixityDigest, occ)
	}
	if occ, ok := ext.(object.ExtensionObjectStatePath); ok {
		manager.objectExternalPath = append(manager.objectExternalPath, occ)
	}
	if occ, ok := ext.(object.ExtensionObjectExtractPath); ok {
		manager.objectExtractPath = append(manager.objectExtractPath, occ)
	}
	if meta, ok := ext.(object.ExtensionMetadata); ok {
		manager.metadata = append(manager.metadata, meta)
	}
	if area, ok := ext.(object.ExtensionArea); ok {
		manager.area = append(manager.area, area)
	}
	if stream, ok := ext.(object.ExtensionStream); ok {
		manager.stream = append(manager.stream, stream)
	}
	if newversion, ok := ext.(object.ExtensionNewVersion); ok {
		manager.newVersion = append(manager.newVersion, newversion)
	}
	return nil
}

func (manager *GOCFLExtensionManager[T]) GetFSName(extName string) (fs.FS, error) {
	return nil, errors.Errorf("extension '%s' not active", extName)
}

func sortExtensions[E extension.Extension](list []E, sortName []string) {
	sortFunc := func(aExt, bExt E) int {
		/*
			if aExt == nil {
				return -1
			}
			if bExt == nil {
				return 1
			}
		*/
		aName := aExt.GetName()
		bName := bExt.GetName()
		var aNum, bNum int
		for num, name := range sortName {
			if name == aName {
				aNum = num
			}
			if name == bName {
				bNum = num
			}
		}
		return cmp.Compare(aNum, bNum)
	}
	slices.SortFunc(list, sortFunc)
}

func excludeExtensions[E extension.Extension](list []E, exclusionSort []string) []E {
	sortFunc := func(aExt, bExt E) int {
		aName := aExt.GetName()
		bName := bExt.GetName()
		var aNum, bNum int
		for num, name := range exclusionSort {
			if name == aName {
				aNum = num
			}
			if name == bName {
				bNum = num
			}
		}
		return cmp.Compare(aNum, bNum)
	}
	// first sort list
	slices.SortFunc(list, sortFunc)

	// find out, which have to be deleted
	var first = true
	var remove []int
	for num, entry := range list {
		/*
			if entry == nil {
				continue
			}
		*/
		if slices.Contains(exclusionSort, entry.GetName()) {
			if first {
				first = false
				continue
			}
			remove = append(remove, num)
		}
	}

	// delete the remove-list from back
	// todo: check garbage collector behaviour
	for i := len(remove) - 1; i >= 0; i-- {
		list = slices.Delete(list, remove[i], remove[i]+1)
	}
	return list
}

func organize[E extension.Extension, T extension.ManagerCore[T]](manager *GOCFLExtensionManager[T], list []E, name string) []E {
	if len(list) == 0 {
		return list
	}
	if excludes, ok := manager.Exclusion[name]; ok {
		for _, exclude := range excludes {
			list = excludeExtensions(list, exclude)
		}
	}
	if sort, ok := manager.Sort[name]; ok {
		sortExtensions(list, sort)
	}
	return list
}

// Finalize organizes the extensions based on the exclusion and sort configuration.
func (manager *GOCFLExtensionManager[T]) Finalize() {
	manager.storageRootPath = organize(manager, manager.storageRootPath, object.ExtensionStorageRootPathName)
	manager.objectContentPath = organize(manager, manager.objectContentPath, object.ExtensionObjectContentPathName)
	manager.objectExtractPath = organize(manager, manager.objectExtractPath, object.ExtensionObjectExtractPathName)
	manager.objectExternalPath = organize(manager, manager.objectExternalPath, object.ExtensionObjectExternalPathName)
	manager.contentChange = organize(manager, manager.contentChange, object.ExtensionContentChangeName)
	manager.objectChange = organize(manager, manager.objectChange, object.ExtensionObjectChangeName)
	manager.fixityDigest = organize(manager, manager.fixityDigest, object.ExtensionFixityDigestName)
	manager.metadata = organize(manager, manager.metadata, object.ExtensionMetadataName)
	manager.area = organize(manager, manager.area, object.ExtensionAreaName)
	manager.stream = organize(manager, manager.stream, object.ExtensionStreamName)
	manager.newVersion = organize(manager, manager.newVersion, object.ExtensionNewVersionName)
}

// IsRegistered returns true if the extension is registered.
func (manager *GOCFLExtensionManager[T]) IsRegistered() bool {
	return true
}

// GetName returns the name of the extension.
func (manager *GOCFLExtensionManager[T]) GetName() string {
	return GOCFLExtensionManagerName
}

// WriteConfig writes the configurations of all managed extensions and the manager itself.
func (manager *GOCFLExtensionManager[T]) WriteConfig(fsys appendfs.FS) error {
	if len(manager.extensions) == 0 {
		return nil
	}
	if manager.initial == nil {
		return errors.New("no extension manager initial")
	}
	for _, ext := range append(manager.extensions, manager.initial) {
		subFS, closer, err := appendfs.Sub(fsys, ext.GetName())
		if err != nil {
			return errors.Wrapf(err, "cannot create sub filesystem for %v/%s", fsys, ext.GetName())
		}
		if err := ext.WriteConfig(subFS); err != nil {
			_ = closer.Close()
			return errors.Wrapf(err, "cannot store '%s'", ext.GetName())
		}
		if err := closer.Close(); err != nil {
			return errors.Wrapf(err, "cannot close sub filesystem for %v/%s", fsys, ext.GetName())
		}
	}

	subFS, closer, err := appendfs.Sub(fsys, manager.GetName())
	if err != nil {
		return errors.Wrapf(err, "cannot create sub filesystem for %v/%s", fsys, manager.GetName())
	}
	defer func() { _ = closer.Close() }()
	configWriter, err := writefs.Create(subFS, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot open config.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, manager.ManagerConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

// StoreRootLayout writes the layout information to the storage root.
func (manager *GOCFLExtensionManager[T]) StoreRootLayout(fsys appendfs.FS) error {
	for _, ext := range manager.storageRootPath {
		if err := ext.WriteLayout(fsys); err != nil {
			return errors.Wrapf(err, "cannot store '%v'", ext)
		}
	}
	return nil
}

// BuildStorageRootPath builds the storage root path for a given object ID.
func (manager *GOCFLExtensionManager[T]) BuildStorageRootPath(storageRoot storageroot.StorageRoot, id string) (string, error) {
	var errs []error
	for _, srp := range manager.storageRootPath {
		p, err := srp.BuildStorageRootPath(storageRoot, id)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if p != "" {
			id = p
		}
	}
	return id, errors.Combine(errs...)
}

// WriteLayout writes the OCFL layout configuration.
func (manager *GOCFLExtensionManager[T]) WriteLayout(fsys appendfs.FS) error {
	if len(manager.storageRootPath) == 0 {
		return nil
	}
	if len(manager.storageRootPath) == 1 {
		return manager.storageRootPath[0].WriteLayout(fsys)
	}
	configWriter, err := writefs.Create(fsys, "ocfl_layout.json")
	if err != nil {
		return errors.Wrap(err, "cannot open ocfl_layout.json")
	}
	defer func() { _ = configWriter.Close() }()
	if err := json.MarshalWrite(configWriter, struct {
		Extension   string `json:"extension"`
		Description string `json:"description"`
	}{
		Extension:   GOCFLExtensionManagerName,
		Description: GOCFLExtensionManagerDescription,
	}, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}
	return nil
}

// SetParams sets external parameters for all managed extensions.
func (manager *GOCFLExtensionManager[T]) SetParams(params map[string]string) error {
	strict, err := extension.StrictExtensionConfigEnabled(params)
	if err != nil {
		return errors.Wrap(err, "invalid strict extension config parameter")
	}
	manager.strictExtensionConfig = strict
	for _, ext := range manager.extensions {
		if err := ext.SetParams(params); err != nil {
			return errors.Wrapf(err, "cannot set params of '%s'", ext.GetName())
		}
	}
	return nil
}

// BuildObjectManifestPath builds the manifest path for an object file.
func (manager *GOCFLExtensionManager[T]) BuildObjectManifestPath(originalPath string, area string) (string, error) {
	var errs []error
	for _, ocp := range manager.objectContentPath {
		p, err := ocp.BuildObjectManifestPath(originalPath, area)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if p != "" {
			originalPath = p
			//return p, errors.Combine(errs...)
		}
	}
	return originalPath, errors.Combine(errs...)
}

// BuildObjectStatePath builds the state path for an object file.
func (manager *GOCFLExtensionManager[T]) BuildObjectStatePath(originalPath string, area string) (string, error) {
	var errs []error
	for _, ocp := range manager.objectExternalPath {
		p, err := ocp.BuildObjectStatePath(originalPath, area)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if p != "" {
			originalPath = p
			//return p, errors.Combine(errs...)
		}
	}
	return originalPath, errors.Combine(errs...)
}

// AddFileBefore is called before adding a file to an object.
func (manager *GOCFLExtensionManager[T]) AddFileBefore(object object.VersionWriter, sourceFS fs.FS, source string, dest string, area string, isDir bool) error {
	var errs []error
	for _, ocp := range manager.contentChange {
		if err := ocp.AddFileBefore(object, sourceFS, source, dest, area, isDir); err != nil {
			errs = append(errs, err)
			continue
		}
	}
	return errors.Combine(errs...)
}

// UpdateFileBefore is called before updating a file in an object.
func (manager *GOCFLExtensionManager[T]) UpdateFileBefore(object object.VersionWriter, sourceFS fs.FS, source, dest, area string, isDir bool) error {
	var errs []error
	for _, ocp := range manager.contentChange {
		if err := ocp.UpdateFileBefore(object, sourceFS, source, dest, area, isDir); err != nil {
			errs = append(errs, err)
			continue
		}
	}
	return errors.Combine(errs...)
}

// DeleteFileBefore is called before deleting a file from an object.
func (manager *GOCFLExtensionManager[T]) DeleteFileBefore(versionWriter object.VersionWriter, dest string, area string) error {
	var errs []error
	for _, ocp := range manager.contentChange {
		if err := ocp.DeleteFileBefore(versionWriter, dest, area); err != nil {
			errs = append(errs, err)
			continue
		}
	}
	return errors.Combine(errs...)
}

// AddFileAfter is called after adding a file to an object.
func (manager *GOCFLExtensionManager[T]) AddFileAfter(versionWriter object.VersionWriter, sourceFS fs.FS, source []string, internalPath, digest, area string, isDir bool) error {
	var errs []error
	for _, ocp := range manager.contentChange {
		if err := ocp.AddFileAfter(versionWriter, sourceFS, source, internalPath, digest, area, isDir); err != nil {
			errs = append(errs, err)
			continue
		}
	}
	return errors.Combine(errs...)
}

// UpdateFileAfter is called after updating a file in an object.
func (manager *GOCFLExtensionManager[T]) UpdateFileAfter(object object.VersionWriter, sourceFS fs.FS, source, area string, isDir bool) error {
	var errs []error
	for _, ocp := range manager.contentChange {
		if err := ocp.UpdateFileAfter(object, sourceFS, source, area, isDir); err != nil {
			errs = append(errs, err)
			continue
		}
	}
	return errors.Combine(errs...)
}

// DeleteFileAfter is called after deleting a file from an object.
func (manager *GOCFLExtensionManager[T]) DeleteFileAfter(object object.VersionWriter, dest string, area string) error {
	var errs []error
	for _, ocp := range manager.contentChange {
		if err := ocp.DeleteFileAfter(object, dest, area); err != nil {
			errs = append(errs, err)
			continue
		}
	}
	return errors.Combine(errs...)
}

// UpdateObjectBefore is called before updating an object.
func (manager *GOCFLExtensionManager[T]) UpdateObjectBefore(object object.VersionWriter) error {
	var errs []error
	for _, ocp := range manager.objectChange {
		if err := ocp.UpdateObjectBefore(object); err != nil {
			errs = append(errs, err)
			continue
		}
	}
	return errors.Combine(errs...)
}

// UpdateObjectAfter is called after updating an object.
func (manager *GOCFLExtensionManager[T]) UpdateObjectAfter(object object.VersionWriter) error {
	var errs []error
	for _, ocp := range manager.objectChange {
		if err := ocp.UpdateObjectAfter(object); err != nil {
			errs = append(errs, err)
			continue
		}
	}
	return errors.Combine(errs...)
}

// GetFixityDigests returns the fixity digests supported by the managed extensions.
func (manager *GOCFLExtensionManager[T]) GetFixityDigests() []checksum.DigestAlgorithm {
	var digests []checksum.DigestAlgorithm
	for _, ext := range manager.fixityDigest {
		digests = append(digests, ext.GetFixityDigests()...)
	}
	slices.Sort(digests)
	digests = slices.Compact(digests)
	return digests
}

// BuildObjectExtractPath builds the extraction path for an object file.
func (manager *GOCFLExtensionManager[T]) BuildObjectExtractPath(originalPath string, area string) (string, error) {
	var err error
	for _, ext := range manager.objectExtractPath {
		originalPath, err = ext.BuildObjectExtractPath(originalPath, area)
		if err != nil {
			return "", errors.Wrapf(err, "cannot call BuildObjectExtractPath")
		}
	}
	return originalPath, nil
}

// GetMetadata returns the metadata for an object from the managed extensions.
func (manager *GOCFLExtensionManager[T]) GetMetadata(sourceFS fs.FS, obj object.Object) (map[string]any, error) {
	var metaResult = map[string]map[string]any{}
	for _, ext := range manager.metadata {
		meta, err := ext.GetMetadata(sourceFS, obj)
		if err != nil {
			return nil, errors.Wrapf(err, "cannot call GetMetadata() from extension '%s'", ext.GetName())
		}
		for h, val := range meta {
			if _, ok := metaResult[h]; !ok {
				metaResult[h] = map[string]any{}
			}
			name := ext.GetName()
			metaResult[h][name] = val
		}
	}
	var result = map[string]any{}
	for h, val := range metaResult {
		result[h] = val
	}
	return result, nil
}

// GetAreaPath returns the path for a given area.
func (manager *GOCFLExtensionManager[T]) GetAreaPath(area string) (string, error) {
	var errs []error
	for _, ext := range manager.area {
		path, err := ext.GetAreaPath(area)
		if err != nil {
			errs = append(errs, errors.Wrapf(err, "cannot call GetArea(%s) from extension '%s'", area, ext.GetName()))
		}
		if path != "" {
			return path, nil
		}
	}

	return "", errors.Combine(errs...)
}

// NeedNewVersion returns true if a new version of an object is needed.
func (manager *GOCFLExtensionManager[T]) NeedNewVersion(object object.VersionWriter) (bool, error) {
	for _, ext := range manager.newVersion {
		need, err := ext.NeedNewVersion(object)
		if err != nil {
			return false, errors.Wrapf(err, "cannot call NeedNewVersion() from extension '%s'", ext.GetName())
		}
		if need {
			return true, nil
		}
	}
	return false, nil
}

// DoNewVersion is called when a new version of an object is created.
func (manager *GOCFLExtensionManager[T]) DoNewVersion(versionWriter object.VersionWriter) error {
	for _, ext := range manager.newVersion {
		if err := ext.DoNewVersion(versionWriter); err != nil {
			return errors.Wrapf(err, "cannot call NeedNewVersion() from extension '%s'", ext.GetName())
		}
	}
	return nil
}

// StreamObject streams an object version.
func (manager *GOCFLExtensionManager[T]) StreamObject(versionWriter object.VersionWriter, reader io.Reader, stateFiles []string, dest string) error {
	if len(manager.stream) == 0 {
		_, _ = io.Copy(io.Discard, reader)
		return nil
	}
	var wg = sync.WaitGroup{}
	var writer []*iou.WriteIgnoreCloser
	extErrors := make(chan error, len(manager.stream))
	for _, ext := range manager.stream {
		wg.Add(1)
		pr, pw := io.Pipe()
		writer = append(writer, iou.NewWriteIgnoreCloser(pw))
		go func(r io.Reader, ext object.ExtensionStream) {
			defer wg.Done()
			if err := ext.StreamObject(versionWriter, r, stateFiles, dest); err != nil {
				extErrors <- errors.Wrapf(err, "cannot call StreamObject() from extension '%s' for object '%s'", ext.GetName(), versionWriter.GetID())
			}
			// discard remaining data
			_, _ = io.Copy(io.Discard, r)
		}(pr, ext)
	}
	var ws []io.Writer
	for _, w := range writer {
		ws = append(ws, bufio.NewWriterSize(w, 1024*1024))
	}
	multiWriter := io.MultiWriter(ws...)
	_, err := io.Copy(multiWriter, reader)
	for _, w := range ws {
		// it's sure that w is a bufio.Writer
		if err := w.(*bufio.Writer).Flush(); err != nil {
			return errors.Wrap(err, "cannot flush buffer")
		}
	}
	for _, w := range writer {
		_ = w.ForceClose()
	}
	if err != nil {
		return errors.Wrap(err, "cannot copy stream to actions")
	}
	// wait for all actions to finish
	wg.Wait()
	close(extErrors)
	var errs []error
	for err := range extErrors {
		errs = append(errs, err)
	}
	return errors.Combine(errs...)
}

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (manager *GOCFLExtensionManager[T]) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

// check interface satisfaction
var (
	_ extension.ManagerCore[object.ExtensionManager]      = (*GOCFLExtensionManager[object.ExtensionManager])(nil)
	_ extension.ManagerCore[storageroot.ExtensionManager] = (*GOCFLExtensionManager[storageroot.ExtensionManager])(nil)
	_ extension.DefaultConfigProvider                     = (*GOCFLExtensionManager[object.ExtensionManager])(nil)
)
