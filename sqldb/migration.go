package sqldb

import (
	"errors"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"gorm.io/gorm"
)

// CreateMigrator builds a golang-migrate instance backed by the given GORM Postgres connection.
func CreateMigrator(db *gorm.DB) (*migrate.Migrate, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	driver, err := postgres.WithInstance(sqlDB, &postgres.Config{})
	if err != nil {
		return nil, err
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"postgres", driver)
	if err != nil {
		return nil, err
	}
	return m, nil
}

// MigrateUp applies all pending migrations.
func MigrateUp(db *gorm.DB) error {
	m, err := CreateMigrator(db)
	if err != nil {
		return err
	}
	return ignoreNoChange(m.Up())
}

// MigrateDown reverts all applied migrations.
func MigrateDown(db *gorm.DB) error {
	m, err := CreateMigrator(db)
	if err != nil {
		return err
	}
	return ignoreNoChange(m.Down())
}

// MigrateStep applies (positive) or reverts (negative) the given number of migrations.
func MigrateStep(db *gorm.DB, step int) error {
	m, err := CreateMigrator(db)
	if err != nil {
		return err
	}
	return ignoreNoChange(m.Steps(step))
}

// ignoreNoChange treats migrate.ErrNoChange (nothing to apply) as success.
func ignoreNoChange(err error) error {
	if errors.Is(err, migrate.ErrNoChange) {
		return nil
	}
	return err
}
