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
	"context"
	"io"
	"strings"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/filesystem/pkg/zipfsw"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

type VersionWriter20Config struct{}

func NewVersionWriter20(_ context.Context, _ factory.Object, conf any, logger ocfllogger.OCFLLogger) object.VersionWriter {
	versionWriterConfig, ok := conf.(*VersionWriter20Config)
	if conf != nil && !ok {
		logger.Error().Msg("invalid config type for versionWriter")
	}
	vw := &versionWriter20{
		versionWriter: &versionWriter{
			logger:      logger,
			updateFiles: []string{},
		},
		config: versionWriterConfig,
	}
	vw.versionWriter.addReader = vw._addReader
	vw.versionWriter.setupVersionFS = vw.setupVersionFS
	return vw
}

type versionWriter20 struct {
	*versionWriter
	config *VersionWriter20Config
	digest string
}

func (versionWriter *versionWriter20) setupVersionFS(ver string) (appendfs.FS, io.Closer, error) {
	inv := versionWriter.obj.GetInventory()

	fp, err := writefs.Create(versionWriter.obj.GetWriteFS(), ver+".zip")
	if err != nil {
		return nil, nil, errors.Wrapf(err, "cannot create version zip file '%s'", ver+".zip")
	}
	writeFS, err := zipfsw.NewFS(
		fp,
		true,
		true,
		ver,
		[]checksum.DigestAlgorithm{inv.GetDigestAlgorithm()},
		func(css map[checksum.DigestAlgorithm]string) error {
			versionWriter.digest = css[inv.GetDigestAlgorithm()]
			return nil
		},
		versionWriter.logger.Logger(),
	)
	if err != nil {
		return nil, nil, errors.Wrapf(err, "cannot create version zip file '%s'", ver+".zip")
	}

	return writeFS.(appendfs.FS), writeFS.(io.Closer), nil
}

func (versionWriter *versionWriter20) WithObject(obj object.Object) object.VersionWriter {
	versionWriter.obj = obj
	versionWriter.versionWriter.objectWriteFS = obj.GetWriteFS()
	return versionWriter
}

func (versionWriter *versionWriter20) WithEcho(echo bool) object.VersionWriter {
	versionWriter.echo = echo
	return versionWriter
}

func (versionWriter *versionWriter20) Init(msg string, name string, address string) error {
	//todo: the init function calls UpdateObjectBefore make sure, that the correct versionWriter is the parameter...
	if err := versionWriter.versionWriter.Init(msg, name, address); err != nil {
		return errors.Wrap(err, "cannot initialize version writer")
	}
	return nil
}

func (versionWriter *versionWriter20) Close() error {
	if err := versionWriter.versionWriter.Close(); err != nil {
		return errors.Wrap(err, "cannot close version writer")
	}
	if versionWriter.digest != "" {
		inv := versionWriter.obj.GetInventory()
		if _, err := writefs.WriteFile(
			versionWriter.obj.GetWriteFS(),
			versionWriter.ver.String()+".zip."+strings.ToLower(inv.GetDigestAlgorithm().String()),
			[]byte(versionWriter.digest+" *"+versionWriter.ver.String()+".zip"),
		); err != nil {
			return errors.Wrap(err, "cannot write version zip file checksum")
		}
	} else {
		return errors.New("versionWriter digest is empty")
	}
	return nil
}

func (versionWriter *versionWriter20) _addReader(r io.ReadCloser, names *object.NamesStruct, filename string, noExtensionHook bool) (string, error) {
	return versionWriter.versionWriter._addReader(r, names, filename, noExtensionHook)
}
