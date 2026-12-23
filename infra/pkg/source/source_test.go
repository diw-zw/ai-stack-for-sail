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
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flytiger-eco/ai-stack-for-sail/infra/pkg/manifest"
)

func testComponent() manifest.Component {
	return manifest.Component{
		Name:         "device-plugin-for-sail",
		ChartVersion: "0.3.2",
		SHA256:       strings.Repeat("a", 64),
		Tier:         1,
		Namespace:    "kube-system",
	}
}

func TestLocalSourceFetch(t *testing.T) {
	dir := t.TempDir()
	component := testComponent()
	want := []byte("chart bytes")
	if err := os.WriteFile(filepath.Join(dir, component.ChartFileName()), want, 0o644); err != nil {
		t.Fatal(err)
	}
	reader, err := NewLocalSource(dir).Fetch(context.Background(), component)
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	got, err := io.ReadAll(reader)
	reader.Close()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("chart bytes = %q, want %q", got, want)
	}
}

func TestLocalSourceRejectsInvalidComponent(t *testing.T) {
	component := testComponent()
	component.ChartVersion = "../outside"
	if _, err := NewLocalSource(t.TempDir()).Fetch(context.Background(), component); err == nil {
		t.Fatal("expected path validation error")
	}
}

func TestHTTPSourceFetch(t *testing.T) {
	component := testComponent()
	want := []byte("remote chart")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/charts/"+component.ChartFileName() {
			t.Errorf("request path = %q", r.URL.Path)
		}
		_, _ = w.Write(want)
	}))
	defer server.Close()

	reader, err := NewHTTPSource(server.URL+"/charts/", server.Client()).Fetch(context.Background(), component)
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	got, err := io.ReadAll(reader)
	reader.Close()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("chart bytes = %q, want %q", got, want)
	}
}

func TestHTTPSourceRejectsBadStatusAndURL(t *testing.T) {
	component := testComponent()
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	if _, err := NewHTTPSource(server.URL, server.Client()).Fetch(context.Background(), component); err == nil {
		t.Fatal("expected HTTP status error")
	}
	if _, err := NewHTTPSource("file:///charts", nil).Fetch(context.Background(), component); err == nil {
		t.Fatal("expected URL scheme error")
	}
}
