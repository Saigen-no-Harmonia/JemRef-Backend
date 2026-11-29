package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"jemref_go/internal/apperr"
	"jemref_go/internal/config"
	handlerDto "jemref_go/internal/handler/dto"
	"jemref_go/internal/middleware"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testApiKey newRouterのテストで登録・送信するAPIキー
const testApiKey = "test-api-key"

// newRouterTestConfig newRouterのテスト用の設定
//
// LOG_LEVELをERRORにし、認証失敗(4xx=WARN)のリクエストログでテスト出力が埋まらないようにする。
func newRouterTestConfig() config.Config {
	return config.Config{Env: "test", LogLevel: "ERROR", ApiKeys: []string{testApiKey}}
}

// newUnreachableDB 接続できない*sql.DBを返す
//
// sql.Openは接続しないため生成は成功し、ハンドラがDBに触れた時点でエラーになる。
// db=nilだとpanicするルートを、認証を通過した先まで実行させるために使う。
func newUnreachableDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", "user:pass@tcp(127.0.0.1:1)/db?timeout=1s")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	return db
}

// errorBody err が対応するレスポンスボディを台帳から組み立てる
func errorBody(t *testing.T, err error) handlerDto.ErrorResponse {
	t.Helper()
	var appErr *apperr.Error
	require.True(t, errors.As(err, &appErr))
	return handlerDto.ErrorResponse{
		Code:    appErr.Def().Code,
		Message: appErr.Def().Message,
	}
}

// unauthorizedBody 認証失敗(E0001)のレスポンスボディを台帳から組み立てる
func unauthorizedBody(t *testing.T) handlerDto.ErrorResponse {
	t.Helper()
	return errorBody(t, middleware.ErrRequireAuthHeader)
}

// TestNewRouter_ルート登録
//
// handler側の RegisterRoutes のテストは「含まれること」だけを見るため、
// ここでは main での配線として余計なルートがないことまで検証する。
// Swagger UI は ENV=local のときだけ登録する。
func TestNewRouter_ルート登録(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// ENVによらず登録されるルート
	commonRoutes := []string{
		// APIキー検証なし
		"GET /api/v0/health",
		// ユーザ認証なし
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

	tests := []struct {
		name     string
		env      string
		expected []string
	}{
		{
			name:     "正常_localではswaggerを含め全ルートが過不足なく登録されている",
			env:      "local",
			expected: append([]string{"GET /swagger/*any"}, commonRoutes...),
		},
		{
			name:     "正常_local以外ではswaggerを登録しない",
			env:      "test",
			expected: commonRoutes,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := newRouterTestConfig()
			cfg.Env = tt.env

			// db / client は組み立て時に使われないため nil を渡す
			r, err := newRouter(cfg, nil, nil)
			require.NoError(t, err)

			actual := make([]string, 0, len(r.Routes()))
			for _, route := range r.Routes() {
				actual = append(actual, route.Method+" "+route.Path)
			}

			assert.ElementsMatch(t, tt.expected, actual)
		})
	}
}

// TestNewRouter_認証
//
// 認証ありルートに FirebaseAuth が付いていること、ErrorHandler がレスポンスへ変換することを検証する。
// FirebaseAuth はAuthorizationヘッダが空なら client を使わないため、client は nil のままでよい。
// 正しいX-API-Keyを付け、ApiKeyAuthを通過した先の FirebaseAuth で拒否されるようにする。
// ステータスコードは台帳(Kind)×kindToStatusで決まるため固定せず、ボディを台帳から組み立てて比較する。
func TestNewRouter_認証(t *testing.T) {
	gin.SetMode(gin.TestMode)

	expectedBody := unauthorizedBody(t)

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
			req.Header.Set(middleware.HeaderApiKey, testApiKey)

			r.ServeHTTP(rec, req)

			var actualBody handlerDto.ErrorResponse
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &actualBody))
			assert.Equal(t, expectedBody, actualBody)
		})
	}
}

