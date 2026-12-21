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

package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRootCommandUsesInfraStackName(t *testing.T) {
	if got := NewRootCommand().Use; got != "sail-infra-stack" {
		t.Fatalf("root command name = %q", got)
	}
}

func TestPackCommandWithLocalCharts(t *testing.T) {
	dir := t.TempDir()
	chart := []byte("local chart")
	sum := sha256.Sum256(chart)
	chartName := "device-plugin-for-sail-0.3.2.tgz"
	if err := os.WriteFile(filepath.Join(dir, chartName), chart, 0o644); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(dir, "stack-manifest.yaml")
	manifestYAML := `apiVersion: sail/v1alpha1
kind: StackManifest
components:
  - name: device-plugin-for-sail
    chartVersion: 0.3.2
    sha256: ` + hex.EncodeToString(sum[:]) + `
    tier: 1
    namespace: kube-system
constraints:
  kubernetes: ">=1.28"
  accelerator: ppu
`
	if err := os.WriteFile(manifestPath, []byte(manifestYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	outputDir := filepath.Join(dir, "dist")
	command := NewRootCommand()
	var output bytes.Buffer
	command.SetOut(&output)
	command.SetArgs([]string{"pack", "--manifest", manifestPath, "--charts-dir", dir, "--version", "v0.1.0", "--output", outputDir})
	if err := command.Execute(); err != nil {
		t.Fatalf("pack Execute() error = %v", err)
	}
	if !strings.Contains(output.String(), "sail-infra-stack-v0.1.0.tgz") {
		t.Fatalf("unexpected output: %s", output.String())
	}
	if _, err := os.Stat(filepath.Join(outputDir, "sail-infra-stack-v0.1.0.tgz")); err != nil {
		t.Fatal(err)
	}
}

func TestSmokeCommandLogsAllPlaceholders(t *testing.T) {
	command := NewRootCommand()
	var output bytes.Buffer
	command.SetOut(&output)
	command.SetArgs([]string{"smoke"})
	if err := command.Execute(); err != nil {
		t.Fatalf("smoke Execute() error = %v", err)
	}
	for _, check := range []string{"device-plugin-registration", "ppu-resource-allocatable", "npd-running", "exporter-metrics"} {
		if !strings.Contains(output.String(), check) {
			t.Errorf("smoke output missing %s: %s", check, output.String())
		}
	}
}
