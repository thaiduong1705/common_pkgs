package redis

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewConfig(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		cfg, err := newConfig("TESTREDIS")
		assert.NoError(t, err)
		assert.Equal(t, "localhost:6379", cfg.Address)
		assert.Equal(t, "", cfg.Password)
		assert.Equal(t, 0, cfg.DB)
	})

	t.Run("from env", func(t *testing.T) {
		t.Setenv("TESTREDIS_REDIS_ADDR", "redis:6380")
		t.Setenv("TESTREDIS_REDIS_PASSWORD", "secret")
		t.Setenv("TESTREDIS_REDIS_DB", "2")
		cfg, err := newConfig("TESTREDIS")
		assert.NoError(t, err)
		assert.Equal(t, "redis:6380", cfg.Address)
		assert.Equal(t, "secret", cfg.Password)
		assert.Equal(t, 2, cfg.DB)
	})

	t.Run("invalid db", func(t *testing.T) {
		t.Setenv("TESTREDIS_REDIS_DB", "abc")
		cfg, err := newConfig("TESTREDIS")
		assert.Error(t, err)
		assert.Nil(t, cfg)
	})
}

func TestNewClient(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		t.Setenv("TESTREDIS_REDIS_ADDR", "redis:6380")
		t.Setenv("TESTREDIS_REDIS_DB", "3")
		client, err := NewClient("TESTREDIS")
		assert.NoError(t, err)
		t.Cleanup(func() { _ = client.Close() })
		assert.Equal(t, "redis:6380", client.Options().Addr)
		assert.Equal(t, 3, client.Options().DB)
	})

	t.Run("config error", func(t *testing.T) {
		t.Setenv("TESTREDIS_REDIS_DB", "abc")
		client, err := NewClient("TESTREDIS")
		assert.Error(t, err)
		assert.Nil(t, client)
	})
}

func TestInitMockRedis(t *testing.T) {
	client := InitMockRedis(t)
	ctx := context.Background()

	assert.NoError(t, client.Set(ctx, "k", "v", 0).Err())
	val, err := client.Get(ctx, "k").Result()
	assert.NoError(t, err)
	assert.Equal(t, "v", val)
}
