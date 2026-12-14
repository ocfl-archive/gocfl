// Package ocfl provides high-level abstractions, factories, and orchestrated
// workflows for interacting with Oxford Common File Layout (OCFL) storage roots and objects.
//
// In addition to fine-grained modular components (StorageRoot, Object, Loader, Initializer,
// VersionWriter, Extractor), this package provides a high-level [Repository] facade.
// The [Repository] facade is inspired by the design of the original ocfl-java library
// (OcflRepository) and is intended as an optional, developer-friendly abstraction layer
// that encapsulates storage layout management, object lifecycle, transactional updates,
// streaming reads, concurrent validation, and lazy iteration.
package ocfl

import (
	"context"
	"io"
	"io/fs"
	"iter"
	"path"
	"runtime"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/lock"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/storageroot"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/v3/pkg/ocfllogger"
	"golang.org/x/sync/errgroup"
)

// VersionInfo encapsulates commit-level metadata when creating or updating an OCFL object version.
// If any fields are left empty during an update, sensible default fallback values are applied.
type VersionInfo struct {
	// Message is the human-readable commit message describing the changes in this version.
	// Defaults to "Auto-commit" if omitted.
	Message string

	// UserName is the name of the user or agent authoring this version.
	// Defaults to "gocfl" if omitted.
	UserName string

	// UserAddress is the URI or email address of the author (e.g. "mailto:alice@example.org").
	// Defaults to "gocfl@localhost" if omitted.
	UserAddress string
}

// ObjectUpdater is a fluent callback interface supplied to [Repository.UpdateObject].
// It provides high-level operations for staging additions, modifications, renames,
// and deletions of files within a new OCFL object version before committing.
type ObjectUpdater interface {
	// AddData adds in-memory raw byte content as a logical file at logicalPath.
	// If a file already exists at logicalPath in the staged version, it is overwritten.
	AddData(data []byte, logicalPath string) error

	// AddReader streams content from an [io.ReadCloser] into a logical file at logicalPath.
	// The reader is automatically closed when the operation completes or fails.
	AddReader(r io.ReadCloser, logicalPath string) error

	// AddFolder recursively walks the provided sourceFS filesystem and stages all files
	// into the object version, preserving their relative paths.
	AddFolder(sourceFS fs.FS) error

	// DeleteFile removes a file from the logical state of the new version.
	// Note: in accordance with OCFL immutability, previous versions retain historical copies.
	DeleteFile(logicalPath string) error

	// RenameFile moves or renames a logical file within the object's version state from
	// sourceLogicalPath to destLogicalPath.
	RenameFile(sourceLogicalPath, destLogicalPath string) error
}

// ObjectDetails provides structured summary information and metadata about an OCFL object.
type ObjectDetails struct {
	// ID is the unique identifier of the OCFL object.
	ID string

	// OCFLVersion is the OCFL specification version used by this object (e.g., v1.0, v1.1).
	OCFLVersion version.OCFLVersion

	// Head is the version number of the current HEAD version (e.g. "v1", "v2").
	Head *inventory.VersionNumber

	// DigestAlgorithm is the cryptographic digest algorithm used for the object inventory manifest (e.g. sha512).
	DigestAlgorithm checksum.DigestAlgorithm

	// Metadata contains detailed inventory metadata, version history, and fixity entries.
	Metadata *inventory.Metadata
}

