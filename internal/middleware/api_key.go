package middleware

import (
	"crypto/sha256"
	"crypto/subtle"

	"github.com/gin-gonic/gin"
)

// HeaderApiKey 呼び出し元識別するAPIキーのヘッダ名
const HeaderApiKey = "X-API-Key"

// ApiKeyAuth X-API-Keyヘッダが登録済みのAPIキーのいずれかと一致することを検証する。
//
// ユーザ単位の認証(FirebaseAuth)とは別に、呼び出し元が自システムのサーバであることを確かめる。
// 比較はsha256したうえで定数時間で行い、一致までの時間やキー長の差から内容を推測させない。
// apiKeysが空なら全リクエストを拒否する(安全側)。
func ApiKeyAuth(apiKeys []string) gin.HandlerFunc {
	hashedKeys := make([][sha256.Size]byte, 0, len(apiKeys))
	for _, k := range apiKeys {
		hashedKeys = append(hashedKeys, sha256.Sum256([]byte(k)))
	}

	return func(c *gin.Context) {
		apiKey := c.GetHeader(HeaderApiKey)
		if apiKey == "" {
			c.Error(ErrRequireApiKey)
			c.Abort()
			return
		}

		hashed := sha256.Sum256([]byte(apiKey))
		// 一致した時点で抜けず全キーと比較し、何本目で一致したかを処理時間に出さない
		matched := 0
		for _, k := range hashedKeys {
			matched |= subtle.ConstantTimeCompare(hashed[:], k[:])
		}
		if matched != 1 {
			c.Error(ErrInvalidApiKey)
			c.Abort()
			return
		}
	}
}
