package main

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed index.html
var page []byte

// 演示板单独存库，避免未来连接 GitHub 后误把模拟审批同步到真实仓库。
func openBoard(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS demo_board(
 id INTEGER PRIMARY KEY CHECK(id=1), version INTEGER NOT NULL, state TEXT NOT NULL);
 INSERT OR IGNORE INTO demo_board VALUES (1,0,'null');`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func handler(db *sql.DB, addr string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != addr || r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+addr {
			http.Error(w, "仅限本机工作台", 403)
			return
		}
		if r.URL.Path == "/" && r.Method == "GET" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		if r.URL.Path != "/board" || r.Header.Get("X-Desk") != "demo" {
			http.NotFound(w, r)
			return
		}
		switch r.Method {
		case "GET":
			var rev int64
			var raw string
			if err := db.QueryRow("SELECT version,state FROM demo_board WHERE id=1").Scan(&rev, &raw); err != nil {
				http.Error(w, "无法读取本地演示库", 500)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"rev":%d,"state":%s}`, rev, raw)
		case "PUT":
			var req struct {
				Rev   int64
				State struct {
					Items     []json.RawMessage `json:"items"`
					Factories []json.RawMessage `json:"factories"`
				}
			}
			data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
			if err != nil || json.Unmarshal(data, &req) != nil || req.State.Items == nil || len(req.State.Factories) < 5 {
				http.Error(w, "数据无效或超过 4 MiB，未保存", 400)
				return
			}
			// 同时打开两个标签时，只接受基于最新版本的整板变更。
			raw, _ := json.Marshal(req.State)
			result, err := db.Exec("UPDATE demo_board SET state=?, version=version+1 WHERE id=1 AND version=?", string(raw), req.Rev)
			if err != nil {
				http.Error(w, "保存失败，请检查本机磁盘", 500)
				return
			}
			if n, err := result.RowsAffected(); err != nil || n != 1 {
				http.Error(w, "另一窗口已更新看板，本次未保存。请刷新后重试", 409)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "不支持此操作", 405)
		}
	})
}

func run() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// 便携版固定以程序目录为准，避免双击与从终端启动打开不同的库。
	path := flag.String("db", filepath.Join(filepath.Dir(exe), "data", "prototype.sqlite3"), "演示数据库位置")
	noOpen := flag.Bool("no-open", false, "仅打印本机地址")
	port := flag.Int("port", 17763, "本机端口，0 自动选择")
	flag.Parse()
	listener, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		return fmt.Errorf("本机端口不可用，请检查是否已打开工作台。%w", err)
	}
	defer listener.Close()
	if err := os.MkdirAll(filepath.Dir(*path), 0700); err != nil {
		return err
	}
	db, err := openBoard(*path)
	if err != nil {
		return fmt.Errorf("无法读写 %s，请确认程序所在目录可写。%w", *path, err)
	}
	defer db.Close()
	addr := listener.Addr().String()
	url := "http://" + addr + "/"
	fmt.Printf("goodnight   %s\nSQLite   %s\n本机交互原型 · 关闭此窗口停止工作台\n", url, *path)
	if !*noOpen {
		cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "rundll32.exe"), "url.dll,FileProtocolHandler", url)
		if err := cmd.Start(); err == nil {
			go cmd.Wait()
		}
	}
	srv := http.Server{Handler: handler(db, addr), ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}
	return srv.Serve(listener)
}

func main() {
	if err := run(); err != nil {
		log.Print(err)
		fmt.Println("按回车退出")
		fmt.Scanln()
		os.Exit(1)
	}
}
