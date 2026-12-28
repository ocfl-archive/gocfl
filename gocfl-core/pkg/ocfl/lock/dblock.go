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

package lock

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"math/big"
	"os"
	"regexp"
	"sync"
	"time"

	"emperror.dev/errors"
	"github.com/google/uuid"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

var validTableRegex = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// DBTX is the common database interface satisfied by [*sql.DB], [*sql.Tx], and [*sql.Conn].
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// DbOption configures a [DbObjectLock] instance.
type DbOption func(*DbObjectLock)

// WithTableName sets the database table name used to store object lock leases.
// Defaults to "ocfl_object_lock".
func WithTableName(name string) DbOption {
	return func(l *DbObjectLock) {
		if name != "" && validTableRegex.MatchString(name) {
			l.tableName = name
		}
	}
}

// WithLockTTL sets the expiration lease duration for acquired locks.
// If a cluster node holding a lock crashes without releasing it, the lock will
// automatically expire after this duration and can be re-acquired by surviving nodes.
// Defaults to 30 seconds.
func WithLockTTL(ttl time.Duration) DbOption {
	return func(l *DbObjectLock) {
		if ttl > 0 {
			l.lockTTL = ttl
		}
	}
}

// WithHeartbeatInterval sets the frequency at which active lock leases are renewed in the database.
// Defaults to 10 seconds.
func WithHeartbeatInterval(interval time.Duration) DbOption {
	return func(l *DbObjectLock) {
		if interval > 0 {
			l.heartbeatInterval = interval
		}
	}
}

// WithRetryInterval sets the minimum and maximum backoff polling intervals when waiting to acquire a lock.
// Defaults to 50ms min and 250ms max.
func WithRetryInterval(minInterval, maxInterval time.Duration) DbOption {
	return func(l *DbObjectLock) {
		if minInterval > 0 {
			l.minRetry = minInterval
		}
		if maxInterval >= l.minRetry {
			l.maxRetry = maxInterval
		}
	}
}

// WithOwnerID sets a custom unique identifier representing the lock holder (e.g. node UUID or pod name).
// Defaults to an automatically generated UUID combined with the local hostname and PID.
func WithOwnerID(ownerID string) DbOption {
	return func(l *DbObjectLock) {
		if ownerID != "" {
			l.ownerID = ownerID
		}
	}
}

// WithAutoCreateTable enables or disables automatic creation of the lock table on first use.
// Defaults to true.
func WithAutoCreateTable(auto bool) DbOption {
	return func(l *DbObjectLock) {
		l.autoCreateTable = auto
	}
}

// WithLocalLock enables or disables two-tier locking (in-memory + database).
// When enabled, concurrent goroutines within the same process synchronize locally
// before querying the database, significantly reducing database contention and roundtrips.
// Defaults to true.
func WithLocalLock(enabled bool) DbOption {
	return func(l *DbObjectLock) {
		l.useLocalLock = enabled
	}
}

// WithLogger sets the optional logger for diagnostic messages and lock events.
func WithLogger(logger ocfllogger.OCFLLogger) DbOption {
	return func(l *DbObjectLock) {
		l.logger = logger
	}
}

// DbObjectLock is a distributed database-backed implementation of [ObjectLock].
// It coordinates exclusive access to OCFL objects across multiple application instances,
// containers, or Kubernetes pods accessing a shared OCFL storage root.
//
// Key Features:
//   - Database Portability: Compatible with PostgreSQL, MariaDB/MySQL, SQLite, etc.
//   - TTL Leases: Automatic recovery from node crashes without manual dead-lock intervention.
//   - Background Heartbeats: Continuously extends lease expiration for long-running transactions.
//   - Two-Tier Concurrency: Combines in-process locking with distributed DB coordination for optimal throughput.
type DbObjectLock struct {
	db                DBTX
	tableName         string
	lockTTL           time.Duration
	heartbeatInterval time.Duration
	minRetry          time.Duration
	maxRetry          time.Duration
	ownerID           string
	autoCreateTable   bool
	useLocalLock      bool
	localLock         *InMemoryObjectLock
	logger            ocfllogger.OCFLLogger

	mu           sync.Mutex
	tableChecked bool
	closed       bool
	activeLocks  map[string]context.CancelFunc
}

