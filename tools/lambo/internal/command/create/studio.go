package create

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/pkg/helper"
	"github.com/spf13/cobra"
)

//go:embed studio.html studio.css studio.js
var studioAssets embed.FS

func init() {
	studio := &cobra.Command{
		Use: "studio", Short: "打开本机可视化模块配置器，预览后确认生成",
		Long: "仅在本机临时端口提供配置页面。可导入字段定义或批量清单，预检所有文件后一次生成。按 Ctrl+C 退出。",
		Args: cobra.NoArgs, RunE: runStudio,
	}
	studio.Flags().Bool("open", true, "自动打开默认浏览器")
	CmdCreate.AddCommand(studio)
}

func runStudio(cmd *cobra.Command, _ []string) error {
	if dryRun || checkOnly || templatePath != "" || schemaPath != "" {
		return fmt.Errorf("可视化配置器只接受 --root 和 --open，字段定义请从页面导入")
	}
	root, err := helper.FindLamboRoot(rootPath)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("打开本地配置器：%w", err)
	}
	defer listener.Close()
	host, token := listener.Addr().String(), rand.Text()
	// 凭据放在片段中，页面脚本用它构造请求头，不进入请求路径和访问日志。
	url := "http://" + host + "/#" + token
	server := &http.Server{
		Handler:           studioHandler(root, host, token),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 2 * time.Minute, IdleTimeout: time.Minute,
	}
	ctx, cancel := signal.NotifyContext(cmd.Context(), os.Interrupt)
	defer cancel()
	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()
	fmt.Fprintf(cmd.OutOrStdout(), "当前项目 %s\n本地配置器 %s\n按 Ctrl+C 退出。\n", root, url)
	if open, _ := cmd.Flags().GetBool("open"); open {
		opener := map[string]string{"darwin": "open", "linux": "xdg-open"}[runtime.GOOS]
		if opener == "" || exec.CommandContext(ctx, opener, url).Run() != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "无法自动打开，请复制上方地址到本机浏览器。")
		}
	}
	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		// 等正在写入的批次完成，避免退出时留下部分文件。
		return server.Shutdown(context.Background())
	}
}

type studioFile struct {
	Path     string `json:"path"`
	Status   string `json:"status"`
	Content  string `json:"content"`
	Existing string `json:"existing,omitempty"`
}

type studioResult struct {
	Root    string       `json:"root"`
	Files   []studioFile `json:"files,omitempty"`
	Preview string       `json:"preview,omitempty"`
	Message string       `json:"message,omitempty"`
}

// 只公开固定静态资源。预览与写入均验证本机来源和会话，不接受任何服务端路径。
func studioHandler(root, host, token string) http.Handler {
	var mu sync.Mutex
	var lastPreview string
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.Host != host {
			http.Error(w, "主机地址不匹配", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodGet {
			switch r.URL.Path {
			case "/", "/studio.js", "/studio.css":
				name := strings.TrimPrefix(r.URL.Path, "/")
				if name == "" {
					name = "studio.html"
				}
				http.ServeFileFS(w, r, studioAssets, name)
			default:
				http.NotFound(w, r)
			}
			return
		}
		if r.Method != http.MethodPost || (r.URL.Path != "/preview" && r.URL.Path != "/generate") {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Origin") != "http://"+host || r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "配置器凭据无效，请重新打开终端中的地址", http.StatusForbidden)
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
		if err != nil {
			http.Error(w, "清单读取失败，浏览器提交不得超过 2 MiB", http.StatusBadRequest)
			return
		}
		// 串行化多标签页的预检和写入，每次提交都在服务器重新生成与比对。
		mu.Lock()
		defer mu.Unlock()
		previous := lastPreview
		lastPreview = ""
		specs, err := decodeBatch(data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		files, err := prepareFiles(root, "all", specs)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		result := studioResult{Root: root}
		hash := sha256.New()
		hash.Write(data)
		pending, err := inspectFiles(root, files, false, func(file outputFile, status string, existing []byte) {
			// 只有预检无冲突才会发出凭证，写入时同时核对输入、内容和新增文件集合。
			fmt.Fprintf(hash, "\x00%s\x00%s\x00%x", file.Path, status, sha256.Sum256(file.Data))
			if r.URL.Path == "/preview" {
				view := studioFile{Path: file.Path, Status: status, Content: string(file.Data)}
				if status == conflictFile {
					view.Existing = string(existing)
				}
				result.Files = append(result.Files, view)
			}
		})
		digest := fmt.Sprintf("%x", hash.Sum(nil))
		code := http.StatusOK
		switch {
		case err != nil:
			result.Message = err.Error()
			code = http.StatusConflict
		case r.URL.Path == "/preview":
			if len(pending) != 0 {
				result.Preview, lastPreview = digest, digest
			}
		case digest != previous || r.Header.Get("X-Lambo-Preview") != digest:
			result.Message = "预览已失效，清单或文件发生了变化，请重新预览"
			code = http.StatusConflict
		default:
			if err = writeNewFiles(root, pending); err != nil {
				result.Message = err.Error()
				code = http.StatusConflict
			} else {
				var log strings.Builder
				fmt.Fprintf(&log, "已为 %d 个模块新增 %d 个文件，保留 %d 个一致文件。\n", len(specs), len(pending), len(files)-len(pending))
				for _, spec := range specs {
					printIntegration(&log, "all", spec)
				}
				result.Message = log.String()
			}
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(result)
	})
}
