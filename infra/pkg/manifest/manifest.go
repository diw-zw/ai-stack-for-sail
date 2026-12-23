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

// Package manifest defines and validates the stack-manifest.yaml schema.
package manifest

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	// APIVersion is the manifest API version understood by this tool.
	APIVersion = "sail/v1alpha1"
	// Kind is the manifest document kind.
	Kind = "StackManifest"
)

var (
	dnsLabelPattern     = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)
	chartVersionPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]*$`)
)

// Manifest is the source of truth for component chart versions and digests.
// Values, when specified, is rendered as values/values.yaml in the bundle.
type Manifest struct {
	APIVersion  string                 `yaml:"apiVersion" json:"apiVersion"`
	Kind        string                 `yaml:"kind" json:"kind"`
	Components  []Component            `yaml:"components" json:"components"`
	Constraints Constraints            `yaml:"constraints" json:"constraints"`
	Values      map[string]interface{} `yaml:"values,omitempty" json:"values,omitempty"`
}

// Component pins one component's chart and deployment tier.
type Component struct {
	Name         string `yaml:"name" json:"name"`
	ChartVersion string `yaml:"chartVersion" json:"chartVersion"`
	SHA256       string `yaml:"sha256" json:"sha256"`
	Tier         int    `yaml:"tier" json:"tier"`
	Namespace    string `yaml:"namespace" json:"namespace"`
}

// Constraints describes the environment in which the stack is supported.
type Constraints struct {
	Kubernetes  string `yaml:"kubernetes" json:"kubernetes"`
	Accelerator string `yaml:"accelerator" json:"accelerator"`
}

// ChartFileName returns the immutable chart artifact name for a component.
func (c Component) ChartFileName() string {
	return c.Name + "-" + c.ChartVersion + ".tgz"
}

// Load reads and strictly decodes a manifest from path.
func Load(path string) (*Manifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open manifest: %w", err)
	}
	defer f.Close()

	m, err := Parse(f)
	if err != nil {
		return nil, fmt.Errorf("parse manifest %q: %w", path, err)
	}
	return m, nil
}

// Parse decodes exactly one YAML document and validates it.
func Parse(r io.Reader) (*Manifest, error) {
	decoder := yaml.NewDecoder(r)
	decoder.KnownFields(true)

	var m Manifest
	if err := decoder.Decode(&m); err != nil {
		return nil, err
	}

	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, errors.New("manifest must contain exactly one YAML document")
		}
		return nil, err
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return &m, nil
}

// Validate checks all manifest fields before any chart is fetched or written.
func (m *Manifest) Validate() error {
	if m == nil {
		return errors.New("manifest is nil")
	}
	if m.APIVersion != APIVersion {
		return fmt.Errorf("apiVersion must be %q", APIVersion)
	}
	if m.Kind != Kind {
		return fmt.Errorf("kind must be %q", Kind)
	}
	if len(m.Components) == 0 {
		return errors.New("components must contain at least one component")
	}
	if strings.TrimSpace(m.Constraints.Kubernetes) == "" {
		return errors.New("constraints.kubernetes is required")
	}
	if strings.TrimSpace(m.Constraints.Accelerator) == "" {
		return errors.New("constraints.accelerator is required")
	}

	seen := make(map[string]struct{}, len(m.Components))
	for i, c := range m.Components {
		prefix := fmt.Sprintf("components[%d]", i)
		if err := validateDNSLabel(c.Name, "name"); err != nil {
			return fmt.Errorf("%s: %w", prefix, err)
		}
		if _, ok := seen[c.Name]; ok {
			return fmt.Errorf("%s: duplicate component name %q", prefix, c.Name)
		}
		seen[c.Name] = struct{}{}
		if c.ChartVersion == "" {
			return fmt.Errorf("%s: chartVersion is required", prefix)
		}
		if len(c.ChartVersion) > 128 || !chartVersionPattern.MatchString(c.ChartVersion) || c.ChartVersion == "." || c.ChartVersion == ".." {
			return fmt.Errorf("%s: chartVersion %q contains invalid characters", prefix, c.ChartVersion)
		}
		if len(c.SHA256) != 64 {
			return fmt.Errorf("%s: sha256 must be a 64-character hexadecimal digest", prefix)
		}
		if _, err := hex.DecodeString(c.SHA256); err != nil {
			return fmt.Errorf("%s: sha256 must be hexadecimal: %w", prefix, err)
		}
		if c.Tier < 1 {
			return fmt.Errorf("%s: tier must be greater than zero", prefix)
		}
		if err := validateDNSLabel(c.Namespace, "namespace"); err != nil {
			return fmt.Errorf("%s: %w", prefix, err)
		}
	}
	return nil
}

func validateDNSLabel(value, field string) error {
	if value == "" {
		return fmt.Errorf("%s is required", field)
	}
	if len(value) > 63 || !dnsLabelPattern.MatchString(value) {
		return fmt.Errorf("%s %q must be a lowercase DNS label", field, value)
	}
	return nil
}
