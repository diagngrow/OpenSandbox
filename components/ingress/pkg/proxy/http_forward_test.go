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

package proxy

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPProxyRewritePreservesHeaders(t *testing.T) {
	var got *http.Request
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))
	defer backend.Close()

	req := httptest.NewRequest(http.MethodGet, backend.URL+"/a/b?q=1", nil)
	req.RemoteAddr = "192.0.2.10:1234"
	req.Header.Set(XForwardedFor, "198.51.100.7")
	req.Header.Set(XForwardedHost, "public.example.com")
	req.Header.Set(XForwardedProto, "https")
	req.Header.Set(SandboxIngress, "sbx-8080")
	req.Header.Set("X-Custom", "kept")
	rec := httptest.NewRecorder()

	NewHTTPProxy().ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
	if rec.Header().Get(ReverseProxyServerPowerBy) != "OpenSandbox-ingress" {
		t.Fatal("ModifyResponse header missing")
	}
	if got.URL.Path != "/a/b" || got.URL.RawQuery != "q=1" {
		t.Fatalf("unexpected forwarded URL %s?%s", got.URL.Path, got.URL.RawQuery)
	}
	if xff := got.Header.Get(XForwardedFor); xff != "198.51.100.7, 192.0.2.10" {
		t.Fatalf("unexpected X-Forwarded-For %q", xff)
	}
	if got.Header.Get(XForwardedHost) != "public.example.com" || got.Header.Get(XForwardedProto) != "https" {
		t.Fatal("X-Forwarded-Host/Proto must be passed through")
	}
	if got.Header.Get(SandboxIngress) != "" {
		t.Fatal("sandbox ingress header must be stripped")
	}
	if got.Header.Get("X-Custom") != "kept" {
		t.Fatal("custom header dropped")
	}
}
