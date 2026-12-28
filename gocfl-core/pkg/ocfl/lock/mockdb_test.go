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

package lock_test

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"
)

type lockRow struct {
	objectID   string
	owner      string
	acquiredAt int64
	expiresAt  int64
}

// memoryDB is a thread-safe in-memory SQL stub implementing lock.DBTX
// specifically tailored for validating DbObjectLock operations without external DB servers.
type memoryDB struct {
	mu     sync.Mutex
	tables map[string]map[string]*lockRow
}

func newMemoryDB() *memoryDB {
	return &memoryDB{
		tables: make(map[string]map[string]*lockRow),
	}
}

type memoryResult struct {
	rowsAffected int64
}

func (r memoryResult) LastInsertId() (int64, error) { return 0, nil }
func (r memoryResult) RowsAffected() (int64, error) { return r.rowsAffected, nil }

func (m *memoryDB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	q := strings.ToUpper(strings.TrimSpace(query))

	if strings.HasPrefix(q, "CREATE TABLE") {
		tableName := extractTableName(query)
		if _, ok := m.tables[tableName]; !ok {
			m.tables[tableName] = make(map[string]*lockRow)
		}
		return memoryResult{rowsAffected: 0}, nil
	}

	if strings.HasPrefix(q, "INSERT INTO") {
		tableName := extractTableName(query)
		tbl, ok := m.tables[tableName]
		if !ok {
			tbl = make(map[string]*lockRow)
			m.tables[tableName] = tbl
		}
		objID := args[0].(string)
		owner := args[1].(string)
		acquiredAt := args[2].(int64)
		expiresAt := args[3].(int64)

		if _, exists := tbl[objID]; exists {
			return nil, fmt.Errorf("duplicate key error: object_id '%s' already exists", objID)
		}

		tbl[objID] = &lockRow{
			objectID:   objID,
			owner:      owner,
			acquiredAt: acquiredAt,
			expiresAt:  expiresAt,
		}
		return memoryResult{rowsAffected: 1}, nil
	}

	if strings.HasPrefix(q, "UPDATE") {
		tableName := extractTableName(query)
		tbl, ok := m.tables[tableName]
		if !ok {
			return memoryResult{rowsAffected: 0}, nil
		}

		if strings.Contains(q, "WHERE OBJECT_ID = ? AND EXPIRES_AT < ?") {
			owner := args[0].(string)
			acquiredAt := args[1].(int64)
			expiresAt := args[2].(int64)
			objID := args[3].(string)
			nowLimit := args[4].(int64)

			row, exists := tbl[objID]
			if exists && row.expiresAt < nowLimit {
				row.owner = owner
				row.acquiredAt = acquiredAt
				row.expiresAt = expiresAt
				return memoryResult{rowsAffected: 1}, nil
			}
			return memoryResult{rowsAffected: 0}, nil
		}

		if strings.Contains(q, "WHERE OBJECT_ID = ? AND OWNER = ?") {
			expiresAt := args[0].(int64)
			objID := args[1].(string)
			owner := args[2].(string)

			row, exists := tbl[objID]
			if exists && row.owner == owner {
				row.expiresAt = expiresAt
				return memoryResult{rowsAffected: 1}, nil
			}
			return memoryResult{rowsAffected: 0}, nil
		}
	}

	if strings.HasPrefix(q, "DELETE FROM") {
		tableName := extractTableName(query)
		tbl, ok := m.tables[tableName]
		if !ok {
			return memoryResult{rowsAffected: 0}, nil
		}
		objID := args[0].(string)
		owner := args[1].(string)

		row, exists := tbl[objID]
		if exists && row.owner == owner {
			delete(tbl, objID)
			return memoryResult{rowsAffected: 1}, nil
		}
		return memoryResult{rowsAffected: 0}, nil
	}

	return memoryResult{rowsAffected: 0}, nil
}

func (m *memoryDB) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return nil
}

func (m *memoryDB) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return nil, nil
}

func extractTableName(query string) string {
	parts := strings.Fields(query)
	for i, part := range parts {
		upper := strings.ToUpper(part)
		if upper == "INTO" || upper == "FROM" || upper == "UPDATE" || upper == "EXISTS" {
			if i+1 < len(parts) {
				name := parts[i+1]
				name = strings.Trim(name, "();, ")
				return name
			}
		}
	}
	return "ocfl_object_lock"
}
