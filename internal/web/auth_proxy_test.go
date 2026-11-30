package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecurityTrustedProxy(t *testing.T) {
	s := &Server{proxy: newTrustedProxy("1", "172.16.0.0/12")}
	h := s.security(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	r := httptest.NewRequest("GET", "/api/v1/releases", nil)
	r.RemoteAddr = "172.18.0.2:1"
	r.Header.Set("X-Authentik-Username", "netty")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Errorf("trusted proxy request: %d", w.Code)
	}
}
