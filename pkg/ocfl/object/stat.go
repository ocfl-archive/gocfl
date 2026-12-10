package object

// StatInfo is a type for statistical information about an OCFL object.
type StatInfo int64

//goland:noinspection GoUnusedConst
const (
	StatObjectFolders          StatInfo = iota // Count of folders in the object.
	StatExtension                              // Extension information.
	StatExtensionConfigs                       // Extension configuration information.
	StatObjects                                // Count of objects.
	StatObjectVersions                         // Count of object versions.
	StatObjectVersionState                     // State of object versions.
	StatObjectManifest                         // Object manifest information.
	StatObjectExtension                        // Object extension information.
	StatObjectExtensionConfigs                 // Object extension configuration information.
)
