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

// User represents the author of an OCFL version.
type User interface {
	// String returns a string representation of the user.
	String() string
	// Equals checks if two users are equal.
	Equals(other User) bool
	// GetAddress returns the user's address.
	GetAddress() string
	// GetName returns the user's name.
	GetName() string
	// Err returns any error encountered during user operations.
	Err() error
	// Finalize completes the user creation or update.
	Finalize()
	// WithAddress sets the user's address.
	WithAddress(address string) User
	// WithName sets the user's name.
	WithName(name string) User
	// Check verifies the user integrity.
	Check(version *VersionNumber) error
}
