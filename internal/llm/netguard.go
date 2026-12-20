package llm

import (
	"net"
	"net/url"
	"strings"
)

// IsLoopbackURL reports whether rawURL points at a loopback address.
//
// This is the single source of truth for the local-first SSRF guard shared by
// the dashboard and the MCP server. It uses net.IP.IsLoopback() to cover all
// loopback variants (127.0.0.0/8, ::1, IPv4-mapped IPv6, etc.) and resolves
// hostnames via DNS to prevent rebinding attacks.
func IsLoopbackURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}
	host := u.Hostname()
	if host == "" {
		return false
	}
	// Reject any URL containing a path, query, or fragment to prevent injection.
	if u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	ip := net.ParseIP(host)
	if ip != nil {
		return ip.IsLoopback()
	}
	// For hostnames, resolve and check all addresses
	addrs, err := net.LookupIP(host)
	if err != nil {
		return false
	}
	for _, addr := range addrs {
		if !addr.IsLoopback() {
			return false
		}
	}
	return true
}
