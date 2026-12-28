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

package extension

import "testing"

func TestIsRegisteredExtensionName(t *testing.T) {
	tests := []struct {
		name   string
		params map[string]string
		want   bool
	}{
		{name: "0005-mutable-head", want: true},
		{name: "unregistered", want: false},
		{name: "local-extension", params: map[string]string{ParamRegisteredExtensions: "local-extension, another-extension"}, want: true},
		{name: "another-extension", params: map[string]string{ParamRegisteredExtensions: "local-extension, another-extension"}, want: true},
		{name: "0005-mutable-head", params: map[string]string{ParamRegisteredExtensions: "local-extension"}, want: false},
		{name: "local-extension", params: map[string]string{ParamRegisteredExtensions: " local-extension , another-extension "}, want: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := IsRegisteredExtensionName(test.name, test.params); got != test.want {
				t.Fatalf("IsRegisteredExtensionName(%q) = %t, want %t", test.name, got, test.want)
			}
		})
	}
}
