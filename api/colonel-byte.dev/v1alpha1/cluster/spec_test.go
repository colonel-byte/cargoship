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

package cluster

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClusterProfilesResolveConcurrency(t *testing.T) {
	t.Run("empty falls back", func(t *testing.T) {
		p := Profiles{}
		v, err := p.ResolveConcurrency(10, "5")
		require.NoError(t, err)
		require.Equal(t, 5, v)
	})

	t.Run("empty falls back to percentage", func(t *testing.T) {
		p := Profiles{}
		v, err := p.ResolveConcurrency(10, "25%")
		require.NoError(t, err)
		require.Equal(t, 3, v)
	})

	t.Run("fixed count is used as-is", func(t *testing.T) {
		p := Profiles{Concurrency: "1"}
		v, err := p.ResolveConcurrency(10, "5")
		require.NoError(t, err)
		require.Equal(t, 1, v)
	})

	t.Run("fixed zero means unlimited", func(t *testing.T) {
		p := Profiles{Concurrency: "0"}
		v, err := p.ResolveConcurrency(10, "5")
		require.NoError(t, err)
		require.Equal(t, 0, v)
	})

	t.Run("percentage scales and rounds up", func(t *testing.T) {
		p := Profiles{Concurrency: "25%"}
		v, err := p.ResolveConcurrency(10, "5")
		require.NoError(t, err)
		require.Equal(t, 3, v)
	})

	t.Run("percentage clamps to a minimum of 1", func(t *testing.T) {
		p := Profiles{Concurrency: "25%"}
		v, err := p.ResolveConcurrency(3, "5")
		require.NoError(t, err)
		require.Equal(t, 1, v)
	})

	t.Run("100 percent covers all hosts", func(t *testing.T) {
		p := Profiles{Concurrency: "100%"}
		v, err := p.ResolveConcurrency(7, "5")
		require.NoError(t, err)
		require.Equal(t, 7, v)
	})

	t.Run("negative fixed count is an error", func(t *testing.T) {
		p := Profiles{Concurrency: "-1"}
		_, err := p.ResolveConcurrency(10, "5")
		require.Error(t, err)
	})

	t.Run("out of range percentage is an error", func(t *testing.T) {
		p := Profiles{Concurrency: "150%"}
		_, err := p.ResolveConcurrency(10, "5")
		require.Error(t, err)
	})

	t.Run("non-numeric value is an error", func(t *testing.T) {
		p := Profiles{Concurrency: "abc"}
		_, err := p.ResolveConcurrency(10, "5")
		require.Error(t, err)
	})
}

func TestParseConcurrency(t *testing.T) {
	t.Run("empty means unlimited", func(t *testing.T) {
		v, err := ParseConcurrency("", 10)
		require.NoError(t, err)
		require.Equal(t, 0, v)
	})

	t.Run("fixed count is used as-is", func(t *testing.T) {
		v, err := ParseConcurrency("5", 10)
		require.NoError(t, err)
		require.Equal(t, 5, v)
	})

	t.Run("percentage scales and rounds up", func(t *testing.T) {
		v, err := ParseConcurrency("25%", 10)
		require.NoError(t, err)
		require.Equal(t, 3, v)
	})

	t.Run("negative fixed count is an error", func(t *testing.T) {
		_, err := ParseConcurrency("-1", 10)
		require.Error(t, err)
	})

	t.Run("non-numeric value is an error", func(t *testing.T) {
		_, err := ParseConcurrency("abc", 10)
		require.Error(t, err)
	})
}

