// Copyright 2026 Alibaba Group Holding Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package web

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"
)

func newProxyTestEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(ProxyMiddleware())
	return r
}

func TestProxyMiddlewareForwardsPathQueryAndHeaders(t *testing.T) {
	var got *http.Request
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(r.Context())
		w.WriteHeader(http.StatusTeapot)
	}))
	defer backend.Close()

	u, _ := url.Parse(backend.URL)
	_, port, _ := net.SplitHostPort(u.Host)

	front := httptest.NewServer(newProxyTestEngine())
	defer front.Close()

	req, _ := http.NewRequest(http.MethodGet, front.URL+"/proxy/"+port+"/api/v1/items?x=1&y=2", nil)
	req.Header.Set("X-Forwarded-For", "1.2.3.4")
	req.Header.Set("X-Forwarded-Host", "spoofed.example")
	req.Header.Set("X-Custom", "kept")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusTeapot {
		t.Fatalf("expected backend status 418, got %d", resp.StatusCode)
	}
	if got == nil {
		t.Fatal("backend was not called")
	}
	if got.URL.Path != "/api/v1/items" || got.URL.RawQuery != "x=1&y=2" {
		t.Fatalf("unexpected forwarded URL %q?%q", got.URL.Path, got.URL.RawQuery)
	}
	if xff := got.Header.Get("X-Forwarded-For"); xff != "1.2.3.4, 127.0.0.1" {
		t.Fatalf("unexpected X-Forwarded-For %q", xff)
	}
	if got.Header.Get("X-Forwarded-Proto") != "http" {
		t.Fatalf("unexpected X-Forwarded-Proto %q", got.Header.Get("X-Forwarded-Proto"))
	}
	if got.Header.Get("X-Forwarded-Host") != "" {
		t.Fatalf("X-Forwarded-Host must be stripped, got %q", got.Header.Get("X-Forwarded-Host"))
	}
	if got.Header.Get("X-Custom") != "kept" {
		t.Fatal("custom request header was dropped")
	}
}

func TestProxyMiddlewareRejectsInvalidPort(t *testing.T) {
	for _, p := range []string{"abc", "0", "65536", "80@evil.example", "080", "-1"} {
		req := httptest.NewRequest(http.MethodGet, "/proxy/"+p+"/x", nil)
		rec := httptest.NewRecorder()
		newProxyTestEngine().ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("port %q: expected 400, got %d", p, rec.Code)
		}
	}
}

func TestAccessTokenMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(accessTokenMiddleware("s3cret"))
	r.GET("/ok", func(c *gin.Context) { c.Status(http.StatusOK) })

	for _, tc := range []struct {
		token string
		want  int
	}{{"", http.StatusUnauthorized}, {"wrong", http.StatusUnauthorized}, {"s3cret", http.StatusOK}} {
		req := httptest.NewRequest(http.MethodGet, "/ok", nil)
		if tc.token != "" {
			req.Header.Set("X-EXECD-ACCESS-TOKEN", tc.token)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Fatalf("token %q: expected %d, got %d", tc.token, tc.want, rec.Code)
		}
	}
}
