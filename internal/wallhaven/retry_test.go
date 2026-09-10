package wallhaven

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestSearchGatewayRetry(t *testing.T) {
	for _, code := range []int{502, 503, 504, 429, 403} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			c := New()
			calls := 0
			c.Do = func(r *http.Request) (*http.Response, error) {
				calls++
				status := code
				body := "failure"
				if calls == 2 {
					status = 200
					body = `{"data":[],"meta":{"current_page":1}}`
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			}
			_, err := c.Search(context.Background(), SearchOptions{})
			if code == 429 || code == 403 {
				if calls != 1 || err == nil {
					t.Fatalf("must not retry: %d %v", calls, err)
				}
			} else if err != nil || calls != 2 {
				t.Fatalf("retry failed: %d %v", calls, err)
			}
		})
	}
}
func TestPersistentGatewayFailureBounded(t *testing.T) {
	c := New()
	calls := 0
	c.Do = func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 502, Body: io.NopCloser(strings.NewReader("failure"))}, nil
	}
	_, err := c.Search(context.Background(), SearchOptions{})
	if calls != 3 || err == nil {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}
func TestRetryCancelled(t *testing.T) {
	c := New()
	calls := 0
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c.Do = func(r *http.Request) (*http.Response, error) {
		calls++
		cancel()
		return &http.Response{StatusCode: 503, Body: io.NopCloser(strings.NewReader("failure"))}, nil
	}
	_, err := c.Search(ctx, SearchOptions{})
	if calls != 1 || !errors.Is(err, context.Canceled) {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}
