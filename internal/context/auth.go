package context

import (
	"time"

	"github.com/gin-gonic/gin"
)

func GetUserId(c *gin.Context) (int64, bool) {
	// 存在チェック
	val, exists := c.Get(CtxKeyUid)
	if !exists {
		return 0, false
	}

	// 型チェック
	uid, ok := val.(int64)
	if !ok || val == int64(0) {
		return 0, false
	}
	return uid, true
}

func GetFirebaseUid(c *gin.Context) (string, bool) {
	// 存在チェック
	val, exists := c.Get(CtxKeyFirebaseUid)
	if !exists {
		return "", false
	}

	firebaseUid, ok := val.(string)
	if !ok || val == "" {
		return "", false
	}

	return firebaseUid, true
}

func GetPublicUid(c *gin.Context) (string, bool) {
	// 存在チェック
	val, exists := c.Get(CtxKeyPublicUid)
	if !exists {
		return "", false
	}

	publicUid, ok := val.(string)
	if !ok || val == "" {
		return "", false
	}

	return publicUid, true
}

func GetEmail(c *gin.Context) (string, bool) {
	// 存在チェック
	val, exists := c.Get(CtxKeyEmail)
	if !exists {
		return "", false
	}

	// 型チェック
	email, ok := val.(string)
	if !ok || val == "" {
		return "", false
	}
	return email, true
}

// GetAuthTime ユーザが最後にサインイン(再認証)した時刻を返す
func GetAuthTime(c *gin.Context) (time.Time, bool) {
	// 存在チェック
	val, exists := c.Get(CtxKeyAuthTime)
	if !exists {
		return time.Time{}, false
	}

	// 型チェック
	authTime, ok := val.(time.Time)
	if !ok || authTime.IsZero() {
		return time.Time{}, false
	}
	return authTime, true
}
