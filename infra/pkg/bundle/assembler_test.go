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

package bundle

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flytiger-eco/ai-stack-for-sail/infra/pkg/manifest"
	"gopkg.in/yaml.v3"
)

type memorySource struct {
	charts map[string][]byte
	err    error
}

func (s *memorySource) Fetch(_ context.Context, component manifest.Component) (io.ReadCloser, error) {
	if s.err != nil {
		return nil, s.err
	}
	data, ok := s.charts[component.ChartFileName()]
	if !ok {
		return nil, errors.New("chart not found")
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func testBundleManifest(charts map[string][]byte) *manifest.Manifest {
	return &manifest.Manifest{
		APIVersion: manifest.APIVersion,
		Kind:       manifest.Kind,
		Components: []manifest.Component{
			{Name: "z-last-tier-one", ChartVersion: "1.0.0", SHA256: digest(charts["z-last-tier-one-1.0.0.tgz"]), Tier: 1, Namespace: "kube-system"},
			{Name: "a-first-tier-one", ChartVersion: "2.0.0", SHA256: digest(charts["a-first-tier-one-2.0.0.tgz"]), Tier: 1, Namespace: "kube-system"},
			{Name: "exporter", ChartVersion: "3.0.0", SHA256: digest(charts["exporter-3.0.0.tgz"]), Tier: 2, Namespace: "monitoring"},
		},
		Constraints: manifest.Constraints{Kubernetes: ">=1.28", Accelerator: "ppu"},
	}
}

func TestAssemblerCreatesSelfContainedArchive(t *testing.T) {
	charts := map[string][]byte{
		"z-last-tier-one-1.0.0.tgz":  []byte("z chart"),
		"a-first-tier-one-2.0.0.tgz": []byte("a chart"),
		"exporter-3.0.0.tgz":         []byte("exporter chart"),
	}
	m := testBundleManifest(charts)
	outputDir := t.TempDir()
	result, err := (&Assembler{Source: &memorySource{charts: charts}}).Assemble(context.Background(), m, Options{Version: "v0.1.0", OutputDir: outputDir})
	if err != nil {
		t.Fatalf("Assemble() error = %v", err)
	}
	if filepath.Base(result.Path) != "sail-infra-stack-v0.1.0.tgz" {
		t.Fatalf("output path = %q", result.Path)
	}
	entries := readArchive(t, result.Path)
	for _, name := range []string{"stack.yaml", "values/values.yaml", "deploy/helmfile.yaml", "deploy/deploy.sh", "charts/z-last-tier-one-1.0.0.tgz", "charts/a-first-tier-one-2.0.0.tgz", "charts/exporter-3.0.0.tgz"} {
		if _, ok := entries[name]; !ok {
			t.Errorf("archive is missing %s", name)
		}
	}
	if got := entries["charts/exporter-3.0.0.tgz"].data; !bytes.Equal(got, charts["exporter-3.0.0.tgz"]) {
		t.Fatal("chart was modified while assembling")
	}

	var stack Stack
	if err := yaml.Unmarshal(entries["stack.yaml"].data, &stack); err != nil {
		t.Fatal(err)
	}
	if stack.Kind != "StackBundle" || stack.Version != "v0.1.0" || len(stack.Components) != 3 {
		t.Fatalf("unexpected stack: %#v", stack)
	}
	if stack.Components[0].Name != "a-first-tier-one" || stack.Components[1].Name != "z-last-tier-one" || stack.Components[2].Name != "exporter" {
		t.Fatalf("components not sorted by tier/name: %#v", stack.Components)
	}
	if stack.Components[2].SHA256 != digest(charts["exporter-3.0.0.tgz"]) {
		t.Fatal("stack does not contain verified digest")
	}

	helmfile := string(entries["deploy/helmfile.yaml"].data)
	if !strings.Contains(helmfile, "chart: ../charts/exporter-3.0.0.tgz") || !strings.Contains(helmfile, "needs:") {
		t.Fatalf("helmfile missing chart paths or tier dependencies:\n%s", helmfile)
	}
	script := string(entries["deploy/deploy.sh"].data)
	if !strings.Contains(script, "run_tier 1") || !strings.Contains(script, "run_tier 2") || !strings.Contains(script, "pids+=(\"$!\")") {
		t.Fatalf("deploy script missing tier/concurrency logic:\n%s", script)
	}
	if entries["deploy/deploy.sh"].mode&0o111 == 0 {
		t.Fatal("deploy.sh is not executable")
	}
	values := string(entries["values/values.yaml"].data)
	if !strings.Contains(values, "imageRegistry") || !strings.Contains(values, "name: sail-infra-stack") {
		t.Fatal("default values were not rendered")
	}
}

func TestAssemblerRejectsDigestMismatchBeforeWriting(t *testing.T) {
	charts := map[string][]byte{"a-first-tier-one-2.0.0.tgz": []byte("a"), "z-last-tier-one-1.0.0.tgz": []byte("z"), "exporter-3.0.0.tgz": []byte("e")}
	m := testBundleManifest(charts)
	m.Components[0].SHA256 = strings.Repeat("0", 64)
	outputDir := t.TempDir()
	_, err := (&Assembler{Source: &memorySource{charts: charts}}).Assemble(context.Background(), m, Options{Version: "v0.1.0", OutputDir: outputDir})
	if err == nil || !strings.Contains(err.Error(), "sha256 mismatch") {
		t.Fatalf("expected digest mismatch, got %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(outputDir, "sail-infra-stack-v0.1.0.tgz")); !os.IsNotExist(statErr) {
		t.Fatal("output archive was written after verification failure")
	}
}

func TestAssemblerRendersCustomValuesAndValidatesOptions(t *testing.T) {
	charts := map[string][]byte{"a-first-tier-one-2.0.0.tgz": []byte("a"), "z-last-tier-one-1.0.0.tgz": []byte("z"), "exporter-3.0.0.tgz": []byte("e")}
	m := testBundleManifest(charts)
	m.Values = map[string]interface{}{"global": map[string]interface{}{"imageRegistry": "registry.example.com"}}
	assembler := &Assembler{Source: &memorySource{charts: charts}}
	if _, err := assembler.Assemble(context.Background(), m, Options{Version: "../bad", OutputDir: t.TempDir()}); err == nil {
		t.Fatal("expected invalid version error")
	}
	if _, err := assembler.Assemble(context.Background(), m, Options{Version: "v1", OutputDir: ""}); err == nil {
		t.Fatal("expected output directory error")
	}
	result, err := assembler.Assemble(context.Background(), m, Options{Version: "v1", OutputDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	entries := readArchive(t, result.Path)
	if !strings.Contains(string(entries["values/values.yaml"].data), "registry.example.com") {
		t.Fatal("custom values were not rendered")
	}
}

type archivedEntry struct {
	data []byte
	mode int64
}

func readArchive(t *testing.T, path string) map[string]archivedEntry {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	gzipReader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer gzipReader.Close()
	entries := make(map[string]archivedEntry)
	tarReader := tar.NewReader(gzipReader)
	for {
		header, err := tarReader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(tarReader)
		if err != nil {
			t.Fatal(err)
		}
		entries[header.Name] = archivedEntry{data: data, mode: header.Mode}
	}
	return entries
}
