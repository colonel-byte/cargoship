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
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/colonel-byte/cargoship/test"
	goyaml "github.com/goccy/go-yaml"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/oras-project/oras-go/v3"
	orasoci "github.com/oras-project/oras-go/v3/content/oci"
	"github.com/oras-project/oras-go/v3/registry/remote"
	"github.com/stretchr/testify/require"
	"github.com/zarf-dev/zarf/src/api/v1beta1"
	"github.com/zarf-dev/zarf/src/pkg/archive"
)

// Publish always tags the package as "<repository>/<metadata.name>:<metadata.version>"
// regardless of the reference passed on the CLI, so these are the coordinates the testdata
// package lands under.
const (
	minimalPackageName    = "e2e-minimal"
	minimalPackageVersion = "0.0.1"
	multiArchPackageName  = "e2e-minimal-multi"
)

// TestCargoshipPublishPullRoundTrip exercises the built cargoship binary's "publish" and
// "pull" commands end-to-end against an in-memory OCI registry, avoiding any dependency on
// a real registry or network access for the OCI transport itself.
func TestCargoshipPublishPullRoundTrip(t *testing.T) {
	roundTrip := func(t *testing.T, pkgPath string, name string) {
		t.Helper()

		addr := test.SetupInMemoryRegistry(t)
		dst, _ := ociRefs(addr, "e2e-test")

		_, _, err := e2e.Cargoship(t, "publish", pkgPath, dst, "--plain-http", "--confirm")
		require.NoError(t, err)

		pullDir := t.TempDir()
		_, _, err = e2e.Cargoship(t, "pull", dst+"/"+name+":"+minimalPackageVersion, "--plain-http", "-o", pullDir)
		require.NoError(t, err)

		wantBytes, err := os.ReadFile(pkgPath)
		require.NoError(t, err)
		gotBytes, err := os.ReadFile(requireSinglePackage(t, pullDir))
		require.NoError(t, err)
		// Not require.Equal, which would print both archives.
		require.True(t, bytes.Equal(wantBytes, gotBytes), "pulled package must be byte-identical to the published one")
	}

	t.Run("a package with no files", func(t *testing.T) {
		roundTrip(t, minimalPackage(t), minimalPackageName)
	})

	t.Run("a package with executable files", func(t *testing.T) {
		outDir := t.TempDir()
		_, _, err := e2e.Cargoship(t, "create", executableDistroDir, "-o", outDir)
		require.NoError(t, err)
		roundTrip(t, requireSinglePackage(t, outDir), "e2e-minimal-executable")
	})
}

