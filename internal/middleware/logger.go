package middleware

import (
	"io"
	"jemref_go/internal/config"
	"log/slog"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lmittmann/tint"
)

// CommonLogger 共通ロガーミドルウェア
func CommonLogger(cfg config.Config) gin.HandlerFunc {
	return CommonLoggerWithWriter(cfg, os.Stdout)
}

// CommonLoggerWithWriter 共通ロガーミドルウェア ログ出力先を指定可能(テスト用)
func CommonLoggerWithWriter(cfg config.Config, w io.Writer) gin.HandlerFunc {
	logger := newLogger(w, cfg.Env, cfg.LogLevel)

	// ログ出力しない設定
	skipList := []string{"/api/v0/health"}
	skip := make(map[string]struct{}, len(skipList))
	for _, path := range skipList {
		skip[path] = struct{}{}
	}

	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		if _, ok := skip[path]; ok {
			return
		}

		end := time.Now()
		latency := end.Sub(start)

		if raw != "" {
			path = path + "?" + raw
		}

		status := c.Writer.Status()
		method := c.Request.Method
		level := slog.LevelInfo
		if status >= 400 && status < 500 {
			level = slog.LevelWarn
		} else if status >= 500 {
			level = slog.LevelError
		}

		logger.LogAttrs(
			c.Request.Context(),
			level,
			"HTTP Request",
			slog.String("method", method),
			slog.String("path", path),
			slog.Int("status", status),
			slog.Duration("latency", latency),
			slog.String("ip", c.ClientIP()),
			slog.String("user_agent", c.Request.UserAgent()),
			slog.String("errors", c.Errors.ByType(gin.ErrorTypePrivate).String()),
		)
	}
}

// newLogger ロガー生成 視認性向上のため、ローカルのみtintのロガーを使用する
func newLogger(w io.Writer, env string, logLevel string) *slog.Logger {
	level := parseLogLevel(logLevel)

	if env == "local" {
		return slog.New(
			tint.NewTextHandler(w, &tint.Options{
				Level:       level,
				ReplaceAttr: maskEmailAttr,
			}),
		)
	}

	return slog.New(
		slog.NewJSONHandler(w, &slog.HandlerOptions{
			Level:       level,
			AddSource:   true,
			ReplaceAttr: maskEmailAttr,
		}),
	)
}

// emailPattern メールアドレス形式 クエリ文字列ではURLエンコードされた@(%40)も対象にする
var emailPattern = regexp.MustCompile(`[A-Za-z0-9._%+\-]+(?:@|%40)[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)

// emailMask メールアドレスの置換後の文字列
const emailMask = "***@***"

// maskEmailAttr 文字列属性に含まれるメールアドレスを伏せる
//
// プライバシーポリシー上、ログにメールアドレスを残さない。エラー詳細に含めないことが前提で、
// これは混入した場合の安全網(errors・pathを含む全ての文字列属性が対象)。
func maskEmailAttr(_ []string, a slog.Attr) slog.Attr {
	if a.Value.Kind() == slog.KindString {
		a.Value = slog.StringValue(emailPattern.ReplaceAllString(a.Value.String(), emailMask))
	}
	return a
}

func parseLogLevel(level string) slog.Level {
	switch strings.ToUpper(level) {
	case "DEBUG":
		return slog.LevelDebug
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
