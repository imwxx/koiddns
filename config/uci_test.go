package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseUCIRoundTrip(t *testing.T) {
	raw := `
config main 'main'
	option enabled '1'
	option execution_cycle_minutes '5'

config provider 'aliyun_home'
	option vendor 'aliyun'
	option access_key_id 'ak'
	option access_key_secret 'sk'

config domain
	option enabled '1'
	option sub_domain 'www'
	option primary_domain 'example.com'
	option provider 'aliyun_home'
	option record_type 'A'
	option line 'default'
	option value ''
	option record_id ''
	option priority '10'
`
	cfg, err := ParseUCI([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Main.ExecutionCycleMinutes != 5 {
		t.Fatalf("cycle=%d", cfg.Main.ExecutionCycleMinutes)
	}
	if len(cfg.Providers) != 1 || cfg.Providers[0].Name != "aliyun_home" {
		t.Fatalf("providers=%+v", cfg.Providers)
	}
	if cfg.Providers[0].VendorName() != "aliyun" {
		t.Fatalf("vendor=%s", cfg.Providers[0].VendorName())
	}
	if len(cfg.Domains) != 1 || !cfg.Domains[0].IsEnabled() {
		t.Fatalf("domains=%+v", cfg.Domains)
	}
}

func TestLoadConfigDetectsUCI(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "koiddns")
	content := `config main 'main'
	option execution_cycle_minutes '3'

config provider 'tencent1'
	option vendor 'tencent'
	option secret_id 'id'
	option secret_key 'key'

config domain
	option sub_domain 'api'
	option primary_domain 'example.com'
	option provider 'tencent1'
	option record_type 'A'
	option line 'default'
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Main.ExecutionCycleMinutes != 3 {
		t.Fatalf("cycle=%d", cfg.Main.ExecutionCycleMinutes)
	}
}

func TestDisabledDomainSkippedInValidateCount(t *testing.T) {
	en := false
	cfg := &Config{
		Main: MainConfig{ExecutionCycleMinutes: 5},
		Providers: []ProviderConfig{{
			Name: "aliyun", AccessKeyId: "a", AccessKeySecret: "b",
		}},
		Domains: []DomainConfig{{
			SubDomain: "www", PrimaryDomain: "example.com",
			Provider: "aliyun", RecordType: "A", Line: "default",
			Enabled: &en,
		}},
	}
	if Validate(cfg) == nil {
		t.Fatal("all domains disabled should fail")
	}
}
