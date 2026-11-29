package main

import (
	"context"
	"net"
	"net/http"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// serveTestTimeout serveが返るまでの待ち時間の上限(返らない場合にテストを止めない)
const serveTestTimeout = 5 * time.Second

// freeAddr 空いているポートのアドレスを返す
//
// 一度Listenしてポートを確保し、すぐに閉じたアドレスを使う。
func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	return addr
}

// startServe serveをgoroutineで実行し、戻り値を受け取るチャネルを返す
func startServe(ctx context.Context, srv *http.Server) <-chan error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- serve(ctx, srv)
	}()
	return errCh
}

// waitServe serveの戻り値を待つ。serveTestTimeout以内に返らなければテストを失敗させる
func waitServe(t *testing.T, errCh <-chan error) error {
	t.Helper()
	select {
	case err := <-errCh:
		return err
	case <-time.After(serveTestTimeout):
		require.FailNow(t, "serve did not return")
		return nil
	}
}

func TestServe_正常(t *testing.T) {
	t.Run("正常_ctxをキャンセルするとnilを返す", func(t *testing.T) {
		addr := freeAddr(t)
		srv := newServer(addr, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}))

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		errCh := startServe(ctx, srv)

		// 起動前にcancelするとListenAndServeを経由しないため、応答を返すまで待ってから停止する
		require.Eventually(t, func() bool {
			resp, err := http.Get("http://" + addr)
			if err != nil {
				return false
			}
			resp.Body.Close()
			return resp.StatusCode == http.StatusNoContent
		}, serveTestTimeout, 10*time.Millisecond)

		cancel()

		assert.NoError(t, waitServe(t, errCh))
	})
}

func TestServe_異常(t *testing.T) {
	t.Run("異常_ポート使用中でエラーを返す", func(t *testing.T) {
		// ポートを先に確保しておく
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		defer ln.Close()

		srv := newServer(ln.Addr().String(), http.NotFoundHandler())

		// ctxはキャンセルしない(起動失敗だけでserveが返ることを検証する)
		errCh := startServe(context.Background(), srv)

		assert.ErrorIs(t, waitServe(t, errCh), syscall.EADDRINUSE)
	})
}
