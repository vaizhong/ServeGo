package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestClientIPTrustsOnlyConfiguredProxyChain(t *testing.T) {
	trusted, err := ParseTrustedProxies("127.0.0.1/32,172.18.0.1/32")
	if err != nil {
		t.Fatal(err)
	}
	a := API{TrustedProxies: trusted}
	for _, tc := range []struct{ peer, xff, want string }{
		{"192.0.2.1:1234", "192.0.2.2", "192.0.2.1"},
		{"127.0.0.1:1234", "192.0.2.3", "192.0.2.3"},
		{"172.18.0.1:1234", "192.0.2.4, 127.0.0.1", "192.0.2.4"},
		{"172.18.0.1:1234", "192.0.2.4, 192.0.2.5", "192.0.2.5"},
		{"127.0.0.1:1234", "garbage", "127.0.0.1"},
		{"[::ffff:192.0.2.1]:1234", "192.0.2.2", "192.0.2.1"},
	} {
		r := httptest.NewRequest("POST", "https://servego.example/api/login", nil)
		r.RemoteAddr = tc.peer
		r.Header.Set("X-Forwarded-For", tc.xff)
		if got := a.clientIP(r); got != tc.want {
			t.Errorf("peer=%s XFF=%s got %s want %s", tc.peer, tc.xff, got, tc.want)
		}
	}
	if _, err := ParseTrustedProxies("0.0.0.0/0"); err == nil {
		t.Fatal("all peers trusted")
	}
	r := httptest.NewRequest("POST", "https://servego.example/api/login", nil)
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Add("X-Forwarded-For", "192.0.2.6")
	r.Header.Add("X-Forwarded-For", "192.0.2.7")
	if got := a.clientIP(r); got != "192.0.2.7" {
		t.Fatalf("multiple header fields bypassed proxy chain: %s", got)
	}
}

func TestProductionCookieAndSecurityHeaders(t *testing.T) {
	a := API{SecureCookie: true}
	w := httptest.NewRecorder()
	a.setCookie(w, "test-token")
	cookie := w.Result().Cookies()[0]
	if cookie.Name != "__Host-servego" || !cookie.HttpOnly || !cookie.Secure || cookie.Path != "/" || cookie.Domain != "" || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatal("cookie security flags missing")
	}
	w = httptest.NewRecorder()
	a.Handler(fstest.MapFS{"index.html": {Data: []byte("app")}}).ServeHTTP(w, httptest.NewRequest("GET", "https://servego.example/", nil))
	if w.Header().Get("Strict-Transport-Security") == "" || w.Header().Get("Content-Security-Policy") == "" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("production security headers missing")
	}
}
