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

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/util"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func NewInitializer(ctx context.Context, factory factory.Object, _ any, logger ocfllogger.OCFLLogger) object.Initializer {
	return &initializer{
		ctx:     ctx,
		factory: factory,
		logger:  logger.With("task", "initializer"),
	}
}

type initializer struct {
	object.Object
	logger  ocfllogger.OCFLLogger
	ctx     context.Context
	factory factory.Object
}

func (initializer *initializer) WithObject(o object.Object) object.Initializer {
	initializer.Object = o
	return initializer
}

func (initializer *initializer) Close() error {
	return nil
}

func (initializer *initializer) Init(id string, digest checksum.DigestAlgorithm, fixity []checksum.DigestAlgorithm) error {
	initializer.logger.Debug().Msgf("%s", id)
	if empty, err := writefs.IsEmpty(initializer.GetWriteFS(), ""); err != nil {
		if errors.Is(err, writefs.ErrNotImplemented) {
			initializer.logger.Warn().Msgf("cannot check whether %v is empty", initializer.GetWriteFS())
		} else {
			return errors.Wrapf(err, "cannot check whether %v is empty", initializer.GetWriteFS())
		}
	} else if !empty {
		return errors.Errorf("cannot create object '%s'. '%v' is not empty", id, initializer.GetWriteFS())
	}
	objectConformanceDeclaration := "ocfl_object_" + string(initializer.factory.GetVersion())
	objectConformanceDeclarationFile := "0=" + objectConformanceDeclaration
	/*


		// first check whether object is not empty
		fp, err := initializer.initializer.destFS.Open(objectConformanceDeclarationFile)
		if err == nil {
			// not empty, close it and return error
			if err := fp.Close(); err != nil {
				return errors.Wrapf(err, "cannot close '%s'", objectConformanceDeclarationFile)
			}
			return fmt.Errorf("cannot create object '%s'. '%v/%s' already exists", id, initializer.initializer.destFS, objectConformanceDeclarationFile)
		}
		cnt, err := fs.ReadDir(initializer.initializer.destFS, ".")
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return errors.Wrapf(err, "cannot read '%v/%s'", initializer.initializer.destFS, ".")
		}
		if len(cnt) > 0 {
			return fmt.Errorf("'%v/%s' is not empty", ".", initializer.initializer.destFS)
		}
	*/
	if _, err := writefs.WriteFile(initializer.GetWriteFS(), objectConformanceDeclarationFile, []byte(objectConformanceDeclaration+"\n")); err != nil {
		return errors.Wrapf(err, "cannot create '%v/%s'", initializer.GetWriteFS(), objectConformanceDeclarationFile)
	}

	if err := writefs.MkDir(initializer.GetWriteFS(), "extensions"); err != nil {
		return errors.Wrapf(err, "cannot create '%v/%s'", initializer.GetWriteFS(), "extensions")
	}
	subFS, closer, err := appendfs.Sub(initializer.GetWriteFS(), "extensions")
	if err != nil {
		return errors.Wrapf(err, "cannot create subfs of %v for folder '%s'", initializer.GetWriteFS(), "extensions")
	}
	defer func() { _ = closer.Close() }()
	if err := initializer.GetExtensionManager().WriteConfig(subFS); err != nil {
		return errors.Wrapf(err, "cannot write extension config to %v", subFS)
	}

	// enforce sha512/sha256
	allowedAlgorithms := []checksum.DigestAlgorithm{
		checksum.DigestSHA512,
		checksum.DigestSHA256,
	}
	allowedAlgorithms = append(allowedAlgorithms, initializer.GetExtensionManager().GetFixityDigests()...)
	//slices.Sort(allowedAlgorithms)
	//allowedAlgorithms = slices.Compact(allowedAlgorithms)
	if !util.SliceContains(allowedAlgorithms, fixity) {
		return errors.Errorf("forbidden digest algorithm for fixity %v. Supported algorithms are %v. (to fix try to use extension 0001-digest-algorithms)", fixity, allowedAlgorithms)
	}

	newInventory := initializer.factory.NewInventory(initializer.ctx).
		WithWriteable().
		WithID(id).
		WithDigestAlgorithm(digest).
		WithFixity(initializer.factory.NewFixity(initializer.ctx).WithAllowedAlgorithms(allowedAlgorithms...).WithAlgorithms(fixity...))
	initializer.WithInventory(newInventory)
	return nil

}

var _ object.Initializer = (*initializer)(nil)
