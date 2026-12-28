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

package display

import (
	"io/fs"
	"math"
	"path"
	"strings"
	"time"

	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"golang.org/x/exp/slices"
)

const (
	StateDir    = "state"
	ManifestDir = "manifest"
	DataDir     = "data"
)

func NewObjectFS(obj object.Object, objectFS fs.FS) (*ObjectFS, error) {
	/*
		metadata, err := obj.GetMetadata()
		if err != nil {
			return nil, errors.Wrap(err, "failed to get metadata")
		}
	*/
	return &ObjectFS{
		object:   obj,
		objectFS: objectFS,
		//		metadata:  metadata,
		inventory: obj.GetInventory(),
		manifest:  obj.GetInventory().GetManifest(),
	}, nil
}

type ObjectFS struct {
	object object.Object
	//	metadata  *ocfl.ObjectMetadata
	inventory inventory.Inventory
	manifest  inventory.Manifest
	objectFS  fs.FS
}

func (o *ObjectFS) readDir(name string, num int) (files []fs.DirEntry, err error) {
	name = strings.TrimSuffix(name, "/")
	if name == "." {
		if num == -1 {
			num = math.MaxInt
		}
		result := []fs.DirEntry{
			NewObjectFileInfoDir(StateDir, time.Time{}),
			NewObjectFileInfoDir(ManifestDir, time.Time{}),
			NewObjectFileInfoDir(DataDir, time.Time{}),
		}
		if num > len(result) {
			return result, nil
		}
		return result[:num], nil
	}
	name = path.Clean(name)
	parts := strings.SplitN(name, "/", 2)
	if len(parts) == 0 {
		return nil, errors.Wrapf(fs.ErrNotExist, "invalid path: %s", name)
	}
	part2 := ""
	if len(parts) == 2 {
		part2 = parts[1]
	}
	switch parts[0] {
	case DataDir:
		return o.readDirData(part2, num)
	case ManifestDir:
		return o.readDirManifest(part2, num)
	case StateDir:
		return o.readDirState(part2, num)
	}
	return nil, errors.Wrapf(fs.ErrNotExist, "invalid path: %s", name)
}
func (o *ObjectFS) openState(name string) (fs.File, error) {
	parts := strings.SplitN(name, "/", 2)
	if len(parts) != 2 {
		return nil, errors.Wrapf(fs.ErrNotExist, "invalid state path: %s", name)
	}
	var versionNumber = inventory.NewVersionNumber().WithString(parts[0])
	/*
		if parts[0] == "latest" {
			versionStr = o.inventory.GetHead()
		} else {
			versionStr = parts[0]
		}
	*/
	filePath := parts[1]
	versions := o.inventory.GetVersions()
	version := versions.GetVersion(versionNumber)
	if version == nil {
		return nil, errors.Wrapf(fs.ErrNotExist, "invalid version: %s", version)
	}
	for cs, paths := range version.GetState().Iterate() {
		if !slices.Contains(paths, filePath) {
			continue
		}
		realpaths, err := o.manifest.GetFiles(cs)
		if err != nil {
			return nil, errors.Wrapf(errors.Combine(fs.ErrNotExist, err), "unknown checksum %s for version %s and path %s", cs, versionNumber.String(), filePath)
		}
		if len(realpaths) == 0 {
			return nil, errors.Wrapf(fs.ErrNotExist, "no files found for checksum %s for version %s and path %s", cs, versionNumber.String(), filePath)
		}
		fsys := o.objectFS
		return fsys.Open(realpaths[0])
	}
	return nil, errors.Wrapf(fs.ErrNotExist, "invalid state path: %s", name)
}
func (o *ObjectFS) statState(name string) (fs.FileInfo, error) {
	parts := strings.SplitN(name, "/", 2)
	if len(parts) != 2 {
		return nil, errors.Wrapf(fs.ErrNotExist, "invalid state path: %s", name)
	}
	var versionNumber = inventory.NewVersionNumber().WithString(parts[0])
	/*
		if parts[0] == "latest" {
			versionStr = o.inventory.GetHead()
		} else {
			versionStr = parts[0]
		}
	*/
	filePath := parts[1]
	versions := o.inventory.GetVersions()
	version := versions.GetVersion(versionNumber)
	if version == nil {
		return nil, errors.Wrapf(fs.ErrNotExist, "invalid version: %s", version)
	}
	for cs, paths := range version.GetState().Iterate() {
		if !slices.Contains(paths, filePath) {
			continue
		}
		realpaths, err := o.manifest.GetFiles(cs)
		if err != nil {
			return nil, errors.Wrapf(errors.Combine(fs.ErrNotExist, err), "unknown checksum %s for version %s and path %s", cs, versionNumber, filePath)
		}
		if len(realpaths) == 0 {
			return nil, errors.Wrapf(fs.ErrNotExist, "no files found for checksum %s for version %s and path %s", cs, versionNumber, filePath)
		}
		fsys := o.objectFS
		return fs.Stat(fsys, realpaths[0])
	}
	return nil, errors.Wrapf(fs.ErrNotExist, "invalid state path: %s", name)
}
func (o *ObjectFS) readDirState(name string, num int) (files []fs.DirEntry, err error) {
	if num == -1 {
		num = math.MaxInt
	}
	files = []fs.DirEntry{}
	name = strings.TrimSuffix(name, "/")
	if name == "" {
		versions := o.inventory.GetVersions()
		for versionNumber, version := range versions.Iterate() {
			files = append(files, NewObjectFileInfoDir(versionNumber.String(), version.GetCreated()))
		}
		return files, nil
	}
	parts := strings.SplitN(name, "/", 2)
	if len(parts) == 0 {
		return nil, errors.Wrapf(fs.ErrNotExist, "invalid state path: %s", name)
	}
	var versionNumber = inventory.NewVersionNumber().WithString(parts[0])
	/*
		if parts[0] == "latest" {
			versionNumber = o.inventory.GetHead()
		} else {
			versionNumber = parts[0]
		}
	*/
	filePath := ""
	if len(parts) > 1 {
		filePath = parts[1]
	}
	versions := o.inventory.GetVersions()
	version := versions.GetVersion(versionNumber)
	if version == nil {
		return nil, errors.Wrapf(fs.ErrNotExist, "invalid version: %s", version)
	}
	var entries []fs.DirEntry
	var found bool
	for _, paths := range version.GetState().Iterate() {
		for _, p := range paths {
			if sub, ok := strings.CutPrefix(p, filePath); ok {
				if sub != "" && sub[0] != '/' && filePath != "" {
					continue
				}
				if sub == "" {
					return []fs.DirEntry{}, errors.Wrapf(fs.ErrInvalid, "invalid state path: %s - not a directory", name)
				}
				sub = strings.TrimPrefix(sub, "/")
				parts = strings.SplitN(sub, "/", 2)
				switch len(parts) {
				case 0:
					return nil, errors.Wrapf(fs.ErrInvalid, "invalid state path: %s - not a directory", name)
				case 1:
					found = true
					// todo: add file fileinfo and metadata from filesystem extension
					e := NewObjectFileInfoFile(parts[0], time.Time{}, 0)
					de, ok := any(e).(fs.DirEntry)
					if !ok {
						return nil, errors.Wrapf(fs.ErrInvalid, "invalid state path: %T - not a fs.DirEntry", e)
					}
					entries = InsertSortedUniqueFunc(entries, de, func(i, j fs.DirEntry) int {
						return strings.Compare(i.Name(), j.Name())
					})
				case 2:
					found = true
					e := NewObjectFileInfoDir(parts[0], time.Time{})
					de, ok := any(e).(fs.DirEntry)
					if !ok {
						return nil, errors.Wrapf(fs.ErrInvalid, "invalid state path: %T - not a fs.DirEntry", e)
					}
					entries = InsertSortedUniqueFunc(entries, de, func(i, j fs.DirEntry) int {
						return strings.Compare(i.Name(), j.Name())
					})
				}
				if len(entries) >= num && found {
					break
				}
			}
		}
		if len(entries) >= num && found {
			break
		}
	}
	if !found {
		// empty folders don't exist
		return nil, errors.Wrapf(fs.ErrNotExist, "invalid state path: %s", name)
	}
	if num > len(entries) {
		return entries, nil
	}
	return entries[:num], nil
}

