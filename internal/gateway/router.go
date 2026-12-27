package gateway

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zhangfanhang/fan-api/internal/billing"
	"github.com/zhangfanhang/fan-api/internal/config"
	"github.com/zhangfanhang/fan-api/internal/provider"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Server struct {
	DB     *gorm.DB
	Models map[string]config.Model
	Admin  string
	Log    *zap.Logger
}

func (s Server) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, _ any) { s.Log.Error("handler panic"); fail(c, 500, "internal_error") }))
	r.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("X-Frame-Options", "DENY")
		c.Next()
	})
	r.GET("/healthz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		db, err := s.DB.DB()
		if err != nil || db.PingContext(ctx) != nil {
			fail(c, 503, "db_unavailable")
			return
		}
		c.JSON(200, gin.H{"status": "ok"})
	})
	r.POST("/v1/chat/completions", s.chat)
	admin := r.Group("/admin", func(c *gin.Context) {
		token := bearer(c)
		if token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(s.Admin)) != 1 {
			fail(c, 401, "invalid_admin_key")
			return
		}
		c.Next()
	})
	admin.GET("/keys", s.list)
	admin.POST("/keys", s.create)
	admin.PUT("/keys/:id", s.update)
	admin.GET("/keys/:id/usage", s.usage)
	r.StaticFile("/", "web/dist/index.html")
	r.StaticFile("/logo.svg", "web/dist/logo.svg")
	r.Static("/assets", "web/dist/assets")
	return r
}

func bearer(c *gin.Context) string {
	kind, value, _ := strings.Cut(c.GetHeader("Authorization"), " ")
	if !strings.EqualFold(kind, "Bearer") {
		return ""
	}
	return strings.TrimSpace(value)
}
func digest(key string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(key))) }
func fail(c *gin.Context, status int, code string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"message": code, "type": "gateway_error", "code": code}})
}
func decode(c *gin.Context, dst any) bool {
	d := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	d.DisallowUnknownFields()
	return d.Decode(dst) == nil && d.Decode(new(any)) == io.EOF
}
func (s Server) chat(c *gin.Context) {
	token := bearer(c)
	if token == "" {
		fail(c, 401, "invalid_api_key")
		return
	}
	var r provider.Request
	if !decode(c, &r) || !r.Validate() {
		fail(c, 400, "invalid_request")
		return
	}
	m, ok := s.Models[r.Model]
	if !ok {
		fail(c, 400, "unknown_model")
		return
	}

	call, err := billing.Admit(s.DB.WithContext(c.Request.Context()), digest(token), m, r)
	switch err {
	case nil:
	case billing.ErrKey:
		fail(c, 401, err.Error())
		return
	case billing.ErrRate:
		fail(c, 429, err.Error())
		return
	case billing.ErrBudget:
		fail(c, 402, err.Error())
		return
	default:
		fail(c, 503, "db_unavailable")
		return
	}
	id := fmt.Sprintf("chatcmpl-%d", call.ID)
	c.Header("X-Request-ID", id)
	reply, upErr := provider.Chat(c.Request.Context(), m, r)
	status, httpStatus := "ok", 200
	if errors.Is(upErr, context.DeadlineExceeded) {
		status, httpStatus = "timeout", 504
	} else if upErr != nil {
		status, httpStatus = upErr.Error(), 502
	}

	// Finish bookkeeping even if the browser has disconnected.
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cost, err := billing.Settle(s.DB.WithContext(ctx), call, reply.Usage, status)
	if err != nil {
		s.Log.Error("settlement failed", zap.Int64("call", call.ID))
		fail(c, 503, "settlement_failed")
		return
	}
	s.Log.Info("chat", zap.Int64("call", call.ID), zap.String("alias", m.Alias), zap.String("status", status))
	if upErr != nil {
		fail(c, httpStatus, status)
		return
	}
	c.Header("X-Cost-Nano-USD", strconv.FormatInt(cost, 10))
	reply.ID = id
	c.JSON(200, reply)
}

type settings struct {
	Name    string `json:"name"`
	Budget  int64  `json:"budget_cents"`
	RPM     int64  `json:"rpm"`
	Enabled *bool  `json:"enabled"`
}

func readSettings(c *gin.Context) (settings, bool) {
	var f settings
	ok := decode(c, &f)
	f.Name = strings.TrimSpace(f.Name)
	if !ok || len(f.Name) == 0 || len(f.Name) > 120 || f.Budget < 1 || f.Budget > 100000000 || f.RPM < 1 || f.RPM > 100000 || f.Enabled == nil {
		fail(c, 400, "invalid_settings")
		return f, false
	}
	return f, true
}
func (s Server) create(c *gin.Context) {
	f, ok := readSettings(c)
	if !ok {
		return
	}
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		fail(c, 500, "key_generation_failed")
		return
	}
	token := "fan-" + hex.EncodeToString(raw[:])
	k := billing.Key{Name: f.Name, Digest: digest(token), Prefix: token[:12], Budget: f.Budget * 10000000, RPM: f.RPM, Enabled: *f.Enabled}
	if err := s.DB.Create(&k).Error; err != nil {
		fail(c, 503, "db_unavailable")
		return
	}
	c.JSON(201, gin.H{"key": k, "token": token})
}
func (s Server) update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		fail(c, 400, "invalid_id")
		return
	}
	f, ok := readSettings(c)
	if !ok {
		return
	}
	result := s.DB.Model(&billing.Key{}).Where("id = ?", id).Updates(map[string]any{
		"name": f.Name, "budget": f.Budget * 10000000, "rpm": f.RPM, "enabled": *f.Enabled,
	})
	if result.Error != nil {
		fail(c, 503, "db_unavailable")
		return
	}
	if result.RowsAffected == 0 {
		fail(c, 404, "key_not_found")
		return
	}
	c.Status(204)
}
func (s Server) list(c *gin.Context) {
	keys := []billing.Key{}
	if err := s.DB.Order("id DESC").Find(&keys).Error; err != nil {
		fail(c, 503, "db_unavailable")
		return
	}
	models := []config.Model{}
	for _, m := range s.Models {
		models = append(models, m)
	}
	sort.Slice(models, func(i, j int) bool { return models[i].Alias < models[j].Alias })
	c.JSON(200, gin.H{"keys": keys, "models": models})
}
func (s Server) usage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	page, pErr := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || id <= 0 || pErr != nil || page < 1 || page > 1000000 {
		fail(c, 400, "invalid_page_or_id")
		return
	}
	var key billing.Key
	err = s.DB.First(&key, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 404, "key_not_found")
		return
	}
	if err != nil {
		fail(c, 503, "db_unavailable")
		return
	}
	groups, calls, err := billing.History(s.DB, id, page)
	if err != nil {
		fail(c, 503, "db_unavailable")
		return
	}
	c.JSON(200, gin.H{"key": key, "models": groups, "calls": calls, "page": page})
}
