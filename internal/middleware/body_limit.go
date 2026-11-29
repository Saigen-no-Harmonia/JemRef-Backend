package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// BodyLimit リクエストボディの大きさを maxBytes までに制限する
//
// Content-Lengthで上限超過が分かる場合は、ボディを読まずに拒否する。
// Content-Lengthが不明(chunked)または偽られている場合に備え、ボディを http.MaxBytesReader で包む。
// その場合は上限を超えた時点で読み込みが *http.MaxBytesError で失敗し、
// ハンドラの bind エラーとして handler.ErrRequestBodyTooLarge に変換される。
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxBytes {
			c.Error(fmt.Errorf("content-length=%d, limit=%d: %w", c.Request.ContentLength, maxBytes, ErrRequestBodyTooLarge))
			c.Abort()
			return
		}

		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
	}
}
