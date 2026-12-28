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

// Package ext_NNNN_timestamp implementiert die OCFL-Erweiterung NNNN-timestamp.
//
// Diese Erweiterung bietet Unterstützung für die Zeitstempelung von Inhalten.
package ext_NNNN_timestamp

import (
	"bytes"
	"crypto"
	"embed"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"io"
	"io/fs"
	"net/http"
	"strings"

	"emperror.dev/errors"
	"github.com/digitorus/timestamp"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	extensiontypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

const TimestampName = "NNNN-timestamp"

//go:embed NNNN-timestamp.md
var TimestampDoc string

//go:embed data/defaults
var defaultConfigsFS embed.FS

func init() {
	extension.RegisterExtensionObject(TimestampName, NewTimestamp, GetTimestampParams, &TimestampDoc)
}

func GetTimestampParams() ([]*extension.ExternalParam, error) {
	return nil, nil
}

func NewTimestamp() (extensiontypes.Extension, error) {
	config := &TimestampConfig{
		Config: &extensiontypes.Config{ExtensionName: TimestampName},
	}
	sl := &Timestamp{
		TimestampConfig: config,
	}
	return sl, nil
}

type TimestampConfig struct {
	*extensiontypes.Config
	Authority map[string]string `json:"Authority"` // https://freetsa.org/tsr
	CertChain bool              `json:"CertChain"`
}
type Timestamp struct {
	*TimestampConfig
	fsys   appendfs.FS
	logger ocfllogger.OCFLLogger
}

func (sl *Timestamp) WithLogger(logger ocfllogger.OCFLLogger) extensiontypes.Extension {
	sl.logger = logger.With("extension", TimestampName)
	return sl
}

func (sl *Timestamp) Load(data jsontext.Value, _ fs.FS) error {
	if err := json.Unmarshal(data, sl.TimestampConfig); err != nil {
		return errors.Wrapf(err, "cannot unmarshal TimestampConfig '%s'", string(data))
	}
	return nil
}

func (sl *Timestamp) trustedTimestamp(object object.Object) error {
	_, checksumString, err := object.GetInventory().Bytes()
	if err != nil {
		return errors.Wrap(err, "cannot marshal inventory")
	}

	var ha crypto.Hash
	switch strings.ToLower(string(object.GetInventory().GetDigestAlgorithm())) {
	case "sha256":
		ha = crypto.SHA256
	case "sha512":
		ha = crypto.SHA512
	case "sha1":
		ha = crypto.SHA1
	case "md5":
		ha = crypto.MD5
	default:
		return errors.Errorf("unsupported hash algorithm '%s'", object.GetInventory().GetDigestAlgorithm())
	}
	/*
		rqst, err := timestamp.CreateRequest(bytes.NewReader(inventory), &timestamp.RequestOptions{
			Hash: ha,
		})
		if err != nil {
			return errors.Wrap(err, "cannot create request")
		}
	*/
	checksumBytes, err := hex.DecodeString(checksumString)
	if err != nil {
		return errors.Wrapf(err, "cannot decode checksum '%s'", checksumString)
	}
	req := &timestamp.Request{
		HashAlgorithm: ha,
		HashedMessage: checksumBytes,
		Certificates:  sl.CertChain,
	}
	rqst, err := req.Marshal()
	if err != nil {
		return errors.Wrap(err, "cannot marshal request")
	}

	sl.logger.Debug().Msgf("Timestamp request: %s", string(rqst))
	/*
		tsr, err := timestamp.ParseRequest(rqst)
		if err != nil {
			return errors.Wrap(err, "cannot parse request")
		}
	*/
	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	for name, url := range sl.Authority {
		tsaReq, err := http.NewRequest("POST", url, bytes.NewReader(rqst))
		if err != nil {
			return errors.Wrap(err, "cannot create request")
		}
		tsaReq.Header.Set("content-type", "application/timestamp-query")
		tsaReq.Header.Set("content-length", fmt.Sprintf("%d", len(rqst)))
		// tsaReq.Header.Set("user-agent", "curl/8.5.0")
		// tsaReq.Header.Set("accept", "*/*")

		resp, err := client.Do(tsaReq)
		if err != nil {
			return errors.Wrap(err, "cannot send request")
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return errors.Wrap(err, "cannot read response")
		}
		if resp.StatusCode != http.StatusOK {
			return errors.Errorf("invalid response from TSA %v: %s", tsaReq, resp.Status)
		}
		ts, err := timestamp.ParseResponse(body)
		if err != nil {
			return errors.Wrapf(err, "cannot parse response '%s'", string(body))
		}
		sl.logger.Debug().Msgf("Timestamp response: %+v", ts)
		//	_ = ts
		sigfile := fmt.Sprintf("data/%s.%s.tsr", name, object.GetInventory().GetHead())
		if _, err := writefs.WriteFile(sl.fsys, sigfile, body); err != nil {
			return errors.Wrapf(err, "cannot write Timestamp file '%s'", sigfile)
		}
		queryfile := fmt.Sprintf("data/%s.%s.tsq", name, object.GetInventory().GetHead())
		if _, err := writefs.WriteFile(sl.fsys, queryfile, rqst); err != nil {
			return errors.Wrapf(err, "cannot write query file '%s'", queryfile)
		}
	}
	return nil
}

func (sl *Timestamp) VersionDone(object object.Object) error {
	if sl.fsys == nil {
		return errors.New("no filesystem set")
	}
	return errors.WithStack(sl.trustedTimestamp(object))
}

func (sl *Timestamp) Terminate() error {
	return nil
}

func (sl *Timestamp) GetMetadata(fs.FS, object.Object) (map[string]any, error) {
	return map[string]any{"TimestampAuthority": sl.Authority}, nil
}

func (sl *Timestamp) GetConfig() any {
	return sl.TimestampConfig
}

func (sl *Timestamp) IsRegistered() bool {
	return false
}

func (sl *Timestamp) SetFS(fsys fs.FS, _ bool) {
	if sfs, ok := fsys.(appendfs.FS); ok {
		sl.fsys = sfs
	}
}

func (sl *Timestamp) SetParams(map[string]string) error {
	return nil
}

func (sl *Timestamp) GetName() string { return TimestampName }

func (sl *Timestamp) WriteConfig(fsys appendfs.FS) error {
	configWriter, err := writefs.Create(fsys, "config.json")
	if err != nil {
		return errors.Wrap(err, "cannot open config.json")
	}
	defer func(configWriter writefs.FileWrite) {
		err := configWriter.Close()
		if err != nil {

		}
	}(configWriter)
	if err := json.MarshalWrite(configWriter, sl.TimestampConfig, jsontext.WithIndent("   ")); err != nil {
		return errors.Wrapf(err, "cannot encode config to file")
	}

	return nil
}

// GetDefaultConfigs returns the embedded default OCFL extension configuration files.
func (sl *Timestamp) GetDefaultConfigs() (fs.FS, error) {
	return fs.Sub(defaultConfigsFS, "data/defaults")
}

// check interface satisfaction
var (
	_ extensiontypes.Extension             = &Timestamp{}
	_ extensiontypes.DefaultConfigProvider = &Timestamp{}
	_ object.ExtensionVersionDone          = &Timestamp{}
)
