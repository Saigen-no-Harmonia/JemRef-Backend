package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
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
	}, nil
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
