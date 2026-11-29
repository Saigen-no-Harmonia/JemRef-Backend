package main

import (
	"jemref_go/internal/config"

	"google.golang.org/api/option"
)

// firebaseOptions Firebase app生成時のオプションを組み立てる
//
// 認証情報ファイルが指定されていればサービスアカウントとして読み込む
// (WithCredentialsFileは任意形式を受け付けるため非推奨。形式を限定するWithAuthCredentialsFileを使う)。
// 未指定(localのみ許可)ならオプションなしとし、Emulator接続またはADCに任せる。
// ファイルはNewAppでは開かれず、app.Auth()の時点で読み込まれる。
func firebaseOptions(cfg config.Config) []option.ClientOption {
	if cfg.FirebaseCredentialsFile == "" {
		return nil
	}
	return []option.ClientOption{
		option.WithAuthCredentialsFile(option.ServiceAccount, cfg.FirebaseCredentialsFile),
	}
}
