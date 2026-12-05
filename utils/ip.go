package utils

import (
	"net"
	"strings"
)

// NormalizeIP 将客户端 IP 规范化为更易读的形式：
//   - 去除首尾空白、方括号以及可选端口；
//   - 将 IPv4 及 IPv4-mapped IPv6（如 ::ffff:192.168.1.5）转为标准 IPv4；
//   - 将 IPv6 回环地址（如 ::1）转为 127.0.0.1；
//   - 纯 IPv6 地址无法无损映射为 IPv4，保留其标准压缩形式。
func NormalizeIP(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}

	if host, _, err := net.SplitHostPort(s); err == nil {
		s = host
	}

	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")

	if parsed := net.ParseIP(s); parsed != nil {
		if v4 := parsed.To4(); v4 != nil {
			return v4.String()
		}
		if parsed.IsLoopback() {
			return "127.0.0.1"
		}
		return parsed.String()
	}

	return s
}
