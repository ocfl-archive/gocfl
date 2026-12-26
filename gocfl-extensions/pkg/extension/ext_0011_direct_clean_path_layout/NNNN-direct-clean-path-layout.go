package ext_0011_direct_clean_path_layout

import (
	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v3/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v3/pkg/ocfllogger"
)

// fallback for object with unregigered naming

const LegacyDirectCleanName = "NNNN-direct-clean-path-layout"

func init() {
	extension.RegisterExtensionStorageRoot(LegacyDirectCleanName, NewLegacyDirectClean, nil, &DirectCleanDoc)
	extension.RegisterExtensionObject(LegacyDirectCleanName, NewLegacyDirectClean, nil, &DirectCleanDoc)
}

func NewLegacyDirectClean() (extension.Extension, error) {
	sl, err := NewDirectClean()
	if err == nil {
		return &LegacyDirectClean{sl.(*DirectClean)}, nil
	}
	return nil, errors.WithStack(err)
}

type LegacyDirectClean struct {
	*DirectClean
}

func (sl *LegacyDirectClean) WithLogger(logger ocfllogger.OCFLLogger) extension.Extension {
	sl.DirectClean.WithLogger(logger)
	return sl
}

func (sl *LegacyDirectClean) IsRegistered() bool {
	return false
}
func (sl *LegacyDirectClean) GetName() string { return LegacyDirectCleanName }
func (sl *LegacyDirectClean) GetConfig() any {
	return sl.DirectCleanConfig
}
