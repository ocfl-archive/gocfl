package ext_NNNN_thumbnail

import (
	"io"
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfllogger"
	"github.com/stretchr/testify/require"
)

func TestRegisterImageThumbnailProvider(t *testing.T) {
	imageThumbnailProviderMu.Lock()
	orig := imageThumbnailProvider
	imageThumbnailProvider = nil
	imageThumbnailProviderMu.Unlock()
	t.Cleanup(func() {
		imageThumbnailProviderMu.Lock()
		imageThumbnailProvider = orig
		imageThumbnailProviderMu.Unlock()
	})

	require.Nil(t, registeredImageThumbnailProvider())

	err := RegisterImageThumbnailProvider(ImageThumbnailProvider{})
	require.Error(t, err)

	err = RegisterImageThumbnailProvider(ImageThumbnailProvider{
		ID: "test-provider",
		Thumbnail: func(io.Reader, string, uint64, uint64, ocfllogger.OCFLLogger) ([]byte, error) {
			return []byte("thumb"), nil
		},
	})
	require.NoError(t, err)

	err = RegisterImageThumbnailProvider(ImageThumbnailProvider{
		ID: "duplicate-provider",
		Thumbnail: func(io.Reader, string, uint64, uint64, ocfllogger.OCFLLogger) ([]byte, error) {
			return []byte("other"), nil
		},
	})
	require.Error(t, err)

	p := registeredImageThumbnailProvider()
	require.NotNil(t, p)
	require.Equal(t, "test-provider", p.ID)
}
