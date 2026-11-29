package config

import (
	"os"
	"testing"

	"jemref_go/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setRequiredEnv Loadの必須変数をすべて設定する(未設定だとlog.Fatalfでプロセスが終了するため)
//
// API_KEYSは各ケースで上書きする。
// ENV=localにし、Emulatorの接続先を消して、Firebaseの検証で落ちず開発者のシェルの設定にも左右されないようにする。
func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("ENV", "local")
	unsetenv(t, "FIREBASE_AUTH_EMULATOR_HOST")
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "3306")
	t.Setenv("DB_USER", "user")
	t.Setenv("DB_PASS", "pass")
	t.Setenv("DB_NAME", "db")
	t.Setenv("LOG_LEVEL", "INFO")
	t.Setenv("API_KEYS", "default-key")
}

// unsetenv テスト終了時に復元される形で環境変数を消す
//
// t.Setenvで復元を登録してから消すことで、空文字の設定と未設定を区別して再現できる。
func unsetenv(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "")
	require.NoError(t, os.Unsetenv(key))
}

// TestLoad_ApiKeys
//
// 未設定のとき・空要素のみのときは log.Fatalf でプロセスが終了するため対象外(mustGetenv と同じ扱い)。
func TestLoad_ApiKeys(t *testing.T) {
	tests := []struct {
		name     string
		apiKeys  string
		expected []string
	}{
		{name: "正常_1本", apiKeys: "a", expected: []string{"a"}},
		{name: "正常_カンマ区切りで複数", apiKeys: "a,b", expected: []string{"a", "b"}},
		{name: "正常_前後の空白を除去", apiKeys: " a , b ", expected: []string{"a", "b"}},
		{name: "正常_空要素を無視", apiKeys: "a,,b,", expected: []string{"a", "b"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRequiredEnv(t)
			t.Setenv("API_KEYS", tt.apiKeys)

			cfg, err := Load()

			require.NoError(t, err)
			assert.Equal(t, tt.expected, cfg.ApiKeys)
		})
	}
}

// TestLoad_TrustedProxies
//
// 未設定・空なら nil(どのプロキシも信頼しない)になることも固定する。
func TestLoad_TrustedProxies(t *testing.T) {
	tests := []struct {
		name           string
		omitEnv        bool
		trustedProxies string
		expected       []string
	}{
		{name: "正常_未設定ならnil", omitEnv: true, expected: nil},
		{name: "正常_空文字ならnil", trustedProxies: "", expected: nil},
		{name: "正常_空要素のみならnil", trustedProxies: " , ,", expected: nil},
		{name: "正常_1件", trustedProxies: "127.0.0.1", expected: []string{"127.0.0.1"}},
		{name: "正常_カンマ区切りで複数", trustedProxies: "127.0.0.1,::1", expected: []string{"127.0.0.1", "::1"}},
		{name: "正常_前後の空白を除去", trustedProxies: " 127.0.0.1 , ::1 ", expected: []string{"127.0.0.1", "::1"}},
		{name: "正常_空要素を無視", trustedProxies: "127.0.0.1,,::1,", expected: []string{"127.0.0.1", "::1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRequiredEnv(t)
			if tt.omitEnv {
				unsetenv(t, "TRUSTED_PROXIES")
			} else {
				t.Setenv("TRUSTED_PROXIES", tt.trustedProxies)
			}

			cfg, err := Load()

			require.NoError(t, err)
			assert.Equal(t, tt.expected, cfg.TrustedProxies)
		})
	}
}

// TestLoad_Firebase
//
// ENVとFirebase関連の設定の組み合わせを検証する。
// 各変数は nil なら未設定(空文字の設定と区別する)。
func TestLoad_Firebase(t *testing.T) {
	credentialsFile := "/path/sa.json"
	emulatorHost := "localhost:9099"

	tests := []struct {
		name                    string
		env                     *string
		emulatorHost            *string
		credentialsFile         *string
		expectedCredentialsFile string
		expectedErrorBody       error
	}{
		{
			name:                    "正常_localでEmulatorあり・認証情報なし",
			env:                     testutil.Ptr("local"),
			emulatorHost:            testutil.Ptr(emulatorHost),
			expectedCredentialsFile: "",
		},
		{
			name:                    "正常_localでEmulatorなし・認証情報なし",
			env:                     testutil.Ptr("local"),
			expectedCredentialsFile: "",
		},
		{
			name:                    "正常_localで認証情報あり",
			env:                     testutil.Ptr("local"),
			credentialsFile:         testutil.Ptr(credentialsFile),
			expectedCredentialsFile: credentialsFile,
		},
		{
			name:                    "正常_local以外で認証情報あり",
			env:                     testutil.Ptr("release"),
			credentialsFile:         testutil.Ptr(credentialsFile),
			expectedCredentialsFile: credentialsFile,
		},
		{
			// SDKも空文字は無視するため
			name:                    "正常_local以外でEmulatorが空文字なら未設定扱い",
			env:                     testutil.Ptr("release"),
			emulatorHost:            testutil.Ptr(""),
			credentialsFile:         testutil.Ptr(credentialsFile),
			expectedCredentialsFile: credentialsFile,
		},
		{
			name:                    "正常_ENV未設定はreleaseとして扱い認証情報で起動できる",
			credentialsFile:         testutil.Ptr(credentialsFile),
			expectedCredentialsFile: credentialsFile,
		},
		{
			name:              "異常_local以外でEmulatorあり",
			env:               testutil.Ptr("release"),
			emulatorHost:      testutil.Ptr(emulatorHost),
			credentialsFile:   testutil.Ptr(credentialsFile),
			expectedErrorBody: ErrEmulatorNotAllowed,
		},
		{
			name:              "異常_local以外で認証情報なし",
			env:               testutil.Ptr("release"),
			expectedErrorBody: ErrFirebaseCredentialsRequired,
		},
		{
			// より危険なEmulatorの設定を先に検出する
			name:              "異常_local以外でEmulatorあり・認証情報なしならEmulatorを優先して検出",
			env:               testutil.Ptr("release"),
			emulatorHost:      testutil.Ptr(emulatorHost),
			expectedErrorBody: ErrEmulatorNotAllowed,
		},
		{
			// ENV未設定は安全側に倒してrelease扱い
			name:              "異常_ENV未設定でEmulatorあり",
			emulatorHost:      testutil.Ptr(emulatorHost),
			credentialsFile:   testutil.Ptr(credentialsFile),
			expectedErrorBody: ErrEmulatorNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRequiredEnv(t)
			setOrUnsetenv(t, "ENV", tt.env)
			setOrUnsetenv(t, "FIREBASE_AUTH_EMULATOR_HOST", tt.emulatorHost)
			setOrUnsetenv(t, "FIREBASE_CREDENTIALS_FILE", tt.credentialsFile)

			cfg, err := Load()

			// 異常系の検証
			if tt.expectedErrorBody != nil {
				assert.ErrorIs(t, err, tt.expectedErrorBody)
				return
			}
			// 正常系の検証
			require.NoError(t, err)
			assert.Equal(t, tt.expectedCredentialsFile, cfg.FirebaseCredentialsFile)
		})
	}
}

// setOrUnsetenv value が nil なら環境変数を消し、そうでなければ設定する
func setOrUnsetenv(t *testing.T, key string, value *string) {
	t.Helper()
	if value == nil {
		unsetenv(t, key)
		return
	}
	t.Setenv(key, *value)
}