// NewDbObjectLock creates a new distributed database object lock manager using the provided database connection.
func NewDbObjectLock(db DBTX, opts ...DbOption) *DbObjectLock {
	hostname, _ := os.Hostname()
	defaultOwner := fmt.Sprintf("%s-%d-%s", hostname, os.Getpid(), uuid.NewString())

	l := &DbObjectLock{
		db:                db,
		tableName:         "ocfl_object_lock",
		lockTTL:           30 * time.Second,
		heartbeatInterval: 10 * time.Second,
		minRetry:          50 * time.Millisecond,
		maxRetry:          250 * time.Millisecond,
		ownerID:           defaultOwner,
		autoCreateTable:   true,
		useLocalLock:      true,
		localLock:         NewInMemoryObjectLock(),
		activeLocks:       make(map[string]context.CancelFunc),
	}

	for _, opt := range opts {
		opt(l)
	}

	return l
}

// EnsureTable creates the lock coordination table if it does not already exist.
func (d *DbObjectLock) EnsureTable(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.tableChecked {
		return nil
	}

	createTableQuery := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
		object_id VARCHAR(255) NOT NULL PRIMARY KEY,
		owner VARCHAR(255) NOT NULL,
		acquired_at BIGINT NOT NULL,
		expires_at BIGINT NOT NULL
	)`, d.tableName)

	_, err := d.db.ExecContext(ctx, createTableQuery)
	if err != nil {
		return errors.Wrapf(err, "failed to ensure lock table '%s'", d.tableName)
	}

	d.tableChecked = true
	return nil
}

func (d *DbObjectLock) randomDelay() time.Duration {
	if d.maxRetry <= d.minRetry {
		return d.minRetry
	}
	diff := d.maxRetry - d.minRetry
	n, err := rand.Int(rand.Reader, big.NewInt(int64(diff)))
	if err != nil {
		return d.minRetry
	}
	return d.minRetry + time.Duration(n.Int64())
}

func (d *DbObjectLock) tryAcquireDB(ctx context.Context, objectID string, now, expires int64) (bool, error) {
	// 1. Try to INSERT new lock entry
	insertQuery := fmt.Sprintf("INSERT INTO %s (object_id, owner, acquired_at, expires_at) VALUES (?, ?, ?, ?)", d.tableName)
	_, err := d.db.ExecContext(ctx, insertQuery, objectID, d.ownerID, now, expires)
	if err == nil {
		return true, nil
	}

	// 2. If INSERT failed (duplicate key), check if existing lock is expired and steal it
	updateQuery := fmt.Sprintf("UPDATE %s SET owner = ?, acquired_at = ?, expires_at = ? WHERE object_id = ? AND expires_at < ?", d.tableName)
	res, err := d.db.ExecContext(ctx, updateQuery, d.ownerID, now, expires, objectID, now)
	if err == nil {
		rows, rowsErr := res.RowsAffected()
		if rowsErr == nil && rows > 0 {
			return true, nil
		}
	}

	return false, nil
}

func (d *DbObjectLock) startHeartbeat(ctx context.Context, objectID string) {
	ticker := time.NewTicker(d.heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			newExpires := time.Now().UnixMilli() + d.lockTTL.Milliseconds()
			updateQuery := fmt.Sprintf("UPDATE %s SET expires_at = ? WHERE object_id = ? AND owner = ?", d.tableName)
			_, _ = d.db.ExecContext(ctx, updateQuery, newExpires, objectID, d.ownerID)
		}
	}
}

func (d *DbObjectLock) releaseDbLock(objectID string) error {
	deleteQuery := fmt.Sprintf("DELETE FROM %s WHERE object_id = ? AND owner = ?", d.tableName)
	_, err := d.db.ExecContext(context.Background(), deleteQuery, objectID, d.ownerID)
	return err
}

// Lock acquires an exclusive write lock for objectID, blocking until acquired or ctx is cancelled.
func (d *DbObjectLock) Lock(ctx context.Context, objectID string) (UnlockFunc, error) {
	if objectID == "" {
		return nil, ErrInvalidObjectID
	}

	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return nil, ErrClosed
	}
	d.mu.Unlock()

	var localUnlock UnlockFunc
	if d.useLocalLock && d.localLock != nil {
		var err error
		localUnlock, err = d.localLock.Lock(ctx, objectID)
		if err != nil {
			return nil, err
		}
	}

	if d.autoCreateTable && !d.tableChecked {
		if err := d.EnsureTable(ctx); err != nil {
			if localUnlock != nil {
				_ = localUnlock()
			}
			return nil, err
		}
	}

	for {
		if err := ctx.Err(); err != nil {
			if localUnlock != nil {
				_ = localUnlock()
			}
			return nil, err
		}

		now := time.Now().UnixMilli()
		expires := now + d.lockTTL.Milliseconds()

		acquired, err := d.tryAcquireDB(ctx, objectID, now, expires)
		if err != nil {
			if localUnlock != nil {
				_ = localUnlock()
			}
			return nil, err
		}

		if acquired {
			hbCtx, hbCancel := context.WithCancel(context.Background())
			d.mu.Lock()
			d.activeLocks[objectID] = hbCancel
			d.mu.Unlock()

			go d.startHeartbeat(hbCtx, objectID)

			var once sync.Once
			return func() error {
				var finalErr error
				once.Do(func() {
					hbCancel()
					d.mu.Lock()
					delete(d.activeLocks, objectID)
					d.mu.Unlock()

					dbErr := d.releaseDbLock(objectID)
					var locErr error
					if localUnlock != nil {
						locErr = localUnlock()
					}
					finalErr = errors.Combine(dbErr, locErr)
				})
				return finalErr
			}, nil
		}

		delay := d.randomDelay()
		select {
		case <-ctx.Done():
			if localUnlock != nil {
				_ = localUnlock()
			}
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
}

// TryLock attempts to acquire an exclusive write lock for objectID without blocking.
func (d *DbObjectLock) TryLock(ctx context.Context, objectID string) (UnlockFunc, bool, error) {
	if objectID == "" {
		return nil, false, ErrInvalidObjectID
	}

	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return nil, false, ErrClosed
	}
	d.mu.Unlock()

	var localUnlock UnlockFunc
	if d.useLocalLock && d.localLock != nil {
		var acquired bool
		var err error
		localUnlock, acquired, err = d.localLock.TryLock(ctx, objectID)
		if err != nil {
			return nil, false, err
		}
		if !acquired {
			return nil, false, nil
		}
	}

	if d.autoCreateTable && !d.tableChecked {
		if err := d.EnsureTable(ctx); err != nil {
			if localUnlock != nil {
				_ = localUnlock()
			}
			return nil, false, err
		}
	}

	now := time.Now().UnixMilli()
	expires := now + d.lockTTL.Milliseconds()

	acquired, err := d.tryAcquireDB(ctx, objectID, now, expires)
	if err != nil {
		if localUnlock != nil {
			_ = localUnlock()
		}
		return nil, false, err
	}

	if !acquired {
		if localUnlock != nil {
			_ = localUnlock()
		}
		return nil, false, nil
	}

	hbCtx, hbCancel := context.WithCancel(context.Background())
	d.mu.Lock()
	d.activeLocks[objectID] = hbCancel
	d.mu.Unlock()

	go d.startHeartbeat(hbCtx, objectID)

	var once sync.Once
	return func() error {
		var finalErr error
		once.Do(func() {
			hbCancel()
			d.mu.Lock()
			delete(d.activeLocks, objectID)
			d.mu.Unlock()

			dbErr := d.releaseDbLock(objectID)
			var locErr error
			if localUnlock != nil {
				locErr = localUnlock()
			}
			finalErr = errors.Combine(dbErr, locErr)
		})
		return finalErr
	}, true, nil
}

// RLock acquires a shared read lock for objectID.
func (d *DbObjectLock) RLock(ctx context.Context, objectID string) (UnlockFunc, error) {
	if objectID == "" {
		return nil, ErrInvalidObjectID
	}

	if d.useLocalLock && d.localLock != nil {
		return d.localLock.RLock(ctx, objectID)
	}

	// In the absence of local lock, acquire exclusive DB lock as safe fallback
	return d.Lock(ctx, objectID)
}

// TryRLock attempts to acquire a shared read lock for objectID without blocking.
func (d *DbObjectLock) TryRLock(ctx context.Context, objectID string) (UnlockFunc, bool, error) {
	if objectID == "" {
		return nil, false, ErrInvalidObjectID
	}

	if d.useLocalLock && d.localLock != nil {
		return d.localLock.TryRLock(ctx, objectID)
	}

	return d.TryLock(ctx, objectID)
}

// DoInWriteLock acquires an exclusive write lock for objectID, executes fn, and releases the lock.
func (d *DbObjectLock) DoInWriteLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error {
	unlock, err := d.Lock(ctx, objectID)
	if err != nil {
		return err
	}
	defer func() { _ = unlock() }()
	return fn(ctx)
}

// DoInReadLock acquires a shared read lock for objectID, executes fn, and releases the lock.
func (d *DbObjectLock) DoInReadLock(ctx context.Context, objectID string, fn func(ctx context.Context) error) error {
	unlock, err := d.RLock(ctx, objectID)
	if err != nil {
		return err
	}
	defer func() { _ = unlock() }()
	return fn(ctx)
}

// Close releases all active heartbeats and closes associated resources.
func (d *DbObjectLock) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.closed = true
	for _, cancel := range d.activeLocks {
		cancel()
	}
	d.activeLocks = make(map[string]context.CancelFunc)

	if d.localLock != nil {
		_ = d.localLock.Close()
	}
	return nil
}

func generateRandomToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
