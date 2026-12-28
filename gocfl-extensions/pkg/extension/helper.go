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

package extension

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"

	"emperror.dev/errors"
	"github.com/andybalholm/brotli"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
)

func ReadFile(extensionName string, fsys fs.FS, obj object.Object, name string, version *inventory.VersionNumber, storageType, storageName string) ([]byte, error) {
	var targetname string
	switch storageType {
	case "area":
		pathName, err := obj.GetExtensionManager().GetAreaPath(storageName)
		if err != nil {
			return nil, errors.Wrapf(err, "cannot get area path for '%s'", storageName)
		}
		targetname = obj.GetInventory().BuildManifestNameVersion(fmt.Sprintf("%s/%s", pathName, name), version)
		//targetname = fmt.Sprintf("%s/content/%s/indexer_%s.jsonl%s", version, path, version, ext)
	case "path":
		pathName, err := obj.GetExtensionManager().GetAreaPath("content")
		if err != nil {
			return nil, errors.Wrapf(err, "cannot get area path for '%s'", "content")
		}
		targetname = obj.GetInventory().BuildManifestNameVersion(fmt.Sprintf("%s/%s/%s", pathName, storageName, name), version)
		//targetname = fmt.Sprintf("%s/content/%s/indexer_%s.jsonl%s", v, sl.IndexerConfig.StorageName, v, ext)
	case "extension":
		targetname = strings.TrimLeft(fmt.Sprintf("%s/%s", path.Join("extensions", extensionName, storageName), name), "/")
	default:
		return nil, errors.Errorf("unsupported storage type '%s'", storageType)
	}

	return fs.ReadFile(fsys, targetname)
}

func ReadJsonL(extensionName string, fsys fs.FS, obj object.Object, version *inventory.VersionNumber, name, compress, storageType, storageName string) ([]byte, error) {
	if fsys == nil {
		return nil, errors.Errorf("[%s/%s] %s: fsys is nil", obj.GetID(), version, name)
	}
	var ext string
	switch compress {
	case "brotli":
		ext = ".br"
	case "gzip":
		ext = ".gz"
	case "none":
	default:
		return nil, errors.Errorf("invalid compression '%s'", compress)
	}
	var targetname string
	switch storageType {
	case "area":
		pathName, err := obj.GetExtensionManager().GetAreaPath(storageName)
		if err != nil {
			return nil, errors.Wrapf(err, "cannot get area path for '%s'", storageName)
		}
		targetname = obj.GetInventory().BuildManifestNameVersion(fmt.Sprintf("%s/%s_%s.jsonl%s", pathName, name, version, ext), version)
		//targetname = fmt.Sprintf("%s/content/%s/indexer_%s.jsonl%s", version, path, version, ext)
	case "path":
		pathName, err := obj.GetExtensionManager().GetAreaPath("content")
		if err != nil {
			return nil, errors.Wrapf(err, "cannot get area path for '%s'", "content")
		}
		targetname = obj.GetInventory().BuildManifestNameVersion(fmt.Sprintf("%s/%s/%s_%s.jsonl%s", pathName, storageName, name, version, ext), version)
		//targetname = fmt.Sprintf("%s/content/%s/indexer_%s.jsonl%s", v, sl.IndexerConfig.StorageName, v, ext)
	case "extension":
		targetname = strings.TrimLeft(fmt.Sprintf("%s/%s_%s.jsonl%s", path.Join("extensions", extensionName, storageName), name, version, ext), "/")
	default:
		return nil, errors.Errorf("unsupported storage type '%s'", storageType)
	}

	var reader io.Reader
	f, err := fsys.Open(targetname)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot open '%v/%s'", fsys, targetname)
	}
	defer func() { _ = f.Close() }()
	switch compress {
	case "brotli":
		reader = brotli.NewReader(f)
	case "gzip":
		r, err := gzip.NewReader(f)
		if err != nil {
			return nil, errors.Wrapf(err, "cannot open gzip reader on '%s'", targetname)
		}
		reader = r
		defer func() { _ = r.Close() }()
	default: //case "none":
		reader = f
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot read '%s'", targetname)
	}
	return data, nil
}

func WriteJsonL(extensionName string, versionWriter object.VersionWriter, name string, brotliData []byte, compress, storageType, storageName string) error {
	var bufReader = bytes.NewBuffer(brotliData)
	var ext string
	var reader io.Reader
	switch compress {
	case "brotli":
		ext = ".br"
		reader = bufReader
	case "gzip":
		ext = ".gz"
		brotliReader := brotli.NewReader(bufReader)
		pr, pw := io.Pipe()
		go func() {
			defer func() { _ = pw.Close() }()
			gzipWriter := gzip.NewWriter(pw)
			defer func() { _ = gzipWriter.Close() }()
			if _, err := io.Copy(gzipWriter, brotliReader); err != nil {
				_ = pw.CloseWithError(errors.Wrapf(err, "error on gzip compressor"))
			}
		}()
		reader = pr
	case "none":
		reader = brotli.NewReader(bufReader)
	default:
		return errors.Errorf("invalid compression '%s'", compress)
	}

	head := versionWriter.GetObject().GetInventory().GetHead()
	switch strings.ToLower(storageType) {
	case "area":
		targetname := fmt.Sprintf("%s_%s.jsonl%s", name, head, ext)
		if _, err := versionWriter.AddReader(io.NopCloser(reader), []string{targetname}, storageName, true, false); err != nil {
			return errors.Wrapf(err, "cannot write '%s'", targetname)
		}
	case "path":
		pathName, err := versionWriter.GetObject().GetExtensionManager().GetAreaPath("content")
		if err != nil {
			return errors.Wrapf(err, "cannot get area path for '%s'", "content")
		}
		targetname := fmt.Sprintf("%s/%s/%s_%s.jsonl%s", pathName, storageName, name, head, ext)

		//targetname := fmt.Sprintf("%s/%s_%s.jsonl%s", name, storageName, head, ext)
		if _, err := versionWriter.AddReader(io.NopCloser(reader), []string{targetname}, "", true, false); err != nil {
			return errors.Wrapf(err, "cannot write '%s'", targetname)
		}
	case "extension":
		targetname := strings.TrimLeft(fmt.Sprintf("extensions/%s/%s/%s_%s.jsonl%s", extensionName, storageName, name, head, ext), "/")
		fsys := versionWriter.GetObject().GetWriteFS()
		fp, err := writefs.Create(fsys, targetname)
		if err != nil {
			return errors.Wrapf(err, "cannot create '%v/%s'", fsys, targetname)
		}
		defer func() { _ = fp.Close() }()
		if _, err := io.Copy(fp, reader); err != nil {
			return errors.Wrapf(err, "cannot write '%v/%s'", fsys, targetname)
		}
	default:
		return errors.Errorf("unsupported storage type '%s'", storageType)
	}

	return nil
}
