package handler

import (
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// bindingTestRequest toBindingErrorのテスト用のリクエストDTO
type bindingTestRequest struct {
	Name string `json:"name" binding:"required"`
}

// bindingTestRequiredErrors bindingTestRequestの必須エラーの対応表
var bindingTestRequiredErrors = map[string]error{
	"Name": ErrMainTitleRequired,
}

// TestToBindingError
//
// 上限超過の判定は、ginの実際のbindを通したエラーで検証する
// (ginが読み込みエラーを包まずに返すか、errors.As で取り出せるかを確かめるため)。
// ボディは middleware.BodyLimit と同じく http.MaxBytesReader で包む。
func TestToBindingError(t *testing.T) {
	const maxBytes = 10

	tests := []struct {
		name string
		body string
		// limitBody ボディを http.MaxBytesReader(maxBytes) で包む
		limitBody         bool
		bind              func(c *gin.Context, obj any) error
		expectedErrorBody error
	}{
		{
			name:              "異常_ShouldBindJSONが上限超過で失敗したら変換される",
			body:              `{"name":"` + strings.Repeat("a", maxBytes) + `"}`,
			limitBody:         true,
			bind:              func(c *gin.Context, obj any) error { return c.ShouldBindJSON(obj) },
			expectedErrorBody: ErrRequestBodyTooLarge,
		},
		{
			// 規約同意の更新(UpdateUserAgreements)で使用
			name:              "異常_ShouldBindBodyWithJSONが上限超過で失敗したら変換される",
			body:              `{"name":"` + strings.Repeat("a", maxBytes) + `"}`,
			limitBody:         true,
			bind:              func(c *gin.Context, obj any) error { return c.ShouldBindBodyWithJSON(obj) },
			expectedErrorBody: ErrRequestBodyTooLarge,
		},
		{
			name:              "異常_必須エラーは対応表のsentinelに変換される",
			body:              `{}`,
			bind:              func(c *gin.Context, obj any) error { return c.ShouldBindJSON(obj) },
			expectedErrorBody: ErrMainTitleRequired,
		},
		{
			name:              "異常_それ以外はErrInvalidRequestBodyになる",
			body:              `{"name":`,
			bind:              func(c *gin.Context, obj any) error { return c.ShouldBindJSON(obj) },
			expectedErrorBody: ErrInvalidRequestBody,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := newJsonRequest(http.MethodPost, "/api/v0/test", tt.body)
			rec, c := newTestContext(req, nil, nil)
			if tt.limitBody {
				req.Body = http.MaxBytesReader(rec, req.Body, maxBytes)
			}

			var obj bindingTestRequest
			bindErr := tt.bind(c, &obj)
			require.Error(t, bindErr)

			actualErr := toBindingError(bindErr, bindingTestRequiredErrors)

			assert.ErrorIs(t, actualErr, tt.expectedErrorBody)
		})
	}
}
