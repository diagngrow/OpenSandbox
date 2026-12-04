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

package proxy

import (
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

type HTTPProxy struct{}

func NewHTTPProxy() *HTTPProxy {
	return &HTTPProxy{}
}

func (hp *HTTPProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	targetURL := r.URL.String()

	proxy, err := hp.newReverseProxy(targetURL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	proxy.ServeHTTP(w, r)
}

func (hp *HTTPProxy) newReverseProxy(targetHost string) (*httputil.ReverseProxy, error) {
	url, err := url.Parse(targetHost)
	if err != nil {
		return nil, err
	}

	// Use Rewrite (not Director): ReverseProxy sanitises hop-by-hop and
	// X-Forwarded-* headers before Rewrite runs, so the headers set here are
	// never dropped afterwards.
	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.Out.URL.Scheme = url.Scheme
			pr.Out.URL.Host = url.Host
			pr.Out.Host = url.Host
			pr.Out.Header.Del(SandboxIngress)
			setForwardedHeaders(pr)
		},
	}
	proxy.ModifyResponse = func(response *http.Response) error {
		response.Header.Add(ReverseProxyServerPowerBy, "OpenSandbox-ingress")
		return nil
	}
	return proxy, nil
}

// setForwardedHeaders keeps the forwarding semantics of the former
// Director-based proxy: the peer address is appended to any incoming
// X-Forwarded-For chain, and client supplied X-Forwarded-Host/-Proto and
// Forwarded headers are passed through unchanged.
func setForwardedHeaders(pr *httputil.ProxyRequest) {
	if clientIP, _, err := net.SplitHostPort(pr.In.RemoteAddr); err == nil {
		if prior := pr.In.Header.Values(XForwardedFor); len(prior) > 0 {
			clientIP = strings.Join(prior, ", ") + ", " + clientIP
		}
		pr.Out.Header.Set(XForwardedFor, clientIP)
	} else if prior := pr.In.Header.Values(XForwardedFor); len(prior) > 0 {
		pr.Out.Header[XForwardedFor] = prior
	}
	for _, h := range []string{XForwardedHost, XForwardedProto, Forwarded} {
		if v := pr.In.Header.Values(h); len(v) > 0 {
			pr.Out.Header[h] = v
		}
	}
}
