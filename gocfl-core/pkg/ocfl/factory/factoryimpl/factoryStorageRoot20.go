package factoryimpl

import (
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfllogger"
)

func NewFactoryStorageRoot20(extensionFactory extension.Factory[storageroot.ExtensionManager], logger ocfllogger.OCFLLogger) factory.StorageRoot {
	return &factoryStorageRoot20{
		StorageRoot: NewFactoryBaseStorageRoot(version.V20, extensionFactory, logger),
	}
}

type factoryStorageRoot20 struct {
	factory.StorageRoot
}

var _ factory.StorageRoot = (*factoryStorageRoot20)(nil)
