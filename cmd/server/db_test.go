package main

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestPingDB
//
// 接続できる場合の正常系は実DBが必要なため対象外(実機の起動で確認する)。
func TestPingDB(t *testing.T) {
	t.Run("異常_接続できないDBならエラーを返す", func(t *testing.T) {
		db := newUnreachableDB(t)

		err := pingDB(context.Background(), db, time.Second)

		assert.Error(t, err)
	})
}
