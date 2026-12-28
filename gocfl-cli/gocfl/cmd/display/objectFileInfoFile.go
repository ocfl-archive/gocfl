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

func NewObjectFileInfoFile(name string, modTime time.Time, size int64) *ObjectFileInfoFile {
	return &ObjectFileInfoFile{
		name:    name,
		modTime: modTime,
		size:    size,
	}
}

type ObjectFileInfoFile struct {
	name    string
	modTime time.Time
	size    int64
}

func (o *ObjectFileInfoFile) Type() fs.FileMode {
	return 0644
}

func (o *ObjectFileInfoFile) Info() (fs.FileInfo, error) {
	return o, nil
}

func (o *ObjectFileInfoFile) Size() int64 {
	return o.size
}

func (o *ObjectFileInfoFile) Mode() fs.FileMode {
	return 0644
}

func (o *ObjectFileInfoFile) ModTime() time.Time {
	return o.modTime
}

func (o *ObjectFileInfoFile) IsDir() bool {
	return false
}

func (o *ObjectFileInfoFile) Sys() any {
	return nil
}

func (o *ObjectFileInfoFile) Name() string {
	return o.name
}

var _ fs.FileInfo = (*ObjectFileInfoFile)(nil)
var _ fs.DirEntry = (*ObjectFileInfoFile)(nil)
