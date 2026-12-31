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
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/k0sproject/rig/v2/cmd"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

const (
	// upstreamKubeletConfPath is the file kubeadm writes on a node once it has either formed
	// (init) or joined (join) the cluster, and only then -- unlike kubelet's own binary, which is
	// present as soon as the package is installed. It is the one honest "already bootstrapped"
	// signal upstream has; RunningVersion succeeding is not, since it only checks the binary.
	upstreamKubeletConfPath = "/etc/kubernetes/kubelet.conf"
)

// joinTokenRegex and caCertHashRegex extract the token and CA cert hash from the ready-to-use
// `kubeadm join ... --token ... --discovery-token-ca-cert-hash ...` line joinCommand prints.
//
// certificateKeyRegex extracts the 64-hex-char key `kubeadm init phase upload-certs
// --upload-certs` prints on its own line after "Using certificate key:".
var (
	joinTokenRegex      = regexp.MustCompile(`--token\s+(\S+)`)
	caCertHashRegex     = regexp.MustCompile(`--discovery-token-ca-cert-hash\s+(\S+)`)
	certificateKeyRegex = regexp.MustCompile(`(?m)^([0-9a-f]{64})$`)
)

// IsBootstrapped reports whether host has already run `kubeadm init` or `kubeadm join`.
func (d *Upstream) IsBootstrapped(host *cluster.Host) bool {
	return host.FileExist(upstreamKubeletConfPath)
}

// Bootstrap forms the cluster on the leader with `kubeadm init`, joins an additional controller
// onto it with kubeadm's HA control-plane path, or joins a worker with a plain `kubeadm join`.
//
// The container runtime comes up first. kubeadm talks to the CRI socket in its own preflight, and
// this is the first point in a run where the package that provides the runtime is installed -- see
// RestartRuntime.
func (d *Upstream) Bootstrap(ctx context.Context, host *cluster.Host, run cluster.RuntimeMeta, dis distro.Distro) error {
	if err := d.RestartRuntime(ctx, host); err != nil {
		return err
	}
	// The rpm leaves the kubelet disabled and kubeadm only starts it, so a reboot would lose the node.
	if err := host.EnableService(ctx, d.GetWorkerService()); err != nil {
		return fmt.Errorf("enabling %s: %w", d.GetWorkerService(), err)
	}
	// The runtime was installed moments ago, so this is the first point an import can work.
	if err := d.ImportImages(host, dis.Spec.Config.ImagesConfig.Path); err != nil {
		return err
	}

	switch {
	case host.Metadata.IsLeader:
		return d.bootstrapLeader(ctx, host)
	default:
		return d.bootstrapJoin(ctx, host, run, dis)
	}
}

// runKubeadm runs a kubeadm command that changes host, and lets it finish once it has started.
//
// kubeadm cannot pick up where it was cut off: a half-run init or join already looks bootstrapped to
// the next apply, and a killed upgrade skips its own rollback. Its waits have limits of their own.
func runKubeadm(ctx context.Context, host *cluster.Host, command string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() {
		logger.From(ctx).Warn("interrupted, but kubeadm has to finish first", "host", host, "command", command)
	})
	defer stop()
	_, err := host.SudoExecOutputContext(context.WithoutCancel(ctx), command)
	return err
}

// bootstrapLeader runs `kubeadm init`. `--upload-certs` stashes the control-plane certs in a Secret
// so an additional controller can join. A join mints its own secrets, so init is told not to print any:
// what it prints goes to the debug log.
func (d *Upstream) bootstrapLeader(ctx context.Context, host *cluster.Host) error {
	if err := runKubeadm(ctx, host, fmt.Sprintf("kubeadm init --config %s --upload-certs --skip-token-print --skip-certificate-key-print", kubeadmConfigPath)); err != nil {
		return fmt.Errorf("kubeadm init: %w", err)
	}
	return nil
}

// joinCommand mints a join token on the leader. The one `kubeadm init` prints expires after a day, so
// a token saved from it cannot add a node to an older cluster.
const joinCommand = "kubeadm token create --ttl 1h --print-join-command"

// bootstrapJoin joins host to the cluster with a token minted for it, rewriting the
// kubeadm-config.yaml ConfigureEngine rendered before there was one.
//
// A controller also needs a certificate key. The Secret `--upload-certs` leaves behind expires after 2
// hours, so the certs are uploaded again for each join rather than racing that.
func (d *Upstream) bootstrapJoin(ctx context.Context, host *cluster.Host, run cluster.RuntimeMeta, dis distro.Distro) error {
	if run.Leader == nil {
		return ErrNoLeader
	}

	out, err := run.Leader.SudoExecOutputContext(ctx, joinCommand, cmd.HideOutput())
	if err != nil {
		return fmt.Errorf("creating a join token on the leader: %w", err)
	}
	token, hash, err := parseJoinCommand(out)
	if err != nil {
		return err
	}

	certKey := ""
	if host.IsController() {
		certOut, err := run.Leader.SudoExecOutputContext(ctx, fmt.Sprintf("kubeadm init phase upload-certs --upload-certs --config %s", kubeadmConfigPath), cmd.HideOutput())
		if err != nil {
			return fmt.Errorf("re-uploading control-plane certs: %w", err)
		}
		if certKey, err = parseCertificateKey(certOut); err != nil {
			return err
		}
	}

	b, err := joinConfig(host, run, dis, token, hash, certKey)
	if err != nil {
		return err
	}
	if err := host.WriteFile(kubeadmConfigPath, string(b), modeConfigFile); err != nil {
		return err
	}

	if err := runKubeadm(ctx, host, fmt.Sprintf("kubeadm join --config %s", kubeadmConfigPath)); err != nil {
		return fmt.Errorf("kubeadm join: %w", err)
	}
	return nil
}

// joinConfig renders the kubeadm-config.yaml host joins with. certKey is only set for a controller.
func joinConfig(host *cluster.Host, run cluster.RuntimeMeta, dis distro.Distro, token, hash, certKey string) ([]byte, error) {
	run.AgentToken, run.ControllerToken = token, token

	jc := buildJoinConfiguration(host, run, dis)
	jc.DigMapping("discovery", "bootstrapToken")["caCertHashes"] = []string{hash}
	if certKey != "" {
		jc.DigMapping("controlPlane")["certificateKey"] = certKey
	}
	return marshalYAMLDocs(jc, buildKubeletConfiguration())
}

// parseJoinCommand extracts the token and CA cert hash from joinCommand's stdout.
func parseJoinCommand(out string) (token, hash string, err error) {
	tm := joinTokenRegex.FindStringSubmatch(out)
	if tm == nil {
		return "", "", errors.New("no join token found in the join command kubeadm printed")
	}
	hm := caCertHashRegex.FindStringSubmatch(out)
	if hm == nil {
		return "", "", errors.New("no CA cert hash found in the join command kubeadm printed")
	}
	return tm[1], hm[1], nil
}

// parseCertificateKey extracts the certificate key from `kubeadm init phase upload-certs
// --upload-certs`'s stdout.
func parseCertificateKey(out string) (string, error) {
	m := certificateKeyRegex.FindStringSubmatch(out)
	if m == nil {
		return "", errors.New("no certificate key found in what kubeadm upload-certs printed")
	}
	return m[1], nil
}
