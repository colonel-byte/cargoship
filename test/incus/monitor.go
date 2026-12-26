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
	"context"
	"fmt"
	"os/exec"
)

// JournalCmd is a command following a node's journal through the Incus guest agent. The
// agent rides vsock rather than the guest's network, so this stream keeps running through
// the events that kill an SSH-borne one -- a firewall coming up, the network settling after
// a sysctl apply. Feed it to the test package's Monitor.WatchCmd as the out-of-band channel.
func JournalCmd(ctx context.Context, f Fleet, n Node) *exec.Cmd {
	return exec.CommandContext(ctx, "incus", "exec", f.instanceName(n), "--",
		"journalctl", "-f", "-o", "short-iso")
}

// ConsoleLog is a node's serial console so far: the kernel-message backstop for anything
// journald rate-limited or never got to write.
func ConsoleLog(ctx context.Context, f Fleet, n Node) ([]byte, error) {
	out, err := exec.CommandContext(ctx, "incus", "console", "--show-log", f.instanceName(n)).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("incus console --show-log %s: %w: %s", f.instanceName(n), err, out)
	}
	return out, nil
}
