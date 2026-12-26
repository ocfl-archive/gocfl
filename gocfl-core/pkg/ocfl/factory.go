package ocfl

import (
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/factory/factoryimpl"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfllogger"
)

// NewFactoryObject returns a FactoryObject for the specified OCFL version.
func NewFactoryObject(
	ver version.OCFLVersion,
	extensionFactory extension.Factory[object.ExtensionManager],
	logger ocfllogger.OCFLLogger,
) factory.Object {
	switch ver {
	case version.V10:
		return factoryimpl.NewFactoryObject10(extensionFactory, logger)
	case version.V11:
		return factoryimpl.NewFactoryObject11(extensionFactory, logger)
	case version.V20:
		return factoryimpl.NewFactoryObject20(extensionFactory, logger)
		// todo: should we do a default??? or add errors
	default:
		return factoryimpl.NewFactoryObject11(extensionFactory, logger)
	}
}

// NewFactoryStorageRoot returns a FactoryStorageRoot for the specified OCFL version.
func NewFactoryStorageRoot(
	ver version.OCFLVersion,
	extensionFactory extension.Factory[storageroot.ExtensionManager],
	logger ocfllogger.OCFLLogger,
) factory.StorageRoot {
	switch ver {
	case version.V10:
		return factoryimpl.NewFactoryStorageRoot10(extensionFactory, logger)
	case version.V11:
		return factoryimpl.NewFactoryStorageRoot11(extensionFactory, logger)
	case version.V20:
		return factoryimpl.NewFactoryStorageRoot20(extensionFactory, logger)
		// todo: should we do a default??? or add errors
	default:
		return factoryimpl.NewFactoryStorageRoot11(extensionFactory, logger)
	}
}
