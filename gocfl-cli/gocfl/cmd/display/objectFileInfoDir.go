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

func NewObjectFileInfoDir(name string, modTime time.Time) *ObjectFileInfoDir {
	return &ObjectFileInfoDir{
		name:    name,
		modTime: modTime,
	}
}

type ObjectFileInfoDir struct {
	name    string
	modTime time.Time
}

func (o *ObjectFileInfoDir) Type() fs.FileMode {
	return fs.ModeDir
}

func (o *ObjectFileInfoDir) Info() (fs.FileInfo, error) {
	return o, nil
}

func (o *ObjectFileInfoDir) Size() int64 {
	return 0
}

func (o *ObjectFileInfoDir) Mode() fs.FileMode {
	return fs.ModeDir
}

func (o *ObjectFileInfoDir) ModTime() time.Time {
	return o.modTime
}

func (o *ObjectFileInfoDir) IsDir() bool {
	return true
}

func (o *ObjectFileInfoDir) Sys() any {
	return nil
}

func (o *ObjectFileInfoDir) Name() string {
	return o.name
}

var _ fs.FileInfo = (*ObjectFileInfoDir)(nil)
