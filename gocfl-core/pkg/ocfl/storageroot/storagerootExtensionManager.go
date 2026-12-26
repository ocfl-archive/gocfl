package storageroot

import "github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/extension"

// ExtensionManager combines all extension interfaces relevant for OCFL storage roots.
type ExtensionManager interface {
	extension.ManagerCore[ExtensionManager]
	ExtensionStorageRootPath
}
