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

//go:build windows

package ext_NNNN_filesystem

import (
	"io/fs"
	"os"
	"runtime"
	"syscall"
	"time"

	"emperror.dev/errors"
	"github.com/gomiran/volmgmt/fileattr"
)

func (fsm *FilesystemMeta) init(fullpath string, fileInfo fs.FileInfo) error {
	fsm.OS = runtime.GOOS
	sys := fileInfo.Sys()
	if sys == nil {
		return errors.New("fileInfo.Sys() is nil")
	}
	win32FileAttributeData, ok := sys.(*syscall.Win32FileAttributeData)
	if !ok {
		return errors.New("fileInfo.Sys() is not *syscall.Win32FileAttributeData")
	}
	fsm.CTime = time.Unix(0, win32FileAttributeData.CreationTime.Nanoseconds())
	fsm.MTime = time.Unix(0, win32FileAttributeData.LastWriteTime.Nanoseconds())
	fsm.ATime = time.Unix(0, win32FileAttributeData.LastAccessTime.Nanoseconds())
	fsm.Size = uint64(win32FileAttributeData.FileSizeLow)

	attr := fileattr.Value(win32FileAttributeData.FileAttributes)
	fsm.Attr = attr.String()

	fi, err := os.Lstat(fullpath)
	if err != nil {
		return errors.WithStack(err)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		fsm.Symlink, err = os.Readlink(fullpath)
		if err != nil {
			return errors.Wrapf(err, "cannot read Symlink %s", fullpath)
		}
	}

	fsm.SystemStat = win32FileAttributeData

	return nil
}
