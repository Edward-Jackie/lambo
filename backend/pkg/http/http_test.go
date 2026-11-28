package http

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestShutdownServerWithShortTimeout(t *testing.T) {
	// 无活跃连接时 Shutdown 应立即返回；短超时也用于证明辅助函数可注入时长。
	srv := &http.Server{Handler: gin.New()}
	if err := shutdownServer(srv, 200*time.Millisecond); err != nil {
		t.Fatalf("无活跃连接时应立即优雅关闭，实际：%v", err)
	}
}

func TestServeAndWaitStopsOnCancel(t *testing.T) {
	gin.SetMode(gin.TestMode)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	engine := gin.New()
	engine.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })
	srv := &http.Server{Handler: engine}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serveAndWait(ctx, srv, listener) }()

	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://" + listener.Addr().String() + "/ping")
	if err != nil {
		t.Fatalf("服务未就绪：%v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("状态码 = %d，期望 200", resp.StatusCode)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("收到取消后应优雅退出并返回 nil，实际：%v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("优雅退出超时")
	}
}

type getResult struct {
	code int
	err  error
}

func TestServeAndWaitDrainsInFlightRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	engine := gin.New()
	engine.GET("/slow", func(c *gin.Context) {
		close(started)
		time.Sleep(150 * time.Millisecond)
		c.String(http.StatusOK, "done")
	})
	srv := &http.Server{Handler: engine}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serveAndWait(ctx, srv, listener) }()

	resultCh := make(chan getResult, 1)
	go func() {
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Get("http://" + listener.Addr().String() + "/slow")
		if err != nil {
			resultCh <- getResult{err: err}
			return
		}
		_ = resp.Body.Close()
		resultCh <- getResult{code: resp.StatusCode}
	}()

	// 请求已进入 handler（即 server 已登记为活跃连接）后再触发退出。
	<-started
	cancel()
	select {
	case result := <-resultCh:
		if result.err != nil {
			t.Fatalf("优雅退出不应中断在途请求，实际：%v", result.err)
		}
		if result.code != http.StatusOK {
			t.Fatalf("在途请求状态码 = %d，期望 200", result.code)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("在途请求未在超时内完成")
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("优雅退出应返回 nil，实际：%v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("优雅退出超时")
	}
}

func TestRunWithGracefulShutdownRejectsNilEngine(t *testing.T) {
	if err := RunWithGracefulShutdown(context.Background(), nil, "127.0.0.1:0"); err == nil {
		t.Fatal("空引擎应返回错误而不是启动服务")
	}
}
