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

package noncluster

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"debug/buildinfo"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"
)

// fipsEnv is set by whatever built the binary under test as the FIPS 140-3 variant:
// `mage test:endToEndNonCluster -fips=true`, and the e2e workflow.
const fipsEnv = "CARGOSHIP_E2E_FIPS"

// fipsOnlyRefusal is the phrase every refusal under GODEBUG=fips140=only carries, whether it
// comes from the Go runtime or from cargoship.
const fipsOnlyRefusal = "FIPS 140-only mode"

// TestCargoshipFIPSVariant checks that the binary under test is the crypto variant the run
// asked for, read from the build settings the Go linker records in it.
func TestCargoshipFIPSVariant(t *testing.T) {
	info, err := buildinfo.ReadFile(e2e.CargoBinPath)
	require.NoError(t, err)

	settings := map[string]string{}
	for _, setting := range info.Settings {
		settings[setting.Key] = setting.Value
	}

	if os.Getenv(fipsEnv) == "" {
		require.NotContains(t, settings, "GOFIPS140", "%s is unset, so the binary should be the stock-crypto build", fipsEnv)
		return
	}
	require.Equal(t, "latest", settings["GOFIPS140"], "%s is set, so the binary should be built with GOFIPS140=latest", fipsEnv)
	require.Contains(t, settings["DefaultGODEBUG"], "fips140=on")
}

// TestCargoshipFIPSOnlyMode runs commands under GODEBUG=fips140=only, where the Go runtime
// refuses every primitive outside the FIPS 140-3 approved set, and pins which side of that
// line each one falls on. It holds for both variants: the setting, not the build, draws the line.
//
// The refused commands are all of age and nothing else. Its own keys and ssh-ed25519 keys are
// X25519, alone or in a hybrid, and an ssh-rsa key gets past the key only to have the payload
// cipher, ChaCha20-Poly1305, refused. Each must fail with the reason rather than hang, which
// generating or reading a hybrid key once did. Ansible Vault and cosign signing are unaffected.
func TestCargoshipFIPSOnlyMode(t *testing.T) {
	clearKeyEnv(t)
	dir := t.TempDir()

	passwordFile := filepath.Join(dir, "vault-password")
	require.NoError(t, os.WriteFile(passwordFile, []byte("supersecret"), 0o600))
	hashed := filepath.Join(dir, "hashed")
	require.NoError(t, os.WriteFile(hashed, []byte("hi\n"), 0o600))

	// Made outside the strict mode, so the strict runs have real keys and ciphertext to refuse.
	x25519 := newAgeKey(t)
	hybridIdentity := filepath.Join(dir, "hybrid.txt")
	_, _, err := e2e.Cargoship(t, "vault", "keygen", "--output", hybridIdentity)
	require.NoError(t, err)
	stdout, _, err := e2e.Cargoship(t, "vault", "keygen", "--public-key", hybridIdentity)
	require.NoError(t, err)
	hybridRecipient := strings.TrimSpace(stdout)
	stdout, _, err = e2e.Cargoship(t, "vault", "encrypt", "hunter2", "--age-recipient", hybridRecipient)
	require.NoError(t, err)
	encrypted := strings.TrimSpace(stdout)

	// age with SSH keys: ed25519 is converted to X25519, RSA is wrapped with RSA-OAEP.
	sshEd25519 := newSSHKey(t, "")
	ed25519Recipient := strings.TrimSpace(sshEd25519.authorized)
	stdout, _, err = e2e.Cargoship(t, "vault", "encrypt", "hunter2", "--age-recipient", ed25519Recipient)
	require.NoError(t, err)
	encryptedToEd25519 := strings.TrimSpace(stdout)

	rsaKey, err := rsa.GenerateKey(rand.Reader, 3072)
	require.NoError(t, err)
	rsaBlock, err := ssh.MarshalPrivateKey(rsaKey, "")
	require.NoError(t, err)
	rsaIdentity := filepath.Join(dir, "id_rsa")
	require.NoError(t, os.WriteFile(rsaIdentity, pem.EncodeToMemory(rsaBlock), 0o600))
	rsaPub, err := ssh.NewPublicKey(&rsaKey.PublicKey)
	require.NoError(t, err)
	rsaRecipient := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(rsaPub)))
	stdout, _, err = e2e.Cargoship(t, "vault", "encrypt", "hunter2", "--age-recipient", rsaRecipient)
	require.NoError(t, err)
	encryptedToRSA := strings.TrimSpace(stdout)

	signingKey, _ := cosignKeyPair(t)
	signed, signedPub := signedPackage(t)

	cases := []struct {
		name    string
		args    []string
		refused bool
	}{
		{
			name: "version",
			args: []string{"version"},
		},
		{
			name: "sha256sum of a file",
			args: []string{"dev", "sha256sum", hashed},
		},
		{
			name: "vault encrypt with a password",
			args: []string{"vault", "encrypt", "--vault-password-file", passwordFile, "hunter2"},
		},
		{
			name:    "vault encrypt to an X25519 age recipient",
			args:    []string{"vault", "encrypt", "hunter2", "--age-recipient", x25519.recipient},
			refused: true,
		},
		{
			name:    "vault encrypt to a hybrid age recipient",
			args:    []string{"vault", "encrypt", "hunter2", "--age-recipient", hybridRecipient},
			refused: true,
		},
		{
			name:    "vault keygen",
			args:    []string{"vault", "keygen"},
			refused: true,
		},
		{
			name:    "vault keygen --public-key of a hybrid identity",
			args:    []string{"vault", "keygen", "--public-key", hybridIdentity},
			refused: true,
		},
		{
			name:    "vault decrypt with a hybrid age identity",
			args:    []string{"vault", "decrypt", "--age-identity-file", hybridIdentity, "--no-color", "--", encrypted},
			refused: true,
		},
		{
			name:    "vault encrypt to an ssh-ed25519 recipient",
			args:    []string{"vault", "encrypt", "hunter2", "--age-recipient", ed25519Recipient},
			refused: true,
		},
		{
			name:    "vault decrypt with an ssh-ed25519 identity",
			args:    []string{"vault", "decrypt", "--age-identity-file", sshEd25519.identityFile, "--no-color", "--", encryptedToEd25519},
			refused: true,
		},
		{
			name:    "vault encrypt to an ssh-rsa recipient",
			args:    []string{"vault", "encrypt", "hunter2", "--age-recipient", rsaRecipient},
			refused: true,
		},
		{
			name:    "vault decrypt with an ssh-rsa identity",
			args:    []string{"vault", "decrypt", "--age-identity-file", rsaIdentity, "--no-color", "--", encryptedToRSA},
			refused: true,
		},
		{
			name: "sign a package with a cosign key",
			args: []string{"sign", minimalPackage(t), "--signing-key", signingKey, "--signing-key-pass", cosignKeyPassword, "-o", t.TempDir()},
		},
		{
			name: "verify a signed package",
			args: []string{"verify", signed, "-k", signedPub},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()

			_, stderr, err := e2e.CargoshipEnv(ctx, []string{"GODEBUG=fips140=only"}, tc.args...)
			require.NoError(t, ctx.Err(), "the command hung under GODEBUG=fips140=only")

			if !tc.refused {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			require.Contains(t, stderr, fipsOnlyRefusal)
		})
	}
}
