// Copyright 2025 Alibaba Group Holding Ltd.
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
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/alibaba/opensandbox/execd/pkg/log"
)

func ProxyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !strings.HasPrefix(c.Request.URL.Path, "/proxy/") {
			c.Next()
			return
		}

		r := c.Request
		w := c.Writer

		rest := strings.TrimPrefix(r.URL.Path, "/proxy/")
		parts := strings.SplitN(rest, "/", 2)
		if len(parts) == 0 || parts[0] == "" {
			http.Error(w, "port is required", http.StatusBadRequest)
			c.Abort()
			return
		}

		port := parts[0]
		if !isValidPort(port) {
			http.Error(w, "invalid port", http.StatusBadRequest)
			c.Abort()
			return
		}
		path := "/"
		if len(parts) == 2 && parts[1] != "" {
			path += parts[1]
		}

		target := &url.URL{
			Scheme: "http",
			Host:   net.JoinHostPort("127.0.0.1", port),
			Path:   path,
		}

		isWebSocket := strings.ToLower(r.Header.Get("Upgrade")) == "websocket"

		// Use Rewrite (not Director) so ReverseProxy's own header sanitisation
		// (hop-by-hop and X-Forwarded-* stripping) runs before our changes and
		// cannot silently drop the headers we set.
		proxy := &httputil.ReverseProxy{
			// Flush SSE chunks promptly; a small interval avoids buffering breaks chunked streams.
			FlushInterval: 200 * time.Millisecond,
			Rewrite: func(pr *httputil.ProxyRequest) {
				out := pr.Out
				out.URL.Scheme = target.Scheme
				out.URL.Host = target.Host
				out.URL.Path = path
				out.URL.RawQuery = r.URL.RawQuery
				out.URL.RawPath = ""
				out.RequestURI = ""

				out.Header.Set("X-Forwarded-For", forwardedFor(r))
				out.Header.Set("X-Forwarded-Proto", "http")
				out.Header.Del("X-Forwarded-Host")

				if isWebSocket {
					out.Header.Set("Connection", "Upgrade")
					out.Header.Set("Upgrade", "websocket")
					out.Header.Set("Sec-WebSocket-Version", "13")
					if key := r.Header.Get("Sec-WebSocket-Key"); key != "" {
						out.Header.Set("Sec-WebSocket-Key", key)
					}
				}
			},
		}

		proxy.Transport = &http.Transport{
			DialContext: (&net.Dialer{
				Timeout:   600 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 100,
			IdleConnTimeout:     600 * time.Second,
		}

		proxy.ErrorHandler = func(rw http.ResponseWriter, req *http.Request, err error) {
			log.Error("Proxy error: %v, request: %s %s", err, req.Method, req.RequestURI)
			http.Error(rw, "Bad Gateway", http.StatusBadGateway)
		}

		log.Info("Proxy: %s %s -> %s (WebSocket: %v)", r.Method, r.RequestURI, target.Host, isWebSocket)

		proxy.ServeHTTP(w, r)
		c.Abort()
	}
}

// isValidPort reports whether p is a decimal TCP port in [1, 65535].
func isValidPort(p string) bool {
	if p == "" || len(p) > 5 {
		return false
	}
	n, err := strconv.Atoi(p)
	if err != nil || strconv.Itoa(n) != p {
		return false
	}
	return n >= 1 && n <= 65535
}

// forwardedFor reproduces the X-Forwarded-For value previously produced by the
// Director-based proxy: the original client (first X-Forwarded-For entry,
// X-Real-IP or RemoteAddr) followed by the immediate peer address.
func forwardedFor(r *http.Request) string {
	client := getClientIP(r)
	if peer, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return client + ", " + peer
	}
	return client
}

func getClientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return strings.Split(ip, ",")[0]
	}
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	return r.RemoteAddr
}
