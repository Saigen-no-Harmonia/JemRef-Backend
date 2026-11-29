package infrastructure

import (
	"database/sql"
	"fmt"
	"jemref_go/internal/config"
	"strings"
	"time"

	// NewDBが使う "mysql" ドライバを登録する(他パッケージのimportに頼らない)
	_ "github.com/go-sql-driver/mysql"
)

// DsnParams DB接続時に必ず指定するDSNパラメータ
//   - loc=UTC       : Goのtime.TimeをUTCとして送受信する(ドライバのデフォルトだが明示する)
//   - time_zone     : 接続ごとに SET time_zone='+00:00' が発行され、MySQL側の時刻関数もUTCになる
//     (MySQLサーバのsystem_time_zoneがJST等であっても接続側で上書きできる)
//   - timeout       : 接続確立(dial)の上限。DBに到達できないとき延々と待たずに失敗させる
//
// テスト(internal/infrastructure/db)も同じパラメータで接続し、本番と挙動を揃える。
var DsnParams = []string{
	"parseTime=true",
	"loc=UTC",
	"time_zone=%27%2B00%3A00%27", // '+00:00'
	"timeout=5s",
}

// 接続プールの設定
//
// MaxOpenConns: 同時接続数の上限。MySQLの max_connections を使い切らないようにする。
// MaxIdleConns: MaxOpenConnsと揃え、負荷の波のたびに接続を張り直さないようにする。
// ConnMaxLifetime: MySQLの wait_timeout や経路上の機器に切られた接続を使い続けないよう、
// それより十分短い間隔で接続を入れ替える。
const (
	MaxOpenConns    = 10
	MaxIdleConns    = 10
	ConnMaxLifetime = 5 * time.Minute
)

// NewDB DB接続
func NewDB(cfg config.Config) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		strings.Join(DsnParams, "&"),
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(MaxOpenConns)
	db.SetMaxIdleConns(MaxIdleConns)
	db.SetConnMaxLifetime(ConnMaxLifetime)

	return db, nil
}
