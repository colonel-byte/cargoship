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
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/colonel-byte/cargoship/test"
	goyaml "github.com/goccy/go-yaml"
	ggcrname "github.com/google/go-containerregistry/pkg/name"
	ggcrremote "github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/stretchr/testify/require"
	"github.com/zarf-dev/zarf/src/api/v1beta1"
	"github.com/zarf-dev/zarf/src/pkg/archive"
)

// These tests cover a distro package written as a Zarf package, by `create --zarf` or by
// `dev zarf package`: that it is one file, and that every command reading a package archive reads it
// as the distro package it carries. What zarf does with one is in TestCargoshipDevZarfPackage.

// zarfShapedPackage builds the definition at dir as a Zarf package and returns its path.
func zarfShapedPackage(t *testing.T, dir string, args ...string) string {
	t.Helper()

	outDir := t.TempDir()
	_, _, err := e2e.Cargoship(t, append([]string{"create", dir, "-o", outDir, "--zarf"}, args...)...)
	require.NoError(t, err)

	pkgPath := requireSinglePackage(t, outDir)
	require.True(t, strings.HasPrefix(filepath.Base(pkgPath), "zarf-package-distro-"), "got %s", pkgPath)
	return pkgPath
}

// unpack returns the directory tarball was decompressed into.
func unpack(t *testing.T, tarball string) string {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, archive.Decompress(t.Context(), tarball, dir, archive.DecompressOpts{}))
	return dir
}

// repack writes dir as a Zarf-named archive and returns its path.
func repack(t *testing.T, dir string) string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	var members []string
	for _, entry := range entries {
		members = append(members, filepath.Join(dir, entry.Name()))
	}
	tarball := filepath.Join(t.TempDir(), "zarf-package-distro-repacked-amd64-0.0.1.tar.zst")
	require.NoError(t, archive.Compress(t.Context(), members, tarball, archive.CompressOpts{}))
	return tarball
}

// zarfDefinition returns the zarf.yaml of the Zarf package at tarball.
func zarfDefinition(t *testing.T, tarball string) v1beta1.Package {
	t.Helper()

	b, err := os.ReadFile(filepath.Join(unpack(t, tarball), "zarf.yaml"))
	require.NoError(t, err)
	var pkg v1beta1.Package
	require.NoError(t, goyaml.Unmarshal(b, &pkg))
	return pkg
}

// zarfIndex returns images/index.json from the Zarf package at tarball.
func zarfIndex(t *testing.T, tarball string) string {
	t.Helper()

	b, err := os.ReadFile(filepath.Join(unpack(t, tarball), "images", "index.json"))
	require.NoError(t, err)
	return string(b)
}

// TestCargoshipCreateZarf covers what `create --zarf` writes.
func TestCargoshipCreateZarf(t *testing.T) {
	t.Run("a multi-architecture package takes its first architecture as the cluster's", func(t *testing.T) {
		zarfPkg := zarfShapedPackage(t, multiArchDistroDir)
		require.Equal(t, "zarf-package-distro-"+multiArchPackageName+"-amd64-"+minimalPackageVersion+".tar.zst", filepath.Base(zarfPkg))

		pkg := zarfDefinition(t, zarfPkg)
		require.Equal(t, "amd64", pkg.Metadata.Architecture)
		require.Len(t, pkg.Components[0].Images, 3, "the index and one tag per architecture")
	})

	t.Run("a package narrowed to one architecture is named for it", func(t *testing.T) {
		zarfPkg := zarfShapedPackage(t, multiArchDistroDir, "-a", "arm64")
		require.Equal(t, "zarf-package-distro-"+multiArchPackageName+"-arm64-"+minimalPackageVersion+".tar.zst", filepath.Base(zarfPkg))

		pkg := zarfDefinition(t, zarfPkg)
		require.Equal(t, "arm64", pkg.Metadata.Architecture)
		require.Len(t, pkg.Components[0].Images, 2, "the index and the one architecture")
	})

	t.Run("it is the package dev zarf package writes from the archive", func(t *testing.T) {
		archiveDir, convertedDir := t.TempDir(), t.TempDir()
		_, _, err := e2e.Cargoship(t, "create", minimalDistroDir, "-o", archiveDir, "--reproducible")
		require.NoError(t, err)
		_, _, err = e2e.Cargoship(t, "dev", "zarf", "package", requireSinglePackage(t, archiveDir), "-o", convertedDir)
		require.NoError(t, err)

		created := zarfShapedPackage(t, minimalDistroDir, "--reproducible")
		require.Equal(t, zarfIndex(t, requireSinglePackage(t, convertedDir)), zarfIndex(t, created))
	})

	t.Run("the config key turns it on and the flag turns it off again", func(t *testing.T) {
		// The environment form of distro.create.zarf, which is read through the same key.
		t.Setenv("DISTRO_DISTRO_CREATE_ZARF", "true")

		outDir := t.TempDir()
		_, _, err := e2e.Cargoship(t, "create", minimalDistroDir, "-o", outDir)
		require.NoError(t, err)
		require.True(t, strings.HasPrefix(filepath.Base(requireSinglePackage(t, outDir)), "zarf-package-distro-"))

		outDir = t.TempDir()
		_, _, err = e2e.Cargoship(t, "create", minimalDistroDir, "-o", outDir, "--zarf=false")
		require.NoError(t, err)
		require.True(t, strings.HasPrefix(filepath.Base(requireSinglePackage(t, outDir)), "cargoship-"))
	})

	t.Run("zarf loads it", func(t *testing.T) {
		zarf, err := exec.LookPath("zarf")
		if err != nil {
			t.Skip("zarf is not on PATH")
		}
		// An inspect loads the package the way a deploy does, checksums included, and needs no cluster.
		cmd := exec.CommandContext(t.Context(), zarf, "package", "inspect", "definition", zarfShapedPackage(t, multiArchDistroDir), "--no-color")
		// No kubeconfig: zarf otherwise waits thirty seconds on a cluster this machine names and cannot reach.
		cmd.Env = append(os.Environ(), "KUBECONFIG="+os.DevNull)
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
		require.Contains(t, string(out), "cargoship.local/"+multiArchPackageName+":"+minimalPackageVersion)
	})
}

