// Copyright 2026 colonel-byte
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

package os

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestPrivateRoutePattern holds the pattern to the three private IPv4 ranges. It used to take any
// 172 address, so a host with a public 172 route had that interface picked as its private one.
func TestPrivateRoutePattern(t *testing.T) {
	pattern := regexp.MustCompile(privateRoutePattern)

	tests := []struct {
		name  string
		route string
		want  bool
	}{
		{
			name:  "10.0.0.0/8",
			route: "10.3.10.0/24 dev eth1 proto kernel scope link src 10.3.10.51",
			want:  true,
		},
		{
			name:  "the bottom of 172.16.0.0/12",
			route: "172.16.0.0/24 dev eth1 proto kernel scope link src 172.16.0.5",
			want:  true,
		},
		{
			name:  "the top of 172.16.0.0/12",
			route: "172.31.255.0/24 dev eth1 proto kernel scope link src 172.31.255.5",
			want:  true,
		},
		{
			name:  "192.168.0.0/16",
			route: "192.168.1.0/24 dev eth1 proto kernel scope link src 192.168.1.5",
			want:  true,
		},
		{
			name:  "172.15, just below the private range",
			route: "172.15.0.0/24 dev eth0 proto kernel scope link src 172.15.0.5",
		},
		{
			name:  "172.32, just above the private range",
			route: "172.32.0.0/24 dev eth0 proto kernel scope link src 172.32.0.5",
		},
		{
			name:  "a public 172 address",
			route: "172.217.4.0/24 dev eth0 proto kernel scope link src 172.217.4.5",
		},
		{
			name:  "192.169, beside the private range",
			route: "192.169.1.0/24 dev eth0 proto kernel scope link src 192.169.1.5",
		},
		{
			name:  "a public address that only ends in 10",
			route: "203.0.113.0/24 dev eth0 proto kernel scope link src 203.0.113.10",
		},
		{
			name:  "a public address with 10 inside it",
			route: "198.51.10.0/24 dev eth0 proto kernel scope link src 198.51.10.5",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, pattern.MatchString(tt.route))
		})
	}
}
