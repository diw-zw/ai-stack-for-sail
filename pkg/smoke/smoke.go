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

// Package smoke contains the post-deployment validation entry points.
package smoke

import (
	"context"
	"fmt"
	"log"
)

const (
	DevicePluginRegistration = "device-plugin-registration"
	PPUResourceAllocatable   = "ppu-resource-allocatable"
	NPDRunning               = "npd-running"
	ExporterMetrics          = "exporter-metrics"
)

// Check is one smoke validation. A nil Run function is an intentional
// placeholder for a future Kubernetes/Prometheus implementation.
type Check struct {
	Name        string
	Description string
	Run         func(context.Context) error
}

// DefaultChecks returns the four checks required by the phase-one design.
func DefaultChecks() []Check {
	return []Check{
		{Name: DevicePluginRegistration, Description: "verify the Sail device plugin registers with kubelet"},
		{Name: PPUResourceAllocatable, Description: "verify PPU resources are allocatable on a node"},
		{Name: NPDRunning, Description: "verify node-problem-detector-for-sail pods are Running"},
		{Name: ExporterMetrics, Description: "verify device-exporter-for-sail metrics can be scraped"},
	}
}

// Runner executes checks in declaration order.
type Runner struct {
	Logger *log.Logger
	Checks []Check
}

// NewRunner creates a runner with the default placeholder checks.
func NewRunner(logger *log.Logger) *Runner {
	if logger == nil {
		logger = log.Default()
	}
	return &Runner{Logger: logger, Checks: DefaultChecks()}
}

// Run logs placeholders and executes any checks that already have an
// implementation. Placeholder checks intentionally do not fail the command.
func (r *Runner) Run(ctx context.Context) error {
	if r == nil {
		return fmt.Errorf("smoke runner is nil")
	}
	logger := r.Logger
	if logger == nil {
		logger = log.Default()
	}
	for _, check := range r.Checks {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if check.Run == nil {
			logger.Printf("smoke check %s: TODO - %s", check.Name, check.Description)
			continue
		}
		logger.Printf("smoke check %s: running", check.Name)
		if err := check.Run(ctx); err != nil {
			return fmt.Errorf("smoke check %s: %w", check.Name, err)
		}
		logger.Printf("smoke check %s: passed", check.Name)
	}
	return nil
}
