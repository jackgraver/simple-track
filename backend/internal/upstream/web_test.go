package upstream

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestPublicAddr(t *testing.T) {
	for addr, want := range map[string]bool{
		"198.185.159.144": true, "2606:4700::1": true,
		"127.0.0.1": false, "10.0.0.5": false, "172.17.0.1": false, "192.168.1.1": false,
		"169.254.169.254": false, "100.64.0.1": false, "0.0.0.0": false, "224.0.0.1": false, "255.255.255.255": false,
		"::1": false, "fe80::1": false, "fd00::1": false, "::ffff:127.0.0.1": false, "::ffff:10.0.0.1": false,
		"64:ff9b::7f00:1": false, "2002:7f00:1::": false,
	} {
		if got := publicAddr(netip.MustParseAddr(addr)); got != want {
			t.Errorf("publicAddr(%s) = %v, want %v", addr, got, want)
		}
	}
}

func TestWebClientRefusesPrivateAddresses(t *testing.T) {
	hit := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit = true }))
	defer srv.Close()
	for _, u := range []string{srv.URL, strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)} {
		if _, _, err := NewWebClient(false).Get(context.Background(), u, "*/*", 100); !errors.Is(err, ErrBadURL) {
			t.Errorf("Get(%s) = %v, want ErrBadURL", u, err)
		}
	}
	if hit {
		t.Fatal("the private server was reached")
	}
}

func TestWebClientGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/old":
			http.Redirect(w, r, "/new", http.StatusFound)
		case "/new":
			_, _ = w.Write([]byte("hello"))
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		case "/file":
			http.Redirect(w, r, "file:///etc/passwd", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewWebClient(true)

	body, from, err := c.Get(context.Background(), srv.URL+"/old", "*/*", 5)
	if err != nil || string(body) != "hello" || from.Path != "/new" {
		t.Errorf("Get(/old) = %q from %v, %v", body, from, err)
	}
	for path, want := range map[string]error{"/loop": ErrFailed, "/gone": ErrFailed, "/file": ErrBadURL} {
		if _, _, err := c.Get(context.Background(), srv.URL+path+"?token=s3cret", "*/*", 5); !errors.Is(err, want) || strings.Contains(Detail(err), "s3cret") {
			t.Errorf("Get(%s) = %s, want %v without the query", path, Detail(err), want)
		}
	}
	if _, _, err := c.Get(context.Background(), srv.URL+"/new", "*/*", 4); !errors.Is(err, ErrFailed) {
		t.Errorf("a body over the limit: %v, want ErrFailed", err)
	}
}
