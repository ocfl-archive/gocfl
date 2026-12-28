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

// Package ext_NNNN_indexer provides automatic configuration and optimization
// for metadata extraction and indexing tools.
package ext_NNNN_indexer

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json/v2"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"time"

	"emperror.dev/errors"
	extensiontypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/detectprg"
	ironmaiden "github.com/ocfl-archive/indexer/v3/pkg/indexer"
	"go.ub.unibas.ch/config/pkg/types"
)

// Autoconfig optimizes the IndexerConfig based on available system tools and running services,
// using the centralized deduplicated detectprg detector.
//
// It checks the following components when enabled on conf:
//   - Siegfried: looks for ~/siegfried/default.sig when SignatureFile is empty, falling back to "internal".
//   - FFMPEG: verifies that ffprobe is executable via detectprg; disables FFMPEG if missing.
//   - ImageMagick: verifies both convert and identify; disables ImageMagick if either is missing.
//   - Tika: sends a 10x10 PNG via HTTP PUT (3s timeout) to AddressMeta (defaulting to
//     http://localhost:9998/meta) and expects HTTP 200 with JSON width/height equal to "10"
//     (supporting width/height, Width/Height, img:width/img:height, and tiff:ImageWidth/tiff:ImageLength);
//     disables Tika on any connection, status, or payload failure.
//
// The returned MiniConfig always sets "optimize" to false.
func Autoconfig(conf *ironmaiden.Config, logger ocfllogger.OCFLLogger) (types.MiniConfig, error) {
	mini, _, err := autoconfigWithNotices(conf, logger)
	return mini, err
}

