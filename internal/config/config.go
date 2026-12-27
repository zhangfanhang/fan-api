package config

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Model struct {
	Alias     string  `json:"alias"`
	Model     string  `json:"model"`
	BaseURL   string  `mapstructure:"base_url" json:"-"`
	KeyEnv    string  `mapstructure:"key_env" json:"-"`
	InputUSD  float64 `mapstructure:"input_usd" json:"input_usd"`
	OutputUSD float64 `mapstructure:"output_usd" json:"output_usd"`
	Secret    string  `mapstructure:"-" json:"-"`
}

// USD per million tokens × 1000 = nanodollars per token.
func (m Model) Rates() (int64, int64) {
	return int64(math.Round(m.InputUSD * 1000)), int64(math.Round(m.OutputUSD * 1000))
}

func validPrice(p float64) bool {
	return p >= 0.001 && p <= 10000 && math.Abs(p*1000-math.Round(p*1000)) < 1e-7
}

func Load(path string) (map[string]Model, error) {
	v := viper.New()
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}
	var cfg struct{ Models []Model }
	if err := v.UnmarshalExact(&cfg); err != nil {
		return nil, err
	}
	models := make(map[string]Model)
	seen := map[string]bool{}
	for _, m := range cfg.Models {
		if seen[m.Alias] || strings.TrimSpace(m.Alias) == "" || strings.TrimSpace(m.Model) == "" || !validPrice(m.InputUSD) || !validPrice(m.OutputUSD) {
			return nil, fmt.Errorf("invalid alias, model or pricing for %q", m.Alias)
		}
		seen[m.Alias] = true
		if m.Alias == "demo" {
			if m.BaseURL != "" || m.KeyEnv != "" {
				return nil, errors.New("demo is reserved for local use")
			}
		} else {
			u, err := url.Parse(m.BaseURL)
			if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || m.KeyEnv == "" {
				return nil, fmt.Errorf("check HTTPS base_url and key_env for %q", m.Alias)
			}
			m.Secret = os.Getenv(m.KeyEnv)
			if m.Secret == "" {
				continue
			}
		}
		models[m.Alias] = m
	}
	if len(models) == 0 {
		return nil, errors.New("no enabled models")
	}
	return models, nil
}
