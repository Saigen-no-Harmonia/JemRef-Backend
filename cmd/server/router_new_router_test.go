package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"jemref_go/internal/apperr"
	"jemref_go/internal/config"
	handlerDto "jemref_go/internal/handler/dto"
	"jemref_go/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newRouterTestConfig newRouterのテスト用の設定
//
// LOG_LEVELをERRORにし、認証失敗(4xx=WARN)のリクエストログでテスト出力が埋まらないようにする。
func newRouterTestConfig() config.Config {
	return config.Config{Env: "test", LogLevel: "ERROR"}
}

// TestNewRouter_ルート登録
//
// handler側の RegisterRoutes のテストは「含まれること」だけを見るため、
// ここでは main での配線として余計なルートがないことまで検証する。
func TestNewRouter_ルート登録(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("正常_全ルートが過不足なく登録されている", func(t *testing.T) {
		// db / client は組み立て時に使われないため nil を渡す
		r, err := newRouter(newRouterTestConfig(), nil, nil)
		require.NoError(t, err)

		expected := []string{
			// 認証なし
			"GET /swagger/*any",
			"GET /api/v0/health",
			"GET /api/v0/policies/:policy_type",
			// 会員登録
			"POST /api/v0/join",
			// 共通認証
			"GET /api/v0/records",
			"GET /api/v0/records/:id",
			"POST /api/v0/records",
			"PUT /api/v0/records/:id",
			"DELETE /api/v0/records/:id",
			"DELETE /api/v0/users",
			"GET /api/v0/users/agreements",
			"PUT /api/v0/users/agreements",
			"PUT /api/v0/users/login",
		}

		actual := make([]string, 0, len(r.Routes()))
		for _, route := range r.Routes() {
			actual = append(actual, route.Method+" "+route.Path)
		}

		assert.ElementsMatch(t, expected, actual)
	})
}

// TestNewRouter_認証
//
// 認証ありルートに FirebaseAuth が付いていること、ErrorHandler がレスポンスへ変換することを検証する。
// FirebaseAuth はAuthorizationヘッダが空なら client を使わないため、client は nil のままでよい。
// ステータスコードは台帳(Kind)×kindToStatusで決まるため固定せず、ボディを台帳から組み立てて比較する。
func TestNewRouter_認証(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var appErr *apperr.Error
	require.True(t, errors.As(middleware.ErrRequireAuthHeader, &appErr))
	expectedBody := handlerDto.ErrorResponse{
		Code:    appErr.Def().Code,
		Message: appErr.Def().Message,
	}

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{name: "正常_会員登録はAuthorizationヘッダなしで拒否される", method: http.MethodPost, path: "/api/v0/join"},
		{name: "正常_書誌一覧取得はAuthorizationヘッダなしで拒否される", method: http.MethodGet, path: "/api/v0/records"},
		{name: "正常_書誌取得はAuthorizationヘッダなしで拒否される", method: http.MethodGet, path: "/api/v0/records/01TESTRECORDID"},
		{name: "正常_書誌登録はAuthorizationヘッダなしで拒否される", method: http.MethodPost, path: "/api/v0/records"},
		{name: "正常_書誌更新はAuthorizationヘッダなしで拒否される", method: http.MethodPut, path: "/api/v0/records/01TESTRECORDID"},
		{name: "正常_書誌削除はAuthorizationヘッダなしで拒否される", method: http.MethodDelete, path: "/api/v0/records/01TESTRECORDID"},
		{name: "正常_退会はAuthorizationヘッダなしで拒否される", method: http.MethodDelete, path: "/api/v0/users"},
		{name: "正常_規約同意状況取得はAuthorizationヘッダなしで拒否される", method: http.MethodGet, path: "/api/v0/users/agreements"},
		{name: "正常_規約同意更新はAuthorizationヘッダなしで拒否される", method: http.MethodPut, path: "/api/v0/users/agreements"},
		{name: "正常_ログインはAuthorizationヘッダなしで拒否される", method: http.MethodPut, path: "/api/v0/users/login"},
	}

	r, err := newRouter(newRouterTestConfig(), nil, nil)
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, nil)

			r.ServeHTTP(rec, req)

			var actualBody handlerDto.ErrorResponse
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &actualBody))
			assert.Equal(t, expectedBody, actualBody)
		})
	}
}

func TestNewRouter_異常(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		trustedProxies []string
	}{
		{name: "異常_TrustedProxiesがIPアドレスでない", trustedProxies: []string{"abc"}},
		{name: "異常_TrustedProxiesのCIDRが不正", trustedProxies: []string{"127.0.0.1/99"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := newRouterTestConfig()
			cfg.TrustedProxies = tt.trustedProxies

			r, err := newRouter(cfg, nil, nil)

			assert.Error(t, err)
			assert.Nil(t, r)
		})
	}
}