// Repository provides a high-level developer experience facade for interacting with an
// OCFL Storage Root and its contained OCFL Objects.
//
// Design & Optional Use:
// The Repository facade is modeled after the ocfl-java (OcflRepository) client architecture.
// It is completely optional: developers requiring fine-grained control over internal extension
// hooks, raw inventory mutations, or manual factory lifecycles may continue using the lower-level
// [storageroot.StorageRoot] and [object.Object] APIs. For standard archival workflows, [Repository]
// significantly reduces boilerplate code and ensures transactional consistency.
//
// Thread Safety & Concurrency:
// Read operations can be safely executed concurrently. Write operations on distinct object IDs
// are safe when backed by concurrent-safe storage roots; updates to the same object ID should be
// serialized.
type Repository interface {
	io.Closer

	// ContainsObject checks whether an object with the given ID exists within the storage root.
	// Returns false if the object directory does not exist or contains no valid files.
	ContainsObject(ctx context.Context, id string) (bool, error)

	// DescribeObject retrieves summary structure details, HEAD version number, digest algorithm,
	// and version metadata for the specified object ID.
	// Requires a readable filesystem in the storage root.
	DescribeObject(ctx context.Context, id string) (*ObjectDetails, error)

	// PutObject ingests an entire directory tree from sourceFS as an object with the given ID.
	// If the object does not exist, it is initialized as v1; if it exists, a new version is created
	// containing the files from sourceFS.
	PutObject(ctx context.Context, id string, sourceFS fs.FS, info VersionInfo) error

	// UpdateObject executes a transactional modification on the specified object using a callback.
	// If the object does not exist, it is initialized automatically. Inside updateFn, callers can
	// add, replace, rename, or delete files via the [ObjectUpdater]. The changes are committed as a
	// new version when updateFn returns nil. If updateFn returns an error, changes are aborted.
	UpdateObject(ctx context.Context, id string, info VersionInfo, updateFn func(u ObjectUpdater) error) error

	// GetObject extracts the logical file tree of the specified version (or HEAD if ver is nil)
	// into the provided destination filesystem destFS.
	// Requires a readable filesystem in the storage root.
	GetObject(ctx context.Context, id string, destFS appendfs.FS, ver *inventory.VersionNumber) error

	// OpenFileReader opens a streaming [io.ReadCloser] for a single logical file within the object's
	// HEAD state. The returned reader must be closed by the caller to release underlying object resources.
	// Requires a readable filesystem in the storage root.
	OpenFileReader(ctx context.Context, id string, logicalPath string) (io.ReadCloser, error)

	// ListObjectIDs discovers and returns a slice of all object IDs stored within the storage root.
	// For large repositories with many objects, prefer [Repository.ObjectIDs] for lazy streaming.
	// Requires a readable filesystem in the storage root.
	ListObjectIDs(ctx context.Context) ([]string, error)

	// ObjectIDs returns a lazy Go iterator (iter.Seq2[string, error]) yielding object IDs as they are
	// discovered during filesystem traversal. Supports context cancellation.
	// Requires a readable filesystem in the storage root.
	ObjectIDs(ctx context.Context) iter.Seq2[string, error]

	// ValidateObject validates a single object against the OCFL specification rules and checksum fixity.
	// Requires a readable filesystem in the storage root.
	ValidateObject(ctx context.Context, id string) error

	// ValidateRepository validates the storage root structure and concurrently validates all contained
	// OCFL objects using a bounded worker pool.
	// Requires a readable filesystem in the storage root.
	ValidateRepository(ctx context.Context) error

	// PurgeObject permanently deletes the object directory and all its versions from the writable storage root.
	// Requires a writable storage root.
	PurgeObject(ctx context.Context, id string) error

	// StorageRoot returns the underlying [storageroot.StorageRoot] instance, allowing direct access
	// to lower-level storage root operations and extensions when needed.
	StorageRoot() storageroot.StorageRoot
}

// defaultObjectUpdater adapts [object.VersionWriter] to the [ObjectUpdater] interface.
type defaultObjectUpdater struct {
	writer object.VersionWriter
}

// AddData writes byte data to the logical path in the version writer.
func (u *defaultObjectUpdater) AddData(data []byte, logicalPath string) error {
	return u.writer.AddData(data, logicalPath, false, "", false, false)
}

// AddReader streams content from an io.ReadCloser into the version writer.
func (u *defaultObjectUpdater) AddReader(r io.ReadCloser, logicalPath string) error {
	_, err := u.writer.AddReader(r, []string{logicalPath}, "", false, false)
	return err
}

// AddFolder recursively adds all files from sourceFS into the version writer.
func (u *defaultObjectUpdater) AddFolder(sourceFS fs.FS) error {
	return u.writer.AddFolder(sourceFS, false, "")
}

// DeleteFile removes the logical path from the current version state.
func (u *defaultObjectUpdater) DeleteFile(logicalPath string) error {
	return u.writer.DeleteFile(logicalPath, "")
}

// RenameFile moves or renames a logical path within the version state.
func (u *defaultObjectUpdater) RenameFile(sourceLogicalPath, destLogicalPath string) error {
	return u.writer.RenameFile(sourceLogicalPath, destLogicalPath, "")
}

// defaultRepository is the standard implementation of the [Repository] facade.
type defaultRepository struct {
	sr     storageroot.StorageRoot
	logger ocfllogger.OCFLLogger
	lock   lock.ObjectLock
}

