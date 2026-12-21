package dbutil

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

// PostgreSQL error codes gorm does not translate on its own,
// see https://www.postgresql.org/docs/current/errcodes-appendix.html.
const (
	pgNotNullViolation = "23502"
	pgStringTooLong    = "22001"
)

// Translate maps a database error to a sentinel error; unrecognized errors are returned
// unchanged. A missing record maps to ErrNotFound. uniqueFields maps the caller's unique
// constraint names to field names, a match adds a DuplicateError. It may be nil.
func Translate(err error, uniqueFields map[string]string) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("%w: %w", ErrNotFound, err)
	}

	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return fmt.Errorf("%w: %w", ErrForeignKeyViolated, err)
	}

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		if field, ok := uniqueFields[constraintName(err)]; ok {
			return fmt.Errorf("%w: %w", &DuplicateError{Field: field}, err)
		}
		return fmt.Errorf("%w: %w", ErrAlreadyExists, err)
	}
	if errors.Is(err, gorm.ErrCheckConstraintViolated) {
		return fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case pgNotNullViolation, pgStringTooLong:
			return fmt.Errorf("%w: %w", ErrInvalidInput, err)
		}
	}

	return err
}

// constraintName returns the name of the violated constraint, or "" if err carries none.
func constraintName(err error) string {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pgErr.ConstraintName
	}
	return ""
}
