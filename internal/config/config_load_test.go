package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setRequiredEnv Loadの必須変数をすべて設定する(未設定だとlog.Fatalfでプロセスが終了するため)
//
// API_KEYSは各ケースで上書きする。
func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "3306")
	t.Setenv("DB_USER", "user")
	t.Setenv("DB_PASS", "pass")
	t.Setenv("DB_NAME", "db")
	t.Setenv("LOG_LEVEL", "INFO")
	t.Setenv("API_KEYS", "default-key")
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
			// t.Setenvで終了時の復元を登録してから消す(空文字の設定と未設定を区別するため)
			t.Setenv("TRUSTED_PROXIES", tt.trustedProxies)
			if tt.omitEnv {
				require.NoError(t, os.Unsetenv("TRUSTED_PROXIES"))
			}

			cfg, err := Load()

			require.NoError(t, err)
			assert.Equal(t, tt.expected, cfg.TrustedProxies)
		})
	}
}
