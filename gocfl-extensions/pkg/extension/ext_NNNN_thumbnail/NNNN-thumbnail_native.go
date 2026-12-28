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

//go:build !imagick || !cgo

package ext_NNNN_thumbnail

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"slices"
	"strings"

	"emperror.dev/errors"
	"github.com/nfnt/resize"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/vp8"
	_ "golang.org/x/image/vp8l"
	_ "golang.org/x/image/webp"
)

func (thumb *Thumbnail) StreamObject(object object.VersionWriter, reader io.Reader, stateFiles []string, _ string) error {
	if len(stateFiles) == 0 {
		return errors.Errorf("no state files for object '%s'", object.GetID())
	}
	if !slices.Contains([]string{"png", "jpeg"}, strings.ToLower(thumb.ThumbnailConfig.Ext)) {
		thumb.logger.Info().Msgf("unsupported target image format '%s'", thumb.ThumbnailConfig.Ext)
		return nil
	}
	inventory := object.GetObject().GetInventory()
	head := inventory.GetHead()
	if _, ok := thumb.counter[head.String()]; !ok {
		thumb.counter[head.String()] = 0
	}
	if _, ok := thumb.streamInfo[head.String()]; !ok {
		thumb.streamInfo[head.String()] = map[string]*ThumbnailResult{}
	}
	infoName := fmt.Sprintf("%s/content/%s", head, stateFiles[0])
	if _, ok := thumb.streamInfo[head.String()][infoName]; ok {
		thumb.logger.Info().Msgf("thumbnail for '%s' already created", stateFiles[0])
		return nil
	}
	//ext := filepath.Ext(stateFiles[0])

	if provider := registeredImageThumbnailProvider(); provider != nil {
		imgBytes, err := provider.Thumbnail(reader, strings.ToLower(thumb.ThumbnailConfig.Ext), thumb.Width, thumb.Height, thumb.logger)
		if err != nil {
			thumb.logger.Info().Msgf("cannot create thumbnail for image '%s' via provider '%s': %v", stateFiles[0], provider.ID, err)
			return nil
		}
		if len(imgBytes) == 0 {
			return nil
		}
		if _, ok := thumb.streamBytes[head.String()]; !ok {
			thumb.streamBytes[head.String()] = map[string][]byte{}
		}
		if _, ok := thumb.streamID[head.String()]; !ok {
			thumb.streamID[head.String()] = map[string]string{}
		}
		thumb.streamBytes[head.String()][infoName] = imgBytes
		providerID := provider.ID
		if providerID == "" {
			providerID = "internal govips"
		}
		thumb.streamID[head.String()][infoName] = providerID
		return nil
	}

	img, format, err := image.Decode(reader)
	if err != nil {
		thumb.logger.Info().Msgf("cannot decode image '%s': %v", stateFiles[0], err)
		return nil
	}
	rect := img.Bounds()
	dx := rect.Dx()
	dy := rect.Dy()
	thumb.logger.Info().Msgf("image format: %s, size: %d x %d", format, dx, dy)

	if dx == 0 || dy == 0 {
		thumb.logger.Info().Msgf("image '%s' has no size", stateFiles[0])
		return nil
	}

	rectAspect := rect.Dx() / rect.Dy()
	thumbAspect := int(thumb.Width) / int(thumb.Height)
	newHeight := uint(thumb.Height)
	newWidth := uint(thumb.Width)
	if rectAspect > thumbAspect {
		newHeight = uint(rect.Dy() * int(thumb.Width) / rect.Dx())
	} else {
		newWidth = uint(rect.Dx() * int(thumb.Height) / rect.Dy())
	}

	newImg := resize.Resize(newWidth, newHeight, img, resize.Lanczos3)
	img = nil // free memory
	if newImg == nil {
		return errors.Errorf("cannot resize image '%s'", stateFiles[0])
	}
	if _, ok := thumb.streamImg[head.String()]; !ok {
		thumb.streamImg[head.String()] = map[string]image.Image{}
	}
	thumb.streamImg[head.String()][infoName] = newImg
	/*
		fsys := object.GetFS()
		if fsys == nil {
			return errors.New("no filesystem set")
		}
		pr, pw := io.Pipe()
		done := make(chan bool, 1)
		go func() {
			var err error = nil
			defer func() {
				if err == nil {
					if err := pw.Close(); err != nil {
						thumb.logger.Error().Err(err).Msg("cannot close pipe")
					}
				} else {
					if err := pw.CloseWithError(errors.Wrap(err, "cannot encode image")); err != nil {
						thumb.logger.Error().Err(err).Msg("cannot close pipe")
					}
				}
				done <- true
			}()
			switch thumb.ThumbnailConfig.Ext {
			case "png":
				err = png.Encode(pw, newImg)
			case "jpeg":
				err = jpeg.Encode(pw, newImg, nil)
			default:
				err = errors.Errorf("unsupported image format '%s'", thumb.ThumbnailConfig.Ext)
			}
		}()

		thumb.counter[head.String()]++
		targetFile, digest, err := thumb.storeThumbnail(object, head, pr)
		if err != nil {
			return errors.Wrap(err, "cannot store thumbnail")
		}
		<-done

		_ = digest
		thumb.logger.Info().Msgf("thumbnail stored: %s", targetFile)
		ml := &ThumbnailResult{
			//SourceDigest: cs,
			Filename:    targetFile,
			Ext:         thumb.ThumbnailConfig.Ext,
			Error:       "",
			ID:          "internal",
			ThumbDigest: digest,
		}
		thumb.streamInfo[head.String()][infoName] = ml

	*/
	return nil
}

