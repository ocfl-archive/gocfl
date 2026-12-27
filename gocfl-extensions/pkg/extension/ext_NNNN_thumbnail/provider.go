package ext_NNNN_thumbnail

import (
	"io"
	"sync"

	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfllogger"
)

// ImageThumbnailProvider contains the optional in-process image thumbnail
// generator supplied by an optional module (such as github.com/ocfl-archive/gocfl/gocfl-extensions/govips).
type ImageThumbnailProvider struct {
	ID        string
	Thumbnail func(reader io.Reader, targetExt string, width, height uint64, logger ocfllogger.OCFLLogger) ([]byte, error)
}

var (
	imageThumbnailProviderMu sync.RWMutex
	imageThumbnailProvider   *ImageThumbnailProvider
)

// RegisterImageThumbnailProvider registers an optional in-process provider that replaces
// the default native Go image decoder/resizer during streaming thumbnail generation.
func RegisterImageThumbnailProvider(provider ImageThumbnailProvider) error {
	if provider.Thumbnail == nil {
		return errors.New("incomplete image thumbnail provider")
	}

	imageThumbnailProviderMu.Lock()
	defer imageThumbnailProviderMu.Unlock()
	if imageThumbnailProvider != nil {
		return errors.New("image thumbnail provider already registered")
	}
	imageThumbnailProvider = &provider
	return nil
}

func registeredImageThumbnailProvider() *ImageThumbnailProvider {
	imageThumbnailProviderMu.RLock()
	defer imageThumbnailProviderMu.RUnlock()
	return imageThumbnailProvider
}
