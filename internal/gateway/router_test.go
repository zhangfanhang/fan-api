package gateway

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zhangfanhang/fan-api/internal/billing"
	"github.com/zhangfanhang/fan-api/internal/config"
	"github.com/zhangfanhang/fan-api/internal/provider"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration tests")
	}
	u, err := url.Parse(dsn)
	if err != nil || u.Host == "" {
		t.Fatal("use a PostgreSQL URL")
	}
	open := func(d string) *gorm.DB {
		db, err := gorm.Open(postgres.Open(d), &gorm.Config{})
		if err != nil {
			t.Fatal("test database unreachable")
		}
		pool, _ := db.DB()
		t.Cleanup(func() { pool.Close() })
		return db
	}
	root := open(dsn)
	schema := fmt.Sprintf("fan_test_%d", time.Now().UnixNano())
	if err := root.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Exec("DROP SCHEMA " + schema + " CASCADE") })
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db := open(u.String())
	if err := db.AutoMigrate(&billing.Key{}, &billing.Call{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func request(r http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	return w
}

const chat = "/v1/chat/completions"
const admin = "test-only-admin-credential"
const body = `{"model":"demo","messages":[{"role":"user","content":"Hi"}]}`

func TestGuards(t *testing.T) {
	r := Server{Log: zap.NewNop(), Admin: admin}.Router()
	for _, tc := range []struct {
		method, path, key, body string
		status                  int
	}{
		{"GET", "/admin/keys", "wrong", "", 401}, {"POST", chat, "", body, 401},
		{"POST", chat, "x", body, 400}, {"POST", chat, "x", body + "{}", 400},
		{"POST", chat, "x", strings.Replace(body, "{", `{"stream":true,`, 1), 400},
		{"POST", chat, "x", strings.Replace(body, "{", `{"tools":[],`, 1), 400},
	} {
		if w := request(r, tc.method, tc.path, tc.key, tc.body); w.Code != tc.status {
			t.Fatalf("got %d want %d", w.Code, tc.status)
		}
	}
}

func TestGateway(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := testDB(t)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer fake-upstream-secret" || !strings.Contains(string(b), `"model":"remote-model"`) {
			t.Error("wrong upstream request")
		}
		if strings.Contains(string(b), "fail") {
			http.Error(w, "fake-upstream-secret", 500)
			return
		}
		fmt.Fprint(w, `{"object":"chat.completion","choices":[{"message":{"role":"assistant","content":"yes"},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":4,"total_tokens":14}}`)
	}))
	defer up.Close()
	models := map[string]config.Model{
		"demo":  {Alias: "demo", Model: "local-echo", InputUSD: 1, OutputUSD: 2},
		"other": {Alias: "other", Model: "remote-model", InputUSD: 1.25, OutputUSD: 3.25, Secret: "fake-upstream-secret", BaseURL: up.URL + "/v1"},
	}
	router := Server{DB: db, Models: models, Admin: admin, Log: zap.NewNop()}.Router()
	check := func(method, path, key, data string, code int) string {
		t.Helper()
		w := request(router, method, path, key, data)
		if w.Code != code || strings.Contains(w.Body.String(), "fake-upstream-secret") {
			t.Fatalf("%s got %d want %d or leaked secret", path, w.Code, code)
		}
		return w.Body.String()
	}
	create := func() string {
		var out struct{ Token string }
		raw := check("POST", "/admin/keys", admin, `{"name":"test","budget_cents":100,"rpm":3,"enabled":true}`, 201)
		if json.Unmarshal([]byte(raw), &out) != nil || !strings.HasPrefix(out.Token, "fan-") {
			t.Fatal("missing key")
		}
		return out.Token
	}
	key := create()
	second := create()
	check("POST", chat, admin, body, 401)
	check("GET", "/admin/keys", key, "", 401)
	raw := check("GET", "/admin/keys", admin, "", 200)
	if strings.Contains(raw, key) || strings.Contains(raw, digest(key)) {
		t.Fatal("key leaked")
	}
	check("POST", chat, key, body, 200)
	other := strings.Replace(body, "demo", "other", 1)
	check("POST", chat, key, other, 200)
	check("POST", chat, key, strings.Replace(other, "Hi", "fail", 1), 502)
	check("POST", chat, key, body, 429)
	check("POST", chat, second, body, 200)

	var data struct {
		Key    billing.Key
		Models []billing.Summary
		Calls  []billing.Call
	}
	raw = check("GET", "/admin/keys/1/usage", admin, "", 200)
	if json.Unmarshal([]byte(raw), &data) != nil || len(data.Models) != 2 || len(data.Calls) != 3 ||
		data.Key.Spent != 20000+25500 || data.Calls[0].Cost != 0 || data.Calls[1].InputRate != 1250 {
		t.Fatalf("wrong ledger %s", raw)
	}
	if _, err := billing.Settle(db, data.Calls[1], provider.Usage{Input: 1}, "ok"); err == nil {
		t.Fatal("duplicated debit")
	}
	var k billing.Key
	db.First(&k, 1)
	if k.Spent != 45500 {
		t.Fatal("duplicate debit not rolled back")
	}
	update := func(enabled bool) {
		check("PUT", "/admin/keys/1", admin, fmt.Sprintf(`{"name":"updated","budget_cents":1,"rpm":4,"enabled":%t}`, enabled), 204)
	}
	update(false)
	check("POST", chat, key, body, 401)
	update(true)
	check("POST", chat, key, strings.Replace(body, "{", `{"max_tokens":8192,`, 1), 402)
	check("POST", chat, key, body, 200)
}

func TestConcurrentLimit(t *testing.T) {
	db := testDB(t)
	model := config.Model{Alias: "demo", InputUSD: 1, OutputUSD: 2}
	r := provider.Request{MaxTokens: 512}
	k := billing.Key{Digest: "concurrent", Budget: r.Reserve(model), RPM: 50, Enabled: true}
	if err := db.Create(&k).Error; err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan billing.Call, 12)
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, err := billing.Admit(db, k.Digest, model, r)
			if err == nil {
				results <- c
			} else if err != billing.ErrBudget {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	close(results)
	if len(results) != 1 {
		t.Fatalf("%d admitted, want 1", len(results))
	}
	if _, err := billing.Settle(db, <-results, provider.Usage{}, "upstream_error"); err != nil {
		t.Fatal(err)
	}
	if _, err := billing.Admit(db, k.Digest, model, r); err != nil {
		t.Fatalf("failed request did not release reservation: %v", err)
	}
	if err := db.Model(&billing.Call{}).Where("key_id = ?", k.ID).Update("created_at", time.Now().Add(-6*time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := billing.Admit(db, k.Digest, model, r); err != nil {
		t.Fatal("stale reservation was not reclaimed", err)
	}
	var expired int64
	db.Model(&billing.Call{}).Where("status = ?", "expired").Count(&expired)
	if expired != 1 {
		t.Fatal("missing expired record")
	}
}
