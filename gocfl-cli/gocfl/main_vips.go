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

package main

import (
	"fmt"
	"os"

	"github.com/davidbyttow/govips/v2/vips"
	"github.com/ocfl-archive/gocfl/gocfl-cli/v4/gocfl/cmd"
	_ "github.com/ocfl-archive/gocfl/gocfl-extensions/govips/v4"
	_ "github.com/ocfl-archive/indexer/govips/v3"
)

func main() {
	if err := vips.Startup(nil); err != nil {
		fmt.Fprintf(os.Stderr, "govips failed to start libvips: %v\n", err)
		os.Exit(1)
	}
	defer vips.Shutdown()

	cmd.Execute()
}
