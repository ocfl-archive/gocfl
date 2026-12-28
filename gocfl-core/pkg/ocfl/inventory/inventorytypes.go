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

package inventory

import (
	"encoding/json/v2"
	"time"

	"emperror.dev/errors"
)

// Spec represents the OCFL inventory specification version URL.
type Spec string

const (
	// Spec10 is the URL for the OCFL 1.0 inventory specification.
	Spec10 Spec = "https://ocfl.io/1.0/spec/#inventory"
	// Spec11 is the URL for the OCFL 1.1 inventory specification.
	Spec11 Spec = "https://ocfl.io/1.1/spec/#inventory"
	// Spec20 is the URL for the OCFL 2.0 inventory specification.
	Spec20 Spec = "https://ocfl.io/2.0/spec/#inventory"
)

// SpecIsLessOrEqual returns true if Specification s1 <= s2.
func SpecIsLessOrEqual(s1, s2 Spec) bool {
	//return s1 == Spec10 && s2 == Spec11
	return s1 <= s2
}

// OCFLString is a helper type for string values in OCFL that can carry an error.
type OCFLString struct {
	string
	err error
}

// NewOCFLString creates a new OCFLString.
func NewOCFLString(str string) *OCFLString {
	return &OCFLString{
		string: str,
		err:    nil,
	}
}

func (s *OCFLString) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		s.err = errors.Wrapf(err, "cannot unmarshal string '%s'", string(data))
		return nil
	}
	s.string = str
	return nil
}

func (s *OCFLString) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.string)
}

func (s *OCFLString) String() string {
	return s.string
}

func (s *OCFLString) Equals(s2 *OCFLString) bool {
	if s.string != s2.String() {
		return false
	}
	return errors.Is(s.err, s2.err)
}

func (s *OCFLString) Err() error {
	if s == nil {
		return nil
	}
	return s.err
}

// OCFLTime is a helper type for time values in OCFL that can carry an error.
// It handles the RFC3339 format required by the OCFL specification.
type OCFLTime struct {
	time.Time
	err error
}

// NewOCFLTime creates a new OCFLTime from a time.Time object, truncated to seconds.
func NewOCFLTime(t time.Time) *OCFLTime {
	return &OCFLTime{
		Time: t.UTC().Truncate(time.Second),
	}
}

func (t *OCFLTime) MarshalJSON() ([]byte, error) {
	tstr := t.Format(time.RFC3339)
	return json.Marshal(tstr)
}
func (t *OCFLTime) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		t.err = errors.Wrapf(err, "cannot unmarshal time '%s'", string(data))
		return nil
	}
	tt, err := time.Parse(time.RFC3339, str)
	if err != nil {
		t.err = errors.Wrapf(err, "cannot parse time %s", string(data))
		return nil
	}
	t.Time = tt

	return nil
}

func (t *OCFLTime) Err() error {
	if t == nil {
		return nil
	}
	return t.err
}

type _User struct {
	Address *OCFLString `json:"address,omitempty"`
	Name    *OCFLString `json:"name"`
}

// OCFLUser represents a user (author) in an OCFL version.
type OCFLUser struct {
	_User
	err error
}

// NewOCFLUser creates a new OCFLUser with the given name and address.
func NewOCFLUser(name, address string) *OCFLUser {
	user := &OCFLUser{
		_User: _User{
			Address: NewOCFLString(address),
			Name:    NewOCFLString(name),
		},
		err: nil,
	}
	return user
}

func (u *OCFLUser) UnmarshalJSON(data []byte) error {
	tu := &_User{}
	if err := json.Unmarshal(data, tu); err != nil {
		u.err = errors.Wrapf(err, "cannot unmarshal user '%s'", string(data))
		return nil
	}
	u._User.Address = tu.Address
	u._User.Name = tu.Name

	return nil
}

func (u *OCFLUser) Finalize() {
	if u.Name == nil {
		u.Name = NewOCFLString("")
	}
	if u.Address == nil {
		u.Address = NewOCFLString("")
	}
}

// OCFLManifest is a helper type for OCFL manifest maps.
type OCFLManifest struct {
	Manifest map[string][]string
	err      error
}

func (m *OCFLManifest) UnmarshalJSON(data []byte) error {
	m.Manifest = map[string][]string{}
	if err := json.Unmarshal(data, &m.Manifest); err != nil {
		m.err = errors.Wrapf(err, "cannot unmarshal versions '%s'", string(data))
		return nil
	}

	return nil
}

func (m *OCFLManifest) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.Manifest)
}
