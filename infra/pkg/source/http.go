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
	"net/http"
	"net/url"
	"strings"

	"github.com/flytiger-eco/ai-stack-for-sail/infra/pkg/manifest"
)

// HTTPSource fetches charts from a repository URL. The chart filename is
// appended to BaseURL using the same convention as LocalSource.
type HTTPSource struct {
	BaseURL string
	Client  *http.Client
}

// NewHTTPSource constructs an HTTP source. A nil client uses http.DefaultClient.
func NewHTTPSource(baseURL string, client *http.Client) *HTTPSource {
	return &HTTPSource{BaseURL: strings.TrimRight(baseURL, "/"), Client: client}
}

// Fetch downloads a chart and rejects non-2xx responses.
func (s *HTTPSource) Fetch(ctx context.Context, component manifest.Component) (io.ReadCloser, error) {
	if s == nil || s.BaseURL == "" {
		return nil, fmt.Errorf("HTTP chart source base URL is empty")
	}
	m := manifest.Manifest{
		APIVersion:  manifest.APIVersion,
		Kind:        manifest.Kind,
		Components:  []manifest.Component{component},
		Constraints: manifest.Constraints{Kubernetes: "any", Accelerator: "any"},
	}
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("invalid chart component: %w", err)
	}
	base, err := url.Parse(s.BaseURL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf("invalid HTTP chart source URL %q", s.BaseURL)
	}
	if base.Scheme != "http" && base.Scheme != "https" {
		return nil, fmt.Errorf("unsupported HTTP chart source scheme %q", base.Scheme)
	}
	base.RawQuery = ""
	base.Fragment = ""
	base.Path = strings.TrimRight(base.Path, "/") + "/" + component.ChartFileName()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create chart request: %w", err)
	}
	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch chart %q: %w", component.ChartFileName(), err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		resp.Body.Close()
		return nil, fmt.Errorf("fetch chart %q: unexpected HTTP status %s", component.ChartFileName(), resp.Status)
	}
	return resp.Body, nil
}
