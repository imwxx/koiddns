package config

import (
	"fmt"
	"strconv"
	"strings"
)

type uciSection struct {
	Type    string
	Name    string
	Options map[string]string
}

// ParseUCI parses an OpenWrt UCI config file into Config.
// Supported sections: main, provider, domain.
func ParseUCI(data []byte) (*Config, error) {
	sections, err := parseUCISections(string(data))
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		Main: MainConfig{ExecutionCycleMinutes: 5},
	}

	for _, sec := range sections {
		switch sec.Type {
		case "main":
			if v := sec.Options["execution_cycle_minutes"]; v != "" {
				n, err := strconv.Atoi(v)
				if err != nil {
					return nil, fmt.Errorf("main.execution_cycle_minutes: %w", err)
				}
				cfg.Main.ExecutionCycleMinutes = n
			}
		case "provider":
			name := sec.Options["name"]
			if name == "" {
				name = sec.Name
			}
			if name == "" {
				return nil, fmt.Errorf("provider section missing name")
			}
			p := ProviderConfig{
				Name:            name,
				Vendor:          firstNonEmpty(sec.Options["vendor"], sec.Options["type"]),
				AccessKeyId:     sec.Options["access_key_id"],
				AccessKeySecret: sec.Options["access_key_secret"],
				SecretId:        sec.Options["secret_id"],
				SecretKey:       sec.Options["secret_key"],
			}
			cfg.Providers = append(cfg.Providers, p)
		case "domain":
			d := DomainConfig{
				SubDomain:     sec.Options["sub_domain"],
				PrimaryDomain: sec.Options["primary_domain"],
				Value:         sec.Options["value"],
				Provider:      sec.Options["provider"],
				RecordType:    sec.Options["record_type"],
				RecordId:      sec.Options["record_id"],
				Line:          sec.Options["line"],
				Priority:      sec.Options["priority"],
			}
			if v, ok := sec.Options["enabled"]; ok {
				en := v == "1" || strings.EqualFold(v, "true") || v == "yes" || v == "on"
				d.Enabled = &en
			}
			cfg.Domains = append(cfg.Domains, d)
		}
	}
	return cfg, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func parseUCISections(content string) ([]uciSection, error) {
	var sections []uciSection
	var cur *uciSection

	flush := func() {
		if cur != nil {
			sections = append(sections, *cur)
			cur = nil
		}
	}

	for lineno, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "config ") {
			flush()
			rest := strings.TrimSpace(strings.TrimPrefix(line, "config "))
			parts := splitUCIArgs(rest)
			if len(parts) < 1 {
				return nil, fmt.Errorf("uci line %d: empty config", lineno+1)
			}
			cur = &uciSection{
				Type:    parts[0],
				Options: map[string]string{},
			}
			if len(parts) >= 2 {
				cur.Name = parts[1]
			}
			continue
		}

		if cur == nil {
			return nil, fmt.Errorf("uci line %d: option/list outside config", lineno+1)
		}

		if strings.HasPrefix(line, "option ") {
			rest := strings.TrimSpace(strings.TrimPrefix(line, "option "))
			parts := splitUCIArgs(rest)
			if len(parts) < 2 {
				return nil, fmt.Errorf("uci line %d: invalid option", lineno+1)
			}
			cur.Options[parts[0]] = parts[1]
			continue
		}

		if strings.HasPrefix(line, "list ") {
			// not used yet; ignore for forward compatibility
			continue
		}

		return nil, fmt.Errorf("uci line %d: unsupported syntax: %s", lineno+1, line)
	}
	flush()
	return sections, nil
}

// splitUCIArgs splits a UCI argument line into unquoted tokens.
func splitUCIArgs(s string) []string {
	var out []string
	for len(s) > 0 {
		s = strings.TrimSpace(s)
		if s == "" {
			break
		}
		if s[0] == '\'' || s[0] == '"' {
			quote := s[0]
			s = s[1:]
			end := strings.IndexByte(s, quote)
			if end < 0 {
				out = append(out, s)
				break
			}
			out = append(out, s[:end])
			s = s[end+1:]
			continue
		}
		sp := strings.IndexByte(s, ' ')
		if sp < 0 {
			out = append(out, s)
			break
		}
		out = append(out, s[:sp])
		s = s[sp+1:]
	}
	return out
}
