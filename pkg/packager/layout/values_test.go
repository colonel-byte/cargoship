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

package layout

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/pkg/helmvalues"
	"github.com/k0sproject/dig"
	"github.com/stretchr/testify/require"
)

func TestIsContainedPath(t *testing.T) {
	contained := []string{
		"values/0-values.yaml",
		"values.yaml",
		"a/b/../c.yaml",
		"./values.yaml",
	}
	for _, p := range contained {
		if !IsContainedPath(p) {
			t.Errorf("IsContainedPath(%q) = false, want true", p)
		}
	}

	escapes := []string{
		"",
		"..",
		"../values.yaml",
		"values/../../values.yaml",
		"/etc/values.yaml",
		`C:\values.yaml`,
		"https://example.com/values.yaml",
		"oci://example.com/values.yaml",
	}
	for _, p := range escapes {
		if IsContainedPath(p) {
			t.Errorf("IsContainedPath(%q) = true, want false", p)
		}
	}
}

// valuesPathDistro builds the minimum distro validateDistroPaths accepts, so a
// failure can only come from the values paths under test.
func valuesPathDistro(files []string, schema string) distro.Distro {
	d := distro.Distro{}
	d.Metadata.Name = "test"
	d.Metadata.Version = "1.0.0"
	d.Spec.Values = distro.Values{Files: files, Schema: schema}
	return d
}

func TestValidateDistroPathsRejectsEscapingValues(t *testing.T) {
	tests := []struct {
		name   string
		files  []string
		schema string
		want   string
	}{
		{
			name:  "traversing file",
			files: []string{"../../secrets.yaml"},
			want:  "values file",
		},
		{
			name:  "absolute file",
			files: []string{"/etc/values.yaml"},
			want:  "values file",
		},
		{
			name:  "remote file",
			files: []string{"https://example.com/values.yaml"},
			want:  "values file",
		},
		{
			name:   "traversing schema",
			schema: "../schema.json",
			want:   "values schema",
		},
		{
			name:   "remote schema",
			schema: "https://example.com/schema.json",
			want:   "values schema",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDistroPaths(valuesPathDistro(tt.files, tt.schema))
			if err == nil {
				t.Fatalf("validateDistroPaths accepted %v %q", tt.files, tt.schema)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to mention %q", err, tt.want)
			}
		})
	}
}

func TestValidateDistroPathsAcceptsPackagedValues(t *testing.T) {
	d := valuesPathDistro([]string{"values/0-values.yaml"}, "values/values.schema.json")
	if err := validateDistroPaths(d); err != nil {
		t.Fatalf("validateDistroPaths rejected packaged values: %v", err)
	}
}

func TestLoadValues(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "values"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name string, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "values", name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("0-values.yaml", "replicas: 1\n")
	write("1-values.yaml", "replicas: 4\n")
	write("values.schema.json", `{"type":"object","properties":{"replicas":{"type":"integer","maximum":3}}}`)

	vals := distro.Values{Files: []string{"values/0-values.yaml", "values/1-values.yaml"}}
	merged, err := LoadValues(context.Background(), dir, vals)
	if err != nil {
		t.Fatal(err)
	}
	if merged["replicas"] != 4 {
		t.Fatalf("replicas = %v, want the later file to win with 4", merged["replicas"])
	}

	vals.Schema = "values/values.schema.json"
	if _, err := LoadValues(context.Background(), dir, vals); err == nil {
		t.Fatal("LoadValues accepted values that violate the schema")
	}
}

