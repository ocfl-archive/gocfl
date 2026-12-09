package factoryimpl

import (
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfllogger"
)

func NewFactoryObject11(extensionFactory extension.Factory[object.ExtensionManager], logger ocfllogger.OCFLLogger) factory.Object {
	return &factoryObject11{
		Object: NewFactoryBaseObject(version.V11, inventory.Spec11, extensionFactory, logger),
	}
}

type factoryObject11 struct {
	factory.Object
}

var _ factory.Object = (*factoryObject11)(nil)
