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

package cache

import (
	"context"

	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
)

// NoOpInventoryCache is a zero-allocation, stateless implementation of [InventoryCache].
// It ignores all store operations and always reports cache misses.
type NoOpInventoryCache struct{}

// NewNoOpCache creates a new zero-overhead [NoOpInventoryCache].
func NewNoOpCache() *NoOpInventoryCache {
	return &NoOpInventoryCache{}
}

// Get always returns (nil, false, nil).
func (n *NoOpInventoryCache) Get(_ context.Context, _ string) (inventory.Inventory, bool, error) {
	return nil, false, nil
}

// GetVersion always returns (nil, false, nil).
func (n *NoOpInventoryCache) GetVersion(_ context.Context, _ string, _ *inventory.VersionNumber) (inventory.Inventory, bool, error) {
	return nil, false, nil
}

// Put always returns nil.
func (n *NoOpInventoryCache) Put(_ context.Context, _ inventory.Inventory) error {
	return nil
}

// PutVersion always returns nil.
func (n *NoOpInventoryCache) PutVersion(_ context.Context, _ string, _ *inventory.VersionNumber, _ inventory.Inventory) error {
	return nil
}

// Invalidate always returns nil.
func (n *NoOpInventoryCache) Invalidate(_ context.Context, _ string) error {
	return nil
}

// InvalidateAll always returns nil.
func (n *NoOpInventoryCache) InvalidateAll(_ context.Context) error {
	return nil
}

// Close always returns nil.
func (n *NoOpInventoryCache) Close() error {
	return nil
}

var _ InventoryCache = (*NoOpInventoryCache)(nil)