// TestLoadValuesChecksTheCargoshipKey is merge at build: the key cargoship reads is held to
// cargoship's own schema whether or not the package's schema describes it, or exists at all, and
// a key under it this binary does not know is left for the warning.
func TestLoadValuesChecksTheCargoshipKey(t *testing.T) {
	tests := []struct {
		name      string
		schema    string
		values    string
		overrides map[string]any
		wantErr   string
	}{
		{
			name:    "a bad known value in a package with no schema",
			values:  "cargoship:\n  etcd:\n    snapshot:\n      retention: 0\n",
			wantErr: "cargoship.etcd.snapshot.retention",
		},
		{
			name:    "a bad known value in a package whose schema does not describe the key",
			schema:  `{"type":"object","properties":{"replicas":{"type":"integer"}}}`,
			values:  "replicas: 1\ncargoship:\n  etcd:\n    snapshot:\n      dir: relative\n",
			wantErr: "cargoship.etcd.snapshot.dir",
		},
		{
			name:   "a bad known value from a cluster's override",
			schema: `{"type":"object","properties":{"replicas":{"type":"integer"}}}`,
			values: "replicas: 1\n",
			overrides: map[string]any{
				"cargoship": map[string]any{
					"etcd": map[string]any{"snapshot": map[string]any{"schedule": "@every 5m"}},
				},
			},
			wantErr: "cargoship.etcd.snapshot.schedule",
		},
		{
			name:   "a key this binary does not know is not refused here",
			schema: `{"type":"object","properties":{"replicas":{"type":"integer"}}}`,
			values: "replicas: 1\ncargoship:\n  foo:\n    bar: true\n  etcd:\n    snapshot:\n      compress: true\n",
		},
		{
			name:    "a package that closes the key itself still refuses an unknown one",
			schema:  `{"type":"object","properties":{"cargoship":{"type":"object","additionalProperties":false}}}`,
			values:  "cargoship:\n  foo: true\n",
			wantErr: "values do not satisfy the schema",
		},
		{
			name:   "good values",
			values: "cargoship:\n  etcd:\n    snapshot:\n      enabled: true\n      schedule: \"@daily\"\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "values.yaml"), []byte(tt.values), 0o644))
			vals := distro.Values{Files: []string{"values.yaml"}}
			if tt.schema != "" {
				require.NoError(t, os.WriteFile(filepath.Join(dir, "values.schema.json"), []byte(tt.schema), 0o644))
				vals.Schema = "values.schema.json"
			}

			_, err := LoadValues(context.Background(), dir, vals, tt.overrides)
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestLoadValuesOverrides(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "values"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name string, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "values", name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("0-values.yaml", "cilium:\n  enabled: false\n  ipam:\n    mode: cluster-pool\n")
	write("values.schema.json", `{
		"type": "object",
		"properties": {
			"cilium": {
				"type": "object",
				"properties": {"enabled": {"type": "boolean"}}
			}
		}
	}`)
	vals := distro.Values{
		Files:  []string{"values/0-values.yaml"},
		Schema: "values/values.schema.json",
	}

	// An override replaces only the keys it names; the rest of the package
	// defaults survive underneath it.
	override := map[string]any{"cilium": map[string]any{"enabled": true}}
	merged, err := LoadValues(context.Background(), dir, vals, override)
	if err != nil {
		t.Fatal(err)
	}
	cilium, ok := merged["cilium"].(map[string]any)
	if !ok {
		t.Fatalf("cilium = %#v, want a map", merged["cilium"])
	}
	if cilium["enabled"] != true {
		t.Fatalf("cilium.enabled = %v, want the override to win with true", cilium["enabled"])
	}
	ipam, ok := cilium["ipam"].(map[string]any)
	if !ok || ipam["mode"] != "cluster-pool" {
		t.Fatalf("cilium.ipam = %#v, want the package default to survive", cilium["ipam"])
	}

	// An override that breaks the schema has to fail like a bad values file.
	bad := map[string]any{"cilium": map[string]any{"enabled": "yes"}}
	if _, err := LoadValues(context.Background(), dir, vals, bad); err == nil {
		t.Fatal("LoadValues accepted an override that violates the schema")
	}
}

// A URL values file is the one path that reaches LoadFiles' temp directory, so
// it is the only way to check that the directory lands under the configured
// base rather than $TMPDIR. A library consumer with a read-only root filesystem
// has nowhere else to write, and nothing else in this file covers the line:
// LoadFiles returns before it touches tmpDir when every path is local.
func TestLoadValuesURLUsesConfiguredTempDirectory(t *testing.T) {
	base := t.TempDir()
	prev := config.CommonOptions.TempDirectory
	t.Cleanup(func() { config.CommonOptions.TempDirectory = prev })
	config.CommonOptions.TempDirectory = base

	// Pointing $TMPDIR at a path that cannot be created stands in for the
	// read-only root filesystem a controller runs with: the download has
	// nowhere to go unless it goes under the configured base. Without that,
	// this test passes whether or not the base is honoured.
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "absent", "tmp"))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// The handler runs on the server's goroutine, so a write failure is an
		// Errorf rather than a Fatal off the test goroutine.
		if _, err := w.Write([]byte("replicas: 2\n")); err != nil {
			t.Errorf("failed to write response: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	vals := distro.Values{Files: []string{srv.URL + "/values.yaml"}}
	merged, err := LoadValues(context.Background(), t.TempDir(), vals)
	if err != nil {
		t.Fatal(err)
	}
	if merged["replicas"] != 2 {
		t.Fatalf("replicas = %v, want 2 from the served file", merged["replicas"])
	}

	// The temp directory is created here and removed here, so the configured
	// base is empty again - a controller's mounted volume does not accumulate
	// downloaded values files across reconciles.
	left, err := os.ReadDir(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 {
		t.Fatalf("%d entries left under the configured temp directory, want 0", len(left))
	}
}

// ciliumLayout builds a layout whose engine configuration carries the cilium
// manifest values a mapping moves.
func ciliumLayout(mappings []distro.ValueMapping) *DistroLayout {
	d := distro.Distro{}
	d.Spec.Values.Mappings = mappings
	d.Spec.Config.Engine = dig.Mapping{
		"manifest": dig.Mapping{
			"rke2-cilium": dig.Mapping{
				"encryption": dig.Mapping{"enabled": false, "type": "wireguard"},
			},
		},
	}
	return &DistroLayout{Distro: d}
}

func cilium(t *testing.T, l *DistroLayout) map[string]any {
	t.Helper()
	got, ok, err := helmvalues.GetValuePath(l.Distro.Spec.Config.Engine, ".manifest.rke2-cilium.encryption")
	if err != nil || !ok {
		t.Fatalf("encryption block missing: ok=%v err=%v", ok, err)
	}
	// An untouched branch is still the dig.Mapping the package was decoded into;
	// one a mapping wrote through comes back as map[string]any over the same
	// data. Both are maps for the purpose of reading a key.
	switch m := got.(type) {
	case map[string]any:
		return m
	case dig.Mapping:
		return m
	}
	t.Fatalf("encryption = %#v, want a map", got)
	return nil
}

func TestApplyValues(t *testing.T) {
	mappings := []distro.ValueMapping{
		{Source: ".cilium.encryption.enabled", Target: ".manifest.rke2-cilium.encryption.enabled"},
	}

	t.Run("a value the cluster sets is projected", func(t *testing.T) {
		l := ciliumLayout(mappings)
		values := map[string]any{"cilium": map[string]any{"encryption": map[string]any{"enabled": true}}}
		if err := l.ApplyValues(values, ClusterFacts{}); err != nil {
			t.Fatal(err)
		}
		enc := cilium(t, l)
		if enc["enabled"] != true {
			t.Fatalf("encryption.enabled = %v, want true", enc["enabled"])
		}
		// The mapping names one key, so the rest of the block is left as the
		// package shipped it.
		if enc["type"] != "wireguard" {
			t.Fatalf("encryption.type = %v, want wireguard", enc["type"])
		}
	})

	t.Run("a value no one sets keeps the package default", func(t *testing.T) {
		l := ciliumLayout(mappings)
		if err := l.ApplyValues(map[string]any{}, ClusterFacts{}); err != nil {
			t.Fatal(err)
		}
		if enc := cilium(t, l); enc["enabled"] != false {
			t.Fatalf("encryption.enabled = %v, want the package default false", enc["enabled"])
		}
	})

	t.Run("no mappings is a no-op", func(t *testing.T) {
		l := ciliumLayout(nil)
		values := map[string]any{"cilium": map[string]any{"encryption": map[string]any{"enabled": true}}}
		if err := l.ApplyValues(values, ClusterFacts{}); err != nil {
			t.Fatal(err)
		}
		if enc := cilium(t, l); enc["enabled"] != false {
			t.Fatalf("encryption.enabled = %v, want it untouched", enc["enabled"])
		}
	})

	t.Run("a bad target path is an error", func(t *testing.T) {
		l := ciliumLayout([]distro.ValueMapping{
			{Source: ".cilium.encryption.enabled", Target: "manifest.rke2-cilium"},
		})
		values := map[string]any{"cilium": map[string]any{"encryption": map[string]any{"enabled": true}}}
		if err := l.ApplyValues(values, ClusterFacts{}); err == nil {
			t.Fatal("ApplyValues accepted a target path without a leading dot")
		}
	})
}

// A mapping copies whatever the value is, so a list is how a package exposes a
// key the engine reads as one -- the disable list every rke2 and k3s example
// projects .addons.disabled onto. Nothing else can produce one: a template
// renders into a scalar, so a list has to arrive through a mapping.
func TestApplyValuesProjectsAList(t *testing.T) {
	layout := func() *DistroLayout {
		d := distro.Distro{}
		d.Spec.Values.Mappings = []distro.ValueMapping{
			{Source: ".addons.disabled", Target: ".config.disable"},
		}
		d.Spec.Config.Engine = dig.Mapping{
			"config": dig.Mapping{"disable": []any{"rke2-ingress-nginx"}},
		}
		return &DistroLayout{Distro: d}
	}

	t.Run("the cluster's list replaces the package's", func(t *testing.T) {
		l := layout()
		values := map[string]any{"addons": map[string]any{
			"disabled": []any{"rke2-ingress-nginx", "rke2-traefik", "rke2-traefik-crd"},
		}}
		if err := l.ApplyValues(values, ClusterFacts{}); err != nil {
			t.Fatal(err)
		}
		// Read it the way the distro does, through the mapping Dup rebuilds: a
		// list that came back as anything else would be written to config.yaml
		// as that instead.
		got := l.Distro.Spec.Config.Engine.DigMapping("config")["disable"]
		want := []any{"rke2-ingress-nginx", "rke2-traefik", "rke2-traefik-crd"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("config.disable = %#v, want %#v", got, want)
		}
	})

	t.Run("an empty list is still a list", func(t *testing.T) {
		l := layout()
		if err := l.ApplyValues(map[string]any{"addons": map[string]any{"disabled": []any{}}}, ClusterFacts{}); err != nil {
			t.Fatal(err)
		}
		if got := l.Distro.Spec.Config.Engine.DigMapping("config")["disable"]; !reflect.DeepEqual(got, []any{}) {
			t.Fatalf("config.disable = %#v, want an empty list", got)
		}
	})

	t.Run("a cluster that sets nothing keeps the package's list", func(t *testing.T) {
		l := layout()
		if err := l.ApplyValues(map[string]any{}, ClusterFacts{}); err != nil {
			t.Fatal(err)
		}
		got := l.Distro.Spec.Config.Engine.DigMapping("config")["disable"]
		if !reflect.DeepEqual(got, []any{"rke2-ingress-nginx"}) {
			t.Fatalf("config.disable = %#v, want the package default", got)
		}
	})
}

// vsphereCPI is a chart entry written the other way the manifest section allows:
// a YAML string rather than a mapping. The vsphere examples mix the two, since
// the cloud provider values are carried verbatim while cilium's are structured.
const vsphereCPI = `vCenter:
  host: ""
  port: 443
`

// mixedLayout builds a layout whose manifest section holds both kinds of chart
// entry, so a mapping that writes into the structured one has string siblings.
func mixedLayout(mappings []distro.ValueMapping) *DistroLayout {
	d := distro.Distro{}
	d.Spec.Values.Mappings = mappings
	d.Spec.Config.Engine = dig.Mapping{
		"manifest": dig.Mapping{
			"rke2-cilium": dig.Mapping{
				"encryption": dig.Mapping{"enabled": false, "type": "wireguard"},
			},
			"rancher-vsphere-cpi": vsphereCPI,
		},
	}
	return &DistroLayout{Distro: d}
}

func TestApplyValuesMixedManifest(t *testing.T) {
	mappings := []distro.ValueMapping{
		{Source: ".cilium.encryption.enabled", Target: ".manifest.rke2-cilium.encryption.enabled"},
	}
	values := map[string]any{"cilium": map[string]any{"encryption": map[string]any{"enabled": true}}}

	t.Run("a string sibling is left alone", func(t *testing.T) {
		l := mixedLayout(mappings)
		if err := l.ApplyValues(values, ClusterFacts{}); err != nil {
			t.Fatal(err)
		}
		if enc := cilium(t, l); enc["enabled"] != true {
			t.Fatalf("encryption.enabled = %v, want true", enc["enabled"])
		}
		got, ok, err := helmvalues.GetValuePath(l.Distro.Spec.Config.Engine, `.manifest.rancher-vsphere-cpi`)
		if err != nil || !ok {
			t.Fatalf("vsphere entry missing: ok=%v err=%v", ok, err)
		}
		if got != vsphereCPI {
			t.Fatalf("vsphere entry = %#v, want the string the package shipped", got)
		}
	})

	// dig replaces a value that is not a Mapping with an empty one, so a branch
	// left as a plain map by a write reads back empty. Every chart has to still
	// be there for the caller that renders the HelmChartConfig files.
	t.Run("the manifest section still digs", func(t *testing.T) {
		l := mixedLayout(mappings)
		if err := l.ApplyValues(values, ClusterFacts{}); err != nil {
			t.Fatal(err)
		}
		engine := l.Distro.Spec.Config.Engine
		manifest := engine.DigMapping("manifest")
		if len(manifest) != 2 {
			t.Fatalf("manifest holds %d charts, want 2: %#v", len(manifest), manifest)
		}
		if _, ok := manifest["rancher-vsphere-cpi"].(string); !ok {
			t.Fatalf("vsphere entry = %#v, want a string", manifest["rancher-vsphere-cpi"])
		}
		enabled := engine.Dig("manifest", "rke2-cilium", "encryption", "enabled")
		if enabled != true {
			t.Fatalf("encryption.enabled = %v, want true", enabled)
		}
	})

	t.Run("a target inside a string entry is an error", func(t *testing.T) {
		l := mixedLayout([]distro.ValueMapping{
			{Source: ".cilium.encryption.enabled", Target: `.manifest.rancher-vsphere-cpi.vCenter.host`},
		})
		if err := l.ApplyValues(values, ClusterFacts{}); err == nil {
			t.Fatal("ApplyValues wrote through a chart entry that is a string")
		}
	})
}

// templatedLayout builds a layout whose engine configuration is written with
// templates rather than mappings: one scalar that stands for a whole value, and
// one chart entry written as a string so a conditional can decide what it holds.
func templatedLayout() *DistroLayout {
	d := distro.Distro{}
	d.Spec.Config.Engine = dig.Mapping{
		"manifest": dig.Mapping{
			"rke2-cilium": dig.Mapping{
				"encryption": dig.Mapping{
					"enabled": "{{ .Values.cilium.encryption.enabled }}",
					"type":    "wireguard",
				},
			},
			"rke2-coredns": "replicas: {{ .Values.coredns.replicas }}\n" +
				"{{- if .Values.coredns.autoscale }}\nautoscaler:\n  enabled: true\n{{- end }}",
		},
	}
	return &DistroLayout{Distro: d}
}

func templateValues(encryption bool, autoscale bool) map[string]any {
	return map[string]any{
		"cilium":  map[string]any{"encryption": map[string]any{"enabled": encryption}},
		"coredns": map[string]any{"replicas": 2, "autoscale": autoscale},
	}
}

func TestApplyValuesRendersTemplates(t *testing.T) {
	// A scalar that is nothing but one template action comes back as the type the
	// value has, not as the text of it, so the engine reads a YAML boolean.
	t.Run("a templated scalar keeps its type", func(t *testing.T) {
		l := templatedLayout()
		if err := l.ApplyValues(templateValues(true, false), ClusterFacts{}); err != nil {
			t.Fatal(err)
		}
		if enc := cilium(t, l); enc["enabled"] != true {
			t.Fatalf("encryption.enabled = %#v, want the boolean true", enc["enabled"])
		}
	})

	// The thing a mapping cannot do: decide whether a block is written at all.
	t.Run("a conditional decides what a chart entry holds", func(t *testing.T) {
		for _, tt := range []struct {
			autoscale bool
			want      string
		}{
			{
				autoscale: true,
				want:      "autoscaler",
			},
			{
				autoscale: false,
				want:      "replicas: 2",
			},
		} {
			l := templatedLayout()
			if err := l.ApplyValues(templateValues(false, tt.autoscale), ClusterFacts{}); err != nil {
				t.Fatal(err)
			}
			got, ok := l.Distro.Spec.Config.Engine.Dig("manifest", "rke2-coredns").(string)
			if !ok {
				t.Fatalf("coredns entry is %#v, want a string", l.Distro.Spec.Config.Engine.Dig("manifest", "rke2-coredns"))
			}
			if !strings.Contains(got, tt.want) {
				t.Fatalf("coredns entry = %q, want it to contain %q", got, tt.want)
			}
			if strings.Contains(got, "autoscaler") != tt.autoscale {
				t.Fatalf("coredns entry = %q, want the autoscaler block only when the value is set", got)
			}
		}
	})

	// Rendering runs before the mappings, so only what the package author wrote is
	// executed. A cluster that sets a value holding {{ gets it written through as
	// the text it is.
	t.Run("a value that looks like a template is not executed", func(t *testing.T) {
		l := templatedLayout()
		l.Distro.Spec.Values.Mappings = []distro.ValueMapping{
			{Source: ".cilium.encryption.type", Target: ".manifest.rke2-cilium.encryption.type"},
		}
		values := templateValues(false, false)
		ciliumValues, ok := values["cilium"].(map[string]any)
		if !ok {
			t.Fatalf("cilium = %#v, want a map", values["cilium"])
		}
		encryption, ok := ciliumValues["encryption"].(map[string]any)
		if !ok {
			t.Fatalf("cilium.encryption = %#v, want a map", ciliumValues["encryption"])
		}
		encryption["type"] = "{{ .Values.cilium.encryption.enabled }}"

		if err := l.ApplyValues(values, ClusterFacts{}); err != nil {
			t.Fatal(err)
		}
		if got := cilium(t, l)["type"]; got != "{{ .Values.cilium.encryption.enabled }}" {
			t.Fatalf("encryption.type = %#v, want the literal text the cluster set", got)
		}
	})

	t.Run("a template naming a value no one defines is an error", func(t *testing.T) {
		l := templatedLayout()
		if err := l.ApplyValues(map[string]any{}, ClusterFacts{}); err == nil {
			t.Fatal("ApplyValues rendered a template whose values are missing")
		}
	})
}

// stageFile writes a file where the packager stages it, under the index of its
// entry in the spec, which is the coupling the upload phases read it back by.
func stageFile(t *testing.T, root, dir string, idx int, name, content string) string {
	t.Helper()
	path := filepath.Join(root, dir, strconv.Itoa(idx), name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRenderFiles(t *testing.T) {
	root := t.TempDir()
	tmpl := "address: {{ .Values.registry.address }}\n"

	rendered := stageFile(t, root, string(config.FilesDir), 0, "registries.yaml", tmpl)
	verbatim := stageFile(t, root, string(config.FilesDir), 1, "untouched.yaml", tmpl)
	osFile := stageFile(t, root, string(config.OSDir), 0, "motd", "welcome to {{ .Values.registry.address }}\n")

	yes := true
	d := distro.Distro{}
	d.Spec.Config.Files = v1alpha1.Files{
		{Target: "/etc/rancher/rke2/registries.yaml", Template: &yes},
		{Target: "/etc/untouched.yaml"},
	}
	d.Spec.Config.OS.Files = v1alpha1.Files{{Target: "/etc/motd", Template: &yes}}
	l := &DistroLayout{Distro: d, dirPath: root}

	values := map[string]any{"registry": map[string]any{"address": "127.0.0.1:31999"}}
	if err := l.RenderFiles(context.Background(), values, ClusterFacts{}); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		path string
		want string
	}{
		{
			path: rendered,
			want: "address: 127.0.0.1:31999\n",
		},
		{
			path: verbatim,
			want: tmpl,
		},
		{
			path: osFile,
			want: "welcome to 127.0.0.1:31999\n",
		},
	} {
		got, err := os.ReadFile(tt.path)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != tt.want {
			t.Fatalf("%s = %q, want %q", tt.path, got, tt.want)
		}
	}

	// A staged file keeps the mode it was staged with: some of these carry
	// registry credentials, and a rewrite is not a reason to widen them.
	info, err := os.Stat(rendered)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("mode = %v, want the mode the file was staged with", info.Mode().Perm())
	}
}

// A package template reads the control-plane address out of the inventory rather than out of
// its own values, so that a kube-vip manifest and the `server:` its joining controllers are
// given cannot name two different addresses.
//
// The unset case is the one worth asserting: it has to be an error rather than an empty
// string, because a static pod advertising no address is a cluster that bootstraps on
// controller one and fails to join controller two, with nothing in between saying why.
func TestRenderFilesReadsClusterFacts(t *testing.T) {
	const tmpl = "address: {{ .Cluster.LoadBalancer }}\n"

	yes := true
	stage := func(t *testing.T) (*DistroLayout, string) {
		t.Helper()
		root := t.TempDir()
		path := stageFile(t, root, string(config.FilesDir), 0, "kube-vip.yaml", tmpl)
		d := distro.Distro{}
		d.Spec.Config.Files = v1alpha1.Files{{Target: "/etc/kubernetes/kube-vip.yaml", Template: &yes}}
		return &DistroLayout{Distro: d, dirPath: root}, path
	}

	t.Run("set", func(t *testing.T) {
		l, path := stage(t)
		cluster := ClusterFacts{LoadBalancer: "kube.cargoship.test"}
		if err := l.RenderFiles(context.Background(), map[string]any{}, cluster); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "address: kube.cargoship.test\n" {
			t.Fatalf("%s = %q, want the inventory's loadbalancer", path, got)
		}
	})

	t.Run("unset", func(t *testing.T) {
		l, _ := stage(t)
		if err := l.RenderFiles(context.Background(), map[string]any{}, ClusterFacts{}); err == nil {
			t.Fatal("RenderFiles rendered a cluster fact the inventory never set")
		}
	})
}

// The engine configuration gets the same .Cluster root the files do, and asserting it matters
// more here than there: this surface renders on a scalar that merely contains "{{" rather than
// on an explicit template: true, so it is the one where a missing root shows up as an unrendered
// literal landing in the engine's own config file rather than as an error.
func TestApplyValuesReadsClusterFacts(t *testing.T) {
	stage := func() *DistroLayout {
		d := distro.Distro{}
		d.Spec.Config.Engine = map[string]any{"tls-san": "{{ .Cluster.LoadBalancer }}"}
		return &DistroLayout{Distro: d, dirPath: t.TempDir()}
	}

	t.Run("set", func(t *testing.T) {
		l := stage()
		if err := l.ApplyValues(map[string]any{}, ClusterFacts{LoadBalancer: "kube.cargoship.test"}); err != nil {
			t.Fatal(err)
		}
		got, ok, err := helmvalues.GetValuePath(l.Distro.Spec.Config.Engine, ".tls-san")
		if err != nil || !ok {
			t.Fatalf("reading .tls-san: %v (found %v)", err, ok)
		}
		if got != "kube.cargoship.test" {
			t.Fatalf(".tls-san = %v, want the inventory's loadbalancer", got)
		}
	})

	t.Run("unset", func(t *testing.T) {
		if err := stage().ApplyValues(map[string]any{}, ClusterFacts{}); err == nil {
			t.Fatal("ApplyValues rendered a cluster fact the inventory never set")
		}
	})
}

func TestRenderFilesReportsAMissingValue(t *testing.T) {
	root := t.TempDir()
	stageFile(t, root, string(config.FilesDir), 0, "registries.yaml", "address: {{ .Values.registry.address }}\n")

	yes := true
	d := distro.Distro{}
	d.Spec.Config.Files = v1alpha1.Files{{Target: "/etc/rancher/rke2/registries.yaml", Template: &yes}}
	l := &DistroLayout{Distro: d, dirPath: root}

	if err := l.RenderFiles(context.Background(), map[string]any{}, ClusterFacts{}); err == nil {
		t.Fatal("RenderFiles rendered a file whose values are missing")
	}
}

// Whether a chart can be switched off is the package author's decision, not a cluster's.
// A cluster reaches spec.config.engine only through a mapping or a template the package
// itself declares -- a Cluster's own engine section carries node labels and taints and
// nothing else -- so a manifest entry with no enabled key, and no mapping onto one, has no
// route by which an inventory or --values could turn it off.
//
// This is asserted rather than left implicit because it is a property of who owns mappings
// rather than of any check: a future field that let an inventory write engine configuration
// directly would erode it without failing anything else.
func TestApplyValuesCannotDisableAChartThePackageDidNotOfferUp(t *testing.T) {
	enabled := func(t *testing.T, l *DistroLayout) (any, bool) {
		t.Helper()
		got, ok, err := helmvalues.GetValuePath(l.Distro.Spec.Config.Engine, ".manifest.rke2-cilium.enabled")
		if err != nil {
			t.Fatalf("reading .manifest.rke2-cilium.enabled: %v", err)
		}
		return got, ok
	}

	// A cluster asking for exactly the thing the package never offered.
	values := map[string]any{
		"addons":  map[string]any{"cilium": map[string]any{"enabled": false}},
		"cilium":  map[string]any{"enabled": false},
		"enabled": false,
	}

	t.Run("no mapping means no route", func(t *testing.T) {
		l := ciliumLayout(nil)
		if err := l.ApplyValues(values, ClusterFacts{}); err != nil {
			t.Fatal(err)
		}
		if got, ok := enabled(t, l); ok {
			t.Fatalf("an inventory introduced .manifest.rke2-cilium.enabled = %v", got)
		}
	})

	t.Run("a mapping onto another key is still no route", func(t *testing.T) {
		l := ciliumLayout([]distro.ValueMapping{
			{Source: ".cilium.enabled", Target: ".manifest.rke2-cilium.encryption.enabled"},
		})
		if err := l.ApplyValues(values, ClusterFacts{}); err != nil {
			t.Fatal(err)
		}
		if got, ok := enabled(t, l); ok {
			t.Fatalf("an inventory introduced .manifest.rke2-cilium.enabled = %v", got)
		}
		// The mapping it did declare still works, so this is not passing by doing nothing.
		if enc := cilium(t, l); enc["enabled"] != false {
			t.Fatalf("encryption.enabled = %v, want the projected false", enc["enabled"])
		}
	})

	t.Run("the author opting in is what makes it switchable", func(t *testing.T) {
		l := ciliumLayout([]distro.ValueMapping{
			{Source: ".addons.cilium.enabled", Target: ".manifest.rke2-cilium.enabled"},
		})
		if err := l.ApplyValues(values, ClusterFacts{}); err != nil {
			t.Fatal(err)
		}
		got, ok := enabled(t, l)
		if !ok || got != false {
			t.Fatalf("enabled = %v (present %v), want the projected false", got, ok)
		}
	})
}
