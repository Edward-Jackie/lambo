package http

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

// shutdownTimeout 是收到退出信号后留给在途请求的最长时间。
const shutdownTimeout = 8 * time.Second

// Run 保持原有签名与调用方式：启动 HTTP 服务，在 SIGINT/SIGTERM 或服务异常时优雅退出。
// 错误只在内部记录，不改变 void 返回值，避免影响 cmd/server/main.go。
func Run(app *gin.Engine, addr string) {
	if err := RunWithGracefulShutdown(context.Background(), app, addr); err != nil {
		log.Printf("HTTP 服务退出：%v", err)
	}
}

// RunWithGracefulShutdown 启动服务并等待退出信号或 server 自身错误。
// ctx 可被上层取消，便于测试与编排；返回后 listener 与连接池均已关闭。
func RunWithGracefulShutdown(ctx context.Context, app *gin.Engine, addr string) error {
	if app == nil {
		return fmt.Errorf("HTTP 引擎为空")
	}
	srv := &http.Server{Addr: addr, Handler: app}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("监听 %s 失败：%w", addr, err)
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	log.Printf("HTTP 服务已启动：%s", addr)
	if err := serveAndWait(ctx, srv, listener); err != nil {
		return err
	}
	log.Printf("HTTP 服务已退出：%s", addr)
	return nil
}

// serveAndWait 在 listener 上服务请求，直到 ctx 被取消或 server 主动退出。
// 收到取消后先执行 Shutdown，再等待 Serve 返回，保证在途请求被处理完才结束。
func serveAndWait(ctx context.Context, srv *http.Server, listener net.Listener) error {
	errCh := make(chan error, 1)
	go func() {
		err := srv.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errCh <- err
	}()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		if err := shutdownServer(srv, shutdownTimeout); err != nil {
			_ = srv.Close()
			<-errCh
			return fmt.Errorf("优雅退出失败：%w", err)
		}
		return <-errCh
	}
}

// shutdownServer 在 timeout 内关闭 server；超时返回错误，由调用方决定是否强制关闭。
func shutdownServer(srv *http.Server, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return srv.Shutdown(ctx)
}
