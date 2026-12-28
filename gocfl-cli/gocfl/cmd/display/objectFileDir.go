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
	"time"
)

func NewObjectFileDir(name string, modTime time.Time, fsys *ObjectFS) *ObjectFileDir {
	return &ObjectFileDir{
		name:    name,
		modTime: modTime,
		fsys:    fsys,
	}
}

type ObjectFileDir struct {
	name    string
	modTime time.Time
	fsys    *ObjectFS
}

func (o *ObjectFileDir) ReadDir(n int) ([]fs.DirEntry, error) {
	return o.fsys.readDir(o.name, n)
}

func (o *ObjectFileDir) Seek(_ int64, _ int) (int64, error) {
	return 0, nil
}

func (o *ObjectFileDir) Read(_ []byte) (int, error) {
	return 0, fs.ErrInvalid
}

func (o *ObjectFileDir) Close() error {
	return nil
}

func (o *ObjectFileDir) Stat() (fs.FileInfo, error) {
	return NewObjectFileInfoDir(o.name, o.modTime), nil
}

var _ fs.File = (*ObjectFileDir)(nil)
var _ fs.ReadDirFile = (*ObjectFileDir)(nil)
