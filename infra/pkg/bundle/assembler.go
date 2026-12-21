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

// Package bundle assembles self-contained sail-infra-stack chart bundles.
package bundle

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/flytiger-eco/ai-stack-for-sail/infra/pkg/manifest"
	"github.com/flytiger-eco/ai-stack-for-sail/infra/pkg/source"
	"gopkg.in/yaml.v3"
)

var bundleVersionPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]*$`)

// Assembler fetches, verifies, renders, and archives a stack.
type Assembler struct {
	Source source.ChartSource
}

// Options controls one bundle build.
type Options struct {
	Version   string
	OutputDir string
}

// Result describes the generated archive.
type Result struct {
	Path  string
	Stack Stack
}

// Stack is the rendered stack.yaml document.
type Stack struct {
	APIVersion  string               `yaml:"apiVersion" json:"apiVersion"`
	Kind        string               `yaml:"kind" json:"kind"`
	Version     string               `yaml:"version" json:"version"`
	Components  []StackComponent     `yaml:"components" json:"components"`
	Constraints manifest.Constraints `yaml:"constraints" json:"constraints"`
}

// StackComponent records both deployment metadata and the verified chart pin.
type StackComponent struct {
	Name         string `yaml:"name" json:"name"`
	Chart        string `yaml:"chart" json:"chart"`
	ChartVersion string `yaml:"chartVersion" json:"chartVersion"`
	SHA256       string `yaml:"sha256" json:"sha256"`
	Tier         int    `yaml:"tier" json:"tier"`
	Namespace    string `yaml:"namespace" json:"namespace"`
}

// Assemble builds sail-infra-stack-<version>.tgz in opts.OutputDir.
// All chart bytes are verified before the output archive is created.
func (a *Assembler) Assemble(ctx context.Context, m *manifest.Manifest, opts Options) (Result, error) {
	if a == nil || a.Source == nil {
		return Result{}, errors.New("chart source is required")
	}
	if err := m.Validate(); err != nil {
		return Result{}, fmt.Errorf("validate manifest: %w", err)
	}
	if err := validateBundleVersion(opts.Version); err != nil {
		return Result{}, err
	}
	if opts.OutputDir == "" {
		return Result{}, errors.New("output directory is required")
	}

	components := append([]manifest.Component(nil), m.Components...)
	sort.Slice(components, func(i, j int) bool {
		if components[i].Tier != components[j].Tier {
			return components[i].Tier < components[j].Tier
		}
		return components[i].Name < components[j].Name
	})

	archiveFiles := make(map[string]archiveFile, len(components)+4)
	stackComponents := make([]StackComponent, 0, len(components))
	for _, component := range components {
		data, err := fetchAndVerify(ctx, a.Source, component)
		if err != nil {
			return Result{}, err
		}
		chartPath := "charts/" + component.ChartFileName()
		archiveFiles[chartPath] = archiveFile{data: data, mode: 0o644}
		stackComponents = append(stackComponents, StackComponent{
			Name:         component.Name,
			Chart:        chartPath,
			ChartVersion: component.ChartVersion,
			SHA256:       strings.ToLower(component.SHA256),
			Tier:         component.Tier,
			Namespace:    component.Namespace,
		})
	}

	stack := Stack{
		APIVersion:  manifest.APIVersion,
		Kind:        "StackBundle",
		Version:     opts.Version,
		Components:  stackComponents,
		Constraints: m.Constraints,
	}
	stackYAML, err := yaml.Marshal(stack)
	if err != nil {
		return Result{}, fmt.Errorf("render stack.yaml: %w", err)
	}
	valuesYAML, err := renderValues(m.Values)
	if err != nil {
		return Result{}, fmt.Errorf("render values.yaml: %w", err)
	}
	helmfileYAML, err := renderHelmfile(stackComponents)
	if err != nil {
		return Result{}, fmt.Errorf("render helmfile.yaml: %w", err)
	}

	archiveFiles["stack.yaml"] = archiveFile{data: stackYAML, mode: 0o644}
	archiveFiles["values/values.yaml"] = archiveFile{data: valuesYAML, mode: 0o644}
	archiveFiles["deploy/helmfile.yaml"] = archiveFile{data: helmfileYAML, mode: 0o644}
	archiveFiles["deploy/deploy.sh"] = archiveFile{data: []byte(renderDeployScript(stackComponents)), mode: 0o755}

	archive, err := makeArchive(archiveFiles)
	if err != nil {
		return Result{}, fmt.Errorf("create bundle archive: %w", err)
	}
	if err := os.MkdirAll(opts.OutputDir, 0o755); err != nil {
		return Result{}, fmt.Errorf("create output directory: %w", err)
	}
	outputPath := filepath.Join(opts.OutputDir, "sail-infra-stack-"+opts.Version+".tgz")
	if err := os.WriteFile(outputPath, archive, 0o644); err != nil {
		return Result{}, fmt.Errorf("write bundle: %w", err)
	}
	return Result{Path: outputPath, Stack: stack}, nil
}

func fetchAndVerify(ctx context.Context, src source.ChartSource, component manifest.Component) ([]byte, error) {
	reader, err := src.Fetch(ctx, component)
	if err != nil {
		return nil, fmt.Errorf("fetch component %q: %w", component.Name, err)
	}
	if reader == nil {
		return nil, fmt.Errorf("fetch component %q: source returned a nil reader", component.Name)
	}
	defer reader.Close()
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("read component %q chart: %w", component.Name, err)
	}
	sum := sha256.Sum256(data)
	actual := hex.EncodeToString(sum[:])
	if !strings.EqualFold(actual, component.SHA256) {
		return nil, fmt.Errorf("component %q sha256 mismatch: expected %s, got %s", component.Name, component.SHA256, actual)
	}
	return data, nil
}

func validateBundleVersion(version string) error {
	if version == "" {
		return errors.New("bundle version is required")
	}
	if len(version) > 128 || !bundleVersionPattern.MatchString(version) || version == "." || version == ".." {
		return fmt.Errorf("invalid bundle version %q", version)
	}
	return nil
}

func renderValues(custom map[string]interface{}) ([]byte, error) {
	if custom != nil {
		return yaml.Marshal(custom)
	}
	return yaml.Marshal(map[string]interface{}{
		"global": map[string]interface{}{
			"name":          "sail-infra-stack",
			"imageRegistry": "",
			"nodeSelector":  map[string]string{},
		},
	})
}

type helmfileDocument struct {
	HelmDefaults helmDefaults      `yaml:"helmDefaults"`
	Releases     []helmfileRelease `yaml:"releases"`
}

type helmDefaults struct {
	Wait bool `yaml:"wait"`
}

type helmfileRelease struct {
	Name            string   `yaml:"name"`
	Namespace       string   `yaml:"namespace"`
	Chart           string   `yaml:"chart"`
	CreateNamespace bool     `yaml:"createNamespace"`
	Values          []string `yaml:"values"`
	Needs           []string `yaml:"needs,omitempty"`
}

func renderHelmfile(components []StackComponent) ([]byte, error) {
	releases := make([]helmfileRelease, 0, len(components))
	for i, component := range components {
		release := helmfileRelease{
			Name:            component.Name,
			Namespace:       component.Namespace,
			Chart:           "../" + component.Chart,
			CreateNamespace: true,
			Values:          []string{"../values/values.yaml"},
		}
		if component.Tier > 1 {
			previousTier := component.Tier - 1
			for _, candidate := range components {
				if candidate.Tier == previousTier {
					release.Needs = append(release.Needs, candidate.Namespace+"/"+candidate.Name)
				}
			}
			// A gap in tier numbers must not silently remove ordering.
			if len(release.Needs) == 0 {
				for _, candidate := range components[:i] {
					if candidate.Tier < component.Tier {
						release.Needs = append(release.Needs, candidate.Namespace+"/"+candidate.Name)
					}
				}
			}
		}
		releases = append(releases, release)
	}
	return yaml.Marshal(helmfileDocument{HelmDefaults: helmDefaults{Wait: true}, Releases: releases})
}

type archiveFile struct {
	data []byte
	mode int64
}

func makeArchive(files map[string]archiveFile) ([]byte, error) {
	var buffer bytes.Buffer
	gzipWriter := gzip.NewWriter(&buffer)
	gzipWriter.Header.ModTime = time.Unix(0, 0)
	tarWriter := tar.NewWriter(gzipWriter)

	names := make([]string, 0, len(files)+4)
	directories := map[string]bool{"charts/": true, "values/": true, "deploy/": true}
	for name := range files {
		names = append(names, name)
	}
	for name := range directories {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if directories[name] {
			header := &tar.Header{Name: name, Typeflag: tar.TypeDir, Mode: 0o755, ModTime: time.Unix(0, 0)}
			if err := tarWriter.WriteHeader(header); err != nil {
				return nil, err
			}
			continue
		}
		file := files[name]
		header := &tar.Header{Name: name, Mode: file.mode, Size: int64(len(file.data)), ModTime: time.Unix(0, 0)}
		if err := tarWriter.WriteHeader(header); err != nil {
			return nil, err
		}
		if _, err := tarWriter.Write(file.data); err != nil {
			return nil, err
		}
	}
	if err := tarWriter.Close(); err != nil {
		return nil, err
	}
	if err := gzipWriter.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
