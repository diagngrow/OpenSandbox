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

func originRequest(publicHost, origin string, headers map[string]string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "http://"+publicHost+"/ws", nil)
	r.Host = publicHost
	if origin != "" {
		r.Header.Set(Origin, origin)
	}
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	r = withOriginalHost(r)
	// Simulate the ingress rewriting Host to the internal sandbox target.
	r.Host = "10.0.0.12:8080"
	return r
}

func TestCheckWebSocketOrigin(t *testing.T) {
	t.Cleanup(func() { SetWebSocketAllowedOrigins(nil) })

	SetWebSocketAllowedOrigins(nil)
	cases := []struct {
		name    string
		r       *http.Request
		allowed bool
	}{
		{"no origin (non-browser client)", originRequest("ingress.example.com", "", nil), true},
		{"same origin", originRequest("ingress.example.com", "https://ingress.example.com", nil), true},
		{"same origin case-insensitive", originRequest("Ingress.Example.com:443", "https://ingress.example.com:443", nil), true},
		{"cross origin rejected", originRequest("ingress.example.com", "https://evil.example", nil), false},
		{"null origin rejected", originRequest("ingress.example.com", "null", nil), false},
		{"internal target host does not count", originRequest("ingress.example.com", "http://10.0.0.12:8080", nil), false},
		{"gateway forwarded host", originRequest("ingress.internal:28888", "https://console.example.com", map[string]string{XForwardedHost: "console.example.com"}), true},
	}
	for _, tc := range cases {
		if got := checkWebSocketOrigin(tc.r); got != tc.allowed {
			t.Errorf("%s: expected %v, got %v", tc.name, tc.allowed, got)
		}
	}

	SetWebSocketAllowedOrigins([]string{" https://console.example.com/ ", ""})
	if !checkWebSocketOrigin(originRequest("ingress.example.com", "https://console.example.com", nil)) {
		t.Error("allowlisted origin must be accepted")
	}
	if checkWebSocketOrigin(originRequest("ingress.example.com", "http://console.example.com", nil)) {
		t.Error("allowlist must match the scheme")
	}

	SetWebSocketAllowedOrigins([]string{"*"})
	if !checkWebSocketOrigin(originRequest("ingress.example.com", "https://evil.example", nil)) {
		t.Error("wildcard must accept any origin")
	}
}