// RepositoryOption configures optional behavior and extensions for a [Repository] facade.
type RepositoryOption func(*defaultRepository)

// WithObjectLock configures an [lock.ObjectLock] (such as [lock.InMemoryObjectLock],
// [lock.DbObjectLock], or [lock.RedisObjectLock]) to serialize concurrent write operations
// on the same object ID.
func WithObjectLock(l lock.ObjectLock) RepositoryOption {
	return func(r *defaultRepository) {
		r.lock = l
	}
}

// NewRepository creates a new [Repository] facade wrapping an already initialized or loaded [storageroot.StorageRoot].
//
// Example:
//
//	repo := ocfl.NewRepository(sr, logger, ocfl.WithObjectLock(lock))
//	defer repo.Close()
func NewRepository(sr storageroot.StorageRoot, logger ocfllogger.OCFLLogger, opts ...RepositoryOption) Repository {
	r := &defaultRepository{
		sr:     sr,
		logger: logger,
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// NewRepositoryFromFS loads a StorageRoot from the provided filesystem fsys and returns a ready-to-use [Repository] facade.
// It automatically detects the OCFL version, initializes the extension manager, and loads the storage root layout.
//
// Example:
//
//	repo, err := ocfl.NewRepositoryFromFS(ctx, fsys, nil, logger, ocfl.WithObjectLock(lock))
//	if err != nil {
//	    log.Fatalf("failed to open OCFL repository: %v", err)
//	}
//	defer repo.Close()
func NewRepositoryFromFS(ctx context.Context, fsys fs.FS, extensionParams map[string]string, logger ocfllogger.OCFLLogger, opts ...RepositoryOption) (Repository, error) {
	sr, err := LoadStorageRoot(ctx, fsys, extensionParams, nil, logger)
	if err != nil {
		return nil, errors.Wrap(err, "cannot load storage root")
	}
	return NewRepository(sr, logger, opts...), nil
}

// ContainsObject checks if an object with the given ID exists within the repository.
func (r *defaultRepository) ContainsObject(ctx context.Context, id string) (bool, error) {
	return r.sr.ObjectExists(id)
}

// DescribeObject loads the object and extracts summary details, HEAD version number,
// digest algorithm, and inventory metadata.
func (r *defaultRepository) DescribeObject(ctx context.Context, id string) (*ObjectDetails, error) {
	if r.lock != nil {
		var details *ObjectDetails
		err := r.lock.DoInReadLock(ctx, id, func(ctx context.Context) error {
			var err error
			details, err = r.describeObjectInternal(ctx, id)
			return err
		})
		return details, err
	}
	return r.describeObjectInternal(ctx, id)
}

func (r *defaultRepository) describeObjectInternal(ctx context.Context, id string) (*ObjectDetails, error) {
	readFS := r.sr.GetReadFS()
	if readFS == nil {
		return nil, errors.New("cannot describe object: repository storage root has no readable filesystem")
	}
	folder, err := r.sr.IdToFolder(id)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot map id '%s' to folder", id)
	}
	objFS, err := fs.Sub(readFS, folder)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot sub fsys for object '%s'", id)
	}
	obj, err := LoadObject(ctx, objFS, nil, r.logger)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot load object '%s'", id)
	}
	defer func() { _ = obj.Close() }()

	inv := obj.GetInventory()
	ext := obj.GetExtractor()
	defer func() { _ = ext.Close() }()

	meta, err := ext.GetMetadata()
	if err != nil {
		return nil, errors.Wrapf(err, "cannot get metadata for object '%s'", id)
	}

	return &ObjectDetails{
		ID:              id,
		OCFLVersion:     obj.GetOCFLVersion(),
		Head:            inv.GetHead(),
		DigestAlgorithm: inv.GetDigestAlgorithm(),
		Metadata:        meta,
	}, nil
}

// PutObject ingests an entire filesystem tree from sourceFS as a complete object version.
func (r *defaultRepository) PutObject(ctx context.Context, id string, sourceFS fs.FS, info VersionInfo) error {
	return r.UpdateObject(ctx, id, info, func(u ObjectUpdater) error {
		return u.AddFolder(sourceFS)
	})
}

