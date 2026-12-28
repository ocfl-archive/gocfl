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

package objectimpl

import (
	"io/fs"

	"emperror.dev/errors"
	"github.com/ocfl-archive/filesystem/pkg/zipfs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func NewVersionFSMap20(logger ocfllogger.OCFLLogger) object.VersionFSMap {
	vfsm := &versionFSMap20{
		versionFSMap: &versionFSMap{
			ma:     map[int]fs.FS{},
			logger: logger.With("task", "versionFSMap20"),
		},
		logger: logger,
	}
	vfsm.loadVersionFS = vfsm._loadVersionFS
	return vfsm
}

type versionFSMap20 struct {
	*versionFSMap
	logger ocfllogger.OCFLLogger
}

func (v *versionFSMap20) _loadVersionFS(version *inventory.VersionNumber) error {
	fi, err := fs.Stat(v.baseFS, version.String())
	if err == nil && fi.IsDir() {
		return v.versionFSMap._loadVersionFS(version)
	}
	fi, err = fs.Stat(v.baseFS, version.String()+".zip")
	if err == nil {
		if fi.IsDir() {
			subFS, err := fs.Sub(v.baseFS, version.String()+".zip")
			if err != nil {
				return errors.Wrapf(err, "cannot open zip folder %s.zip", version)
			}
			v.ma[version.Int()] = subFS
			return nil
		}
		subFS, err := zipfs.NewFSFile(v.baseFS, version.String()+".zip", v.logger.Logger())
		if err != nil {
			return errors.Wrapf(err, "cannot open zip file %s.zip", version)
		}
		v.ma[version.Int()] = subFS
		return nil
	}
	return errors.Errorf("folders %s and %s.zip not found", version, version)
}

var _ object.VersionFSMap = (*versionFSMap20)(nil)
