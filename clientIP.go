package main

import (
	"net"
	"net/http"
	"strings"
)

func getClientIP(r *http.Request) string {
	// check the X-Forwarded-For header for proxies
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		ips := strings.Split(xff, ",")
		clientIP := strings.TrimSpace(ips[0])
		if clientIP != "" {
			return clientIP
		}
	}

	// check X-Real-IP header if XFF is absent
	xri := r.Header.Get("X-Real-IP")
	if xri != "" {
		return strings.TrimSpace(xri)
	}

	// fallback to RemoteAddr (stripping the port)
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr // fallback if parsing fails (e.g. no port present)
	}
	return ip
}
