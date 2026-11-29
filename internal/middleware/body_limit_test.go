package middleware

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMiddleware_BodyLimit(t *testing.T) {
	path := "/api/v0/test"
	const maxBytes = 10

	tests := []struct {
		name string
		body string
		// unknownLength Content-Lengthを示さない(chunked)リクエストにする
		unknownLength bool
		callNext      bool
		// expectedReadBody ハンドラが読み込めたボディ
		expectedReadBody string
		// expectedReadErr ハンドラでの読み込みエラー(nilなら読み込み成功)
		expectedReadErr   *http.MaxBytesError
		expectedErrorBody error
	}{
		{
			name:             "正常_ボディなし",
			body:             "",
			callNext:         true,
			expectedReadBody: "",
		},
		{
			name:             "正常_上限未満",
			body:             strings.Repeat("a", maxBytes-1),
			callNext:         true,
			expectedReadBody: strings.Repeat("a", maxBytes-1),
		},
		{
			name:             "正常_上限ちょうど",
			body:             strings.Repeat("a", maxBytes),
			callNext:         true,
			expectedReadBody: strings.Repeat("a", maxBytes),
		},
		{
			name:             "正常_Content-Length不明でも上限内なら読める",
			body:             strings.Repeat("a", maxBytes),
			unknownLength:    true,
			callNext:         true,
			expectedReadBody: strings.Repeat("a", maxBytes),
		},
		{
			// ミドルウェア自体は通過し、読み込みの途中で打ち切られる。
			// E0027への変換はハンドラの toBindingError が行う(handler側のテストで検証)。
			name:             "正常_Content-Length不明で上限超過なら読み込みが失敗する",
			body:             strings.Repeat("a", maxBytes+1),
			unknownLength:    true,
			callNext:         true,
			expectedReadBody: strings.Repeat("a", maxBytes),
			expectedReadErr:  &http.MaxBytesError{Limit: maxBytes},
		},
		{
			name:              "異常_Content-Lengthが上限超過ならボディを読まずに拒否",
			body:              strings.Repeat("a", maxBytes+1),
			callNext:          false,
			expectedErrorBody: ErrRequestBodyTooLarge,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			r := gin.New()

			var actualError error
			setErrorCatcher(r, &actualError)

			// テスト対象
			r.Use(BodyLimit(maxBytes))

			handlerCalled := false
			var readBody []byte
			var readErr error
			r.POST(path, func(c *gin.Context) {
				handlerCalled = true
				readBody, readErr = io.ReadAll(c.Request.Body)
				c.Status(http.StatusOK)
			})

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(tt.body))
			if tt.unknownLength {
				req.ContentLength = -1
				req.TransferEncoding = []string{"chunked"}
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
			assert.Equal(t, tt.expectedReadBody, string(readBody))
			if tt.expectedReadErr == nil {
				assert.NoError(t, readErr)
				return
			}
			var maxBytesErr *http.MaxBytesError
			require.True(t, errors.As(readErr, &maxBytesErr))
			assert.Equal(t, tt.expectedReadErr, maxBytesErr)
		})
	}
}