// TestCargoshipDevZarfYAML covers the zarf.yaml written for a published package: which images it
// lists for each way a package can have been published, and the references it refuses.
func TestCargoshipDevZarfYAML(t *testing.T) {
	// zarfImages runs the command and returns the images of the one component it writes.
	zarfImages := func(t *testing.T, src string) []string {
		t.Helper()

		stdout, _, err := e2e.Cargoship(t, "dev", "zarf", "yaml", src, "--plain-http")
		require.NoError(t, err)

		var pkg v1beta1.Package
		require.NoError(t, goyaml.Unmarshal([]byte(stdout), &pkg))
		require.Equal(t, v1beta1.APIVersion, pkg.APIVersion)
		require.Equal(t, v1beta1.ZarfPackageConfig, pkg.Kind)
		require.Len(t, pkg.Components, 1)

		images := make([]string, 0, len(pkg.Components[0].Images))
		for _, image := range pkg.Components[0].Images {
			images = append(images, image.Name)
		}
		return images
	}

	t.Run("lists the per-architecture tag", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)
		dst, src := ociRefs(addr, "e2e-test")
		_, _, err := e2e.Cargoship(t, "publish", minimalPackage(t), dst, "--plain-http", "--confirm")
		require.NoError(t, err)

		repo := addr + "/e2e-test/" + minimalPackageName
		require.Equal(t, []string{repo + ":" + minimalPackageVersion + "-amd64"}, zarfImages(t, src))
	})

	t.Run("lists a tag per architecture of a multi-architecture package", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)
		dst := "oci://" + addr + "/e2e-test"
		_, _, err := e2e.Cargoship(t, "publish", multiArchPackage(t), dst, "--plain-http", "--confirm")
		require.NoError(t, err)

		repo := addr + "/e2e-test/" + multiArchPackageName
		require.Equal(t, []string{
			repo + ":" + minimalPackageVersion + "-amd64",
			repo + ":" + minimalPackageVersion + "-arm64",
		}, zarfImages(t, dst+"/"+multiArchPackageName+":"+minimalPackageVersion))
	})

	t.Run("lists the manifest digest of a package published without the tags", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)
		dst, src := ociRefs(addr, "e2e-test")
		_, _, err := e2e.Cargoship(t, "publish", minimalPackage(t), dst, "--plain-http", "--confirm", "--arch-tags=false")
		require.NoError(t, err)

		repo := "e2e-test/" + minimalPackageName
		index := fetchIndex(t, addr, repo, minimalPackageVersion)
		require.Equal(t, []string{addr + "/" + repo + "@" + index.Manifests[0].Digest.String()}, zarfImages(t, src))
	})

	t.Run("lists the one digest of a multi-architecture package once", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)
		dst := "oci://" + addr + "/e2e-test"
		_, _, err := e2e.Cargoship(t, "publish", multiArchPackage(t), dst, "--plain-http", "--confirm", "--arch-tags=false")
		require.NoError(t, err)

		repo := "e2e-test/" + multiArchPackageName
		index := fetchIndex(t, addr, repo, minimalPackageVersion)
		require.Equal(t, []string{addr + "/" + repo + "@" + index.Manifests[0].Digest.String()},
			zarfImages(t, dst+"/"+multiArchPackageName+":"+minimalPackageVersion))
	})

	t.Run("warns on standard error when it lists a digest", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)
		dst, src := ociRefs(addr, "e2e-test")
		_, _, err := e2e.Cargoship(t, "publish", minimalPackage(t), dst, "--plain-http", "--confirm", "--arch-tags=false")
		require.NoError(t, err)

		stdout, stderr, err := e2e.Cargoship(t, "dev", "zarf", "yaml", src, "--plain-http")
		require.NoError(t, err)
		require.Contains(t, stderr, "listed by digest")
		require.NotContains(t, stdout, "listed by digest", "the warning must not land in the redirected file")
	})

	t.Run("a reference without an oci:// prefix errors", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)

		_, _, err := e2e.Cargoship(t, "dev", "zarf", "yaml", addr+"/e2e-test/"+minimalPackageName+":"+minimalPackageVersion, "--plain-http")
		require.Error(t, err)
	})

	t.Run("a tag nothing was published under errors", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)
		_, src := ociRefs(addr, "e2e-test")

		_, _, err := e2e.Cargoship(t, "dev", "zarf", "yaml", src, "--plain-http")
		require.Error(t, err)
	})
}

