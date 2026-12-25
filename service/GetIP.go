package service

import (
	"net"
	"net/http"
	"strings"
)

func isTrustedProxyIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate()
}

func GetIP(r *http.Request) string {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip_2 := net.ParseIP(ip)

	if r.Header != nil && isTrustedProxyIP(ip_2) {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			if len(parts) > 0 {
				if parsed := net.ParseIP(strings.TrimSpace(parts[0])); parsed != nil {
					return parsed.String()
				}
			}
		}
		if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
			if parsed := net.ParseIP(xri); parsed != nil {
				return parsed.String()
			}
		}
	}

	return ip_2.String()
}
