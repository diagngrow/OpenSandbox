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

package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/runtime"
	"knative.dev/pkg/injection"
	"knative.dev/pkg/signals"

	"github.com/alibaba/opensandbox/ingress/pkg/flag"
	"github.com/alibaba/opensandbox/ingress/pkg/proxy"
	"github.com/alibaba/opensandbox/ingress/pkg/renewintent"
	"github.com/alibaba/opensandbox/ingress/pkg/sandbox"
	"github.com/alibaba/opensandbox/ingress/pkg/signature"
	slogger "github.com/alibaba/opensandbox/internal/logger"
	"github.com/alibaba/opensandbox/internal/version"
)

func main() {
	version.EchoVersion("OpenSandbox Ingress")

	flag.InitFlags()

	cfg := injection.ParseAndGetRESTConfigOrDie()
	cfg.ContentType = runtime.ContentTypeProtobuf
	cfg.UserAgent = "opensandbox-ingress/" + version.GitCommit

	ctx := signals.NewContext()
	ctx = withLogger(ctx, flag.LogLevel)

	// Create sandbox provider factory
	providerFactory := sandbox.NewProviderFactory(
		cfg,
		time.Second*30, // resync period
	)

	// Create sandbox provider based on provider type
	sandboxProvider, err := providerFactory.CreateProvider(sandbox.ProviderType(flag.ProviderType))
	if err != nil {
		log.Panicf("Failed to create sandbox provider: %v", err)
	}

	// Start provider (includes cache sync)
	if err := sandboxProvider.Start(ctx); err != nil {
		log.Panicf("Failed to start sandbox provider: %v", err)
	}

	var renewPublisher renewintent.Publisher
	if flag.RenewIntentEnabled {
		redisClient, err := renewintent.RedisClientFromDSN(flag.RenewIntentRedisDSN)
		if err != nil {
			log.Panicf("Failed to create Redis client for renew-intent: %v", err)
		}
		renewPublisher = renewintent.NewRedisPublisher(ctx, redisClient, renewintent.RedisPublisherConfig{
			QueueKey:    flag.RenewIntentQueueKey,
			QueueMaxLen: flag.RenewIntentQueueMaxLen,
			MinInterval: time.Duration(flag.RenewIntentMinIntervalSec) * time.Second,
			Logger:      proxy.Logger,
		})
	}

	var secure *signature.Verifier
	if keyStr := strings.TrimSpace(flag.SecureAccessKeys); keyStr != "" {
		keys, err := signature.ParseKeys(flag.SecureAccessKeys)
		if err != nil {
			log.Panicf("parse secure-access-keys: %v", err)
		}
		secure = &signature.Verifier{Keys: keys}
	}

	// Create reverse proxy with sandbox provider
	reverseProxy := proxy.NewProxy(ctx, sandboxProvider, proxy.Mode(flag.Mode), renewPublisher, secure)
	proxy.SetWebSocketAllowedOrigins(strings.Split(flag.WebSocketAllowedOrigins, ","))

	mux := http.NewServeMux()
	mux.Handle("/", reverseProxy)
	mux.HandleFunc("/status.ok", proxy.Healthz)

	server, useTLS, err := newServer(fmt.Sprintf(":%v", flag.Port), mux, flag.TLSCertFile, flag.TLSKeyFile)
	if err != nil {
		log.Panicf("Invalid server configuration: %v", err)
	}
	if useTLS {
		err = server.ListenAndServeTLS(flag.TLSCertFile, flag.TLSKeyFile)
	} else {
		// Plain HTTP is kept for deployments where TLS is terminated by a
		// fronting load balancer / service mesh; set --tls-cert-file and
		// --tls-key-file to serve HTTPS directly.
		err = server.ListenAndServe()
	}
	if err != nil {
		log.Panicf("Error starting http server: %v", err)
	}

	panic("unreachable")
}

// newServer builds the ingress HTTP server. TLS is enabled when both a
// certificate and a key file are provided (TLS 1.2 minimum).
func newServer(addr string, handler http.Handler, certFile, keyFile string) (*http.Server, bool, error) {
	certFile, keyFile = strings.TrimSpace(certFile), strings.TrimSpace(keyFile)
	if (certFile == "") != (keyFile == "") {
		return nil, false, fmt.Errorf("--tls-cert-file and --tls-key-file must be set together")
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 30 * time.Second,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12},
	}
	return server, certFile != "", nil
}

func withLogger(ctx context.Context, logLevel string) context.Context {
	logger := slogger.MustNew(slogger.Config{Level: logLevel}).Named("opensandbox.ingress")
	return proxy.WithLogger(ctx, logger)
}
