package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"
)

// shutdownTimeout 停止シグナル受信後、処理中のリクエストの完了を待つ上限
const shutdownTimeout = 20 * time.Second

// newServer タイムアウトを設定したhttp.Serverを生成する
func newServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

// serve サーバを起動し、ctxが終了したら処理中のリクエストを待って停止する
//
// 起動に失敗した場合(ポート使用中等)はそのエラーを返す。
// ctxは呼び出し側で停止シグナルと紐づける(テストではcancelで停止を再現できる)。
func serve(ctx context.Context, srv *http.Server) error {
	// ListenAndServeはブロックするため別goroutineで実行、エラーはerrChで受け取る
	errCh := make(chan error, 1)
	go func() {
		log.Printf("listening addr: %v", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh: // サーバエラーの場合
		return fmt.Errorf("server error: %w", err)
	case <-ctx.Done(): // 停止シグナルの場合
	}

	log.Print("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("failed to shutdown: %w", err)
	}

	return nil
}
