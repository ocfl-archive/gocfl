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

package objectimpl

import (
	"testing"
	"time"

	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
)

func TestEqualLogicalVersionStateAcrossDigestAlgorithms(t *testing.T) {
	const (
		sha256Digest = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
		sha512Digest = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
		otherDigest  = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
	)
	contentPath := "v1/content/file.txt"
	versionContentPath := "v2/content/file.txt"
	contentDigests := map[checksum.DigestAlgorithm]map[string][]string{
		checksum.DigestSHA512: {
			sha512Digest: {contentPath, versionContentPath},
		},
		checksum.DigestSHA256: {
			sha256Digest: {versionContentPath},
		},
	}
	rootInventory := validatorTestInventory{digestAlgorithm: checksum.DigestSHA512, manifest: validatorTestManifest{entries: map[string][]string{sha512Digest: {contentPath}}}}
	versionInventory := validatorTestInventory{digestAlgorithm: checksum.DigestSHA256, manifest: validatorTestManifest{entries: map[string][]string{sha256Digest: {versionContentPath}}}}
	rootVersion := validatorTestVersion{state: validatorTestState{entries: map[string][]string{sha512Digest: {"logical/file.txt"}}}}
	versionEntry := validatorTestVersion{state: validatorTestState{entries: map[string][]string{sha256Digest: {"logical/file.txt"}}}}

	if !equalLogicalVersionState(rootInventory, rootVersion, versionInventory, versionEntry, checksum.DigestSHA512, contentDigests) {
		t.Fatal("equivalent logical states with different digest algorithms were reported as different")
	}

	versionEntry.state = validatorTestState{entries: map[string][]string{sha256Digest: {"logical/other.txt"}}}
	if equalLogicalVersionState(rootInventory, rootVersion, versionInventory, versionEntry, checksum.DigestSHA512, contentDigests) {
		t.Fatal("different logical paths were reported as the same state")
	}

	versionEntry.state = validatorTestState{entries: map[string][]string{sha256Digest: {"logical/file.txt"}}}
	contentDigests[checksum.DigestSHA512] = map[string][]string{
		sha512Digest: {contentPath},
		otherDigest:  {versionContentPath},
	}
	if equalLogicalVersionState(rootInventory, rootVersion, versionInventory, versionEntry, checksum.DigestSHA512, contentDigests) {
		t.Fatal("different content for the same logical path was reported as the same state")
	}
}

func TestEqualLogicalVersionStateDetectsIncorrectManifestDigest(t *testing.T) {
	const (
		actualDigest    = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
		incorrectDigest = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	)
	contentPath := "v1/content/file.txt"
	contentDigests := map[checksum.DigestAlgorithm]map[string][]string{
		checksum.DigestSHA512: {actualDigest: {contentPath}},
	}
	rootInventory := validatorTestInventory{digestAlgorithm: checksum.DigestSHA512, manifest: validatorTestManifest{entries: map[string][]string{actualDigest: {contentPath}}}}
	oldInventory := validatorTestInventory{digestAlgorithm: checksum.DigestSHA512, manifest: validatorTestManifest{entries: map[string][]string{incorrectDigest: {contentPath}}}}
	rootVersion := validatorTestVersion{state: validatorTestState{entries: map[string][]string{actualDigest: {"file.txt"}}}}
	oldVersion := validatorTestVersion{state: validatorTestState{entries: map[string][]string{incorrectDigest: {"file.txt"}}}}

	if equalLogicalVersionState(rootInventory, rootVersion, oldInventory, oldVersion, checksum.DigestSHA512, contentDigests) {
		t.Fatal("an incorrect prior manifest digest was treated as the same object state")
	}
}

func TestEqualVersionMetadataExcludesState(t *testing.T) {
	left := validatorTestVersion{
		created: time.Unix(1, 0),
		message: "left message",
		user:    validatorTestUser{name: "archivist"},
	}
	right := validatorTestVersion{
		created: time.Unix(1, 0),
		message: "right message",
		user:    validatorTestUser{name: "archivist"},
	}

	if equalVersionMetadata(left, right) {
		t.Fatal("different version metadata was reported as equal")
	}
}

type validatorTestInventory struct {
	inventory.Inventory
	digestAlgorithm checksum.DigestAlgorithm
	manifest        inventory.Manifest
}

func (i validatorTestInventory) GetManifest() inventory.Manifest {
	return i.manifest
}

func (i validatorTestInventory) GetDigestAlgorithm() checksum.DigestAlgorithm {
	return i.digestAlgorithm
}

type validatorTestManifest struct {
	inventory.Manifest
	entries map[string][]string
}

func (m validatorTestManifest) Iterate() func(yield func(digest string, internal []string) bool) {
	return func(yield func(digest string, internal []string) bool) {
		for digest, paths := range m.entries {
			if !yield(digest, paths) {
				return
			}
		}
	}
}

type validatorTestVersion struct {
	inventory.Version
	state   inventory.State
	created time.Time
	message string
	user    inventory.User
}

func (v validatorTestVersion) GetState() inventory.State {
	return v.state
}

func (v validatorTestVersion) GetCreated() time.Time {
	return v.created
}

func (v validatorTestVersion) GetMessage() string {
	return v.message
}

func (v validatorTestVersion) GetUser() inventory.User {
	return v.user
}

type validatorTestState struct {
	inventory.State
	entries map[string][]string
}

func (s validatorTestState) Iterate() func(yield func(digest string, external []string) bool) {
	return func(yield func(digest string, external []string) bool) {
		for digest, paths := range s.entries {
			if !yield(digest, paths) {
				return
			}
		}
	}
}

type validatorTestUser struct {
	inventory.User
	name string
}

func (u validatorTestUser) Equals(other inventory.User) bool {
	return other != nil && u.name == other.GetName()
}

func (u validatorTestUser) GetName() string {
	return u.name
}
