package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"jemref_go/internal/config"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		name     string
		logLevel string
		expected slog.Level
	}{
		{name: "DEBUG", logLevel: "DEBUG", expected: slog.LevelDebug},
		{name: "小文字でも判定できる", logLevel: "debug", expected: slog.LevelDebug},
		{name: "WARN", logLevel: "WARN", expected: slog.LevelWarn},
		{name: "ERROR", logLevel: "ERROR", expected: slog.LevelError},
		{name: "INFO", logLevel: "INFO", expected: slog.LevelInfo},
		{name: "未知の文字列はINFO扱い", logLevel: "UNKNOWN", expected: slog.LevelInfo},
		{name: "空文字はINFO扱い", logLevel: "", expected: slog.LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, parseLogLevel(tt.logLevel))
		})
	}
}

func TestMiddleware_CommonLogger(t *testing.T) {
	path := "/api/v0/test"

	tests := []struct {
		name          string
		routePath     string
		rawQuery      string
		statusCode    int
		expectSkipLog bool
		expectedLevel string
	}{
		{
			name:          "正常_2xxはINFOレベルで出力される",
			routePath:     path,
			statusCode:    http.StatusOK,
			expectedLevel: "INFO",
		},
		{
			name:          "正常_4xxはWARNレベルで出力される",
			routePath:     path,
			statusCode:    http.StatusNotFound,
			expectedLevel: "WARN",
		},
		{
			name:          "正常_5xxはERRORレベルで出力される",
			routePath:     path,
			statusCode:    http.StatusInternalServerError,
			expectedLevel: "ERROR",
		},
		{
			name:          "正常_クエリパラメータがpathに連結される",
			routePath:     path,
			rawQuery:      "foo=bar",
			statusCode:    http.StatusOK,
			expectedLevel: "INFO",
		},
		{
			name:          "正常_healthエンドポイントはログ出力されない",
			routePath:     "/api/v0/health",
			statusCode:    http.StatusOK,
			expectSkipLog: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			router := gin.New()

			cfg := config.Config{Env: "test", LogLevel: "DEBUG"}
			var buf bytes.Buffer
			router.Use(CommonLoggerWithWriter(cfg, &buf))

			router.GET(tt.routePath, func(c *gin.Context) {
				c.Status(tt.statusCode)
			})

			req := httptest.NewRequest(http.MethodGet, tt.routePath, nil)
			req.URL.RawQuery = tt.rawQuery
			req.Header.Set("User-Agent", "test-agent")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if tt.expectSkipLog {
				assert.Empty(t, buf.String())
				return
			}

			var logLine map[string]any
			require.NoError(t, json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &logLine))

			expectedPath := tt.routePath
			if tt.rawQuery != "" {
				expectedPath += "?" + tt.rawQuery
			}

			assert.Equal(t, "HTTP Request", logLine["msg"])
			assert.Equal(t, tt.expectedLevel, logLine["level"])
			assert.Equal(t, http.MethodGet, logLine["method"])
			assert.Equal(t, expectedPath, logLine["path"])
			assert.Equal(t, float64(tt.statusCode), logLine["status"])
			assert.Equal(t, "192.0.2.1", logLine["ip"])
			assert.Equal(t, "test-agent", logLine["user_agent"])
			assert.Equal(t, "", logLine["errors"])
			assert.Contains(t, logLine, "latency")
		})
	}
}

// newLoggerのlocal(tint)分岐は人間可読テキスト形式でパース困難なため、
// panicせず実行できることのみ簡易的に確認する。
func TestMiddleware_CommonLogger_LocalEnvUsesTintHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	cfg := config.Config{Env: "local", LogLevel: "DEBUG"}
	var buf bytes.Buffer

	assert.NotPanics(t, func() {
		router.Use(CommonLoggerWithWriter(cfg, &buf))
	})

	router.GET("/api/v0/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v0/test", nil)
	rec := httptest.NewRecorder()

	assert.NotPanics(t, func() {
		router.ServeHTTP(rec, req)
	})

	assert.NotEmpty(t, buf.String())
}

