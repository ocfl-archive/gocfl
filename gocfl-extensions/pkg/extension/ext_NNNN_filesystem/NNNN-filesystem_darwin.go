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

//go:build darwin

package ext_NNNN_filesystem

import (
	"io/fs"
	"os"
	"runtime"
	"syscall"
	"time"

	"emperror.dev/errors"
)

func (fsm *FilesystemMeta) init(fullpath string, fileInfo fs.FileInfo) error {
	fsm.OS = runtime.GOOS
	sys := fileInfo.Sys()
	if sys == nil {
		return errors.New("fileInfo.Sys() is nil")
	}
	stat_t, ok := sys.(*syscall.Stat_t)
	if !ok {
		return errors.New("fileInfo.Sys() is not *syscall.Stat_t")
	}
	fsm.ATime = time.Unix(stat_t.Atimespec.Sec, stat_t.Atimespec.Nsec)
	fsm.CTime = time.Unix(stat_t.Ctimespec.Sec, stat_t.Ctimespec.Nsec)
	fsm.MTime = time.Unix(stat_t.Mtimespec.Sec, stat_t.Mtimespec.Nsec)
	fsm.Size = uint64(stat_t.Size)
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
	unixPerms := fi.Mode() & os.ModePerm
	fsm.Attr = unixPerms.String()
	fsm.SystemStat = stat_t

	return nil
}
