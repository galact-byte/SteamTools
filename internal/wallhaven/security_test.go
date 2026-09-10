package wallhaven

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestProductionTransportChecksRedirect(t *testing.T) {
	hits := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Content-Type", "image/png")
		w.Write([]byte("test"))
	}))
	defer target.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, http.StatusFound) }))
	defer source.Close()
	c := New()
	c.AllowURL = func(u *url.URL) error {
		if u.String() == source.URL {
			return nil
		}
		return DefaultAllowURL(u)
	}
	_, err := c.FetchImage(context.Background(), source.URL)
	if err == nil || hits != 0 {
		t.Fatalf("redirect escaped validation: err=%v hits=%d", err, hits)
	}
}

func TestImageRequestHasUserAgent(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.UserAgent() != "SteamTools/1.0" {
			t.Errorf("missing application User-Agent: %q", r.UserAgent())
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write([]byte("test"))
	}))
	defer s.Close()
	_, err := newTestClient(s).FetchImage(context.Background(), s.URL)
	if err != nil {
		t.Fatal(err)
	}
}
