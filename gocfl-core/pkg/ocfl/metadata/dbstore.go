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

package metadata

import (
	"context"
	"database/sql"
	"fmt"
	"iter"
	"regexp"
	"sync"
	"time"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

var validTableRegex = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// DBTX is the common database interface satisfied by [*sql.DB], [*sql.Tx], and [*sql.Conn].
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// DbOption configures a [DbMetadataStore] instance.
type DbOption func(*DbMetadataStore)

// WithTableName sets the database table name used to store object metadata.
// Defaults to "ocfl_object_metadata".
func WithTableName(name string) DbOption {
	return func(s *DbMetadataStore) {
		if name != "" && validTableRegex.MatchString(name) {
			s.tableName = name
		}
	}
}

// WithAutoCreateTable enables or disables automatic creation of the metadata table on first use.
// Defaults to true.
func WithAutoCreateTable(auto bool) DbOption {
	return func(s *DbMetadataStore) {
		s.autoCreateTable = auto
	}
}

// WithLogger sets the optional logger for diagnostic messages.
func WithLogger(logger ocfllogger.OCFLLogger) DbOption {
	return func(s *DbMetadataStore) {
		s.logger = logger
	}
}

// DbMetadataStore is a relational database implementation of [ObjectMetadataStore].
// It is compatible with SQLite, PostgreSQL, and MySQL/MariaDB and enables O(1) lookups
// and memory-efficient streaming of millions of OCFL objects.
type DbMetadataStore struct {
	db              DBTX
	tableName       string
	autoCreateTable bool
	logger          ocfllogger.OCFLLogger

	mu           sync.Mutex
	tableChecked bool
	closed       bool
}

// NewDbStore creates a new database-backed [ObjectMetadataStore].
func NewDbStore(db DBTX, opts ...DbOption) *DbMetadataStore {
	s := &DbMetadataStore{
		db:              db,
		tableName:       "ocfl_object_metadata",
		autoCreateTable: true,
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}

// EnsureTable creates the object metadata table if it does not already exist.
func (s *DbMetadataStore) EnsureTable(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.tableChecked {
		return nil
	}

	query := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
		object_id VARCHAR(1024) NOT NULL PRIMARY KEY,
		head_version VARCHAR(64) NOT NULL,
		ocfl_version VARCHAR(32) NOT NULL,
		inventory_digest VARCHAR(256) NOT NULL,
		digest_algorithm VARCHAR(64) NOT NULL,
		storage_path TEXT,
		last_modified BIGINT NOT NULL
	)`, s.tableName)

	if _, err := s.db.ExecContext(ctx, query); err != nil {
		return errors.Wrapf(err, "failed to ensure metadata table '%s'", s.tableName)
	}

	s.tableChecked = true
	return nil
}

func (s *DbMetadataStore) checkReady(ctx context.Context) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return ErrStoreClosed
	}
	auto := s.autoCreateTable && !s.tableChecked
	s.mu.Unlock()

	if auto {
		if err := s.EnsureTable(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Get retrieves the indexed metadata for objectID.
func (s *DbMetadataStore) Get(ctx context.Context, objectID string) (*ObjectMetadata, bool, error) {
	if objectID == "" {
		return nil, false, ErrInvalidObjectID
	}
	if err := s.checkReady(ctx); err != nil {
		return nil, false, err
	}

	query := fmt.Sprintf("SELECT head_version, ocfl_version, inventory_digest, digest_algorithm, storage_path, last_modified FROM %s WHERE object_id = ?", s.tableName)
	row := s.db.QueryRowContext(ctx, query, objectID)

	var headStr, ocflVerStr, invDigest, digestAlg, storagePath string
	var lastModifiedUnix int64

	err := row.Scan(&headStr, &ocflVerStr, &invDigest, &digestAlg, &storagePath, &lastModifiedUnix)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, errors.Wrapf(err, "failed to query metadata for object '%s'", objectID)
	}

	meta := &ObjectMetadata{
		ObjectID:        objectID,
		HeadVersion:     inventory.NewVersionNumber().WithString(headStr),
		OCFLVersion:     version.OCFLVersion(ocflVerStr),
		InventoryDigest: invDigest,
		DigestAlgorithm: checksum.DigestAlgorithm(digestAlg),
		StoragePath:     storagePath,
		LastModified:    time.UnixMilli(lastModifiedUnix),
	}

	return meta, true, nil
}

// Put inserts or updates the metadata entry for an object.
func (s *DbMetadataStore) Put(ctx context.Context, meta *ObjectMetadata) error {
	if meta == nil {
		return ErrNilMetadata
	}
	if meta.ObjectID == "" {
		return ErrInvalidObjectID
	}
	if err := s.checkReady(ctx); err != nil {
		return err
	}

	headStr := ""
	if meta.HeadVersion != nil {
		headStr = meta.HeadVersion.String()
	}
	lastMod := meta.LastModified.UnixMilli()

	// 1. Try to UPDATE first
	updateQuery := fmt.Sprintf("UPDATE %s SET head_version = ?, ocfl_version = ?, inventory_digest = ?, digest_algorithm = ?, storage_path = ?, last_modified = ? WHERE object_id = ?", s.tableName)
	res, err := s.db.ExecContext(ctx, updateQuery, headStr, string(meta.OCFLVersion), meta.InventoryDigest, string(meta.DigestAlgorithm), meta.StoragePath, lastMod, meta.ObjectID)
	if err == nil {
		rows, rowsErr := res.RowsAffected()
		if rowsErr == nil && rows > 0 {
			return nil
		}
	}

	// 2. If row not found, INSERT
	insertQuery := fmt.Sprintf("INSERT INTO %s (object_id, head_version, ocfl_version, inventory_digest, digest_algorithm, storage_path, last_modified) VALUES (?, ?, ?, ?, ?, ?, ?)", s.tableName)
	_, err = s.db.ExecContext(ctx, insertQuery, meta.ObjectID, headStr, string(meta.OCFLVersion), meta.InventoryDigest, string(meta.DigestAlgorithm), meta.StoragePath, lastMod)
	if err != nil {
		// Retry UPDATE once in case of a race condition on INSERT
		_, updateErr := s.db.ExecContext(ctx, updateQuery, headStr, string(meta.OCFLVersion), meta.InventoryDigest, string(meta.DigestAlgorithm), meta.StoragePath, lastMod, meta.ObjectID)
		if updateErr != nil {
			return errors.Wrapf(err, "failed to insert or update metadata for object '%s'", meta.ObjectID)
		}
	}

	return nil
}

// Delete removes the indexed metadata entry for objectID.
func (s *DbMetadataStore) Delete(ctx context.Context, objectID string) error {
	if objectID == "" {
		return ErrInvalidObjectID
	}
	if err := s.checkReady(ctx); err != nil {
		return err
	}

	query := fmt.Sprintf("DELETE FROM %s WHERE object_id = ?", s.tableName)
	if _, err := s.db.ExecContext(ctx, query, objectID); err != nil {
		return errors.Wrapf(err, "failed to delete metadata for object '%s'", objectID)
	}

	return nil
}

// Contains checks if objectID exists in the index in O(1) time.
func (s *DbMetadataStore) Contains(ctx context.Context, objectID string) (bool, error) {
	if objectID == "" {
		return false, ErrInvalidObjectID
	}
	if err := s.checkReady(ctx); err != nil {
		return false, err
	}

	query := fmt.Sprintf("SELECT 1 FROM %s WHERE object_id = ?", s.tableName)
	var dummy int
	err := s.db.QueryRowContext(ctx, query, objectID).Scan(&dummy)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, errors.Wrapf(err, "failed to check existence for object '%s'", objectID)
	}

	return true, nil
}

// IterObjectIDs returns a Go 1.23+ sequence iterator for streaming all indexed object IDs lazily.
func (s *DbMetadataStore) IterObjectIDs(ctx context.Context) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		if err := s.checkReady(ctx); err != nil {
			yield("", err)
			return
		}

		query := fmt.Sprintf("SELECT object_id FROM %s ORDER BY object_id ASC", s.tableName)
		rows, err := s.db.QueryContext(ctx, query)
		if err != nil {
			yield("", errors.Wrap(err, "failed to query object IDs"))
			return
		}
		defer func() { _ = rows.Close() }()

		for rows.Next() {
			select {
			case <-ctx.Done():
				yield("", ctx.Err())
				return
			default:
				var objID string
				if scanErr := rows.Scan(&objID); scanErr != nil {
					yield("", errors.Wrap(scanErr, "failed to scan object ID row"))
					return
				}
				if !yield(objID, nil) {
					return
				}
			}
		}

		if err := rows.Err(); err != nil {
			yield("", errors.Wrap(err, "error during object ID iteration"))
		}
	}
}

// Count returns the total number of indexed objects.
func (s *DbMetadataStore) Count(ctx context.Context) (int64, error) {
	if err := s.checkReady(ctx); err != nil {
		return 0, err
	}

	query := fmt.Sprintf("SELECT COUNT(*) FROM %s", s.tableName)
	var count int64
	if err := s.db.QueryRowContext(ctx, query).Scan(&count); err != nil {
		return 0, errors.Wrap(err, "failed to count metadata rows")
	}

	return count, nil
}

// Close marks the database metadata store as closed.
func (s *DbMetadataStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.closed = true
	return nil
}

var _ ObjectMetadataStore = (*DbMetadataStore)(nil)