// TestCargoshipDevZarfPackage covers the Zarf package written from an archive: that it is whole by the
// checks zarf loads one with, and that the images in it are a package cargoship can pull.
func TestCargoshipDevZarfPackage(t *testing.T) {
	pkgPath := multiArchPackage(t)
	outDir := t.TempDir()
	_, _, err := e2e.Cargoship(t, "dev", "zarf", "package", pkgPath, "-o", outDir)
	require.NoError(t, err)

	dir := t.TempDir()
	tarball := filepath.Join(outDir, "zarf-package-distro-"+multiArchPackageName+"-amd64-"+minimalPackageVersion+".tar.zst")
	require.NoError(t, archive.Decompress(t.Context(), tarball, dir, archive.DecompressOpts{}))

	b, err := os.ReadFile(filepath.Join(dir, "zarf.yaml"))
	require.NoError(t, err)
	var pkg v1beta1.Package
	require.NoError(t, goyaml.Unmarshal(b, &pkg))
	require.Equal(t, "amd64", pkg.Metadata.Architecture)

	sums, err := os.ReadFile(filepath.Join(dir, "checksums.txt"))
	require.NoError(t, err)
	require.Equal(t, fmt.Sprintf("%x", sha256.Sum256(sums)), pkg.Build.AggregateChecksum)
	listed := map[string]string{}
	for line := range strings.Lines(string(sums)) {
		sum, name, ok := strings.Cut(strings.TrimSpace(line), " ")
		require.True(t, ok)
		listed[name] = sum
	}
	require.NoError(t, filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || entry.Name() == "zarf.yaml" || entry.Name() == "checksums.txt" {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(dir, path)
		require.Equal(t, fmt.Sprintf("%x", sha256.Sum256(content)), listed[name], name)
		delete(listed, name)
		return err
	}))
	require.Empty(t, listed, "checksums.txt lists files the package does not hold")

	// What zarf does on deploy: push each listed image with its host replaced.
	addr := test.SetupInMemoryRegistry(t)
	store, err := orasoci.New(filepath.Join(dir, "images"))
	require.NoError(t, err)
	var tags []string
	for _, image := range pkg.Components[0].Images {
		name := strings.TrimPrefix(image.Name, "cargoship.local/")
		repo, err := remote.NewRepository(addr + "/" + strings.Split(name, ":")[0])
		require.NoError(t, err)
		repo.Registry.PlainHTTP = true
		tag := strings.Split(name, ":")[1]
		_, err = oras.Copy(t.Context(), store, image.Name, repo, tag, oras.DefaultCopyOptions)
		require.NoError(t, err)
		tags = append(tags, tag)
	}
	require.Equal(t, []string{minimalPackageVersion, minimalPackageVersion + "-amd64", minimalPackageVersion + "-arm64"}, tags)

	want, err := os.ReadFile(pkgPath)
	require.NoError(t, err)
	for _, tag := range tags {
		pullDir := t.TempDir()
		_, _, err = e2e.Cargoship(t, "pull", "oci://"+addr+"/"+multiArchPackageName+":"+tag, "--plain-http", "-o", pullDir)
		require.NoError(t, err)
		got, err := os.ReadFile(requireSinglePackage(t, pullDir))
		require.NoError(t, err)
		require.Equal(t, want, got, "the package pulled from %s must be byte-identical to the archive", tag)
	}

	t.Run("a reference errors", func(t *testing.T) {
		_, _, err := e2e.Cargoship(t, "dev", "zarf", "package", "oci://"+addr+"/"+multiArchPackageName+":"+minimalPackageVersion)
		require.Error(t, err)
	})
}

// TestCargoshipLoadLeavesNothing covers the commands that read a package: none may leave a copy of
// the archive, or the package it unpacked, in the temporary directory.
func TestCargoshipLoadLeavesNothing(t *testing.T) {
	addr := test.SetupInMemoryRegistry(t)
	dst, _ := ociRefs(addr, "e2e-test")
	privPath, _ := cosignKeyPair(t)
	signedPkg, pubPath := signedPackage(t)
	// Published up front, for the pull below to be refused.
	_, published := ociRefs(addr, "e2e-published")
	_, _, err := e2e.Cargoship(t, "publish", minimalPackage(t), strings.TrimSuffix(published, "/"+minimalPackageName+":"+minimalPackageVersion), "--plain-http", "--confirm")
	require.NoError(t, err)

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name: "publish",
			args: []string{"publish", minimalPackage(t), dst, "--plain-http", "--confirm"},
		},
		{
			name:    "publish that cannot reach the registry",
			args:    []string{"publish", minimalPackage(t), "oci://127.0.0.1:1/e2e-test", "--plain-http", "--confirm", "--retries", "1"},
			wantErr: true,
		},
		{
			name: "verify a signed package",
			args: []string{"verify", signedPkg, "--key", pubPath},
		},
		{
			name:    "verify an unsigned package",
			args:    []string{"verify", minimalPackage(t)},
			wantErr: true,
		},
		{
			name: "sign",
			args: []string{"sign", minimalPackage(t), "--signing-key", privPath, "--signing-key-pass", cosignKeyPassword, "-o", t.TempDir()},
		},
		{
			name: "mirror",
			args: []string{"mirror", minimalPackage(t), dst, "--images", "--plain-http"},
		},
		{
			name:    "pull refusing an unsigned package from a registry",
			args:    []string{"pull", published, "--plain-http", "--verify=always", "-o", t.TempDir()},
			wantErr: true,
		},
		{
			name:    "apply refusing an unsigned package",
			args:    []string{"apply", minimalPackage(t), "--config", clusterFixture, "--confirm", "--verify=always"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			_, _, err := e2e.Cargoship(t, append(tt.args, "--tmpdir", tmpDir)...)
			require.Equal(t, tt.wantErr, err != nil, "%v", err)

			left, err := os.ReadDir(tmpDir)
			require.NoError(t, err)
			require.Empty(t, left, "everything written to the temporary directory must be removed")
		})
	}
}