// TestCargoshipReadsZarfShapedPackage covers each command that loads a package archive, given a Zarf
// package in its place.
func TestCargoshipReadsZarfShapedPackage(t *testing.T) {
	t.Run("publish, then pull the distro package back", func(t *testing.T) {
		zarfPkg := zarfShapedPackage(t, multiArchDistroDir)
		addr := test.SetupInMemoryRegistry(t)
		dst := "oci://" + addr + "/e2e-test"
		_, _, err := e2e.Cargoship(t, "publish", zarfPkg, dst, "--plain-http", "--confirm")
		require.NoError(t, err)

		pullDir := t.TempDir()
		_, _, err = e2e.Cargoship(t, "pull", dst+"/"+multiArchPackageName+":"+minimalPackageVersion, "--plain-http", "-o", pullDir)
		require.NoError(t, err)
		pulled := requireSinglePackage(t, pullDir)
		require.True(t, strings.HasPrefix(filepath.Base(pulled), "cargoship-"), "a pull writes the distro package, got %s", pulled)

		// Wrapping the pulled archive again names the manifest the first wrap did, so nothing was lost.
		rewrapDir := t.TempDir()
		_, _, err = e2e.Cargoship(t, "dev", "zarf", "package", pulled, "-o", rewrapDir)
		require.NoError(t, err)
		require.Equal(t, zarfIndex(t, zarfPkg), zarfIndex(t, requireSinglePackage(t, rewrapDir)))
	})

	t.Run("pull over http writes the distro package, not a copy", func(t *testing.T) {
		zarfPkg := zarfShapedPackage(t, minimalDistroDir)
		srv := httptest.NewServer(http.FileServer(http.Dir(filepath.Dir(zarfPkg))))
		defer srv.Close()
		content, err := os.ReadFile(zarfPkg)
		require.NoError(t, err)

		pullDir := t.TempDir()
		_, _, err = e2e.Cargoship(t, "pull", srv.URL+"/"+filepath.Base(zarfPkg), "--shasum", fmt.Sprintf("%x", sha256.Sum256(content)), "-o", pullDir)
		require.NoError(t, err)
		pulled := requireSinglePackage(t, pullDir)
		require.True(t, strings.HasPrefix(filepath.Base(pulled), "cargoship-"), "got %s", pulled)

		dir := unpack(t, pulled)
		require.FileExists(t, filepath.Join(dir, "distro.yaml"))
		require.NoFileExists(t, filepath.Join(dir, "zarf.yaml"))
	})

	t.Run("dev zarf package converts one again", func(t *testing.T) {
		zarfPkg := zarfShapedPackage(t, multiArchDistroDir)
		outDir := t.TempDir()
		_, _, err := e2e.Cargoship(t, "dev", "zarf", "package", zarfPkg, "-o", outDir, "-a", "arm64")
		require.NoError(t, err)

		converted := requireSinglePackage(t, outDir)
		require.Contains(t, filepath.Base(converted), "-arm64-")
		require.Equal(t, zarfIndex(t, zarfPkg), zarfIndex(t, converted))
	})

	t.Run("verify checks the signature of the package inside", func(t *testing.T) {
		privPath, pubPath := cosignKeyPair(t)
		_, otherPubPath := cosignKeyPair(t)
		zarfPkg := zarfShapedPackage(t, minimalDistroDir, "--signing-key", privPath, "--signing-key-pass", cosignKeyPassword)

		_, _, err := e2e.Cargoship(t, "verify", zarfPkg, "--key", pubPath)
		require.NoError(t, err)

		_, _, err = e2e.Cargoship(t, "verify", zarfPkg, "--key", otherPubPath)
		require.Error(t, err)
	})

	t.Run("sign writes the signed distro package", func(t *testing.T) {
		privPath, pubPath := cosignKeyPair(t)
		outDir := t.TempDir()
		_, _, err := e2e.Cargoship(t, "sign", zarfShapedPackage(t, minimalDistroDir),
			"--signing-key", privPath, "--signing-key-pass", cosignKeyPassword, "-o", outDir)
		require.NoError(t, err)

		signed := requireSinglePackage(t, outDir)
		require.True(t, strings.HasPrefix(filepath.Base(signed), "cargoship-"), "got %s", signed)
		_, _, err = e2e.Cargoship(t, "verify", signed, "--key", pubPath)
		require.NoError(t, err)
	})

	t.Run("mirror pushes the images of the package inside", func(t *testing.T) {
		src := test.SetupInMemoryRegistry(t)
		pushTestImage(t, src, pauseImageTag)
		pushTestImage(t, src, ciliumImageTag)
		zarfDir := t.TempDir()
		_, _, err := e2e.Cargoship(t, "dev", "zarf", "package", imagePackage(t, src), "-o", zarfDir)
		require.NoError(t, err)

		addr := test.SetupInMemoryRegistry(t)
		_, _, err = e2e.Cargoship(t, "mirror", requireSinglePackage(t, zarfDir), "oci://"+addr+"/e2e-mirror", "--images", "--plain-http")
		require.NoError(t, err)

		for _, tag := range []string{pauseImageTag, ciliumImageTag} {
			ref, err := ggcrname.ParseReference(fmt.Sprintf("%s/e2e-mirror/%s", addr, tag))
			require.NoError(t, err)
			_, err = ggcrremote.Image(ref)
			require.NoError(t, err, "the mirror holds no %s", tag)
		}
	})

	// A package that passed would go on to the hosts in the inventory, which this suite does not
	// have. The refusal comes from the package's own signature state, so the package was read.
	for _, command := range []string{"apply", "prepare", "engine-config-sync"} {
		t.Run(command+" reads it as far as its signature", func(t *testing.T) {
			_, stderr, err := e2e.Cargoship(t, command, zarfShapedPackage(t, minimalDistroDir),
				"--config", clusterFixture, "--confirm", "--verify=always")
			require.Error(t, err)
			require.Contains(t, stderr, "package is not signed")
		})
	}

	t.Run("nothing is left in the temporary directory", func(t *testing.T) {
		zarfPkg := zarfShapedPackage(t, minimalDistroDir)
		tmpDir := t.TempDir()
		// Unsigned, so verify fails after the load this is about.
		_, _, err := e2e.Cargoship(t, "verify", zarfPkg, "--tmpdir", tmpDir)
		require.Error(t, err)

		left, err := os.ReadDir(tmpDir)
		require.NoError(t, err)
		require.Empty(t, left)
	})
}