// UpdateObject executes a transactional modification callback on the object.
// If the object does not exist, it is initialized; otherwise its latest state is updated.
func (r *defaultRepository) UpdateObject(ctx context.Context, id string, info VersionInfo, updateFn func(u ObjectUpdater) error) error {
	if r.lock != nil {
		return r.lock.DoInWriteLock(ctx, id, func(ctx context.Context) error {
			return r.updateObjectInternal(ctx, id, info, updateFn)
		})
	}
	return r.updateObjectInternal(ctx, id, info, updateFn)
}

func (r *defaultRepository) updateObjectInternal(ctx context.Context, id string, info VersionInfo, updateFn func(u ObjectUpdater) error) error {
	if !r.sr.IsWriteable() {
		return errors.New("cannot update object: repository storage root is read-only")
	}

	folder, err := r.sr.IdToFolder(id)
	if err != nil {
		return errors.Wrapf(err, "cannot map id '%s' to folder", id)
	}

	writeFS := r.sr.GetWriteFS()
	objFS, closer, err := appendfs.Sub(writeFS, folder)
	if err != nil {
		return errors.Wrapf(err, "cannot sub fsys for object '%s' at '%s'", id, folder)
	}
	if closer != nil {
		defer func() { _ = closer.Close() }()
	}

	exists, err := r.sr.ObjectExists(id)
	if err != nil {
		return errors.Wrapf(err, "cannot check if object '%s' exists", id)
	}

	var obj object.Object
	if !exists {
		obj, err = InitObject(ctx, objFS, nil, r.sr.GetVersion(), id, r.sr.GetDigest(), nil, r.logger)
		if err != nil {
			return errors.Wrapf(err, "cannot init object '%s'", id)
		}
	} else {
		obj, err = LoadObject(ctx, objFS, nil, r.logger)
		if err != nil {
			return errors.Wrapf(err, "cannot load object '%s'", id)
		}
	}
	defer func() { _ = obj.Close() }()

	msg := info.Message
	if msg == "" {
		msg = "Auto-commit"
	}
	user := info.UserName
	if user == "" {
		user = "gocfl"
	}
	addr := info.UserAddress
	if addr == "" {
		addr = "gocfl@localhost"
	}

	vw, err := obj.StartUpdate(msg, user, addr, false)
	if err != nil {
		return errors.Wrapf(err, "cannot start update for object '%s'", id)
	}
	defer func() { _ = vw.Close() }()

	updater := &defaultObjectUpdater{writer: vw}
	if err := updateFn(updater); err != nil {
		return errors.Wrapf(err, "update callback failed for object '%s'", id)
	}

	if err := vw.Close(); err != nil {
		return errors.Wrapf(err, "cannot close and commit version writer for object '%s'", id)
	}

	r.sr.SetModified()
	return nil
}

// GetObject extracts the logical file tree of a version into destFS.
func (r *defaultRepository) GetObject(ctx context.Context, id string, destFS appendfs.FS, ver *inventory.VersionNumber) error {
	if r.lock != nil {
		return r.lock.DoInReadLock(ctx, id, func(ctx context.Context) error {
			return r.getObjectInternal(ctx, id, destFS, ver)
		})
	}
	return r.getObjectInternal(ctx, id, destFS, ver)
}

func (r *defaultRepository) getObjectInternal(ctx context.Context, id string, destFS appendfs.FS, ver *inventory.VersionNumber) error {
	readFS := r.sr.GetReadFS()
	if readFS == nil {
		return errors.New("cannot get object: repository storage root has no readable filesystem")
	}
	folder, err := r.sr.IdToFolder(id)
	if err != nil {
		return errors.Wrapf(err, "cannot map id '%s' to folder", id)
	}
	return Extract(ctx, readFS, destFS, folder, ver, false, "", r.logger)
}

// OpenFileReader opens a streaming read handle for a specific logical file in the object's HEAD state.
func (r *defaultRepository) OpenFileReader(ctx context.Context, id string, logicalPath string) (io.ReadCloser, error) {
	if r.lock != nil {
		unlock, err := r.lock.RLock(ctx, id)
		if err != nil {
			return nil, err
		}
		rc, err := r.openFileReaderInternal(ctx, id, logicalPath)
		if err != nil {
			_ = unlock()
			return nil, err
		}
		return &closableReader{
			ReadCloser: rc,
			onClose:    unlock,
		}, nil
	}
	return r.openFileReaderInternal(ctx, id, logicalPath)
}