func TestCargoshipPublishPullTagOverride(t *testing.T) {
	pkgPath := minimalPackage(t)

	addr := test.SetupInMemoryRegistry(t)
	dst := fmt.Sprintf("oci://%s/e2e-test", addr)
	customTag := "0.0.1-override"
	src := fmt.Sprintf("%s/%s:%s", dst, minimalPackageName, customTag)

	_, _, err := e2e.Cargoship(t, "publish", pkgPath, dst, "--tag", customTag, "--plain-http", "--confirm")
	require.NoError(t, err)

	pullDir := t.TempDir()
	_, _, err = e2e.Cargoship(t, "pull", src, "--plain-http", "-o", pullDir)
	require.NoError(t, err)

	pulled, err := filepath.Glob(filepath.Join(pullDir, "*.tar.zst"))
	require.NoError(t, err)
	require.Len(t, pulled, 1, "expected exactly one package pulled back")

	wantBytes, err := os.ReadFile(pkgPath)
	require.NoError(t, err)
	gotBytes, err := os.ReadFile(pulled[0])
	require.NoError(t, err)
	require.Equal(t, wantBytes, gotBytes)
}

// TestCargoshipPublish covers publish's argument validation.
func TestCargoshipPublish(t *testing.T) {
	t.Run("destination without an oci:// prefix errors", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)

		_, _, err := e2e.Cargoship(t, "publish", minimalPackage(t), addr+"/e2e-test", "--plain-http", "--confirm")
		require.Error(t, err)
	})

	t.Run("missing source package errors", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)
		dst, _ := ociRefs(addr, "e2e-test")

		_, _, err := e2e.Cargoship(t, "publish", filepath.Join(t.TempDir(), "nope.tar.zst"), dst, "--plain-http", "--confirm")
		require.Error(t, err)
	})

	t.Run("one arg errors", func(t *testing.T) {
		_, _, err := e2e.Cargoship(t, "publish", minimalPackage(t))
		require.Error(t, err)
	})
}

