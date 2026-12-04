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

package iptables

import (
	"fmt"
	"os/exec"
	"strings"
)

// runRule executes a single iptables/ip6tables rule.
//
// The binary is never taken from the rule slice verbatim: it is resolved from a
// fixed allowlist so that only iptables or ip6tables can ever be executed, and
// arguments are passed directly to execve (no shell), so they cannot be
// interpreted as additional commands.
func runRule(rule []string) ([]byte, error) {
	if len(rule) == 0 {
		return nil, fmt.Errorf("empty iptables rule")
	}
	var bin string
	switch rule[0] {
	case "iptables":
		bin = "iptables"
	case "ip6tables":
		bin = "ip6tables"
	default:
		return nil, fmt.Errorf("refusing to execute non-iptables binary %q", rule[0])
	}
	args := rule[1:]
	for _, a := range args {
		if strings.ContainsAny(a, "\x00\n\r") {
			return nil, fmt.Errorf("invalid character in iptables argument %q", a)
		}
	}
	return exec.Command(bin, args...).CombinedOutput() //nolint:gosec // binary allowlisted, args built internally, no shell
}
