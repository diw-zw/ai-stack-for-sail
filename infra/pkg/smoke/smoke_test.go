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

package smoke

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"testing"
)

func TestDefaultChecksLogPlaceholders(t *testing.T) {
	var output bytes.Buffer
	runner := NewRunner(log.New(&output, "", 0))
	if err := runner.Run(context.Background()); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	for _, name := range []string{DevicePluginRegistration, PPUResourceAllocatable, NPDRunning, ExporterMetrics} {
		if !strings.Contains(output.String(), name) || !strings.Contains(output.String(), "TODO") {
			t.Errorf("output does not contain placeholder for %s: %s", name, output.String())
		}
	}
}

func TestRunnerExecutesImplementedChecksAndStopsOnFailure(t *testing.T) {
	var output bytes.Buffer
	called := false
	runner := &Runner{Logger: log.New(&output, "", 0), Checks: []Check{
		{Name: "implemented", Run: func(context.Context) error { called = true; return nil }},
		{Name: "broken", Run: func(context.Context) error { return errors.New("not healthy") }},
		{Name: "not-reached", Run: func(context.Context) error { t.Fatal("check should not run"); return nil }},
	}}
	if err := runner.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "broken") {
		t.Fatalf("expected wrapped check error, got %v", err)
	}
	if !called || !strings.Contains(output.String(), "implemented") {
		t.Fatal("implemented check did not run")
	}
}

func TestRunnerHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := NewRunner(nil).Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() error = %v, want context.Canceled", err)
	}
}