func (o *ObjectFS) openManifest(cs string) (fs.File, error) {
	realpaths, err := o.manifest.GetFiles(cs)
	if err != nil {
		return nil, errors.Wrapf(fs.ErrNotExist, "unknown checksum %s", cs)
	}
	if len(realpaths) == 0 {
		return nil, errors.Wrapf(fs.ErrNotExist, "no files found for checksum %s", cs)
	}
	fsys := o.objectFS
	return fsys.Open(realpaths[0])
}
func (o *ObjectFS) statManifest(cs string) (fs.FileInfo, error) {
	realpaths, err := o.manifest.GetFiles(cs)
	if err != nil {
		return nil, errors.Wrapf(errors.Combine(fs.ErrNotExist, err), "unknown checksum %s", cs)
	}
	if len(realpaths) == 0 {
		return nil, errors.Wrapf(fs.ErrNotExist, "no files found for checksum %s", cs)
	}
	fsys := o.objectFS
	return fs.Stat(fsys, realpaths[0])
}
func (o *ObjectFS) readDirManifest(cs string, num int) (files []fs.DirEntry, err error) {
	if cs != "" {
		if _, err := o.manifest.GetFiles(cs); err != nil {
			return nil, errors.Wrapf(errors.Combine(fs.ErrNotExist, err), "unknown checksum %s", cs)
		}
		return nil, errors.Wrapf(fs.ErrInvalid, "%s is a file", cs)
	}
	if num == -1 {
		num = math.MaxInt
	}
	files = []fs.DirEntry{}
	var count int
	for checksum := range o.manifest.Iterate() {
		if count >= num {
			break
		}
		// todo: add size and time from filesystem extension
		files = append(files, NewObjectFileInfoFile(checksum, time.Time{}, 0))
		count++
	}
	return files, nil
}