func TestRegistryProxyUnreferencedRewrites(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		proxy *RegistryProxy
		want  []string
	}{
		"a nil proxy has nothing to report": {
			proxy: nil,
		},
		"a captured group no replacement references": {
			proxy: &RegistryProxy{
				Rewrite: map[string]string{"^rancher/(.*)": "mirror/static"},
			},
			want: []string{"^rancher/(.*)"},
		},
		"every reference form counts as a use": {
			proxy: &RegistryProxy{
				Rewrite: map[string]string{
					"^rancher/(.*)":    "mirror/$1",
					"^library/(.*)$":   "mirror/${1}",
					"^(?P<repo>.*)$":   "mirror/${repo}",
					"^longhornio/(.*)": "mirror/$0",
				},
			},
		},
		"a prefix rewrite captures nothing to discard": {
			proxy: &RegistryProxy{
				Rewrite: map[string]string{"^rancher/": "mirror/rancher/"},
			},
		},
		"an escaped dollar is not a reference": {
			proxy: &RegistryProxy{
				Rewrite: map[string]string{"^rancher/(.*)": "mirror/$$1"},
			},
			want: []string{"^rancher/(.*)"},
		},
		"reported patterns are sorted": {
			proxy: &RegistryProxy{
				Rewrite: map[string]string{
					"^zeta/(.*)":  "mirror/zeta",
					"^alpha/(.*)": "mirror/alpha",
				},
			},
			want: []string{"^alpha/(.*)", "^zeta/(.*)"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, tc.proxy.UnreferencedRewrites())
		})
	}
}

