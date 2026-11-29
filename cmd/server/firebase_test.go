package main

import (
	"context"
	"io/fs"
	"path/filepath"
	"testing"

	"jemref_go/internal/config"

	firebase "firebase.google.com/go/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFirebaseOptions(t *testing.T) {
	t.Run("正常_未指定ならオプションなし", func(t *testing.T) {
		opts := firebaseOptions(config.Config{FirebaseCredentialsFile: ""})

		assert.Empty(t, opts)
	})

	// 件数だけでは指定したパスが使われるか分からないため、実際にapp.Auth()まで生成して確かめる。
	// ファイルはNewAppでは開かれず、app.Auth()で読み込まれる(存在しなければ起動時にここで失敗する)。
	// 存在しないパスなので通信は発生しない。
	t.Run("正常_指定したファイルがAuth生成時に読み込まれる", func(t *testing.T) {
		// Emulator接続中はSDKが認証情報を読まないため、開発者のシェルの設定に左右されないよう消す
		t.Setenv("FIREBASE_AUTH_EMULATOR_HOST", "")
		path := filepath.Join(t.TempDir(), "not-exist.json")

		app, err := firebase.NewApp(context.Background(), nil, firebaseOptions(config.Config{FirebaseCredentialsFile: path})...)
		require.NoError(t, err)
		_, err = app.Auth(context.Background())

		assert.ErrorIs(t, err, fs.ErrNotExist)
		assert.ErrorContains(t, err, path)
	})
}
