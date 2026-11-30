package web

import (
	"net"
	"net/http"
	"os"
	"strings"
)

// trustedProxy lets a reverse proxy that already authenticated the user
// (Caddy forward_auth + Authentik) sign requests in via X-Authentik-Username.
// Opt-in: TRUSTED_PROXY_AUTH=1 and TRUSTED_PROXY_CIDRS (comma separated).
// The header is honoured only when the TCP peer is inside those CIDRs.
type trustedProxy struct {
	nets []*net.IPNet
}

func newTrustedProxy(enabled string, cidrs string) *trustedProxy {
	if enabled != "1" && !strings.EqualFold(enabled, "true") {
		return nil
	}
	tp := &trustedProxy{}
	for _, c := range strings.Split(cidrs, ",") {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if !strings.Contains(c, "/") {
			if strings.Contains(c, ":") {
				c += "/128"
			} else {
				c += "/32"
			}
		}
		if _, n, err := net.ParseCIDR(c); err == nil {
			tp.nets = append(tp.nets, n)
		}
	}
	if len(tp.nets) == 0 {
		return nil // enabled without CIDRs = fail closed
	}
	return tp
}

func trustedProxyFromEnv() *trustedProxy {
	return newTrustedProxy(os.Getenv("TRUSTED_PROXY_AUTH"), os.Getenv("TRUSTED_PROXY_CIDRS"))
}

// user returns the proxy-authenticated username, or "".
func (t *trustedProxy) user(r *http.Request) string {
	if t == nil {
		return ""
	}
	u := strings.TrimSpace(r.Header.Get("X-Authentik-Username"))
	if u == "" {
		return ""
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return ""
	}
	for _, n := range t.nets {
		if n.Contains(ip) {
			return u
		}
	}
	return ""
}
