// Copyright 2026 The flytiger-eco Authors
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

package manifest

import (
	"strings"
	"testing"
)

func testManifest() *Manifest {
	return &Manifest{
		APIVersion: APIVersion,
		Kind:       Kind,
		Components: []Component{{
			Name:         "device-plugin-for-sail",
			ChartVersion: "0.3.2",
			SHA256:       strings.Repeat("a", 64),
			Tier:         1,
			Namespace:    "kube-system",
		}},
		Constraints: Constraints{Kubernetes: ">=1.28", Accelerator: "ppu"},
	}
}

func TestParseAndValidate(t *testing.T) {
	input := `apiVersion: sail/v1alpha1
kind: StackManifest
components:
  - name: device-plugin-for-sail
    chartVersion: 0.3.2
    sha256: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
    tier: 1
    namespace: kube-system
constraints:
  kubernetes: ">=1.28"
  accelerator: ppu
values:
  global:
    imageRegistry: registry.example.com
`
	m, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got := m.Components[0].ChartFileName(); got != "device-plugin-for-sail-0.3.2.tgz" {
		t.Fatalf("ChartFileName() = %q", got)
	}
	if m.Values["global"] == nil {
		t.Fatal("expected values to be decoded")
	}
}

func TestParseRejectsUnknownFieldsAndMultipleDocuments(t *testing.T) {
	valid := `apiVersion: sail/v1alpha1
kind: StackManifest
components:
  - name: device-plugin-for-sail
    chartVersion: 0.3.2
    sha256: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
    tier: 1
    namespace: kube-system
constraints:
  kubernetes: ">=1.28"
  accelerator: ppu
`
	if _, err := Parse(strings.NewReader(valid + "unknown: true\n")); err == nil {
		t.Fatal("expected unknown field error")
	}
	if _, err := Parse(strings.NewReader(valid + "---\n" + valid)); err == nil {
		t.Fatal("expected multiple document error")
	}
}

func TestValidateRejectsInvalidFields(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Manifest)
	}{
		{"api version", func(m *Manifest) { m.APIVersion = "v1" }},
		{"kind", func(m *Manifest) { m.Kind = "Other" }},
		{"empty components", func(m *Manifest) { m.Components = nil }},
		{"duplicate name", func(m *Manifest) { m.Components = append(m.Components, m.Components[0]) }},
		{"invalid name", func(m *Manifest) { m.Components[0].Name = "Device_Plugin" }},
		{"empty chart version", func(m *Manifest) { m.Components[0].ChartVersion = "" }},
		{"path traversal version", func(m *Manifest) { m.Components[0].ChartVersion = "../secret" }},
		{"short digest", func(m *Manifest) { m.Components[0].SHA256 = "abc" }},
		{"non hex digest", func(m *Manifest) { m.Components[0].SHA256 = strings.Repeat("g", 64) }},
		{"zero tier", func(m *Manifest) { m.Components[0].Tier = 0 }},
		{"invalid namespace", func(m *Manifest) { m.Components[0].Namespace = "kube_system" }},
		{"missing kubernetes constraint", func(m *Manifest) { m.Constraints.Kubernetes = "" }},
		{"missing accelerator constraint", func(m *Manifest) { m.Constraints.Accelerator = "" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := testManifest()
			tt.edit(m)
			if err := m.Validate(); err == nil {
				t.Fatal("Validate() error = nil")
			}
		})
	}
}
