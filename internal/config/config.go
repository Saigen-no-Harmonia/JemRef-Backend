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

	var trustedProxies []string
	if p := os.Getenv("TRUSTED_PROXIES"); p != "" {
		tpslice := strings.Split(p, ",")
		for _, tp := range tpslice {
			if tpstr := strings.TrimSpace(tp); tpstr != "" {
				trustedProxies = append(trustedProxies, tpstr)
			}
		}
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
