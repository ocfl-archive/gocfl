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

package ocfl

import (
	"io/fs"

	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension/extensionimpl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func NewExtensionFactory[T extension.ManagerCore[T]](
	params map[string]string,
	logger ocfllogger.OCFLLogger,
) (extension.Factory[T], error) {
	factory, err := extensionimpl.NewFactory[T](params, logger)
	if err != nil {
		return nil, errors.Wrap(err, "cannot create extension factory")
	}
	return factory, nil
}

// SetupExtensionManager initializes an extension factory and loads the extension manager from the provided filesystem.
// The function uses the type parameter T (usually storageroot.ExtensionManager or object.ExtensionManager)
// to instantiate the appropriate manager type.
// It takes configuration parameters, a filesystem containing extension configuration files, and a logger.
// It is intended to be called once for the storage root and once for objects to manage their respective extensions.
// Returns the loaded manager, the used factory, and any error encountered.
func SetupExtensionManager[T extension.ManagerCore[T]](
	params map[string]string,
	fsys fs.FS,
	logger ocfllogger.OCFLLogger,
) (T, extension.Factory[T], error) {
	factory, err := NewExtensionFactory[T](params, logger)
	if err != nil {
		var result T
		return result, nil, errors.Wrap(err, "cannot create extension factory")
	}
	m, err := factory.LoadExtensionManager(fsys)
	if err != nil {
		var result T
		return result, nil, errors.Wrapf(err, "loading extension manager [%T]", result)
	}
	return m, factory, nil
}