// TestCargoshipPublishVerify covers publish's verification flags. publish registers the
// full verify flag set, but until the loader forwarded VerificationStrategy for local
// package sources these flags were accepted and silently ignored, so an unverifiable
// package published anyway.
func TestCargoshipPublishVerify(t *testing.T) {
	t.Run("verify always on an unsigned package errors before anything is published", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)
		dst, src := ociRefs(addr, "e2e-test")

		_, stderr, err := e2e.Cargoship(t, "publish", minimalPackage(t), dst,
			"--plain-http", "--confirm", "--verify=always")
		require.Error(t, err)
		require.Contains(t, stderr, "no verification material available")

		// The failure must happen at load, before the package reaches the registry.
		_, _, err = e2e.Cargoship(t, "pull", src, "--plain-http", "-o", t.TempDir())
		require.Error(t, err, "nothing should have been pushed")
	})

	t.Run("unsigned package publishes when verification is not enforced", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)
		dst, _ := ociRefs(addr, "e2e-test")

		_, _, err := e2e.Cargoship(t, "publish", minimalPackage(t), dst, "--plain-http", "--confirm")
		require.NoError(t, err)
	})

	t.Run("verify always with the matching key publishes", func(t *testing.T) {
		pkgPath, pubPath := signedPackage(t)
		addr := test.SetupInMemoryRegistry(t)
		dst, src := ociRefs(addr, "e2e-test")

		_, _, err := e2e.Cargoship(t, "publish", pkgPath, dst,
			"--plain-http", "--confirm", "--verify=always", "-k", pubPath)
		require.NoError(t, err)

		pullDir := t.TempDir()
		_, _, err = e2e.Cargoship(t, "pull", src, "--plain-http", "-o", pullDir, "--verify=always", "-k", pubPath)
		require.NoError(t, err)
		requireSinglePackage(t, pullDir)
	})

	t.Run("verify always with an unrelated key errors", func(t *testing.T) {
		pkgPath, _ := signedPackage(t)
		_, otherPubPath := cosignKeyPair(t)
		addr := test.SetupInMemoryRegistry(t)
		dst, _ := ociRefs(addr, "e2e-test")

		_, _, err := e2e.Cargoship(t, "publish", pkgPath, dst,
			"--plain-http", "--confirm", "--verify=always", "-k", otherPubPath)
		require.Error(t, err)
	})

	t.Run("verify never skips a signature that would not validate", func(t *testing.T) {
		pkgPath, _ := signedPackage(t)
		_, otherPubPath := cosignKeyPair(t)
		addr := test.SetupInMemoryRegistry(t)
		dst, _ := ociRefs(addr, "e2e-test")

		_, _, err := e2e.Cargoship(t, "publish", pkgPath, dst,
			"--plain-http", "--confirm", "--verify=never", "-k", otherPubPath)
		require.NoError(t, err)
	})
}

// TestCargoshipVerifyFlagParsing pins how --verify takes its value. It carried a
// NoOptDefVal, which made the space-separated form parse the mode as a positional
// argument and fail with an argument-count error.
func TestCargoshipVerifyFlagParsing(t *testing.T) {
	t.Run("space-separated value is accepted", func(t *testing.T) {
		pkgPath, pubPath := signedPackage(t)
		addr := test.SetupInMemoryRegistry(t)
		dst, _ := ociRefs(addr, "e2e-test")

		_, _, err := e2e.Cargoship(t, "publish", pkgPath, dst,
			"--plain-http", "--confirm", "--verify", "always", "-k", pubPath)
		require.NoError(t, err)
	})

	// Run directly rather than through e2e.Cargoship: that helper appends --no-color, and a
	// trailing --verify would consume it as its value.
	t.Run("without a value errors", func(t *testing.T) {
		cmd := exec.CommandContext(t.Context(), e2e.CargoBinPath,
			"pull", "oci://example.invalid/nope:0.0.1", "-o", t.TempDir(), "--no-color", "--verify")
		out, err := cmd.CombinedOutput()
		require.Error(t, err)
		require.Contains(t, string(out), "flag needs an argument")
	})

	t.Run("an unknown mode errors", func(t *testing.T) {
		_, stderr, err := e2e.Cargoship(t, "pull", "oci://example.invalid/nope:0.0.1", "-o", t.TempDir(), "--verify", "sometimes")
		require.Error(t, err)
		require.Contains(t, stderr, "must be never, if-possible, or always")
	})
}

// TestCargoshipPull covers pull's shasum check and its error paths.
func TestCargoshipPull(t *testing.T) {
	pkgPath := minimalPackage(t)
	addr := test.SetupInMemoryRegistry(t)
	dst, src := ociRefs(addr, "e2e-test")

	_, _, err := e2e.Cargoship(t, "publish", pkgPath, dst, "--plain-http", "--confirm")
	require.NoError(t, err)

	// For OCI sources --shasum is the manifest digest, which the CLI appends to the
	// reference as "<ref>@sha256:<shasum>".
	t.Run("matching manifest digest succeeds", func(t *testing.T) {
		pullDir := t.TempDir()
		_, _, err := e2e.Cargoship(t, "pull", src, "--plain-http", "-o", pullDir,
			"--shasum", manifestDigest(t, addr, "e2e-test/"+minimalPackageName, minimalPackageVersion))
		require.NoError(t, err)
		requireSinglePackage(t, pullDir)
	})

	t.Run("mismatched manifest digest errors", func(t *testing.T) {
		wrong := sha256.Sum256([]byte("not the manifest"))

		_, _, err := e2e.Cargoship(t, "pull", src, "--plain-http", "-o", t.TempDir(),
			"--shasum", hex.EncodeToString(wrong[:]))
		require.Error(t, err)
	})

	t.Run("unknown tag errors", func(t *testing.T) {
		missing := fmt.Sprintf("oci://%s/e2e-test/%s:9.9.9", addr, minimalPackageName)

		_, _, err := e2e.Cargoship(t, "pull", missing, "--plain-http", "-o", t.TempDir())
		require.Error(t, err)
	})

	t.Run("no args errors", func(t *testing.T) {
		_, _, err := e2e.Cargoship(t, "pull")
		require.Error(t, err)
	})
}

