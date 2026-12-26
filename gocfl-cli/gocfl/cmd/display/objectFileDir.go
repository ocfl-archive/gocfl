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