// maskEmailAttrの置換対象を固定する
// 日本語ドメインなど一般的でない形式は伏せられないが、エラー詳細にメールアドレスを含めないことが前提のため許容する
func TestMaskEmailAttr(t *testing.T) {
	tests := []struct {
		name     string
		input    slog.Attr
		expected slog.Attr
	}{
		{
			name:     "正常_メールアドレスを伏せる",
			input:    slog.String("errors", "email=foo@example.com"),
			expected: slog.String("errors", "email=***@***"),
		},
		{
			name:     "正常_複数のメールアドレスをすべて伏せる",
			input:    slog.String("errors", "a@example.com, b.c+d@sub.example.co.jp"),
			expected: slog.String("errors", "***@***, ***@***"),
		},
		{
			name:     "正常_URLエンコードされた@も伏せる",
			input:    slog.String("path", "/api/v0/records?q=foo%40example.com&title=a"),
			expected: slog.String("path", "/api/v0/records?q=***@***&title=a"),
		},
		{
			name:     "正常_TLDのない値は伏せない",
			input:    slog.String("errors", "a@b foo@localhost"),
			expected: slog.String("errors", "a@b foo@localhost"),
		},
		{
			// DSN形式のエラー文を壊さない
			name:     "正常_@の後にドメインが続かない値は伏せない",
			input:    slog.String("errors", "user@tcp(127.0.0.1:3306)"),
			expected: slog.String("errors", "user@tcp(127.0.0.1:3306)"),
		},
		{
			name:     "正常_メールアドレスを含まない値は変更しない",
			input:    slog.String("path", "/api/v0/records?title=%E9%9F%B3%E6%A5%BD"),
			expected: slog.String("path", "/api/v0/records?title=%E9%9F%B3%E6%A5%BD"),
		},
		{
			name:     "正常_文字列以外の属性は変更しない",
			input:    slog.Int("status", 500),
			expected: slog.Int("status", 500),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := maskEmailAttr(nil, tt.input)

			// slog.Valueは内部にポインタを持つためassert.Equalで直接比較せず、要素ごとに比較する
			assert.Equal(t, tt.expected.Key, actual.Key)
			assert.Equal(t, tt.expected.Value.Kind(), actual.Value.Kind())
			assert.Equal(t, tt.expected.Value.String(), actual.Value.String())
		})
	}
}

func TestMiddleware_CommonLogger_メールアドレスのマスク(t *testing.T) {
	path := "/api/v0/test"

	tests := []struct {
		name     string
		rawQuery string
		// handlerErr ハンドラがc.Errorに積むエラー(nilなら積まない)
		handlerErr             error
		expectedPath           string
		expectedErrorsContains string
		// unexpected ログ出力に含まれてはならない文字列
		unexpected string
	}{
		{
			name:                   "正常_errorsのメールアドレスが伏せられる",
			handlerErr:             errors.New("create user email=foo@example.com"),
			expectedPath:           path,
			expectedErrorsContains: "create user email=***@***",
			unexpected:             "foo@example.com",
		},
		{
			// クエリ全体を残す方針のため、メールアドレス以外のクエリはそのまま出力される
			name:         "正常_pathのクエリ内のメールアドレスが伏せられる",
			rawQuery:     "title=a&q=foo@example.com",
			expectedPath: path + "?title=a&q=***@***",
			unexpected:   "foo@example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			router := gin.New()

			cfg := config.Config{Env: "test", LogLevel: "DEBUG"}
			var buf bytes.Buffer
			router.Use(CommonLoggerWithWriter(cfg, &buf))

			router.GET(path, func(c *gin.Context) {
				if tt.handlerErr != nil {
					_ = c.Error(tt.handlerErr)
					c.Status(http.StatusInternalServerError)
					return
				}
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.URL.RawQuery = tt.rawQuery
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.NotContains(t, buf.String(), tt.unexpected)

			var logLine map[string]any
			require.NoError(t, json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &logLine))

			assert.Equal(t, tt.expectedPath, logLine["path"])
			// errorsはginの整形(Error #01: ...)に依存しないよう部分一致で検証する
			assert.Contains(t, logLine["errors"], tt.expectedErrorsContains)
		})
	}
}

// tintの出力は人間可読テキスト形式でパース困難なため、文字列の包含のみで確認する
func TestMiddleware_CommonLogger_LocalEnvメールアドレスのマスク(t *testing.T) {
	t.Run("正常_localでもメールアドレスが伏せられる", func(t *testing.T) {
		gin.SetMode(gin.TestMode)
		router := gin.New()

		cfg := config.Config{Env: "local", LogLevel: "DEBUG"}
		var buf bytes.Buffer
		router.Use(CommonLoggerWithWriter(cfg, &buf))

		router.GET("/api/v0/test", func(c *gin.Context) {
			_ = c.Error(errors.New("create user email=foo@example.com"))
			c.Status(http.StatusInternalServerError)
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v0/test", nil)
		req.URL.RawQuery = "q=bar@example.com"
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Contains(t, buf.String(), "***@***")
		assert.NotContains(t, buf.String(), "foo@example.com")
		assert.NotContains(t, buf.String(), "bar@example.com")
	})
}
