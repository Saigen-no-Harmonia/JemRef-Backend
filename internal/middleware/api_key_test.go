package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMiddleware_ApiKeyAuth(t *testing.T) {
	path := "/api/v0/test"
	apiKeys := []string{"key-current", "key-next"}

	tests := []struct {
		name              string
		apiKeys           []string
		omitHeader        bool
		apiKey            string
		callNext          bool
		expectedErrorBody error
	}{
		{
			name:     "正常_1本目のキーと一致",
			apiKeys:  apiKeys,
			apiKey:   "key-current",
			callNext: true,
		},
		{
			// キー入れ替え中は新旧どちらでも通る
			name:     "正常_2本目のキーと一致",
			apiKeys:  apiKeys,
			apiKey:   "key-next",
			callNext: true,
		},
		{
			name:              "異常_X-API-Keyヘッダなし",
			apiKeys:           apiKeys,
			omitHeader:        true,
			callNext:          false,
			expectedErrorBody: ErrRequireApiKey,
		},
		{
			name:              "異常_X-API-Keyが空文字",
			apiKeys:           apiKeys,
			apiKey:            "",
			callNext:          false,
			expectedErrorBody: ErrRequireApiKey,
		},
		{
			name:              "異常_キー不一致",
			apiKeys:           apiKeys,
			apiKey:            "wrong",
			callNext:          false,
			expectedErrorBody: ErrInvalidApiKey,
		},
		{
			name:              "異常_登録キーの先頭部分のみ",
			apiKeys:           apiKeys,
			apiKey:            "key-cur",
			callNext:          false,
			expectedErrorBody: ErrInvalidApiKey,
		},
		{
			name:              "異常_登録キーに余分な文字が続く",
			apiKeys:           apiKeys,
			apiKey:            "key-current!",
			callNext:          false,
			expectedErrorBody: ErrInvalidApiKey,
		},
		{
			// 値の正規化はしない
			name:              "異常_前後に空白を含む",
			apiKeys:           apiKeys,
			apiKey:            " key-current ",
			callNext:          false,
			expectedErrorBody: ErrInvalidApiKey,
		},
		{
			name:              "異常_大文字小文字が異なる",
			apiKeys:           apiKeys,
			apiKey:            "KEY-CURRENT",
			callNext:          false,
			expectedErrorBody: ErrInvalidApiKey,
		},
		{
			// 登録キーがなければ安全側に倒してすべて拒否する
			name:              "異常_登録キーが0件",
			apiKeys:           []string{},
			apiKey:            "key-current",
			callNext:          false,
			expectedErrorBody: ErrInvalidApiKey,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			r := gin.New()

			var actualError error
			setErrorCatcher(r, &actualError)

			// テスト対象
			r.Use(ApiKeyAuth(tt.apiKeys))

			handlerCalled := false
			r.GET(path, func(c *gin.Context) {
				handlerCalled = true
				c.Status(http.StatusOK)
			})

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, path, nil)
			if !tt.omitHeader {
				req.Header.Set(HeaderApiKey, tt.apiKey)
			}

			r.ServeHTTP(rec, req)

			assert.Equal(t, tt.callNext, handlerCalled)

			// 異常系の検証
			if tt.expectedErrorBody != nil {
				require.Error(t, actualError)
				assert.ErrorIs(t, actualError, tt.expectedErrorBody)
				return
			}
			// 正常系の検証
			assert.NoError(t, actualError)
			assert.Equal(t, http.StatusOK, rec.Code)
		})
	}
}
