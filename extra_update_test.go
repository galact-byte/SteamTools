package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCompareSemver(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"v0.3.2", "0.3.1", 1},
		{"0.3.1", "v0.3.1", 0},
		{"0.3.0", "0.3.1", -1},
		{"1.0.0", "0.9.9", 1},
		{"v0.4.0-rc1", "0.3.1", 1},
		{"0.4.0-rc.1", "0.4.0", -1},
		{"0.4.0-rc.10", "0.4.0-rc.2", 1},
		{"0.4.0+build.2", "0.4.0+build.1", 0},
	}
	for _, tc := range cases {
		if got := compareSemver(tc.a, tc.b); got != tc.want {
			t.Fatalf("compareSemver(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestCheckForUpdatesFrom_NewReleaseAndSanitizeURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"tag_name":     "v0.4.0",
			"html_url":     "https://evil.example/phish",
			"body":         "全新桌面客户端界面",
			"published_at": "2026-12-27T12:00:00Z",
		})
	}))
	defer srv.Close()

	res, err := checkForUpdatesFrom(srv.Client(), srv.URL, "0.3.1")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !res.HasUpdate {
		t.Fatalf("expected HasUpdate=true, got false")
	}
	if res.LatestVersion != "0.4.0" {
		t.Fatalf("latest = %q, want 0.4.0", res.LatestVersion)
	}
	if res.ReleaseURL != githubFallbackReleaseURL {
		t.Fatalf("unsafe url was not sanitized: %q", res.ReleaseURL)
	}
}

func TestCheckForUpdatesFrom_UpToDateAndTrustedURL(t *testing.T) {
	trusted := githubRepoURL + "/releases/tag/v0.3.1"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"tag_name": "v0.3.1",
			"html_url": trusted,
		})
	}))
	defer srv.Close()

	res, err := checkForUpdatesFrom(srv.Client(), srv.URL, "0.3.1")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if res.HasUpdate {
		t.Fatalf("expected HasUpdate=false")
	}
	if res.ReleaseURL != trusted {
		t.Fatalf("release url = %q, want %q", res.ReleaseURL, trusted)
	}
}

func TestCheckForUpdatesInvalidVersion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"tag_name": r.URL.Path[1:], "name": "v1.0.0"})
	}))
	defer srv.Close()
	for _, tag := range []string{"nightly", "v1.2", "v1.2.x", "v01.2.3", "v1.2.3-01", "vv1.2.3"} {
		if _, err := checkForUpdatesFrom(srv.Client(), srv.URL+"/"+tag, "0.3.1"); err == nil {
			t.Errorf("接受了无效标签 %q", tag)
		}
	}
	if _, err := checkForUpdatesFrom(srv.Client(), srv.URL+"/v1.0.0", "dev"); err == nil {
		t.Error("接受了无效当前版本")
	}
}

func TestCheckForUpdatesFrom_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rate limited", http.StatusForbidden)
	}))
	defer srv.Close()

	if _, err := checkForUpdatesFrom(srv.Client(), srv.URL, "0.3.1"); err == nil {
		t.Fatalf("expected error on HTTP 403")
	}
}
