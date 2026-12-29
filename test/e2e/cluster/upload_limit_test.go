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
	"crypto/rand"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/colonel-byte/cargoship/pkg/throttle"
	"github.com/dustin/go-humanize"
	"github.com/k0sproject/rig/v2/remotefs"
)

// uploadLimitSeconds is how long the probe's bytes take to send at the configured rate.
const uploadLimitSeconds = 3

// Test_49_UploadLimit covers pkg/throttle on a real connection: with a limit set, bytes sent to
// every host at once take as long as the limit says they should.
//
// The probe is split evenly across the fleet and uploaded in parallel, which is what tells a
// shared limit from a per-host one. A limiter per host would finish in a fraction of the time,
// one fraction per host, and the link the limit exists to protect would carry the multiple.
//
// It runs before phase 50, so the whole budget is the probe's and nothing else is uploading.
func (s *ApplyPhaseSuite) Test_49_UploadLimit() {
	rate, err := throttle.ParseRate(os.Getenv(throttle.EnvLimit))
	s.Require().NoError(err)
	if rate == 0 {
		s.T().Skipf("%s is not set, so uploads are unlimited and there is no rate to hold them to", throttle.EnvLimit)
	}

	hosts := s.harness.hosts()
	s.Require().NotEmpty(hosts)

	probe := make([]byte, uploadLimitSeconds*int(rate)/len(hosts))
	_, err = rand.Read(probe)
	s.Require().NoError(err)
	local := filepath.Join(s.T().TempDir(), "upload-limit-probe")
	s.Require().NoError(os.WriteFile(local, probe, 0o600))

	const remote = "/var/tmp/cargoship-upload-limit-probe"
	errs := make([]error, len(hosts))
	var wg sync.WaitGroup
	start := time.Now()
	for i, host := range hosts {
		wg.Go(func() {
			fsys, err := throttle.FS(host.Sudo().FS())
			if err == nil {
				// Upload compares digests itself, so a pass also says the bytes arrived intact.
				err = remotefs.Upload(fsys, local, remote, remotefs.WithPermissions(0o600))
			}
			errs[i] = err
		})
	}
	wg.Wait()
	elapsed := time.Since(start)

	for i, host := range hosts {
		s.Require().NoErrorf(errs[i], "%s: throttled upload failed", host)
		s.Require().NoErrorf(host.Sudo().FS().Remove(remote), "%s: failed to remove the probe", host)
	}

	// A second under the nominal time: the limiter's opening burst and timer slack both shorten it.
	floor := (uploadLimitSeconds - 1) * time.Second
	s.T().Logf("sent %d bytes to each of %d hosts in %s at %s/s", len(probe), len(hosts), elapsed, humanize.IBytes(rate))
	s.Require().GreaterOrEqualf(elapsed, floor,
		"%d hosts took %s to receive %ds of data at %s/s, so the limit is not shared or not applied", len(hosts), elapsed, uploadLimitSeconds, humanize.IBytes(rate))
}
