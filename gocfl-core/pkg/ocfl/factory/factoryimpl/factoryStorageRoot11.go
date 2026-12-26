package factoryimpl

import (
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfllogger"
)

func NewFactoryStorageRoot11(extensionFactory extension.Factory[storageroot.ExtensionManager], logger ocfllogger.OCFLLogger) factory.StorageRoot {
	return &factoryStorageRoot11{
		StorageRoot: NewFactoryBaseStorageRoot(version.V11, extensionFactory, logger),
	}
}

type factoryStorageRoot11 struct {
	factory.StorageRoot
}

var _ factory.StorageRoot = (*factoryStorageRoot11)(nil)