func (o *ObjectFS) openData(name string) (fs.File, error) {
	for _, realpaths := range o.manifest.Iterate() {
		if !slices.Contains(realpaths, name) {
			continue
		}
		fsys := o.objectFS
		return fsys.Open(realpaths[0])
	}
	return nil, errors.Wrapf(fs.ErrNotExist, "unknown file %s", name)
}
func (o *ObjectFS) statData(name string) (fs.FileInfo, error) {
	for _, realpaths := range o.manifest.Iterate() {
		if !slices.Contains(realpaths, name) {
			continue
		}
		fsys := o.objectFS
		return fs.Stat(fsys, realpaths[0])
	}
	return nil, errors.Wrapf(fs.ErrNotExist, "unknown file %s", name)
}
func (o *ObjectFS) readDirData(name string, num int) (files []fs.DirEntry, err error) {
	if num == -1 {
		num = math.MaxInt
	}
	files = []fs.DirEntry{}
	name = strings.TrimSuffix(name, "/")
	var entries []fs.DirEntry
	var found bool
	for _, paths := range o.manifest.Iterate() {
		for _, p := range paths {
			if sub, ok := strings.CutPrefix(p, name); ok {
				if sub != "" && sub[0] != '/' && name != "" {
					continue
				}
				if sub == "" {
					return []fs.DirEntry{}, errors.Wrapf(fs.ErrInvalid, "invalid state path: %s - not a directory", name)
				}
				sub = strings.TrimPrefix(sub, "/")
				parts := strings.SplitN(sub, "/", 2)
				switch len(parts) {
				case 0:
					return nil, errors.Wrapf(fs.ErrInvalid, "invalid state path: %s - not a directory", name)
				case 1:
					found = true
					// todo: add file fileinfo and metadata from filesystem extension
					e := NewObjectFileInfoFile(parts[0], time.Time{}, 0)
					de, ok := any(e).(fs.DirEntry)
					if !ok {
						return nil, errors.Wrapf(fs.ErrInvalid, "invalid state path: %T - not a fs.DirEntry", e)
					}
					entries = InsertSortedUniqueFunc(entries, de, func(i, j fs.DirEntry) int {
						return strings.Compare(i.Name(), j.Name())
					})
				case 2:
					found = true
					e := NewObjectFileInfoDir(parts[0], time.Time{})
					de, ok := any(e).(fs.DirEntry)
					if !ok {
						return nil, errors.Wrapf(fs.ErrInvalid, "invalid state path: %T - not a fs.DirEntry", e)
					}
					entries = InsertSortedUniqueFunc(entries, de, func(i, j fs.DirEntry) int {
						return strings.Compare(i.Name(), j.Name())
					})
				}
				if len(entries) >= num && found {
					break
				}
			}
		}
		if len(entries) >= num && found {
			break
		}
	}
	if !found {
		// empty folders don't exist
		return nil, errors.Wrapf(fs.ErrNotExist, "invalid state path: %s", name)
	}
	if num > len(entries) {
		return entries, nil
	}
	return entries[:num], nil
}
func (o *ObjectFS) Open(name string) (fs.File, error) {
	name = strings.TrimSuffix(name, "/")
	_, err := o.readDir(name, 0)
	if errors.Is(err, fs.ErrNotExist) {
		if path.Base(name) == "index.html" {
			dir := path.Dir(name)
			files, err := o.readDir(dir, -1)
			if err != nil {
				return nil, errors.Wrapf(err, "failed to read directory %s", dir)
			}
			var html strings.Builder
			html.WriteString(`
<!DOCTYPE html>
<html>
<head>
	<title>Index of ` + dir + `</title>
</head>
<body>
	<h1>Index of ` + dir + `</h1>
	<ul>
`)
			if dir != "." {
				html.WriteString(`<li><a href="../">[up]</a></li>`)
			}
			for _, file := range files {
				html.WriteString(`<li><a href="` + file.Name() + `">` + file.Name() + `</a></li>`)
			}
			html.WriteString(`
	</ul>
</body>
</html>
`)
			return NewFileBuffer("index.html", []byte(html.String())), nil
		}
		// if not exists, file does not exist too
		return nil, errors.Wrapf(err, "failed to read directory %s", name)
	}
	if !errors.Is(err, fs.ErrInvalid) {
		// if not invalid, it's a directory
		return NewObjectFileDir(name, time.Time{}, o), nil
	}

	parts := strings.SplitN(name, "/", 2)
	if len(parts) != 2 {
		return nil, errors.Wrapf(fs.ErrNotExist, "invalid path: %s", name)
	}
	pathStr := parts[1]
	switch parts[0] {
	case DataDir:
		return o.openData(pathStr)
	case ManifestDir:
		return o.openManifest(pathStr)
	case StateDir:
		return o.openState(pathStr)
	}
	return nil, errors.Wrapf(fs.ErrNotExist, "invalid path: %s", name)
}