func (r *defaultRepository) openFileReaderInternal(ctx context.Context, id string, logicalPath string) (io.ReadCloser, error) {
	readFS := r.sr.GetReadFS()
	if readFS == nil {
		return nil, errors.New("cannot open file reader: repository storage root has no readable filesystem")
	}
	folder, err := r.sr.IdToFolder(id)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot map id '%s' to folder", id)
	}
	objFS, err := fs.Sub(readFS, folder)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot sub fsys for object '%s'", id)
	}
	obj, err := LoadObject(ctx, objFS, nil, r.logger)
	if err != nil {
		return nil, errors.Wrapf(err, "cannot load object '%s'", id)
	}

	inv := obj.GetInventory()
	if inv == nil {
		_ = obj.Close()
		return nil, errors.Errorf("object '%s' has no inventory", id)
	}

	// Find internal physical path for the logical path
	var foundPath string
	cleanLogical := path.Clean(logicalPath)
	err = inv.IterateFiles(nil, func(internals, externals []string, digest string) error {
		for _, ext := range externals {
			if path.Clean(ext) == cleanLogical && len(internals) > 0 {
				foundPath = internals[0]
				return nil
			}
		}
		return nil
	})
	if err != nil {
		_ = obj.Close()
		return nil, errors.Wrapf(err, "failed to scan state files for '%s'", logicalPath)
	}

	if foundPath == "" {
		_ = obj.Close()
		return nil, errors.Errorf("file '%s' not found in HEAD state of object '%s'", logicalPath, id)
	}

	fp, err := objFS.Open(foundPath)
	if err != nil {
		_ = obj.Close()
		return nil, errors.Wrapf(err, "cannot open file '%s' at '%s'", logicalPath, foundPath)
	}

	return &closableReader{
		ReadCloser: fp,
		onClose: func() error {
			return obj.Close()
		},
	}, nil
}

// closableReader wraps an [io.ReadCloser] alongside an onClose hook (e.g. closing the underlying OCFL object).
type closableReader struct {
	io.ReadCloser
	onClose func() error
}

// Close closes the underlying reader and invokes the onClose hook, returning combined errors if any occur.
func (cr *closableReader) Close() error {
	return errors.Combine(cr.ReadCloser.Close(), cr.onClose())
}

// ObjectIDs returns an iterator sequence ([iter.Seq2]) that scans the storage root and yields object IDs lazily.
func (r *defaultRepository) ObjectIDs(ctx context.Context) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		readFS := r.sr.GetReadFS()
		if readFS == nil {
			yield("", errors.New("cannot list object IDs: repository storage root has no readable filesystem"))
			return
		}
		folders, err := findObjectFolders(ctx, readFS, ".")
		if err != nil {
			yield("", errors.Wrap(err, "cannot retrieve object folders"))
			return
		}

		for _, folder := range folders {
			if err := ctx.Err(); err != nil {
				yield("", err)
				return
			}
			objFS, err := fs.Sub(readFS, folder)
			if err != nil {
				r.logger.Warn().Msgf("cannot sub fsys for folder '%s': %v", folder, err)
				continue
			}
			obj, err := LoadObject(ctx, objFS, nil, r.logger)
			if err != nil {
				r.logger.Warn().Msgf("cannot load object at folder '%s': %v", folder, err)
				continue
			}
			var id string
			if inv := obj.GetInventory(); inv != nil {
				id = inv.GetID()
			}
			_ = obj.Close()
			if id != "" {
				if !yield(id, nil) {
					return
				}
			}
		}
	}
}

