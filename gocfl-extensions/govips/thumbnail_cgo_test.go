// Copyright 2022-2026 University Library Basel
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build cgo && govips

package govips

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/stretchr/testify/require"
)

func createTestPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 128, A: 255})
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func TestGenerateThumbnail_PNG(t *testing.T) {
	src := createTestPNG(t, 400, 200)
	out, err := GenerateThumbnail(bytes.NewReader(src), "png", 100, 100, nil)
	require.NoError(t, err)
	require.NotEmpty(t, out)

	cfg, format, err := image.DecodeConfig(bytes.NewReader(out))
	require.NoError(t, err)
	require.Equal(t, "png", format)
	require.Equal(t, 100, cfg.Width)
	require.Equal(t, 50, cfg.Height)
}

func TestGenerateThumbnail_JPEG(t *testing.T) {
	src := createTestPNG(t, 200, 400)
	out, err := GenerateThumbnail(bytes.NewReader(src), "jpeg", 100, 100, nil)
	require.NoError(t, err)
	require.NotEmpty(t, out)

	cfg, format, err := image.DecodeConfig(bytes.NewReader(out))
	require.NoError(t, err)
	require.Equal(t, "jpeg", format)
	require.Equal(t, 50, cfg.Width)
	require.Equal(t, 100, cfg.Height)

	// Verify it decodes cleanly as JPEG
	_, err = jpeg.Decode(bytes.NewReader(out))
	require.NoError(t, err)
}

func TestGenerateThumbnail_Errors(t *testing.T) {
	src := createTestPNG(t, 100, 100)

	_, err := GenerateThumbnail(bytes.NewReader(src), "gif", 64, 64, nil)
	require.Error(t, err)

	_, err = GenerateThumbnail(bytes.NewReader(src), "png", 0, 64, nil)
	require.Error(t, err)

	_, err = GenerateThumbnail(bytes.NewReader([]byte("not an image")), "png", 64, 64, nil)
	require.Error(t, err)
}
