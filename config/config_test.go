package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateRejectsBadCycleAndEmptyDomains(t *testing.T) {
	err := Validate(&Config{Main: MainConfig{ExecutionCycleMinutes: 0}})
	if err == nil {
		t.Fatal("expected error for non-positive cycle")
	}
	err = Validate(&Config{
		Main: MainConfig{ExecutionCycleMinutes: 5},
		Providers: []ProviderConfig{{
			Name: "aliyun", AccessKeyId: "a", AccessKeySecret: "b",
		}},
	})
	if err == nil {
		t.Fatal("expected error for empty domains")
	}
}

func TestValidateProviderCredentials(t *testing.T) {
	base := Config{
		Main: MainConfig{ExecutionCycleMinutes: 5},
		Domains: []DomainConfig{{
			SubDomain: "www", PrimaryDomain: "example.com",
			Provider: "aliyun", RecordType: "A", Line: "default",
		}},
	}

	cfg := base
	cfg.Providers = []ProviderConfig{{Name: "aliyun", AccessKeyId: "a"}}
	if Validate(&cfg) == nil {
		t.Fatal("aliyun missing secret should fail")
	}

	cfg = base
	cfg.Providers = []ProviderConfig{{Name: "tencent", SecretId: "a", SecretKey: "b"}}
	cfg.Domains[0].Provider = "tencent"
	if err := Validate(&cfg); err != nil {
		t.Fatalf("valid tencent: %v", err)
	}

	cfg = base
	cfg.Providers = []ProviderConfig{{Name: "cloudflare"}}
	if Validate(&cfg) == nil {
		t.Fatal("unsupported provider should fail")
	}
}

func TestValidateRequiresLine(t *testing.T) {
	cfg := &Config{
		Main: MainConfig{ExecutionCycleMinutes: 5},
		Providers: []ProviderConfig{{
			Name: "aliyun", AccessKeyId: "a", AccessKeySecret: "b",
		}},
		Domains: []DomainConfig{{
			SubDomain: "www", PrimaryDomain: "example.com",
			Provider: "aliyun", RecordType: "A",
		}},
	}
	if Validate(cfg) == nil {
		t.Fatal("missing line should fail")
	}
}

func TestLoadConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "koiddns.yaml")
	if err := GenerateSampleConfig(path); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Main.ExecutionCycleMinutes != 5 {
		t.Fatalf("cycle=%d", cfg.Main.ExecutionCycleMinutes)
	}
	if len(cfg.Providers) != 2 || len(cfg.Domains) != 2 {
		t.Fatalf("providers=%d domains=%d", len(cfg.Providers), len(cfg.Domains))
	}
}

func TestLoadConfigInvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(path, []byte("main: [\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(path); err == nil {
		t.Fatal("expected YAML parse error")
	}
}