func (o *ObjectFS) Stat(name string) (fs.FileInfo, error) {
	name = strings.TrimSuffix(name, "/")
	_, err := o.readDir(name, 0)
	if errors.Is(err, fs.ErrNotExist) {
		// if not exists, file does not exist too
		return nil, errors.Wrapf(err, "failed to read directory %s", name)
	}
	if !errors.Is(err, fs.ErrInvalid) {
		// if not invalid, it's a directory
		return NewObjectFileInfoDir(name, time.Time{}), nil
	}
	parts := strings.SplitN(name, "/", 2)
	if len(parts) != 2 {
		return nil, errors.Wrapf(fs.ErrNotExist, "invalid path: %s", name)
	}
	switch parts[0] {
	case DataDir:
		return o.statData(parts[1])
	case ManifestDir:
		return o.statManifest(parts[1])
	case StateDir:
		return o.statState(parts[1])
	}
	return nil, errors.Wrapf(fs.ErrNotExist, "invalid path: %s", name)
}

/*
func (o *ObjectFS) folderState(name string) (folders []string, err error) {
	parts := strings.SplitN(name, "/", 2)
	if len(parts) != 2 {
		return nil, errors.Wrapf(fs.ErrNotExist, "invalid state path: %s", name)
	}
	var versionStr string
	if parts[0] == "latest" {
		versionStr = o.inventory.GetHead()
	} else {
		versionStr = parts[0]
	}
	path := parts[1]
	versions := o.inventory.GetVersions()
	version, ok := versions[versionStr]
	if !ok {
		return nil, errors.Wrapf(fs.ErrNotExist, "invalid version: %s", version)
	}
	for _, paths := range version.State.State {
		if slices.Contains(paths, path) {
			return paths, nil
		}
	}
	return []string{}, nil
}

func (o *ObjectFS) checksumState(name string) (cs string, realpaths []string, err error) {
	parts := strings.SplitN(name, "/", 2)
	if len(parts) != 2 {
		return "", nil, errors.Wrapf(fs.ErrNotExist, "invalid state path: %s", name)
	}
	var versionStr string
	if parts[0] == "latest" {
		versionStr = o.inventory.GetHead()
	} else {
		versionStr = parts[0]
	}
	path := parts[1]
	versions := o.inventory.GetVersions()
	version, ok := versions[versionStr]
	if !ok {
		return "", nil, errors.Wrapf(fs.ErrNotExist, "invalid version: %s", version)
	}
	for checksum, paths := range version.State.State {
		if slices.Contains(paths, path) {
			realpaths, ok = o.manifest[checksum]
			if !ok {
				return "", nil, errors.Wrapf(fs.ErrNotExist, "unknown checksum %s for version %s and path %s", checksum, versionStr, path)
			}
			if len(realpaths) == 0 {
				return "", nil, errors.Wrapf(fs.ErrNotExist, "no files found for checksum %s for version %s and path %s", checksum, versionStr, path)
			}
			return checksum, realpaths, nil
		}
	}
	return "", []string{}, nil
}
*/

var _ fs.FS = &ObjectFS{}
