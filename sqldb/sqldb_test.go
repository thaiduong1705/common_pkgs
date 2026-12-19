package sqldb

import (
	"errors"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/stretchr/testify/assert"
)

func TestNewConfig(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		cfg, err := newConfig("TESTDB")
		assert.NoError(t, err)
		assert.Equal(t, "localhost", cfg.Host)
		assert.Equal(t, "postgres", cfg.User)
		assert.Equal(t, "5432", cfg.Port)
	})

	t.Run("from env", func(t *testing.T) {
		t.Setenv("TESTDB_DB_HOST", "db")
		t.Setenv("TESTDB_DB_USER", "me")
		t.Setenv("TESTDB_DB_PASSWORD", "pw")
		t.Setenv("TESTDB_DB_NAME", "bookmarks")
		t.Setenv("TESTDB_DB_PORT", "5433")
		cfg, err := newConfig("TESTDB")
		assert.NoError(t, err)
		assert.Equal(t, "host=db user=me password=pw dbname=bookmarks port=5433 sslmode=disable TimeZone=Asia/Ho_Chi_Minh", cfg.GetDSN())
	})
}

func TestNewClient_ConnectionError(t *testing.T) {
	t.Setenv("TESTDB_DB_HOST", "127.0.0.1")
	t.Setenv("TESTDB_DB_PORT", "1")
	db, err := NewClient("TESTDB")
	assert.Error(t, err)
	assert.Nil(t, db)
}

func TestInitMockDatabase(t *testing.T) {
	db := InitMockDatabase(t)

	type item struct{ ID int }
	assert.NoError(t, db.AutoMigrate(&item{}))
	assert.NoError(t, db.Create(&item{ID: 1}).Error)

	var count int64
	assert.NoError(t, db.Model(&item{}).Count(&count).Error)
	assert.Equal(t, int64(1), count)
}

func TestMigrations_UnsupportedDriver(t *testing.T) {
	// SQLite is not Postgres, so building the migrator must fail cleanly.
	db := InitMockDatabase(t)

	m, err := CreateMigrator(db)
	assert.Error(t, err)
	assert.Nil(t, m)

	assert.Error(t, MigrateUp(db))
	assert.Error(t, MigrateDown(db))
	assert.Error(t, MigrateStep(db, 1))
}

func TestIgnoreNoChange(t *testing.T) {
	other := errors.New("boom")

	assert.NoError(t, ignoreNoChange(nil))
	assert.NoError(t, ignoreNoChange(migrate.ErrNoChange))
	assert.ErrorIs(t, ignoreNoChange(other), other)
}
