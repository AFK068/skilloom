package redis_test

import (
	"errors"
	"testing"

	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/AFK068/skilloom/ingest/internal/store/redis"
	"github.com/AFK068/skilloom/ingest/internal/store/redis/mock"
)

func TestGet(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		rdb := mock.NewMockRDB(gomock.NewController(t))
		rdb.EXPECT().
			Get(t.Context(), "k").
			Return(goredis.NewStringResult("v", nil))
		c := &redis.Client{RDB: rdb}

		// ACT
		got, err := c.Get(t.Context(), "k")

		// ASSERT
		require.NoError(t, err)
		assert.Equal(t, "v", got)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		rdb := mock.NewMockRDB(gomock.NewController(t))
		rdb.EXPECT().
			Get(t.Context(), "k").
			Return(goredis.NewStringResult("", goredis.Nil))
		c := &redis.Client{RDB: rdb}

		// ACT
		got, err := c.Get(t.Context(), "k")

		// ASSERT
		require.ErrorIs(t, err, redis.ErrNotFound)
		assert.Empty(t, got)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		wantErr := errors.New("redis down")
		rdb := mock.NewMockRDB(gomock.NewController(t))
		rdb.EXPECT().
			Get(t.Context(), "k").
			Return(goredis.NewStringResult("", wantErr))
		c := &redis.Client{RDB: rdb}

		// ACT
		got, err := c.Get(t.Context(), "k")

		// ASSERT
		require.ErrorIs(t, err, wantErr)
		assert.Empty(t, got)
	})
}
