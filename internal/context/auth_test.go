package context

import (
	"jemref_go/internal/testutil"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestAuth_GetAuthTime(t *testing.T) {
	authTime := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		value    any        // nilならcontextに格納しない
		expected *time.Time // nilなら取得失敗(false)
	}{
		{
			name:     "正常_格納あり",
			value:    authTime,
			expected: testutil.Ptr(authTime),
		},
		{
			name:     "異常_キーなし",
			value:    nil,
			expected: nil,
		},
		{
			// FirebaseAuthがUnix秒をtime.Timeへ変換し忘れた場合の検出
			name:     "異常_型違い",
			value:    authTime.Unix(),
			expected: nil,
		},
		{
			name:     "異常_ゼロ値",
			value:    time.Time{},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			if tt.value != nil {
				c.Set(CtxKeyAuthTime, tt.value)
			}

			actual, ok := GetAuthTime(c)

			if tt.expected == nil {
				assert.False(t, ok)
				assert.True(t, actual.IsZero())
				return
			}
			assert.True(t, ok)
			assert.Equal(t, *tt.expected, actual)
		})
	}
}
