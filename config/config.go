package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v2"
)

type ProviderConfig struct {
	// Name is the unique id referenced by domains (UCI section name, or YAML name).
	Name string `yaml:"name"`
	// Vendor is aliyun|tencent. Empty means Name is the vendor (YAML compatibility).
	Vendor          string `yaml:"vendor,omitempty"`
	AccessKeyId     string `yaml:"accessKeyId,omitempty"`
	AccessKeySecret string `yaml:"accessKeySecret,omitempty"`
	SecretId        string `yaml:"secretId,omitempty"`
	SecretKey       string `yaml:"secretKey,omitempty"`
}

// VendorName returns the cloud vendor key used by the DNS client.
func (p ProviderConfig) VendorName() string {
	if p.Vendor != "" {
		return p.Vendor
	}
	return p.Name
}

type DomainConfig struct {
	SubDomain     string `yaml:"subDomain"`
	PrimaryDomain string `yaml:"primaryDomain"`
	Value         string `yaml:"value"`
	Provider      string `yaml:"provider"`
	RecordType    string `yaml:"recordType"`
	RecordId      string `yaml:"recordId"`
	Line          string `yaml:"line"`
	Priority      string `yaml:"priority"`
	// Enabled is nil/true when omitted (YAML backward compatible).
	Enabled *bool `yaml:"enabled,omitempty"`
}

func (d DomainConfig) IsEnabled() bool {
	return d.Enabled == nil || *d.Enabled
}

type MainConfig struct {
	ExecutionCycleMinutes int `yaml:"executionCycleMinutes"`
}

type Config struct {
	Main      MainConfig       `yaml:"main"`
	Providers []ProviderConfig `yaml:"providers"`
	Domains   []DomainConfig   `yaml:"domains"`
}

func LoadConfig(file string) (*Config, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	var cfg *Config
	if looksLikeUCI(data) {
		cfg, err = ParseUCI(data)
	} else {
		cfg = &Config{}
		err = yaml.Unmarshal(data, cfg)
	}
	if err != nil {
		return nil, err
	}
	if err := Validate(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func looksLikeUCI(data []byte) bool {
	for _, line := range bytes.Split(data, []byte("\n")) {
		trimmed := strings.TrimSpace(string(line))
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		return strings.HasPrefix(trimmed, "config ")
	}
	return false
}

// Validate 校验配置合法性。
func Validate(cfg *Config) error {
	if cfg.Main.ExecutionCycleMinutes <= 0 {
		return errors.New("main.executionCycleMinutes must be positive")
	}
	enabledDomains := 0
	for _, d := range cfg.Domains {
		if d.IsEnabled() {
			enabledDomains++
		}
	}
	if enabledDomains == 0 {
		return errors.New("domains cannot be empty (need at least one enabled domain)")
	}
	providerNames := make(map[string]bool)
	for i, p := range cfg.Providers {
		if p.Name == "" {
			return fmt.Errorf("providers[%d]: name cannot be empty", i)
		}
		vendor := p.VendorName()
		switch vendor {
		case "aliyun":
			if p.AccessKeyId == "" || p.AccessKeySecret == "" {
				return fmt.Errorf("providers[%d]: aliyun requires accessKeyId and accessKeySecret", i)
			}
		case "tencent":
			if p.SecretId == "" || p.SecretKey == "" {
				return fmt.Errorf("providers[%d]: tencent requires secretId and secretKey", i)
			}
		default:
			return fmt.Errorf("providers[%d]: unsupported vendor %q", i, vendor)
		}
		providerNames[p.Name] = true
	}
	for i, d := range cfg.Domains {
		if !d.IsEnabled() {
			continue
		}
		if d.SubDomain == "" {
			return fmt.Errorf("domains[%d]: subDomain is required", i)
		}
		if d.PrimaryDomain == "" {
			return fmt.Errorf("domains[%d]: primaryDomain is required", i)
		}
		if d.RecordType == "" {
			return fmt.Errorf("domains[%d]: recordType is required", i)
		}
		if d.Line == "" {
			return fmt.Errorf("domains[%d]: line is required", i)
		}
		if d.Provider == "" {
			return fmt.Errorf("domains[%d]: provider is required", i)
		}
		if !providerNames[d.Provider] {
			return fmt.Errorf("domains[%d]: unknown provider %q", i, d.Provider)
		}
	}
	return nil
}

type Line struct {
	Id          string `yaml:"id"`
	Value       string `yaml:"value"`
	Description string `yaml:"description"`
}

func LoadProviderLines() map[string][]Line {
	data := map[string][]Line{}

	ali := map[string]string{
		"default":  "默认",
		"telecom":  "中国电信",
		"unicom":   "中国联通",
		"mobile":   "中国移动",
		"oversea":  "境外",
		"edu":      "中国教育网",
		"drpeng":   "中国鹏博士",
		"btvn":     "中国广电网",
		"aliyun":   "阿里云",
		"search":   "搜索引擎",
		"internal": "中国地区",
	}
	var aliyun []Line
	for k, v := range ali {
		aliyun = append(aliyun, Line{Id: k, Value: k, Description: v})
	}

	tens := map[string]string{
		"default":  "默认",
		"telecom":  "电信",
		"unicom":   "联通",
		"mobile":   "移动",
		"oversea":  "境外",
		"edu":      "教育网",
		"drpeng":   "鹏博士",
		"btvn":     "广电",
		"aliyun":   "阿里云",
		"search":   "搜索引擎",
		"internal": "中国",
	}
	var tencent []Line
	for k, v := range tens {
		tencent = append(tencent, Line{Id: k, Value: k, Description: v})
	}
	data["aliyun"] = aliyun
	data["tencent"] = tencent
	return data
}
