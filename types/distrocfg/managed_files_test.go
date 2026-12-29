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

package distrocfg

import (
	"errors"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/stretchr/testify/require"
)

const (
	staleCA    = "/etc/cargoship/tls/gone.example.com.crt"
	keptCA     = "/etc/cargoship/tls/kept.example.com.crt"
	registries = "/etc/rancher/rke2/registries.yaml"
	// Neither of these is in the record: the firewall's own state, and a file an operator wrote
	// under a name cargoship also uses.
	nftRules       = "/etc/cargoship/nftables.nft"
	operatorValues = "/var/lib/rancher/rke2/server/manifests/rke2-cilium-config.yaml"
)

// recordedHost is a host carrying every file above, whose record names the ones cargoship wrote.
func recordedHost(record string) *fakeHost {
	fake := &fakeHost{
		files:     map[string]string{DistroReleaseFile: record},
		fileExist: map[string]bool{DistroReleaseFile: true},
	}
	for _, path := range []string{staleCA, keptCA, registries, nftRules, operatorValues, upstreamAuditFilePath, upstreamPSSFilePath} {
		fake.files[path] = "content"
		fake.fileExist[path] = true
	}
	return fake
}

const record = `{"managedFiles": ["` + registries + `", "` + staleCA + `", "` + keptCA + `", "/etc/cargoship/tls/already-gone.crt"]}`

func TestStaleFiles(t *testing.T) {
	desired := map[string]DesiredFile{keptCA: {}}

	cases := map[string]struct {
		fake *fakeHost
		want []string
	}{
		"only what the record names and nothing wants": {
			fake: recordedHost(record),
			want: []string{staleCA, registries},
		},
		"never what kubeadm's API server still mounts": {
			fake: recordedHost(`{"managedFiles": ["` + upstreamAuditFilePath + `", "` + upstreamPSSFilePath + `", "` + staleCA + `"]}`),
			want: []string{staleCA},
		},
		"no record": {
			fake: &fakeHost{},
		},
		"a record that does not parse": {
			fake: recordedHost("{"),
		},
		"a record from before files were listed": {
			fake: recordedHost("{}"),
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.want, StaleFiles(tc.fake.attach(&cluster.Host{}), desired))
		})
	}
}

func TestRemoveStaleFiles(t *testing.T) {
	fake := recordedHost(record)

	require.NoError(t, RemoveStaleFiles(fake.attach(&cluster.Host{}), map[string]DesiredFile{keptCA: {}}))

	require.NotContains(t, fake.files, staleCA)
	require.NotContains(t, fake.files, registries, "credentials outlived the registry they were for")
	require.Contains(t, fake.files, keptCA)
	require.Contains(t, fake.files, nftRules)
	require.Contains(t, fake.files, operatorValues)
}

// A file that cannot be deleted is reported rather than swallowed, so it does not come back as
// drift on every run with nothing said about why.
func TestRemoveStaleFilesError(t *testing.T) {
	fake := recordedHost(record)
	fake.deleteFileErr = errors.New("permission denied")

	require.ErrorContains(t, RemoveStaleFiles(fake.attach(&cluster.Host{}), nil), staleCA)
}