func (thumb *Thumbnail) AddFileAfter(versionWriter object.VersionWriter, _ fs.FS, _ []string, internalPath, digest, _ string, _ bool) error {
	inventory := versionWriter.GetObject().GetInventory()
	head := inventory.GetHead()
	if _, ok := thumb.counter[head.String()]; !ok {
		thumb.counter[head.String()] = 0
	}
	infoName := internalPath // fmt.Sprintf("%s/content/%s", head, dest)
	if _, ok := thumb.streamInfo[head.String()]; !ok {
		return nil
	}
	if imgBytes, ok := thumb.streamBytes[head.String()][infoName]; ok {
		providerID := thumb.streamID[head.String()][infoName]
		if providerID == "" {
			providerID = "internal govips"
		}
		defer func() {
			delete(thumb.streamBytes[head.String()], infoName)
			delete(thumb.streamID[head.String()], infoName)
		}()
		fsys := versionWriter.GetFS()
		if fsys == nil {
			return errors.New("no filesystem set")
		}
		thumb.counter[head.String()]++
		targetFile, thumbDigest, err := thumb.storeThumbnail(versionWriter, head, io.NopCloser(bytes.NewReader(imgBytes)))
		if err != nil {
			return errors.Wrap(err, "cannot store thumbnail")
		}
		thumb.logger.Info().Msgf("thumbnail stored: %s", targetFile)
		ml := &ThumbnailResult{
			Filename:    targetFile,
			Ext:         thumb.ThumbnailConfig.Ext,
			Error:       "",
			ID:          providerID,
			ThumbDigest: thumbDigest,
		}
		thumb.streamInfo[head.String()][infoName] = ml
		return nil
	}
	newImg, ok := thumb.streamImg[head.String()][infoName]
	if !ok {
		return nil
	}
	defer func() {
		delete(thumb.streamImg[head.String()], infoName)
		newImg = nil
	}()
	fsys := versionWriter.GetFS()
	if fsys == nil {
		return errors.New("no filesystem set")
	}
	pr, pw := io.Pipe()
	done := make(chan bool, 1)
	go func() {
		var err error = nil
		defer func() {
			if err == nil {
				if err := pw.Close(); err != nil {
					thumb.logger.Error().Err(err).Msg("cannot close pipe")
				}
			} else {
				if err := pw.CloseWithError(errors.Wrap(err, "cannot encode image")); err != nil {
					thumb.logger.Error().Err(err).Msg("cannot close pipe")
				}
			}
			done <- true
		}()
		switch thumb.ThumbnailConfig.Ext {
		case "png":
			err = png.Encode(pw, newImg)
		case "jpeg":
			err = jpeg.Encode(pw, newImg, nil)
		default:
			err = errors.Errorf("unsupported image format '%s'", thumb.ThumbnailConfig.Ext)
		}
	}()

	thumb.counter[head.String()]++
	targetFile, digest, err := thumb.storeThumbnail(versionWriter, head, pr)
	if err != nil {
		return errors.Wrap(err, "cannot store thumbnail")
	}
	thumb.logger.Info().Msgf("thumbnail stored: %s", targetFile)
	ml := &ThumbnailResult{
		//SourceDigest: cs,
		Filename:    targetFile,
		Ext:         thumb.ThumbnailConfig.Ext,
		Error:       "",
		ID:          "internal",
		ThumbDigest: digest,
	}
	thumb.streamInfo[head.String()][infoName] = ml
	return nil
}

func (thumb *Thumbnail) AddFileBefore(object.VersionWriter, fs.FS, string, string, string, bool) error {
	return nil
}

func (thumb *Thumbnail) UpdateFileBefore(object.VersionWriter, fs.FS, string, string, string, bool) error {
	return nil
}

func (thumb *Thumbnail) DeleteFileBefore(object.VersionWriter, string, string) error {
	return nil
}

func (thumb *Thumbnail) UpdateFileAfter(object.VersionWriter, fs.FS, string, string, bool) error {
	return nil
}

func (thumb *Thumbnail) DeleteFileAfter(object.VersionWriter, string, string) error {
	return nil
}

var _ object.ExtensionContentChange = &Thumbnail{}
