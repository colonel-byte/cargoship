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

package test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReleaseChecksumPicksTheArchive(t *testing.T) {
	const checksums = "aaa  cargoship_Linux_x86_64.tar.gz.sbom.json\nbbb  cargoship_Linux_x86_64.tar.gz\n"

	sum, err := releaseChecksum(checksums, releaseArchive("linux", "amd64"))
	require.NoError(t, err)
	require.Equal(t, "bbb", sum)

	_, err = releaseChecksum(checksums, releaseArchive("linux", "arm64"))
	require.ErrorContains(t, err, "cargoship_Linux_arm64.tar.gz")
}