// TestCargoshipPullHTTP covers pull's http(s) source branch, where --shasum is the SHA256
// of the package file itself and is mandatory.
func TestCargoshipPullHTTP(t *testing.T) {
	pkgPath := minimalPackage(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, pkgPath)
	}))
	t.Cleanup(srv.Close)
	srcURL := srv.URL + "/" + filepath.Base(pkgPath)

	t.Run("matching shasum succeeds", func(t *testing.T) {
		pullDir := t.TempDir()
		_, _, err := e2e.Cargoship(t, "pull", srcURL, "-o", pullDir, "--shasum", sha256File(t, pkgPath))
		require.NoError(t, err)
		requireSinglePackage(t, pullDir)
	})

	t.Run("mismatched shasum errors", func(t *testing.T) {
		wrong := sha256.Sum256([]byte("not the package"))

		_, _, err := e2e.Cargoship(t, "pull", srcURL, "-o", t.TempDir(), "--shasum", hex.EncodeToString(wrong[:]))
		require.Error(t, err)
	})

	t.Run("missing shasum errors", func(t *testing.T) {
		_, _, err := e2e.Cargoship(t, "pull", srcURL, "-o", t.TempDir())
		require.Error(t, err)
	})
}

// TestCargoshipPublishMultiArch covers a package covering more than one architecture. It holds one
// set of blobs, so it publishes as one manifest, and the index tagged at the version is what makes
// it resolvable from either architecture: the same manifest digest listed once per architecture.
func TestCargoshipPublishMultiArch(t *testing.T) {
	pkgPath := multiArchPackage(t)
	require.Contains(t, filepath.Base(pkgPath), "multi", "a package covering several architectures takes multi in its name")

	addr := test.SetupInMemoryRegistry(t)
	dst := fmt.Sprintf("oci://%s/e2e-test", addr)
	src := fmt.Sprintf("%s/%s:%s", dst, multiArchPackageName, minimalPackageVersion)

	_, _, err := e2e.Cargoship(t, "publish", pkgPath, dst, "--plain-http", "--confirm")
	require.NoError(t, err)

	index := fetchIndex(t, addr, "e2e-test/"+multiArchPackageName, minimalPackageVersion)
	require.Len(t, index.Manifests, 2)
	require.Equal(t, []string{"amd64", "arm64"}, indexArchitectures(index))
	require.Equal(t, index.Manifests[0].Digest, index.Manifests[1].Digest,
		"both architectures must resolve to the one manifest the package pushed")

	wantBytes, err := os.ReadFile(pkgPath)
	require.NoError(t, err)

	for _, arch := range []string{"amd64", "arm64"} {
		t.Run("pulls from "+arch, func(t *testing.T) {
			pullDir := t.TempDir()
			_, _, err := e2e.Cargoship(t, "pull", src, "--plain-http", "-o", pullDir, "-a", arch)
			require.NoError(t, err)

			gotBytes, err := os.ReadFile(requireSinglePackage(t, pullDir))
			require.NoError(t, err)
			require.Equal(t, wantBytes, gotBytes)
		})
	}
}

