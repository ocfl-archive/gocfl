package factoryimpl

import (
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfllogger"
)

func NewFactoryObject10(extensionFactory extension.Factory[object.ExtensionManager], logger ocfllogger.OCFLLogger) factory.Object {
	return &factoryObject10{
		Object: NewFactoryBaseObject(version.V10, inventory.Spec10, extensionFactory, logger),
	}
}

type factoryObject10 struct {
	factory.Object
}

var _ factory.Object = (*factoryObject10)(nil)