// ListObjectIDs discovers and collects all object IDs in the storage root into a slice.
func (r *defaultRepository) ListObjectIDs(ctx context.Context) ([]string, error) {
	var ids []string
	for id, err := range r.ObjectIDs(ctx) {
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// ValidateObject validates the given object against the OCFL specification.
func (r *defaultRepository) ValidateObject(ctx context.Context, id string) error {
	if r.lock != nil {
		return r.lock.DoInReadLock(ctx, id, func(ctx context.Context) error {
			return r.validateObjectInternal(ctx, id)
		})
	}
	return r.validateObjectInternal(ctx, id)
}

func (r *defaultRepository) validateObjectInternal(ctx context.Context, id string) error {
	readFS := r.sr.GetReadFS()
	if readFS == nil {
		return errors.New("cannot validate object: repository storage root has no readable filesystem")
	}
	folder, err := r.sr.IdToFolder(id)
	if err != nil {
		return errors.Wrapf(err, "cannot map id '%s' to folder", id)
	}
	objFS, err := fs.Sub(readFS, folder)
	if err != nil {
		return errors.Wrapf(err, "cannot sub fsys for object '%s'", id)
	}
	return ValidateObject(ctx, objFS, r.logger)
}

// ValidateRepository validates the storage root and concurrently validates all discovered objects.
func (r *defaultRepository) ValidateRepository(ctx context.Context) error {
	readFS := r.sr.GetReadFS()
	if readFS == nil {
		return errors.New("cannot validate repository: repository storage root has no readable filesystem")
	}
	if err := r.sr.Check(); err != nil {
		return errors.Wrap(err, "storage root check failed")
	}
	folders, err := findObjectFolders(ctx, readFS, ".")
	if err != nil {
		return errors.Wrap(err, "cannot list object folders")
	}

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(runtime.GOMAXPROCS(0) * 2)

	for _, folder := range folders {
		g.Go(func() error {
			objFS, err := fs.Sub(readFS, folder)
			if err != nil {
				return errors.Wrapf(err, "cannot sub fsys for folder '%s'", folder)
			}
			if err := ValidateObject(gctx, objFS, r.logger); err != nil {
				return errors.Wrapf(err, "validation failed for object at '%s'", folder)
			}
			return nil
		})
	}

	return g.Wait()
}

// findObjectFolders recursively discovers all directories ending in an OCFL object declaration.
func findObjectFolders(ctx context.Context, fsys fs.FS, currentPath string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(fsys, currentPath)
	if err != nil {
		return nil, err
	}
	var hasFile bool
	var subDirs []string
	for _, entry := range entries {
		name := entry.Name()
		if name == "." || name == ".." || name == "" {
			continue
		}
		if entry.IsDir() {
			if (currentPath == "." || currentPath == "") && name == "extensions" {
				continue
			}
			subDirs = append(subDirs, name)
		} else {
			hasFile = true
		}
	}

	if hasFile && currentPath != "." && currentPath != "" {
		return []string{currentPath}, nil
	}

	var results []string
	for _, subDir := range subDirs {
		var nextPath string
		if currentPath == "." || currentPath == "" {
			nextPath = subDir
		} else {
			nextPath = path.Join(currentPath, subDir)
		}
		folders, err := findObjectFolders(ctx, fsys, nextPath)
		if err != nil {
			return nil, err
		}
		results = append(results, folders...)
	}
	return results, nil
}

// PurgeObject permanently deletes the object directory and all its files from the storage root.
func (r *defaultRepository) PurgeObject(ctx context.Context, id string) error {
	if r.lock != nil {
		return r.lock.DoInWriteLock(ctx, id, func(ctx context.Context) error {
			return r.purgeObjectInternal(ctx, id)
		})
	}
	return r.purgeObjectInternal(ctx, id)
}

func (r *defaultRepository) purgeObjectInternal(ctx context.Context, id string) error {
	if !r.sr.IsWriteable() {
		return errors.New("cannot purge object: repository storage root is read-only")
	}
	folder, err := r.sr.IdToFolder(id)
	if err != nil {
		return errors.Wrapf(err, "cannot map id '%s' to folder", id)
	}
	writeFS := r.sr.GetWriteFS()
	if err := removeRecursive(ctx, writeFS, folder); err != nil {
		return errors.Wrapf(err, "failed to delete object folder '%s'", folder)
	}
	r.sr.SetModified()
	return nil
}

// removeRecursive walks the directory bottom-up and removes files and subdirectories.
func removeRecursive(ctx context.Context, fsys fs.FS, dir string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		// If dir doesn't exist, nothing to purge
		return nil
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		sub := path.Join(dir, entry.Name())
		if entry.IsDir() {
			if err := removeRecursive(ctx, fsys, sub); err != nil {
				return err
			}
		} else {
			if err := writefs.Remove(fsys, sub); err != nil {
				return err
			}
		}
	}
	return writefs.Remove(fsys, dir)
}

// StorageRoot returns the underlying [storageroot.StorageRoot].
func (r *defaultRepository) StorageRoot() storageroot.StorageRoot {
	return r.sr
}

// Close closes the underlying storage root and terminates any extension or lock managers.
func (r *defaultRepository) Close() error {
	var lockErr error
	if r.lock != nil {
		lockErr = r.lock.Close()
	}
	srErr := r.sr.Close()
	return errors.Combine(lockErr, srErr)
}