// TestCargoshipPublishArchTags covers the tags publish writes beside the index, one per
// architecture and each naming the package's manifest, and the ways of leaving them out.
func TestCargoshipPublishArchTags(t *testing.T) {
	const repo = "e2e-test/" + minimalPackageName
	archTag := minimalPackageVersion + "-amd64"

	t.Run("the tag names the manifest and pulls the package", func(t *testing.T) {
		pkgPath := minimalPackage(t)
		addr := test.SetupInMemoryRegistry(t)
		dst, src := ociRefs(addr, "e2e-test")

		_, _, err := e2e.Cargoship(t, "publish", pkgPath, dst, "--plain-http", "--confirm")
		require.NoError(t, err)

		index := fetchIndex(t, addr, repo, minimalPackageVersion)
		require.Len(t, index.Manifests, 1)
		require.Equal(t, index.Manifests[0].Digest.Encoded(), manifestDigest(t, addr, repo, archTag))

		pullDir := t.TempDir()
		_, _, err = e2e.Cargoship(t, "pull", src+"-amd64", "--plain-http", "-o", pullDir)
		require.NoError(t, err)

		wantBytes, err := os.ReadFile(pkgPath)
		require.NoError(t, err)
		gotBytes, err := os.ReadFile(requireSinglePackage(t, pullDir))
		require.NoError(t, err)
		require.Equal(t, wantBytes, gotBytes)
	})

	t.Run("a multi-architecture package is tagged once per architecture", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)
		multiRepo := "e2e-test/" + multiArchPackageName

		_, _, err := e2e.Cargoship(t, "publish", multiArchPackage(t), "oci://"+addr+"/e2e-test", "--plain-http", "--confirm")
		require.NoError(t, err)

		index := fetchIndex(t, addr, multiRepo, minimalPackageVersion)
		for _, arch := range []string{"amd64", "arm64"} {
			require.Equal(t, index.Manifests[0].Digest.Encoded(), manifestDigest(t, addr, multiRepo, minimalPackageVersion+"-"+arch))
		}
	})

	t.Run("--tag moves the tags with it", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)
		dst, _ := ociRefs(addr, "e2e-test")

		_, _, err := e2e.Cargoship(t, "publish", minimalPackage(t), dst, "--tag", "custom", "--plain-http", "--confirm")
		require.NoError(t, err)

		require.True(t, tagExists(t, addr, repo, "custom-amd64"))
		require.False(t, tagExists(t, addr, repo, archTag))
	})

	t.Run("--arch-tags=false leaves them out", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)
		dst, _ := ociRefs(addr, "e2e-test")

		_, _, err := e2e.Cargoship(t, "publish", minimalPackage(t), dst, "--plain-http", "--confirm", "--arch-tags=false")
		require.NoError(t, err)

		require.True(t, tagExists(t, addr, repo, minimalPackageVersion))
		require.False(t, tagExists(t, addr, repo, archTag))
	})

	t.Run("the config setting leaves them out", func(t *testing.T) {
		t.Setenv("DISTRO_DISTRO_PUBLISH_ARCH_TAGS", "false")
		addr := test.SetupInMemoryRegistry(t)
		dst, _ := ociRefs(addr, "e2e-test")

		_, _, err := e2e.Cargoship(t, "publish", minimalPackage(t), dst, "--plain-http", "--confirm")
		require.NoError(t, err)

		require.True(t, tagExists(t, addr, repo, minimalPackageVersion))
		require.False(t, tagExists(t, addr, repo, archTag))
	})

	t.Run("a tag too long for its suffix is refused before anything is pushed", func(t *testing.T) {
		addr := test.SetupInMemoryRegistry(t)
		dst, _ := ociRefs(addr, "e2e-test")
		// 125 characters is a legal tag and leaves no room for "-amd64" inside the 128 allowed.
		longTag := strings.Repeat("a", 125)

		_, _, err := e2e.Cargoship(t, "publish", minimalPackage(t), dst, "--tag", longTag, "--plain-http", "--confirm")
		require.Error(t, err)
		require.False(t, tagExists(t, addr, repo, longTag))

		_, _, err = e2e.Cargoship(t, "publish", minimalPackage(t), dst, "--tag", longTag, "--plain-http", "--confirm", "--arch-tags=false")
		require.NoError(t, err, "the same tag fits once there is no suffix to carry")
	})
}