// autoconfigWithNotices runs the same probing logic as Autoconfig and additionally returns
// structured ConfigNotice entries describing fallbacks (NoticeInfo) and disabled tools or
// unreachable services (NoticeWarning).
func autoconfigWithNotices(conf *ironmaiden.Config, logger ocfllogger.OCFLLogger) (types.MiniConfig, []extensiontypes.ConfigNotice, error) {
	if conf == nil {
		return types.MiniConfig{}, nil, nil
	}
	miniConfig := types.MiniConfig{}
	var notices []extensiontypes.ConfigNotice

	if conf.Siegfried.SignatureFile == "" {
		current, err := user.Current()
		if err != nil {
			return nil, notices, errors.Wrap(err, "cannot get current user")
		}
		fp := filepath.Join(current.HomeDir, "siegfried", "default.sig")
		fi, err := os.Stat(fp)
		if err == nil && !fi.IsDir() {
			conf.Siegfried.SignatureFile = fp
		} else {
			conf.Siegfried.SignatureFile = "internal"
			notices = append(notices, extensiontypes.ConfigNotice{
				Level:     extensiontypes.NoticeInfo,
				Component: "siegfried",
				Message:   "signature file not found, falling back to internal signatures",
				Hint:      "expected at " + fp,
			})
		}
		miniConfig["siegfried.signaturefile"] = conf.Siegfried.SignatureFile
	}
	miniConfig["siegfried.enabled"] = conf.Siegfried.Enabled

	if conf.FFMPEG.Enabled {
		if ffprobepath, ok := detectprg.CheckProgram(detectprg.ProgramFFProbe, conf.FFMPEG.FFProbe); ok {
			conf.FFMPEG.FFProbe = ffprobepath
		} else {
			conf.FFMPEG.Enabled = false
		}
		if !conf.FFMPEG.Enabled {
			if logger != nil {
				logger.Info().Msg("FFMPEG/FFProbe disabled - tool not found")
			}
			notices = append(notices, extensiontypes.ConfigNotice{
				Level:     extensiontypes.NoticeWarning,
				Component: "ffmpeg",
				Message:   "FFMPEG/FFProbe disabled - tool not found",
				Hint:      "install ffprobe or configure indexer.ffmpeg.ffprobe",
			})
		}
		miniConfig["ffmpeg.enabled"] = conf.FFMPEG.Enabled
		miniConfig["ffmpeg.ffprobe"] = conf.FFMPEG.FFProbe
	}

	if conf.ImageMagick.Enabled {
		if hasGoVips {
			if logger != nil {
				logger.Info().Msg("govips enabled - skipping ImageMagick CLI probe for identify")
			}
			notices = append(notices, extensiontypes.ConfigNotice{
				Level:     extensiontypes.NoticeInfo,
				Component: "imagemagick",
				Message:   "identify action uses in-process govips backend - skipping ImageMagick CLI probe",
			})
			miniConfig["imagemagick.enabled"] = conf.ImageMagick.Enabled
		} else {
			var missing []string
			if convertpath, ok := detectprg.CheckProgram(detectprg.ProgramMagickConvert, conf.ImageMagick.Convert); ok {
				conf.ImageMagick.Convert = convertpath
			} else {
				conf.ImageMagick.Enabled = false
				missing = append(missing, "convert")
			}
			if identifypath, ok := detectprg.CheckProgram(detectprg.ProgramMagickIdentify, conf.ImageMagick.Identify); ok {
				conf.ImageMagick.Identify = identifypath
			} else {
				conf.ImageMagick.Enabled = false
				missing = append(missing, "identify")
			}
			if !conf.ImageMagick.Enabled {
				if logger != nil {
					logger.Info().Msg("ImageMagick disabled - tool not found")
				}
				hint := "install ImageMagick or configure indexer.imagemagick.convert and indexer.imagemagick.identify"
				if len(missing) > 0 {
					hint = "missing: " + missing[0]
					for _, m := range missing[1:] {
						hint += ", " + m
					}
				}
				notices = append(notices, extensiontypes.ConfigNotice{
					Level:     extensiontypes.NoticeWarning,
					Component: "imagemagick",
					Message:   "ImageMagick disabled - tool not found",
					Hint:      hint,
				})
			}
			miniConfig["imagemagick.enabled"] = conf.ImageMagick.Enabled
			miniConfig["imagemagick.identify"] = conf.ImageMagick.Identify
			miniConfig["imagemagick.convert"] = conf.ImageMagick.Convert
		}
	}

	if conf.Tika.Enabled {
		tikaReason := ""
		tikaoptimize := func() error {
			if conf.Tika.AddressMeta == "" {
				conf.Tika.AddressMeta = "http://localhost:9998/meta"
			}
			baseImage := image.NewRGBA(image.Rect(0, 0, 10, 10))
			imageBuffer := bytes.NewBuffer(nil)
			if err := png.Encode(imageBuffer, baseImage); err != nil {
				return errors.Wrap(err, "png.Encode")
			}
			client := &http.Client{}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
			defer cancel()
			reader := bytes.NewBuffer(imageBuffer.Bytes())
			req, err := http.NewRequestWithContext(ctx, http.MethodPut, conf.Tika.AddressMeta, reader)
			if err != nil {
				return errors.Wrapf(err, "cannot create tika request - %v", conf.Tika.AddressMeta)
			}
			req.Header.Add("Accept", "application/json")
			resp, err := client.Do(req)
			if err != nil {
				conf.Tika.Enabled = false
				tikaReason = "endpoint unreachable: " + conf.Tika.AddressMeta
				return nil
			}
			defer func() {
				_ = resp.Body.Close()
			}()

			if resp.StatusCode != http.StatusOK {
				conf.Tika.Enabled = false
				tikaReason = "unexpected HTTP status from " + conf.Tika.AddressMeta
				return nil
			}
			bodyData, err := io.ReadAll(resp.Body)
			if err != nil {
				return errors.Wrapf(err, "cannot read tika response - %v", conf.Tika.AddressMeta)
			}
			var meta struct {
				Width           string `json:"width"`
				Height          string `json:"height"`
				UpperWidth      string `json:"Width"`
				UpperHeight     string `json:"Height"`
				ImgWidth        string `json:"img:width"`
				ImgHeight       string `json:"img:height"`
				TiffImageWidth  string `json:"tiff:ImageWidth"`
				TiffImageLength string `json:"tiff:ImageLength"`
			}
			if err := json.Unmarshal(bodyData, &meta); err != nil {
				conf.Tika.Enabled = false
				tikaReason = "invalid JSON response from " + conf.Tika.AddressMeta
				return nil
			}
			width := cmp.Or(meta.Width, meta.UpperWidth, meta.ImgWidth, meta.TiffImageWidth)
			height := cmp.Or(meta.Height, meta.UpperHeight, meta.ImgHeight, meta.TiffImageLength)
			if width != "10" || height != "10" {
				conf.Tika.Enabled = false
				tikaReason = "unexpected metadata response from " + conf.Tika.AddressMeta
				return nil
			}
			return nil
		}
		if err := tikaoptimize(); err != nil {
			return nil, notices, errors.Wrap(err, "tikaoptimize")
		}
		if !conf.Tika.Enabled {
			if logger != nil {
				logger.Info().Msg("Tika disabled - service unreachable or invalid response")
			}
			notices = append(notices, extensiontypes.ConfigNotice{
				Level:     extensiontypes.NoticeWarning,
				Component: "tika",
				Message:   "Tika disabled - service unreachable or invalid response",
				Hint:      tikaReason,
			})
		}
		miniConfig["tika.enabled"] = conf.Tika.Enabled
		miniConfig["tika.addressmeta"] = conf.Tika.AddressMeta
	}
	miniConfig["enabled"] = conf.Enabled
	miniConfig["optimize"] = false
	return miniConfig, notices, nil
}
