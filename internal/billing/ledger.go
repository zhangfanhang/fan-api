// Package billing owns quota admission and atomic usage settlement.
package billing

import (
	"errors"
	"time"

	"github.com/zhangfanhang/fan-api/internal/config"
	"github.com/zhangfanhang/fan-api/internal/provider"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Key struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name"`
	Prefix    string    `json:"prefix"`
	Digest    string    `json:"-" gorm:"uniqueIndex;not null"`
	Budget    int64     `json:"budget_nano"`
	Spent     int64     `json:"spent_nano"`
	RPM       int64     `json:"rpm"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
}

type Call struct {
	ID         int64     `json:"id" gorm:"primaryKey"`
	KeyID      int64     `json:"key_id" gorm:"index:idx_call_window,priority:1"`
	Alias      string    `json:"alias"`
	Model      string    `json:"model"`
	InputRate  int64     `json:"input_rate"`
	OutputRate int64     `json:"output_rate"`
	Input      int64     `json:"input"`
	Output     int64     `json:"output"`
	Cost       int64     `json:"cost_nano"`
	Reserve    int64     `json:"reserve_nano"`
	Status     string    `json:"status"`
	DurationMS int64     `json:"duration_ms"`
	CreatedAt  time.Time `json:"created_at" gorm:"index:idx_call_window,priority:2"`
}

var ErrKey = errors.New("invalid_api_key")
var ErrRate = errors.New("rate_limit_exceeded")
var ErrBudget = errors.New("insufficient_quota")

// Lock one key, not the whole table. Never hold a DB lock during HTTP.
func Admit(db *gorm.DB, digest string, m config.Model, r provider.Request) (Call, error) {
	var call Call
	err := db.Transaction(func(tx *gorm.DB) error {
		var k Key
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("digest = ?", digest).First(&k).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrKey
		}
		if err != nil {
			return err
		}
		if !k.Enabled {
			return ErrKey
		}
		now := time.Now()
		var recent, held int64
		if err := tx.Model(&Call{}).Where("key_id = ? AND created_at > ?", k.ID, now.Add(-time.Minute)).Count(&recent).Error; err != nil {
			return err
		}
		if recent >= k.RPM {
			return ErrRate
		}

		// Reclaim abandoned reservations after a crash. Never silently mark them paid.
		if err := tx.Model(&Call{}).Where("key_id = ? AND status = ? AND created_at < ?", k.ID, "pending", now.Add(-5*time.Minute)).Update("status", "expired").Error; err != nil {
			return err
		}
		if err := tx.Model(&Call{}).Select("COALESCE(SUM(reserve),0)").Where("key_id = ? AND status = ?", k.ID, "pending").Scan(&held).Error; err != nil {
			return err
		}
		reserve := r.Reserve(m)
		if k.Budget-k.Spent-held < reserve {
			return ErrBudget
		}
		in, out := m.Rates()
		call = Call{KeyID: k.ID, Alias: m.Alias, Model: m.Model, InputRate: in, OutputRate: out, Reserve: reserve, Status: "pending", CreatedAt: now}
		return tx.Create(&call).Error
	})
	return call, err
}

// Both updates commit together. Checking pending prevents duplicate charges.
func Settle(db *gorm.DB, c Call, u provider.Usage, status string) (int64, error) {
	cost := int64(0)
	if status == "ok" {
		cost = c.InputRate*u.Input + c.OutputRate*u.Output
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&Key{}).Where("id = ?", c.KeyID).Update("spent", gorm.Expr("spent + ?", cost))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrKey
		}
		result = tx.Model(&Call{}).Where("id = ? AND key_id = ? AND status = ?", c.ID, c.KeyID, "pending").Updates(map[string]any{
			"status": status, "cost": cost, "input": u.Input, "output": u.Output, "duration_ms": time.Since(c.CreatedAt).Milliseconds(),
		})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("no pending call")
		}
		return nil
	})
	return cost, err
}

type Summary struct {
	Alias    string `json:"alias"`
	Model    string `json:"model"`
	Attempts int64  `json:"attempts"`
	Success  int64  `json:"success"`
	Input    int64  `json:"input"`
	Output   int64  `json:"output"`
	Cost     int64  `json:"cost_nano"`
}

func History(db *gorm.DB, keyID int64, page int) ([]Summary, []Call, error) {
	groups := []Summary{}
	calls := []Call{}
	query := func() *gorm.DB { return db.Model(&Call{}).Where("key_id = ?", keyID) }
	err := query().Select(`
		alias, model,
		COUNT(*) AS attempts,
		COUNT(*) FILTER (WHERE status = 'ok') AS success,
		SUM(input) AS input, SUM(output) AS output, SUM(cost) AS cost`).
		Group("alias, model").Order("cost DESC, model").Scan(&groups).Error
	if err != nil {
		return nil, nil, err
	}
	err = query().Order("id DESC").Limit(20).Offset((page - 1) * 20).Find(&calls).Error
	return groups, calls, err
}