// TestCargoshipPullForeignArchitecture covers pulling a package built for one architecture onto a
// host of another. There is only one manifest to choose from, so failing the platform match is no
// reason to refuse: pulling a package is not running it, and a foreign package is still worth
// fetching to inspect, sign, or push somewhere else.
func TestCargoshipPullForeignArchitecture(t *testing.T) {
	pkgPath := minimalPackage(t)
	addr := test.SetupInMemoryRegistry(t)
	dst, src := ociRefs(addr, "e2e-test")

	_, _, err := e2e.Cargoship(t, "publish", pkgPath, dst, "--plain-http", "--confirm")
	require.NoError(t, err)

	// testdata/minimal targets amd64 whatever the host running the suite is.
	pullDir := t.TempDir()
	_, _, err = e2e.Cargoship(t, "pull", src, "--plain-http", "-o", pullDir, "-a", "arm64")
	require.NoError(t, err)

	wantBytes, err := os.ReadFile(pkgPath)
	require.NoError(t, err)
	gotBytes, err := os.ReadFile(requireSinglePackage(t, pullDir))
	require.NoError(t, err)
	require.Equal(t, wantBytes, gotBytes)
}

// multiArchPackage builds testdata/minimal-multi and returns the path to the archive.
func multiArchPackage(t *testing.T) string {
	t.Helper()

	outDir := t.TempDir()
	_, _, err := e2e.Cargoship(t, "create", multiArchDistroDir, "-o", outDir)
	require.NoError(t, err)

	return requireSinglePackage(t, outDir)
}

// fetchIndex reads the image index the registry holds at repo:tag.
func fetchIndex(t *testing.T, addr string, repo string, tag string) ocispec.Index {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet,
		fmt.Sprintf("http://%s/v2/%s/manifests/%s", addr, repo, tag), nil)
	require.NoError(t, err)
	req.Header.Set("Accept", ocispec.MediaTypeImageIndex)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() {
		require.NoError(t, resp.Body.Close())
	}()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, ocispec.MediaTypeImageIndex, resp.Header.Get("Content-Type"))

	var index ocispec.Index
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&index))

	return index
}

// indexArchitectures lists the architectures an index records, in index order.
func indexArchitectures(index ocispec.Index) []string {
	arches := make([]string, 0, len(index.Manifests))
	for _, manifest := range index.Manifests {
		if manifest.Platform != nil {
			arches = append(arches, manifest.Platform.Architecture)
		}
	}

	return arches
}

// tagExists reports whether the registry holds anything at repo:tag.
func tagExists(t *testing.T, addr string, repo string, tag string) bool {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodHead,
		fmt.Sprintf("http://%s/v2/%s/manifests/%s", addr, repo, tag), nil)
	require.NoError(t, err)
	req.Header.Set("Accept", "application/vnd.oci.image.manifest.v1+json, application/vnd.oci.image.index.v1+json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	if resp.StatusCode == http.StatusNotFound {
		return false
	}
	require.Equal(t, http.StatusOK, resp.StatusCode)
	return true
}

// manifestDigest asks the registry for the manifest digest behind repo:tag and returns it
// without the "sha256:" prefix, which is the form --shasum expects.
func manifestDigest(t *testing.T, addr string, repo string, tag string) string {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodHead,
		fmt.Sprintf("http://%s/v2/%s/manifests/%s", addr, repo, tag), nil)
	require.NoError(t, err)
	req.Header.Set("Accept", "application/vnd.oci.image.manifest.v1+json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.Equal(t, http.StatusOK, resp.StatusCode)

	digest := resp.Header.Get("Docker-Content-Digest")
	require.NotEmpty(t, digest, "registry did not report a manifest digest")

	return strings.TrimPrefix(digest, "sha256:")
}

// ociRefs returns the publish destination and the resulting pull source for the testdata
// package in the given repository namespace.
func ociRefs(addr string, namespace string) (dst string, src string) {
	dst = fmt.Sprintf("oci://%s/%s", addr, strings.Trim(namespace, "/"))
	src = fmt.Sprintf("%s/%s:%s", dst, minimalPackageName, minimalPackageVersion)

	return dst, src
}
