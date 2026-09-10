package main

import (
 "net/http"
 "net/http/httptest"
 "testing"
)

func TestWallhavenThumbnailRejectsInvalidID(t *testing.T) {
 h := wallhavenMiddleware(http.NotFoundHandler())
 for _, path := range []string{"/__wallhaven/thumbnail/invalid", "/__wallhaven/thumbnail/../../secret", "/__wallhaven/thumbnail/abcdef?url=http://localhost"} {
  w := httptest.NewRecorder()
  h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
  if w.Code != http.StatusBadRequest { t.Errorf("%s: status %d", path, w.Code) }
 }
}
func TestWallhavenMiddlewarePassesOtherRoutes(t *testing.T) {
 w := httptest.NewRecorder()
 wallhavenMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })).ServeHTTP(w, httptest.NewRequest("GET", "/other", nil))
 if w.Code != 204 { t.Fatal(w.Code) }
}
