package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// 起動時の設定エラー(Loadが返し、mainで起動を中断する)
var (
	// ErrEmulatorNotAllowed Emulator接続先が設定されているとAdmin SDKが署名のないトークンを受け入れるため、local以外では禁止する
	ErrEmulatorNotAllowed = errors.New("FIREBASE_AUTH_EMULATOR_HOST must not be set unless ENV=local")
	// ErrFirebaseCredentialsRequired local以外ではADCの探索に頼らず、認証情報ファイルを明示させる
	ErrFirebaseCredentialsRequired = errors.New("FIREBASE_CREDENTIALS_FILE is required unless ENV=local")
)

type Config struct {
	Addr           string
	DBHost         string
	DBUser         string
	DBPort         string
	DBPassword     string
	DBName         string
	Env            string
	TrustedProxies []string
	LogLevel       string
	ApiKeys        []string
	// FirebaseCredentialsFile サービスアカウントの認証情報ファイルのパス(localでは未設定可)
	FirebaseCredentialsFile string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	env := getenv("ENV", "release")
	addr := getenv("APP_ADDR", "127.0.0.1:8080")
	host := mustGetenv("DB_HOST")
	user := mustGetenv("DB_USER")
	port := mustGetenv("DB_PORT")
	password := mustGetenv("DB_PASS")
	name := mustGetenv("DB_NAME")
	logLevel := mustGetenv("LOG_LEVEL")

	// 入れ替え中は新旧のキーを並べて指定できるよう、カンマ区切りで複数受け付ける
	apiKeys := splitCsv(mustGetenv("API_KEYS"))
	if len(apiKeys) == 0 {
		log.Fatalf("API_KEYS is required")
	}

	trustedProxies := splitCsv(os.Getenv("TRUSTED_PROXIES"))

	credentialsFile := os.Getenv("FIREBASE_CREDENTIALS_FILE")
	if err := validateFirebase(env, os.Getenv("FIREBASE_AUTH_EMULATOR_HOST"), credentialsFile); err != nil {
		return Config{}, fmt.Errorf("invalid firebase config: %w", err)
	}

	return Config{
		Env:            env,
		Addr:           addr,
		TrustedProxies: trustedProxies,
		DBHost:         host,
		DBUser:         user,
		DBPort:         port,
		DBPassword:     password,
		DBName:         name,
		LogLevel:       logLevel,
		ApiKeys:        apiKeys,

		FirebaseCredentialsFile: credentialsFile,
	}, nil
}

// validateFirebase ENVとFirebase関連の設定の組み合わせを検証する
//
// emulatorHostはAdmin SDKが環境変数から直接読むため、Configには持たせず検証にだけ使う。
// どちらにも違反する場合は、より危険なEmulatorの設定を先に検出する。
func validateFirebase(env, emulatorHost, credentialsFile string) error {
	if env == "local" {
		return nil
	}
	if emulatorHost != "" {
		return ErrEmulatorNotAllowed
	}
	if credentialsFile == "" {
		return ErrFirebaseCredentialsRequired
	}
	return nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func mustGetenv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("%s is required", key)
	}
	return v
}

// splitCsv カンマ区切りの値を分割し、前後の空白を除く(空要素は捨てる)
func splitCsv(s string) []string {
	var values []string
	for _, v := range strings.Split(s, ",") {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			values = append(values, trimmed)
		}
	}
	return values
}
