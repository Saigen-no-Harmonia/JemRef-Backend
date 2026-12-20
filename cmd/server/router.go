package main

import (
	"database/sql"
	"fmt"
	"jemref_go/internal/api"
	"jemref_go/internal/config"
	"jemref_go/internal/domain/id"
	"jemref_go/internal/handler"
	infraDB "jemref_go/internal/infrastructure/db"
	"jemref_go/internal/middleware"
	"jemref_go/internal/usecase"
	"log"
	"time"

	_ "jemref_go/docs"

	"firebase.google.com/go/v4/auth"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// maxRequestBodyBytes リクエストボディの上限(Apacheの LimitRequestBody と揃える)
const maxRequestBodyBytes = 1 << 20 // 1MiB

// recentAuthMaxAge 重要操作(退会)で許容する最終サインインからの経過時間
const recentAuthMaxAge = 5 * time.Minute

// newRouter ミドルウェア・ルーティングを組み立てる
//
// db / client は各コンストラクタが保持するだけで組み立て時には使わないため、
// テストでは nil を渡せる(nil のまま db / client に触れるルートへリクエストすると panic する)。
func newRouter(cfg config.Config, db *sql.DB, client *auth.Client) (*gin.Engine, error) {
	// middlewareの初期化
	log.Print("initializing middleware")
	r := gin.New()
	setupMiddleware(r, cfg)

	// プロキシ用許可設定
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, fmt.Errorf("proxy config err: %w", err)
	}

	// ルーティング
	log.Print("initializing routing")
	healthHandler := handler.NewHealthHandler(db)
	generalHandler := newGeneralHandler(db)
	recordHandler := newRecordHandler(db)
	userHandler := newUserHandler(db, client)

	// APIキー検証なしルート ----------------------------------------------
	// 公開用のドキュメントはGitHub Pagesで配信するため、Swagger UIはローカルでのみ提供する
	if cfg.Env == "local" {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}
	r.GET("/api/v0/health", healthHandler.Health)

	// APIキー検証ありルート(以降のグループはすべてこのグループから派生させる) ----
	api := r.Group("/api/v0")
	// 未認証のリクエストを先に弾くため、APIキー検証 → ボディ上限の順にする
	api.Use(
		middleware.ApiKeyAuth(cfg.ApiKeys),
		middleware.BodyLimit(maxRequestBodyBytes),
	)

	// ユーザ認証なしルート ------------------------------------------------
	api.GET("/policies/:"+handler.ParamPolicyType, generalHandler.GetPolicies)

	// ユーザ認証ありルート ------------------------------------------------

	authUC := newAuthUsecase(db, client)
	// 会員登録用
	join := api.Group("")
	join.Use(
		middleware.FirebaseAuth(client),
		middleware.ChkUnregistered(authUC),
	)
	join.POST("/join", userHandler.CreateUser)

	// 共通認証
	auth := api.Group("")
	auth.Use(
		middleware.FirebaseAuth(client),
		middleware.FindCurrentUser(authUC),
	)

	// 直近の再認証を要する重要操作(共通認証から派生させる)
	recentAuth := auth.Group("")
	recentAuth.Use(middleware.RequireRecentAuth(recentAuthMaxAge, time.Now))

	// ルーティング登録
	recordHandler.RegisterRoutes(auth)
	userHandler.RegisterRoutes(auth)
	userHandler.RegisterRecentAuthRoutes(recentAuth)
	log.Print("finish routing")

	return r, nil
}

func setupMiddleware(r *gin.Engine, cfg config.Config) {
	r.Use(gin.Recovery())

	// logger → ErrorHandler の初期化順には依存関係がある。
	// Loggerはc.NextでErrorHandlerによるレスポンス/ログ出力内容の確定を待つ
	r.Use(middleware.CommonLogger(cfg))
	r.Use(api.ErrorHandler())
}

func newRecordHandler(db *sql.DB) *handler.RecordHandler {
	recordRepo := infraDB.NewRecordRepositoryImpl(db)
	txManager := infraDB.NewTxManager(db)
	idGen := id.NewUlidGenerator()
	uc := usecase.NewRecordUsecaseImpl(recordRepo, txManager, idGen)
	return handler.NewRecordHandler(uc)
}

func newUserHandler(db *sql.DB, client *auth.Client) *handler.UserHandler {
	userRepo := infraDB.NewUserRepositoryImpl(db)
	generalRepo := infraDB.NewGeneralRepositoryImpl(db)
	firebaseRepo := infraDB.NewFirebaseRepositoryImpl(client)
	idGen := id.NewUlidGenerator()
	uc := usecase.NewUserUsecaseImpl(userRepo, generalRepo, firebaseRepo, idGen)
	return handler.NewUserHandler(uc)
}

func newGeneralHandler(db *sql.DB) *handler.GeneralHandler {
	repo := infraDB.NewGeneralRepositoryImpl(db)
	uc := usecase.NewGeneralUsecaseImpl(repo)
	return handler.NewGeneralHandler(uc)
}

func newAuthUsecase(db *sql.DB, c *auth.Client) *usecase.AuthUsecaseImpl {
	userRepo := infraDB.NewUserRepositoryImpl(db)
	FirebaseRepo := infraDB.NewFirebaseRepositoryImpl(c)
	return usecase.NewAuthUsecaseImpl(userRepo, FirebaseRepo)
}
