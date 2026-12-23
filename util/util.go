package util

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// DefaultIPFetchTimeout 获取公网 IP 的 HTTP 超时时间
const DefaultIPFetchTimeout = 10 * time.Second

// DefaultIPSources 按顺序尝试的公网 IP 探测源。
var DefaultIPSources = []string{
	"http://ipinfo.io/ip",
	"https://api.ipify.org",
	"https://ifconfig.me/ip",
	"https://icanhazip.com",
}

// GetPublicIP 从默认多源获取公网 IP，全部失败时返回聚合错误。
func GetPublicIP() (string, error) {
	return GetPublicIPFromSources(DefaultIPSources, DefaultIPFetchTimeout)
}

// GetPublicIPFrom 从指定 URL 获取公网 IP，超时后校验是否为合法 IP。
func GetPublicIPFrom(url string, timeout time.Duration) (string, error) {
	client := &http.Client{Timeout: timeout}
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("unexpected status %d from %s", resp.StatusCode, url)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64))
	if err != nil {
		return "", err
	}
	ip := strings.TrimSpace(string(body))
	if ip == "" {
		return "", errors.New("empty response from IP service")
	}
	if net.ParseIP(ip) == nil {
		return "", errors.New("invalid IP: " + ip)
	}
	return ip, nil
}

// GetPublicIPFromSources 按顺序尝试多个源，返回第一个合法 IP。
func GetPublicIPFromSources(sources []string, timeout time.Duration) (string, error) {
	if len(sources) == 0 {
		return "", errors.New("no IP sources configured")
	}
	var errs []string
	for _, src := range sources {
		ip, err := GetPublicIPFrom(src, timeout)
		if err == nil {
			return ip, nil
		}
		errs = append(errs, fmt.Sprintf("%s: %v", src, err))
	}
	return "", fmt.Errorf("all IP sources failed: %s", strings.Join(errs, "; "))
}
