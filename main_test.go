package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPersistence(t *testing.T) {
	p := filepath.Join(t.TempDir(), "测试.db")
	if err := os.WriteFile(p, nil, 0600); err != nil {
		t.Fatal(err)
	}
	db, err := openBoard(p)
	if err != nil {
		t.Fatal(p, err)
	}
	if _, err = db.Exec("UPDATE demo_board SET version=3"); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = openBoard(p)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var v int
	if err = db.QueryRow("SELECT version FROM demo_board").Scan(&v); err != nil || v != 3 {
		t.Fatal(v, err)
	}
}

func TestBoard(t *testing.T) {
	db, err := openBoard(filepath.Join(t.TempDir(), "new.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const addr = "127.0.0.1:17763"
	h := handler(db, addr)
	const first = `{"rev":0,"state":{"factories":[{},{},{},{},{}],"items":[{"title":"第一个问题"}]}}`
	for _, tc := range []struct {
		method, origin, body string
		want                 int
	}{
		{http.MethodPut, "http://wrong.example", first, 403},
		{http.MethodPut, "http://" + addr, "{}", 400},
		{http.MethodPut, "http://" + addr, first, 204},
		{http.MethodPut, "http://" + addr, strings.Replace(first, "第一个问题", "旧标签的修改", 1), 409},
		{http.MethodGet, "", "", 200},
	} {
		r := httptest.NewRequest(tc.method, "http://"+addr+"/board", strings.NewReader(tc.body))
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("X-Desk", "demo")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatalf("期望 %d，实际 %d，%s", tc.want, w.Code, w.Body.String())
		}
		if tc.method == http.MethodGet && !strings.Contains(w.Body.String(), "第一个问题") {
			t.Fatal("失效写入覆盖了最新数据")
		}
	}
}
