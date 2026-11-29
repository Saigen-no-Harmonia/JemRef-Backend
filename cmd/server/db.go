package main

import (
	"context"
	"database/sql"
	"time"
)

// dbPingTimeout 起動時のDB疎通確認の上限
const dbPingTimeout = 5 * time.Second

// pingDB timeout以内にDBへ接続できることを確かめる
//
// 失敗時は起動を中断する(MySQLの起動待ち等はsystemdの Restart=on-failure で再試行させる)。
func pingDB(ctx context.Context, db *sql.DB, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	return db.PingContext(ctx)
}
