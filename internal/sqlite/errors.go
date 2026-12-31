package sqlite

import (
	"context"
	"errors"
	"syscall"

	"github.com/ncruces/go-sqlite3"
	ioerrors "gitlab.p0w.ru/adm/go-libs/go-ioerrors"
)

func fail(code ioerrors.Code) error {
	kind := ioerrors.KindAvailability
	switch code {
	case "EDB_INVALID_OPTIONS", "EDB_UNSAFE_PATH", "EDB_UNSUPPORTED_MODE", "EDB_UNSUPPORTED_FORMAT", "EDB_UNSUPPORTED_CAPABILITY":
		kind = ioerrors.KindValidation
	case "EDB_OWNED", "EDB_OWNERSHIP_UNAVAILABLE":
		kind = ioerrors.KindConflict
	}
	return ioerrors.New(code, "database operation rejected", ioerrors.WithKind(kind), ioerrors.WithPublicMessage("database operation rejected"))
}

// Preserve typed classification, never driver messages, SQL, payloads or paths.
func safeError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return ioerrors.Wrap(context.Canceled, ioerrors.CodeCancelled, "operation cancelled")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return ioerrors.Wrap(context.DeadlineExceeded, ioerrors.CodeDeadlineExceeded, "operation deadline exceeded")
	}
	if ioerrors.CodeOf(err) != ioerrors.CodeUnknown {
		return err
	}
	var ec sqlite3.ExtendedErrorCode
	if errors.As(err, &ec) {
		code := ioerrors.Code("EDB_SQLITE_FAILURE")
		switch sqlite3.ErrorCode(ec & 255) {
		case sqlite3.CONSTRAINT:
			return ioerrors.Wrap(ec, ioerrors.CodeConflict, "native constraint rejected", ioerrors.WithKind(ioerrors.KindConflict))
		case sqlite3.BUSY, sqlite3.LOCKED:
			code = "EDB_BUSY"
		case sqlite3.READONLY:
			code = "EDB_READ_ONLY"
		case sqlite3.CORRUPT, sqlite3.NOTADB:
			code = "EDB_INVALID_FORMAT"
		case sqlite3.FULL:
			code = "EDB_STORAGE_FULL"
		case sqlite3.IOERR:
			code = "EDB_STORAGE_IO"
		}
		return ioerrors.Wrap(ec, code, "sqlite operation failed", ioerrors.WithKind(ioerrors.KindAvailability))
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return ioerrors.Wrap(errno, "EDB_FILESYSTEM_FAILURE", "filesystem operation failed", ioerrors.WithKind(ioerrors.KindAvailability))
	}
	return fail("EDB_OPERATION_FAILED")
}

// SafeError preserves typed codes and redacts native details at controlled internal seams.
func SafeError(err error) error { return safeError(err) }
