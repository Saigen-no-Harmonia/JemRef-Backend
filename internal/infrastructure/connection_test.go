package infrastructure

import (
	"testing"

	"jemref_go/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewDB
//
// sql.Openは接続しないため、DBなしで実行できる。
// MaxIdleConns / ConnMaxLifetime は database/sql から値を読み出す手段がないため検証できない(レビューで担保する)。
func TestNewDB(t *testing.T) {
	t.Run("正常_接続プールの上限が設定される", func(t *testing.T) {
		cfg := config.Config{
			DBHost:     "127.0.0.1",
			DBPort:     "1",
			DBUser:     "user",
			DBPassword: "pass",
			DBName:     "db",
		}

		db, err := NewDB(cfg)
		require.NoError(t, err)
		t.Cleanup(func() { db.Close() })

		assert.Equal(t, MaxOpenConns, db.Stats().MaxOpenConnections)
	})
}
