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

package main

import (
	"crypto/tls"
	"net/http"
	"testing"
)

func TestNewServerTLSConfiguration(t *testing.T) {
	h := http.NewServeMux()

	srv, useTLS, err := newServer(":0", h, "", "")
	if err != nil || useTLS {
		t.Fatalf("plain server: useTLS=%v err=%v", useTLS, err)
	}
	if srv.ReadHeaderTimeout == 0 {
		t.Fatal("ReadHeaderTimeout must be set")
	}

	srv, useTLS, err = newServer(":0", h, "/tls/tls.crt", "/tls/tls.key")
	if err != nil || !useTLS {
		t.Fatalf("tls server: useTLS=%v err=%v", useTLS, err)
	}
	if srv.TLSConfig.MinVersion != tls.VersionTLS12 {
		t.Fatalf("unexpected MinVersion %x", srv.TLSConfig.MinVersion)
	}

	if _, _, err := newServer(":0", h, "/tls/tls.crt", ""); err == nil {
		t.Fatal("expected error when only the certificate is set")
	}
}
