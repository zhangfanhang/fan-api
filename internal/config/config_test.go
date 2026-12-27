package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "")
	path := filepath.Join(t.TempDir(), "config.yaml")
	const fixture = `models:
  - {alias: demo, model: local-echo, input_usd: 1, output_usd: 2}
  - {alias: openai, model: test, base_url: "https://example.org/v1", key_env: OPENAI_API_KEY, input_usd: 0.15, output_usd: 0.6}
`
	if err := os.WriteFile(path, []byte(fixture), 0600); err != nil {
		t.Fatal(err)
	}
	models, err := Load(path)
	if err != nil || len(models) != 1 || models["demo"].Model != "local-echo" {
		t.Fatal("expected demo only", err)
	}
	t.Setenv("OPENAI_API_KEY", "only-a-test")
	models, err = Load(path)
	if err != nil || models["openai"].Secret != "only-a-test" {
		t.Fatal("missing upstream", err)
	}
	in, out := models["openai"].Rates()
	if in != 150 || out != 600 || validPrice(0.0001) {
		t.Fatal("price conversion")
	}
}
