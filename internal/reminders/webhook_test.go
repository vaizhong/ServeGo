package reminders

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestWebhookRejectsUnsafeTargets(t *testing.T) {
	for _, target := range []string{
		"http://example.com/hook", "https://user:pass@example.com/hook", "https://example.com:8443/hook", "https://example.com/#fragment",
		"https://127.0.0.1/hook", "https://[::1]/", "https://[::ffff:127.0.0.1]/", "https://169.254.169.254/",
		"https://10.1.2.3/", "https://100.100.100.200/", "https://198.18.0.1/", "https://[fc00::1]/", "https://[64:ff9b::a00:1]/",
	} {
		if validateWebhook(target) == nil {
			t.Errorf("unsafe URL accepted: %s", target)
		}
	}
	for _, target := range []string{"https://notify.example.com/hook?token=a", "https://8.8.8.8:443/hook", "https://[2606:4700:4700::1111]/"} {
		if err := validateWebhook(target); err != nil {
			t.Errorf("valid URL rejected: %s: %v", target, err)
		}
	}
}

func TestWebhookPreservesTLSHostnameAndDoesNotFollowRedirects(t *testing.T) {
	calls := 0
	hostname := ""
	receiver := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.TLS.ServerName != hostname || r.Host != hostname {
			t.Error("TLS/HTTP hostname changed to dial IP")
		}
		if r.URL.Path == "/redirect" {
			w.Header().Set("Location", "https://127.0.0.1/private")
			w.WriteHeader(302)
			return
		}
		w.WriteHeader(204)
	}))
	defer receiver.Close()
	hostname = receiver.Certificate().DNSNames[0]
	roots := x509.NewCertPool()
	roots.AddCert(receiver.Certificate())
	client := NewWebhookClient()
	transport := client.Transport.(*http.Transport)
	transport.TLSClientConfig = &tls.Config{RootCAs: roots}
	transport.DialContext = publicDial(func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
	}, func(ctx context.Context, network, address string) (net.Conn, error) {
		if address != "8.8.8.8:443" {
			t.Error("unvalidated dial target")
		}
		return (&net.Dialer{}).DialContext(ctx, network, receiver.Listener.Addr().String())
	})
	s := Service{Client: client}
	if err := s.Send(context.Background(), Config{WebhookURL: "https://" + hostname + "/hook"}, Event{}); err != nil {
		t.Fatal(err)
	}
	if err := s.Send(context.Background(), Config{WebhookURL: "https://" + hostname + "/redirect"}, Event{}); err == nil {
		t.Fatal("redirect accepted")
	}
	if calls != 2 {
		t.Fatalf("unexpected redirect connection: %d calls", calls)
	}
	transport.CloseIdleConnections()
}

func TestWebhookDialValidatesEveryDNSAnswerAndPinsConnection(t *testing.T) {
	ctx := context.Background()
	for _, answers := range [][]string{{"127.0.0.1"}, {"8.8.8.8", "10.0.0.1"}, {"::ffff:192.168.1.1"}, {"100.64.0.1"}, {"2001:db8::1"}, {}} {
		lookup := func(context.Context, string, string) ([]netip.Addr, error) {
			var ips []netip.Addr
			for _, answer := range answers {
				ips = append(ips, netip.MustParseAddr(answer))
			}
			return ips, nil
		}
		called := false
		dial := publicDial(lookup, func(context.Context, string, string) (net.Conn, error) {
			called = true
			return nil, errors.New("unexpected dial")
		})
		if _, err := dial(ctx, "tcp", "notify.example.com:443"); err == nil || called {
			t.Fatalf("unsafe answers dialed: %v", answers)
		}
	}
	lookups := 0
	lookup := func(context.Context, string, string) ([]netip.Addr, error) {
		lookups++
		if lookups > 1 {
			return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
		}
		return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
	}
	stop := errors.New("test dial")
	dial := publicDial(lookup, func(_ context.Context, _ string, address string) (net.Conn, error) {
		if address != "8.8.8.8:443" {
			t.Fatalf("hostname resolved again instead of pinned IP: %s", address)
		}
		return nil, stop
	})
	if _, err := dial(ctx, "tcp", "notify.example.com:443"); !errors.Is(err, stop) || lookups != 1 {
		t.Fatal("validated address not used")
	}
	client := NewWebhookClient()
	if client.Transport.(*http.Transport).Proxy != nil {
		t.Fatal("environment proxy bypasses IP validation")
	}
	if !errors.Is(client.CheckRedirect(nil, nil), http.ErrUseLastResponse) {
		t.Fatal("redirects followed")
	}
}
