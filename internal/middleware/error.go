package middleware

import (
	"errors"

	"jemref_go/internal/apperr"
)

// ErrTestUnexpected 分岐でカバーしていない予期しないエラーのテスト用
// apperr.Errorにしないことで、変換されず500に落ちることを検証できる。
var ErrTestUnexpected = errors.New("middleware test unexpected")

// 認証失敗の各原因はレスポンスを共通化する(どの段階で失敗したかを漏らさない)。
// 原因はログにのみ残すため、Err()ではなくNew()で定義
var (
	ErrRequireAuthHeader    = apperr.Unauthorized.New("Authorizationヘッダがありません。")
	ErrRequireBearerToken   = apperr.Unauthorized.New("Bearerトークンがありません。")
	ErrRequireFirebaseUid   = apperr.Unauthorized.New("Firebase Uidがありません。")
	ErrInvalidFirebaseToken = apperr.Unauthorized.New("Firebase tokenが不正です。")
	ErrRequireEmail         = apperr.Unauthorized.New("Firebaseからのメールアドレス取得に失敗しました。")
	ErrRequireApiKey        = apperr.Unauthorized.New("X-API-Keyヘッダがありません。")
	ErrInvalidApiKey        = apperr.Unauthorized.New("APIキーが不正です。")
	ErrRequireAuthTime      = apperr.Unauthorized.New("auth_timeがありません。")
)

// ボディの上限超過。Content-Lengthで判定できない場合(chunked等)は、
// 読み込み時に handler.ErrRequestBodyTooLarge として検出される。
var ErrRequestBodyTooLarge = apperr.PayloadTooLarge.New("Content-Lengthが上限を超えています。")

var (
	ErrUserAlreadyExists = apperr.UserAlreadyExists.New("会員登録済みのユーザです。")
	ErrUserDeleted       = apperr.UserDeleted.New("削除済みのユーザです。")
)

// ErrRecentAuthRequired 最終認証から許容時間を超えている(フロントは再認証してから再送する)
var ErrRecentAuthRequired = apperr.RecentAuthRequired.New("最終認証から許容時間を超えています。")
