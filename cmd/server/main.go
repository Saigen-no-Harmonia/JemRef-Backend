// @title JemRef Beta API
// @version 1.0
// @license.name Capra
// @description JemRef Beta backend API
// @description This API requires a valid Firebase ID Token.
// @description Requests without authentication will be rejected.
// @description All endpoints except /health also require the X-API-Key header.
// @host localhost:8080
// @BasePath /api/v0
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
package main

import (
	"context"
	"fmt"
	"jemref_go/internal/config"
	"jemref_go/internal/infrastructure"
	"log"
	"os/signal"
	"syscall"

	firebase "firebase.google.com/go/v4"
	"github.com/gin-gonic/gin"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	log.Print("initializing config")
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to initialize config: %w", err)
	}

	// DB初期化
	log.Print("initializing database")
	log.Printf("DB_HOST=%s, DB_Port=%s, DB_Name=%s, DB_User=%s",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		cfg.DBUser,
	)

	db, err := infrastructure.NewDB(cfg)
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	// DB接続先・認証情報の誤りを先に検出しておく
	if err := pingDB(context.Background(), db, dbPingTimeout); err != nil {
		return fmt.Errorf("failed to connect database: %w", err)
	}

	// firebase初期化
	log.Print("initializing firebase app")
	app, err := firebase.NewApp(context.Background(), nil, firebaseOptions(cfg)...)
	if err != nil {
		return fmt.Errorf("failed to initialize firebase app: %w", err)
	}
	client, err := app.Auth(context.Background())
	if err != nil {
		return fmt.Errorf("failed to initialize firebase client: %w", err)
	}

	// gin.SetModeはプロセス全体に効くため、newRouterに含めずここで設定する
	setGinMode(cfg.Env)

	r, err := newRouter(cfg, db, client)
	if err != nil {
		return err
	}

	// サーバ実行
	log.Print("server starting")
	srv := newServer(cfg.Addr, r)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	return serve(ctx, srv)
}

// setGinMode ENV=localのときのみdebugモード、それ以外はreleaseモードにする
func setGinMode(env string) {
	if env == "local" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
}
