package web

import (
	"net/http/httptest"
	"testing"
)

func TestTrustedProxy(t *testing.T) {
	tp := newTrustedProxy("1", "10.1.2.50, 172.16.0.0/12")
	cases := []struct {
		remote, hdr, want string
	}{
		{"10.1.2.50:5555", "netty", "netty"},
		{"172.18.0.3:1", "rick", "rick"},
		{"10.1.2.99:1", "netty", ""}, // spoof from other LAN host
		{"10.1.2.50:5555", "", ""},
		{"[::1]:1", "x", ""},
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remote
		if c.hdr != "" {
			r.Header.Set("X-Authentik-Username", c.hdr)
		}
		if got := tp.user(r); got != c.want {
			t.Errorf("%s %q: got %q want %q", c.remote, c.hdr, got, c.want)
		}
	}
	if newTrustedProxy("", "10.0.0.0/8") != nil || newTrustedProxy("1", "") != nil {
		t.Error("disabled or CIDR-less config must be nil (fail closed)")
	}
}
