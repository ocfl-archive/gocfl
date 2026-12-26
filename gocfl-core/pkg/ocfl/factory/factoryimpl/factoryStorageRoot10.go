package factoryimpl

import (
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfllogger"
)

func NewFactoryStorageRoot10(extensionFactory extension.Factory[storageroot.ExtensionManager], logger ocfllogger.OCFLLogger) factory.StorageRoot {
	return &factoryStorageRoot10{
		StorageRoot: NewFactoryBaseStorageRoot(version.V10, extensionFactory, logger),
	}
}

type factoryStorageRoot10 struct {
	factory.StorageRoot
}

var _ factory.StorageRoot = (*factoryStorageRoot10)(nil)
