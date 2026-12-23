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

package source

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/flytiger-eco/ai-stack-for-sail/infra/pkg/manifest"
)

// LocalSource reads chart archives from a directory. It never searches or
// mutates the source directory.
type LocalSource struct {
	Dir string
}

// NewLocalSource constructs a local chart source rooted at dir.
func NewLocalSource(dir string) *LocalSource {
	return &LocalSource{Dir: dir}
}

// Fetch opens <dir>/<component>-<chartVersion>.tgz.
func (s *LocalSource) Fetch(_ context.Context, component manifest.Component) (io.ReadCloser, error) {
	if s == nil || s.Dir == "" {
		return nil, fmt.Errorf("local chart source directory is empty")
	}
	if component.Name == "" || component.ChartVersion == "" {
		return nil, fmt.Errorf("component name and chartVersion are required")
	}
	// Validate the complete component when using a source directly as well as
	// through the assembler. This keeps untrusted names from escaping Dir.
	m := manifest.Manifest{
		APIVersion:  manifest.APIVersion,
		Kind:        manifest.Kind,
		Components:  []manifest.Component{component},
		Constraints: manifest.Constraints{Kubernetes: "any", Accelerator: "any"},
	}
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("invalid chart component: %w", err)
	}
	path := filepath.Join(s.Dir, component.ChartFileName())
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open chart %q: %w", path, err)
	}
	return f, nil
}
