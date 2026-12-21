package dbutil

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestTranslate(t *testing.T) {
	t.Parallel()
	otherErr := errors.New("connection refused")

	testcases := []struct {
		name        string
		err         error
		expectedErr error
	}{
		{name: "nil", err: nil, expectedErr: nil},
		{name: "duplicated key", err: gorm.ErrDuplicatedKey, expectedErr: ErrAlreadyExists},
		{name: "foreign key", err: gorm.ErrForeignKeyViolated, expectedErr: ErrForeignKeyViolated},
		{name: "check constraint", err: gorm.ErrCheckConstraintViolated, expectedErr: ErrInvalidInput},
		{name: "not null violation", err: &pgconn.PgError{Code: "23502"}, expectedErr: ErrInvalidInput},
		{name: "string too long", err: &pgconn.PgError{Code: "22001"}, expectedErr: ErrInvalidInput},
		{name: "other pg error is unchanged", err: &pgconn.PgError{Code: "42P01"}, expectedErr: &pgconn.PgError{Code: "42P01"}},
		{name: "unknown error is unchanged", err: otherErr, expectedErr: otherErr},
		{name: "check constraint", err: gorm.ErrRecordNotFound, expectedErr: ErrNotFound},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			actual := Translate(tc.err, nil)
			if tc.expectedErr == nil {
				assert.NoError(t, actual)
				return
			}
			if pgErr, ok := errors.AsType[*pgconn.PgError](tc.expectedErr); ok {
				var got *pgconn.PgError
				assert.ErrorAs(t, actual, &got)
				assert.Equal(t, pgErr.Code, got.Code)
				assert.NotErrorIs(t, actual, ErrInvalidInput)
				return
			}
			assert.ErrorIs(t, actual, tc.expectedErr)
		})
	}
}

func TestTranslate_DuplicatedField(t *testing.T) {
	t.Parallel()
	uniqueFields := map[string]string{"uni_bookmarks_code": "Code"}

	testcases := []struct {
		name          string
		constraint    string
		expectedField string
	}{
		{name: "known constraint", constraint: "uni_bookmarks_code", expectedField: "Code"},
		{name: "unknown constraint", constraint: "bookmarks_pkey"},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			pgErr := &pgconn.PgError{Code: "23505", ConstraintName: tc.constraint}
			err := Translate(fmt.Errorf("%w: %w", gorm.ErrDuplicatedKey, pgErr), uniqueFields)

			assert.ErrorIs(t, err, ErrAlreadyExists)
			dupErr, ok := errors.AsType[*DuplicateError](err)
			assert.Equal(t, tc.expectedField != "", ok)
			if ok {
				assert.Equal(t, tc.expectedField, dupErr.Field)
			}
		})
	}
}
