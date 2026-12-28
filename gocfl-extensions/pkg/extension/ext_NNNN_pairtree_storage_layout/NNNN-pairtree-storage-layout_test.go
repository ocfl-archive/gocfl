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

package ext_NNNN_pairtree_storage_layout

import (
	"fmt"

	"testing"

	"github.com/je4/utils/v2/pkg/checksum"
)

func TestPairtreeIDEncode(t *testing.T) {
	fmt.Printf("(NewPairTreeStorageLayout(%s, %s, %v, %s)\n", "", "", 2, checksum.DigestSHA256)

	ext, err := NewStorageLayoutPairTree()
	if err != nil {
		t.Fatalf("instantiate failed - %v", err)
	}
	ptsl, ok := ext.(*StorageLayoutPairTree)
	if !ok {
		t.Fatal("extension is not a StorageLayoutPairTree")
	}
	ptsl.ShortyLength = 2
	ptsl.DigestAlgorithm = string(checksum.DigestSHA256)

	sourceID := "ark:/13030/xt12t3"
	testResult := "ar/k+/=1/30/30/=x/t1/2t/3"
	dest, _ := ptsl.BuildStorageRootPath(nil, sourceID)
	if dest != testResult {
		t.Errorf("IDEncode(%s) => %s != %s", sourceID, dest, testResult)
	} else {
		fmt.Printf("IDEncode(%s) => %s\n", sourceID, dest)
	}

	/* wrong example????
	sourceID = "http://n2t.info/urn:nbn:se:kb:repos-1"
	testResult = "ht/tp/+=/=n/2t/,i/nf/o=/ur/n+/n/bn/+s/e+/kb/+/re/p/OS/-1"
	dest, _ = ptsl.BuildStorageRootPath(nil, sourceID)
	if dest != testResult {
		t.Errorf("IDEncode(%s) => %s != %s", sourceID, dest, testResult)
	} else {
		fmt.Printf("IDEncode(%s) => %s\n", sourceID, dest)
	}
	*/

	sourceID = "what-the-*@?#!^!?"
	testResult = "wh/at/-t/he/-^/2a/@^/3f/#!/^5/e!/^3/f"
	dest, _ = ptsl.BuildStorageRootPath(nil, sourceID)
	if dest != testResult {
		t.Errorf("IDEncode(%s) => %s != %s", sourceID, dest, testResult)
	} else {
		fmt.Printf("IDEncode(%s) => %s\n", sourceID, dest)
	}
}
