package nacosconfig

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestLoadFromNacosUsesPublishedDSN(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/nacos/v1/auth/login":
			if r.Method != http.MethodPost || r.PostFormValue("username") != "reader" || r.PostFormValue("password") != "secret" {
				t.Error("wrong login request")
			}
			_, _ = w.Write([]byte(`{"accessToken":"test-token"}`))
		case "/nacos/v1/cs/configs":
			q := r.URL.Query()
			if q.Get("dataId") != "jra" || q.Get("group") != "DEFAULT_GROUP" || q.Get("tenant") != "public" || q.Get("accessToken") != "test-token" {
				t.Error("wrong configuration request")
			}
			_, _ = w.Write([]byte("database:\n  driver: mysql\n  mysql:\n    dsn: published:secret@(mysql:3306)/jra?parseTime=true\nhttp:\n  port: 8080\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	t.Setenv("JRA_NACOS_ADDR", server.URL)
	t.Setenv("JRA_NACOS_USERNAME", "reader")
	t.Setenv("JRA_NACOS_PASSWORD", "secret")
	t.Setenv("JRA_NACOS_DATA_ID", "")
	t.Setenv("JRA_NACOS_GROUP", "")
	t.Setenv("JRA_NACOS_NAMESPACE", "")
	t.Setenv("JRA_DB_DSN", "ignored:wrong@(wrong:3306)/wrong")
	cfg, err := LoadFromEnv(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cfg.Database.Mysql.Dsn, "@(mysql:3306)/jra") || strings.Contains(cfg.Database.Mysql.Dsn, "wrong") {
		t.Fatal("DSN did not come from Nacos")
	}
}

func TestLoadFailsClosedOnMissingConfiguration(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/nacos/v1/auth/login" {
			_, _ = w.Write([]byte(`{"accessToken":"test-token"}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	_, err := Load(context.Background(), Options{Address: server.URL, Username: "reader", Password: "secret", DataID: "jra", Group: "DEFAULT_GROUP", Namespace: "public"})
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("expected missing config error, got %v", err)
	}
}

func TestLiveNacosConfiguration(t *testing.T) {
	if os.Getenv("JRA_NACOS_TEST_LIVE") != "1" {
		t.Skip("set JRA_NACOS_TEST_LIVE=1 for a live read-only check")
	}
	cfg, err := LoadFromEnv(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Database.Mysql.Dsn == "" {
		t.Fatal("Nacos config has no MySQL DSN")
	}
}
