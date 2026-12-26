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

package incus

import (
	"bytes"
	"embed"
	"fmt"
	"text/template"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

// seedView is what the user-data templates are rendered against.
type seedView struct {
	Name      string
	PublicKey string
	// User is the account the bastion's template creates.
	User string
}

// userData renders a node's cloud-init user-data: the fleet key authorized for root, and the
// package and service seeding copied from test/microvm/image.go for the reasons recorded
// there -- the phases gate on *running* services, so a stock cloud image with firewalld,
// fapolicyd or ufw absent is a fleet where those branches never run. Ubuntu allows SSH
// before enabling ufw, because the image's default-deny would otherwise lock the node out at
// port 22 before the key is ever used.
//
// The community images carry no SSH server. ssh_pwauth stays unset because it makes cloud-init
// write an sshd_config before the package is installed, which then displaces the packaged one
// and its UsePAM, without which sshd refuses root's locked account even with a key. Rocky's image
// sets it by default, so that template puts the packaged file back.
//
// A container gets a template of its own: no fapolicyd or firewall, and the iptables an RPM install
// would have pulled in. See docs/guides/lxc-containers.md.
func userData(n Node, publicKey string, container bool) (string, error) {
	kind := n.OSID
	if container {
		kind += "-container"
	}
	return renderUserData(kind, seedView{
		Name:      n.Name,
		PublicKey: publicKey,
	})
}

// renderUserData renders the user-data template of the given kind.
func renderUserData(kind string, view seedView) (string, error) {
	name := fmt.Sprintf("templates/user-data-%s.yaml.tmpl", kind)
	tmpl, err := template.ParseFS(templateFS, name)
	if err != nil {
		return "", fmt.Errorf("parsing %s: %w", name, err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, view); err != nil {
		return "", fmt.Errorf("rendering user-data for %s: %w", view.Name, err)
	}
	return buf.String(), nil
}
