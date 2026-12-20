package middleware

import (
	ctxutil "jemref_go/internal/context"
	"jemref_go/internal/testutil"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMiddleware_RequireRecentAuth(t *testing.T) {
	path := "/api/v0/test"
	maxAge := 5 * time.Minute
	fixedNow := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name              string
		authTime          *time.Time // nilならcontextに格納しない
		expectedErrorBody error
	}{
		{
			name:     "正常_認証直後",
			authTime: testutil.Ptr(fixedNow),
		},
		{
			name:     "正常_ちょうど5分は許可する",
			authTime: testutil.Ptr(fixedNow.Add(-maxAge)),
		},
		{
			// auth_timeは秒精度のため、境界の超過も秒単位で確認する
			name:              "異常_5分を1秒超過",
			authTime:          testutil.Ptr(fixedNow.Add(-maxAge - time.Second)),
			expectedErrorBody: ErrRecentAuthRequired,
		},
		{
			name:              "異常_contextにauth_timeがない",
			authTime:          nil,
			expectedErrorBody: ErrRequireAuthTime,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			r := gin.New()

			var actualError error
			// テスト用初期設定
			setErrorCatcher(r, &actualError)
			if tt.authTime != nil {
				r.Use(func(c *gin.Context) {
					c.Set(ctxutil.CtxKeyAuthTime, *tt.authTime)
				})
			}

			// テスト対象
			r.Use(RequireRecentAuth(maxAge, func() time.Time { return fixedNow }))

			// 後続で実行される仮Handler
			handlerCalled := false
			r.GET(path, func(c *gin.Context) {
				handlerCalled = true
				c.Status(http.StatusOK)
			})

			// テスト実行
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, path, nil)
			r.ServeHTTP(rec, req)

			// 異常系
			if tt.expectedErrorBody != nil {
				assert.False(t, handlerCalled)
				require.Error(t, actualError)
				assert.ErrorIs(t, actualError, tt.expectedErrorBody)
				return
			}

			// 正常系
			assert.True(t, handlerCalled)
			assert.NoError(t, actualError)
			assert.Equal(t, http.StatusOK, rec.Code)
		})
	}
}