func TestClusterRegistriesValidate(t *testing.T) {
	cases := map[string]struct {
		registry Registries
		wantErr  string
	}{
		"a mirror alone is enough": {
			registry: Registries{
				Name:  "docker.io",
				Proxy: &RegistryProxy{URL: "https://mirror.example.com"},
			},
		},
		"credentials alone are enough, for a direct pull": {
			registry: Registries{
				Name:           "nexus.example.com",
				Authentication: RegistryAuth{Username: "robot", Password: "secretpassword"},
			},
		},
		"tls alone is enough": {
			registry: Registries{
				Name: "nexus.example.com",
				TLS:  &RegistryTLS{CAFile: "/etc/pki/ca.crt"},
			},
		},
		"a name on its own configures nothing": {
			registry: Registries{Name: "nexus.example.com"},
			wantErr:  `registry "nexus.example.com": needs at least one of proxy.url, auth, or tls`,
		},
		"a nameless entry has nothing to apply to": {
			registry: Registries{
				Proxy: &RegistryProxy{URL: "https://mirror.example.com"},
			},
			wantErr: "registry: name is required",
		},
		"a name written as a url matches no image": {
			registry: Registries{
				Name:  "https://docker.io",
				Proxy: &RegistryProxy{URL: "https://mirror.example.com"},
			},
			wantErr: `registry "https://docker.io": name is a registry host, not a URL -- drop the scheme`,
		},
		"a name carrying a repository path matches no image": {
			registry: Registries{
				Name:  "docker.io/library",
				Proxy: &RegistryProxy{URL: "https://mirror.example.com"},
			},
			wantErr: `registry "docker.io/library": name is a registry host, not a repository path -- drop everything after the host`,
		},
		"a name with whitespace in it matches no image": {
			registry: Registries{
				Name:  "docker.io ",
				Proxy: &RegistryProxy{URL: "https://mirror.example.com"},
			},
			wantErr: `registry "docker.io ": name contains whitespace`,
		},
		"every registry at once is a name an engine knows": {
			registry: Registries{
				Name: "*",
				TLS:  &RegistryTLS{InsecureSkipVerify: true},
			},
		},
		"a proxy url with no host redirects pulls nowhere": {
			registry: Registries{
				Name:  "docker.io",
				Proxy: &RegistryProxy{URL: "https:///v2"},
			},
			wantErr: `registry "docker.io": proxy.url "https:///v2" has no host`,
		},
		"a proxy url an engine cannot pull over": {
			registry: Registries{
				Name:  "docker.io",
				Proxy: &RegistryProxy{URL: "ftp://mirror.example.com"},
			},
			wantErr: `registry "docker.io": proxy.url "ftp://mirror.example.com" uses scheme "ftp", want http or https`,
		},
		"credentials belong in auth, not in the proxy url": {
			registry: Registries{
				Name:  "docker.io",
				Proxy: &RegistryProxy{URL: "https://robot:secretpassword@mirror.example.com"},
			},
			wantErr: `registry "docker.io": proxy.url carries credentials -- put them in auth instead`,
		},
		"a rewrite the engine could not compile": {
			registry: Registries{
				Name: "docker.io",
				Proxy: &RegistryProxy{
					URL:     "https://mirror.example.com",
					Rewrite: map[string]string{"^rancher/(.*": "mirror/$1"},
				},
			},
			wantErr: "registry \"docker.io\": proxy.rewrite pattern \"^rancher/(.*\" is not a valid regular expression: error parsing regexp: missing closing ): `^rancher/(.*`",
		},
		"a rewrite with nothing to rewrite to": {
			registry: Registries{
				Name: "docker.io",
				Proxy: &RegistryProxy{
					URL:     "https://mirror.example.com",
					Rewrite: map[string]string{"^rancher/(.*)": ""},
				},
			},
			wantErr: `registry "docker.io": proxy.rewrite pattern "^rancher/(.*)" has an empty replacement`,
		},
		"a rewrite referencing a group the pattern does not capture loses that piece": {
			registry: Registries{
				Name: "docker.io",
				Proxy: &RegistryProxy{
					URL:     "https://mirror.example.com",
					Rewrite: map[string]string{"^rancher/(.*)": "mirror/$2"},
				},
			},
			wantErr: `registry "docker.io": proxy.rewrite replacement "mirror/$2" for pattern "^rancher/(.*)" references group $2, but the pattern captures 1`,
		},
		"a rewrite referencing a group of a pattern that captures none": {
			registry: Registries{
				Name: "docker.io",
				Proxy: &RegistryProxy{
					URL:     "https://mirror.example.com",
					Rewrite: map[string]string{"^rancher/": "mirror/${1}"},
				},
			},
			wantErr: `registry "docker.io": proxy.rewrite replacement "mirror/${1}" for pattern "^rancher/" references group $1, but the pattern captures 0`,
		},
		"a prefix rewrite needs no group reference": {
			registry: Registries{
				Name: "docker.io",
				Proxy: &RegistryProxy{
					URL:     "https://mirror.example.com",
					Rewrite: map[string]string{"^rancher/": "mirror/rancher/"},
				},
			},
		},
		"a rewrite may reference the whole match, a named group, or a braced group": {
			registry: Registries{
				Name: "docker.io",
				Proxy: &RegistryProxy{
					URL: "https://mirror.example.com",
					Rewrite: map[string]string{
						"^rancher/(.*)":    "mirror/${1}",
						"^(.*)/(.*)$":      "$2",
						"^library/(.*)$":   "mirror/$0",
						"^(?P<repo>.*)$":   "mirror/${repo}",
						"^longhornio/(.*)": "mirror/$$1/${1}",
					},
				},
			},
		},
		"half of a basic auth pair authenticates nothing": {
			registry: Registries{
				Name:           "nexus.example.com",
				Authentication: RegistryAuth{Username: "robot"},
			},
			wantErr: `registry "nexus.example.com": auth.user is set without auth.pass`,
		},
		"a password with nobody to go with": {
			registry: Registries{
				Name:           "nexus.example.com",
				Authentication: RegistryAuth{Password: "secretpassword"},
			},
			wantErr: `registry "nexus.example.com": auth.pass is set without auth.user`,
		},
		"a proxy without a url redirects pulls nowhere": {
			registry: Registries{
				Name:  "docker.io",
				Proxy: &RegistryProxy{Rewrite: map[string]string{"^rancher/(.*)": "mirror/$1"}},
			},
			wantErr: `registry "docker.io": proxy.url is required when proxy is set`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.registry.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestClusterRegistryTLSValidate(t *testing.T) {
	const caPEM = `-----BEGIN CERTIFICATE-----
dGhpcyBpcyBub3QgYSByZWFsIGNlcnRpZmljYXRl
-----END CERTIFICATE-----
`

	cases := map[string]struct {
		tls     *RegistryTLS
		wantErr string
	}{
		"no tls at all is fine": {},
		"an inline CA is fine": {
			tls: &RegistryTLS{CA: caPEM},
		},
		"a CA path is fine": {
			tls: &RegistryTLS{CAFile: "/etc/pki/ca.crt"},
		},
		"a client certificate needs its key": {
			tls:     &RegistryTLS{CertFile: "/etc/pki/client.crt"},
			wantErr: `registry "nexus.example.com": tls.certFile and tls.keyFile go together`,
		},
		"two ways to give the same CA": {
			tls:     &RegistryTLS{CA: caPEM, CAFile: "/etc/pki/ca.crt"},
			wantErr: `registry "nexus.example.com": set tls.ca or tls.caFile, not both`,
		},
		"a CA that is not a certificate": {
			tls:     &RegistryTLS{CA: "/etc/pki/ca.crt"},
			wantErr: `registry "nexus.example.com": tls.ca is not a PEM-encoded certificate`,
		},
		"a vault-encrypted CA is still ciphertext here": {
			tls: &RegistryTLS{CA: "$ANSIBLE_VAULT;1.1;AES256\n62306432326630316632\n"},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.tls.Validate("nexus.example.com")
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

// A proxy address is completed to https when it was written without a scheme, and left alone
// when it already carries one.
func TestClusterRegistriesMirrorEndpoint(t *testing.T) {
	cases := map[string]string{
		"":                                "",
		"mirror.example.com":              "https://mirror.example.com",
		"mirror.example.com:5000":         "https://mirror.example.com:5000",
		"mirror.example.com:5000/v2":      "https://mirror.example.com:5000/v2",
		"https://mirror.example.com:5000": "https://mirror.example.com:5000",
		"http://mirror.example.com":       "http://mirror.example.com",
	}
	for url, want := range cases {
		registry := Registries{Name: "docker.io"}
		if url != "" {
			registry.Proxy = &RegistryProxy{URL: url}
		}
		require.Equal(t, want, registry.MirrorEndpoint(), "proxy url %q", url)
	}
}

// An engine matches its per-registry configuration on the host alone, so a proxy address with a
// scheme or a path comes back reduced to host[:port]. Without a proxy, the registry itself is
// the host the credentials belong to.
func TestClusterRegistriesConfigHost(t *testing.T) {
	cases := map[string]string{
		"":                                   "docker.io",
		"mirror.example.com":                 "mirror.example.com",
		"mirror.example.com:5000":            "mirror.example.com:5000",
		"https://mirror.example.com:5000":    "mirror.example.com:5000",
		"https://mirror.example.com/v2":      "mirror.example.com",
		"http://mirror.example.com:5000/v2/": "mirror.example.com:5000",
		"mirror.example.com/ghcr":            "mirror.example.com",
	}
	for url, want := range cases {
		registry := Registries{Name: "docker.io"}
		if url != "" {
			registry.Proxy = &RegistryProxy{URL: url}
		}
		require.Equal(t, want, registry.ConfigHost(), "proxy url %q", url)
	}
}

func TestValidateRegistries(t *testing.T) {
	const caPEM = `-----BEGIN CERTIFICATE-----
dGhpcyBpcyBub3QgYSByZWFsIGNlcnRpZmljYXRl
-----END CERTIFICATE-----
`
	robot := RegistryAuth{Username: "robot", Password: "secretpassword"}

	cases := map[string]struct {
		registries []Registries
		wantErr    string
	}{
		"nothing configured is fine": {},
		"several registries behind one mirror, sharing its credentials": {
			registries: []Registries{
				{Name: "docker.io", Proxy: &RegistryProxy{URL: "https://mirror.example.com"}, Authentication: robot},
				{Name: "ghcr.io", Proxy: &RegistryProxy{URL: "https://mirror.example.com/ghcr"}, Authentication: robot},
			},
		},
		"the same registry twice": {
			registries: []Registries{
				{Name: "docker.io", Proxy: &RegistryProxy{URL: "https://mirror.example.com"}},
				{Name: "docker.io", Proxy: &RegistryProxy{URL: "https://other.example.com"}},
			},
			wantErr: `registry "docker.io": listed more than once`,
		},
		"one mirror, two sets of credentials": {
			registries: []Registries{
				{Name: "docker.io", Proxy: &RegistryProxy{URL: "https://mirror.example.com"}, Authentication: robot},
				{Name: "ghcr.io", Proxy: &RegistryProxy{URL: "https://mirror.example.com/ghcr"}, Authentication: RegistryAuth{Token: "tok"}},
			},
			wantErr: `registries "docker.io" and "ghcr.io" both configure host "mirror.example.com" with different auth or tls settings`,
		},
		"one mirror, two sets of tls settings": {
			registries: []Registries{
				{Name: "docker.io", Proxy: &RegistryProxy{URL: "https://mirror.example.com"}, TLS: &RegistryTLS{CA: caPEM}},
				{Name: "ghcr.io", Proxy: &RegistryProxy{URL: "https://mirror.example.com/ghcr"}, TLS: &RegistryTLS{InsecureSkipVerify: true}},
			},
			wantErr: `registries "docker.io" and "ghcr.io" both configure host "mirror.example.com" with different auth or tls settings`,
		},
		"a bad entry is still reported": {
			registries: []Registries{{Name: "docker.io"}},
			wantErr:    `registry "docker.io": needs at least one of proxy.url, auth, or tls`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := ValidateRegistries(tc.registries)
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestValidateTrustedInterfaces(t *testing.T) {
	cases := map[string]struct {
		interfaces []string
		wantErr    string
	}{
		"empty": {
			interfaces: nil,
		},
		"plain names": {
			interfaces: []string{"cilium_host", "eth0", "br-ex", "vlan.100"},
		},
		"trailing plus wildcard": {
			interfaces: []string{"lxc+"},
		},
		"empty entry": {
			interfaces: []string{""},
			wantErr:    `trust.interfaces: invalid interface name ""`,
		},
		"whitespace": {
			interfaces: []string{"eth0; rm -rf /"},
			wantErr:    `trust.interfaces: invalid interface name "eth0; rm -rf /"`,
		},
		"glob star": {
			interfaces: []string{"lxc*"},
			wantErr:    `trust.interfaces: invalid interface name "lxc*"`,
		},
		"plus in the middle": {
			interfaces: []string{"lxc+0"},
			wantErr:    `trust.interfaces: invalid interface name "lxc+0"`,
		},
		"name over ifnamsiz": {
			interfaces: []string{"abcdefghijklmnop"},
			wantErr:    `trust.interfaces: invalid interface name "abcdefghijklmnop"`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := ValidateTrustedInterfaces(tc.interfaces)
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestValidateTrustedSources(t *testing.T) {
	cases := map[string]struct {
		cidrs   []string
		want    []string
		wantErr string
	}{
		"empty": {
			cidrs: nil,
		},
		"valid v4 and v6 cidrs": {
			cidrs: []string{"10.123.0.0/16", "fd00:1234::/48"},
			want:  []string{"10.123.0.0/16", "fd00:1234::/48"},
		},
		"ipv4 range expands to minimal cidrs": {
			cidrs: []string{"10.1.2.2-10.1.2.150"},
			want: []string{
				"10.1.2.2/31",
				"10.1.2.4/30",
				"10.1.2.8/29",
				"10.1.2.16/28",
				"10.1.2.32/27",
				"10.1.2.64/26",
				"10.1.2.128/28",
				"10.1.2.144/30",
				"10.1.2.148/31",
				"10.1.2.150/32",
			},
		},
		"single ip range": {
			cidrs: []string{"10.1.2.5-10.1.2.5"},
			want:  []string{"10.1.2.5/32"},
		},
		"ipv6 range": {
			cidrs: []string{"fd00::1-fd00::4"},
			want:  []string{"fd00::1/128", "fd00::2/127", "fd00::4/128"},
		},
		"bare ip without prefix": {
			cidrs:   []string{"10.123.0.1"},
			wantErr: `trust.sources: invalid CIDR "10.123.0.1": netip.ParsePrefix("10.123.0.1"): no '/'`,
		},
		"invalid cidr": {
			cidrs:   []string{"10.123.0.0/33"},
			wantErr: `trust.sources: invalid CIDR "10.123.0.0/33": netip.ParsePrefix("10.123.0.0/33"): prefix length out of range`,
		},
		"reversed range": {
			cidrs:   []string{"10.1.2.150-10.1.2.2"},
			wantErr: `trust.sources: range "10.1.2.150-10.1.2.2" has start after end`,
		},
		"mixed family range": {
			cidrs:   []string{"10.1.2.2-fd00::1"},
			wantErr: `trust.sources: range "10.1.2.2-fd00::1" mixes IPv4 and IPv6 addresses`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := ExpandTrustedSources(tc.cidrs)
			if tc.wantErr == "" {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
				require.NoError(t, ValidateTrustedSources(tc.cidrs))
				return
			}
			require.EqualError(t, err, tc.wantErr)
			require.EqualError(t, ValidateTrustedSources(tc.cidrs), tc.wantErr)
		})
	}
}