// TestCargoshipRefusesBrokenZarfShapedPackage covers Zarf packages that are not a whole distro
// package. Cargoship trusts nothing in the Zarf wrapping, so each is refused by the package's own checks.
func TestCargoshipRefusesBrokenZarfShapedPackage(t *testing.T) {
	// blobOf returns the path of the blob holding the distro package's file named title.
	blobOf := func(t *testing.T, dir, title string) string {
		t.Helper()
		want, err := os.ReadFile(filepath.Join(unpack(t, minimalPackage(t)), title))
		require.NoError(t, err)
		return filepath.Join(dir, "images", "blobs", "sha256", fmt.Sprintf("%x", sha256.Sum256(want)))
	}

	t.Run("a file of the distro package was changed", func(t *testing.T) {
		dir := unpack(t, zarfShapedPackage(t, minimalDistroDir, "--reproducible"))
		blob := blobOf(t, dir, "checksums.txt")
		require.FileExists(t, blob, "a reproducible build of the same definition holds the same checksums.txt")
		// Removed first: a blob is written read-only.
		require.NoError(t, os.Remove(blob))
		require.NoError(t, os.WriteFile(blob, []byte("0000 files/0/changed\n"), 0o600))

		_, stderr, err := e2e.Cargoship(t, "verify", repack(t, dir))
		require.Error(t, err)
		require.Contains(t, stderr, "unable to load package")
	})

	t.Run("a file of the distro package is missing", func(t *testing.T) {
		dir := unpack(t, zarfShapedPackage(t, minimalDistroDir, "--reproducible"))
		require.NoError(t, os.Remove(blobOf(t, dir, "checksums.txt")))

		_, stderr, err := e2e.Cargoship(t, "verify", repack(t, dir))
		require.Error(t, err)
		require.Contains(t, stderr, "unable to load package")
	})

	t.Run("the zarf package holds no distro package", func(t *testing.T) {
		dir := unpack(t, zarfShapedPackage(t, minimalDistroDir))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "images", "index.json"), []byte(`{"schemaVersion":2,"manifests":[]}`), 0o600))

		_, stderr, err := e2e.Cargoship(t, "verify", repack(t, dir))
		require.Error(t, err)
		require.Contains(t, stderr, "does not hold a cargoship package")
	})
}