// TestNewRouter_APIキー認証
//
// /health 以外の全ルートに ApiKeyAuth が付いていることを検証する。
// 拒否されるケースは ApiKeyAuth の時点で止まるため、db / client は nil のままでよい。
// 拒否されないケースはハンドラまで進むため、接続できないDBを渡してDBエラーで終わらせ、
// 認証失敗(401・E0001)でないことだけを確かめる(DBエラー時の応答はこのテストの関心外)。
func TestNewRouter_APIキー認証(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("正常_X-API-Keyなしで拒否される", func(t *testing.T) {
		expectedBody := unauthorizedBody(t)

		tests := []struct {
			name   string
			method string
			path   string
		}{
			{name: "正常_規約取得はX-API-Keyなしで拒否される", method: http.MethodGet, path: "/api/v0/policies/terms"},
			{name: "正常_会員登録はX-API-Keyなしで拒否される", method: http.MethodPost, path: "/api/v0/join"},
			{name: "正常_書誌一覧取得はX-API-Keyなしで拒否される", method: http.MethodGet, path: "/api/v0/records"},
			{name: "正常_書誌取得はX-API-Keyなしで拒否される", method: http.MethodGet, path: "/api/v0/records/01TESTRECORDID"},
			{name: "正常_書誌登録はX-API-Keyなしで拒否される", method: http.MethodPost, path: "/api/v0/records"},
			{name: "正常_書誌更新はX-API-Keyなしで拒否される", method: http.MethodPut, path: "/api/v0/records/01TESTRECORDID"},
			{name: "正常_書誌削除はX-API-Keyなしで拒否される", method: http.MethodDelete, path: "/api/v0/records/01TESTRECORDID"},
			{name: "正常_退会はX-API-Keyなしで拒否される", method: http.MethodDelete, path: "/api/v0/users"},
			{name: "正常_規約同意状況取得はX-API-Keyなしで拒否される", method: http.MethodGet, path: "/api/v0/users/agreements"},
			{name: "正常_規約同意更新はX-API-Keyなしで拒否される", method: http.MethodPut, path: "/api/v0/users/agreements"},
			{name: "正常_ログインはX-API-Keyなしで拒否される", method: http.MethodPut, path: "/api/v0/users/login"},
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
	})

	t.Run("正常_認証で拒否されない", func(t *testing.T) {
		tests := []struct {
			name       string
			path       string
			omitApiKey bool
		}{
			{name: "正常_healthはX-API-Keyなしでも認証で拒否されない", path: "/api/v0/health", omitApiKey: true},
			{name: "正常_規約取得は正しいX-API-Keyで認証を通過する", path: "/api/v0/policies/terms"},
		}

		r, err := newRouter(newRouterTestConfig(), newUnreachableDB(t), nil)
		require.NoError(t, err)

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				rec := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodGet, tt.path, nil)
				if !tt.omitApiKey {
					req.Header.Set(middleware.HeaderApiKey, testApiKey)
				}

				r.ServeHTTP(rec, req)

				assert.NotEqual(t, http.StatusUnauthorized, rec.Code)
			})
		}
	})
}

// TestNewRouter_ボディ上限
//
// api グループに ApiKeyAuth → BodyLimit → FirebaseAuth の順で付いていることを検証する。
// 正しいX-API-Keyを付け、Authorizationヘッダは付けない。
// 上限超過なら FirebaseAuth に届く前に E0027 で、上限内なら FirebaseAuth で E0001 で拒否される。
// FirebaseAuth はAuthorizationヘッダが空なら client を使わないため、db / client は nil のままでよい。
func TestNewRouter_ボディ上限(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		bodySize     int
		expectedBody handlerDto.ErrorResponse
	}{
		{
			name:         "正常_上限超過のボディは認証前に拒否される",
			bodySize:     maxRequestBodyBytes + 1,
			expectedBody: errorBody(t, middleware.ErrRequestBodyTooLarge),
		},
		{
			name:         "正常_上限内のボディはユーザ認証まで進む",
			bodySize:     1,
			expectedBody: unauthorizedBody(t),
		},
	}

	r, err := newRouter(newRouterTestConfig(), nil, nil)
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/v0/records", strings.NewReader(strings.Repeat("a", tt.bodySize)))
			req.Header.Set(middleware.HeaderApiKey, testApiKey)

			r.ServeHTTP(rec, req)

			var actualBody handlerDto.ErrorResponse
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &actualBody))
			assert.Equal(t, tt.expectedBody, actualBody)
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
